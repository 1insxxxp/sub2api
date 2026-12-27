"""Check Image Studio with local synthetic data and intercepted generation calls."""

import argparse
import io
import json
from pathlib import Path
from urllib.parse import urlsplit

from PIL import Image, ImageDraw
from playwright.sync_api import expect, sync_playwright

from check_orders import SETTINGS, USER
from check_public import intercept
from workspace_assertions import assert_support_toolbar_clearance


BASE = '/api/v1/user/images'
RATIOS = [dict(ratio='1:1', size='1024x1024', billing_tier='1K'),
          dict(ratio='16:9', size='1536x864', billing_tier='2K')]
QUALITIES = [dict(quality=q, label=q, billing_tier=q, estimated_cost=cost)
             for q, cost in [('1K', .03), ('2K', .07), ('4K', .16)]]
MODEL = dict(model='gpt-image-2', label='产品与插画 ' + 'studio-' * 8,
             capabilities=['generation', 'edit'])
CONFIG = dict(enabled=True, aspect_ratios=RATIOS, max_reference_image_mb=20,
              retention_days=30, max_images_per_user=100)


def image_bytes():
    image = Image.new('RGB', (640, 480), '#e9f0f7')
    draw = ImageDraw.Draw(image)
    draw.rectangle((0, 350, 640, 480), fill='#cfddd8')
    draw.ellipse((190, 365, 465, 411), fill='#a4b8bc')
    draw.rounded_rectangle((230, 105, 410, 385), 26, fill='#ffffff', outline='#386474', width=3)
    draw.rectangle((267, 65, 371, 108), fill='#78a5b7')
    draw.rounded_rectangle((251, 177, 389, 296), 8, fill='#d7e8ee')
    draw.ellipse((292, 194, 348, 250), fill='#f0b366')
    output = io.BytesIO()
    image.save(output, format='PNG')
    return output.getvalue()


PNG = image_bytes()


def check(browser, args, width, theme):
    palette = {768: 'teal', 1024: 'coral', 1280: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=920), has_touch=width < 1024,
                                  locale='zh-CN', color_scheme=theme, reduced_motion='reduce', service_workers='block')
    group = dict(id=9, name='产品摄影 ' + 'P' * 40, platform='openai', models=[MODEL, dict(MODEL, model='gpt-image-2.6', label='GIF', output_formats=['gif'], edit_output_formats=['gif'])],
                 qualities=QUALITIES, prices=[])
    key = dict(id=15, name='设计团队 ' + 'W' * 50, group_id=9, group=group, status='active', expires_at=None)
    rows = [dict(id=n, user_id=23, mode='generation', model='gpt-image-2', prompt='白色香氛瓶，柔和自然光。' * 30,
                 aspect_ratio='1:1', size='1024x1024', image_url=f'http://127.0.0.1:{args.port}/fixture-image/{n}.png',
                 cost=.03, bytes=len(PNG), mime_type='image/png', created_at='2026-12-20T12:00:00Z') for n in range(1, 5)]
    state = dict(config=0, history=0, fail_history=False, submit_failure=True)
    errors, submissions, edits, deleted, tasks = [], [], [], [], {}

    def respond(route):
        request = route.request
        url = urlsplit(request.url)
        path = url.path
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if path.startswith('/fixture-image/') or path.endswith('/download'):
            return route.fulfill(content_type='image/png', body=PNG)
        if request.method == 'GET' and path == '/api/v1/auth/me':
            return route.fulfill(json=dict(code=0, data=USER))
        if request.method == 'GET' and path == '/api/v1/keys':
            return route.fulfill(json=dict(code=0, data=dict(items=[key], total=1)))
        if request.method == 'GET' and path == BASE + '/config':
            state['config'] += 1
            if state['config'] == 1:
                return route.fulfill(status=503, json=dict(code=503, message='连接暂不可用'))
            return route.fulfill(json=dict(code=0, data=CONFIG))
        if request.method == 'GET' and path == BASE + '/options':
            return route.fulfill(json=dict(code=0, data=dict(enabled=True, default_group_id=9, groups=[group])))
        if request.method == 'GET' and path == BASE:
            state['history'] += 1
            if state['fail_history']:
                return route.fulfill(status=503, json=dict(code=503, message='历史暂不可用'))
            return route.fulfill(json=dict(code=0, data=dict(items=rows, total=len(rows))))
        if request.method == 'GET' and path == BASE + '/tasks':
            return route.fulfill(json=dict(code=0, data=dict(items=[], total=0)))
        if request.method == 'GET' and path.startswith(BASE + '/tasks/'):
            return route.fulfill(json=dict(code=0, data=tasks[int(path.rsplit('/', 1)[1])]))
        if request.method == 'POST' and path == BASE + '/tasks':
            submissions.append(request.post_data_json)
            if state['submit_failure']:
                return route.fulfill(status=503, json=dict(code=503, message='生成失败'))
            task = dict(request.post_data_json, id=100 + len(submissions), status='succeeded', mode='generation', image=rows[len(submissions) % 4])
            tasks[task['id']] = task
            return route.fulfill(json=dict(code=0, data=task))
        if request.method == 'POST' and path == BASE + '/edit':
            edits.append(request.post_data_buffer)
            return route.fulfill(json=dict(code=0, data=dict(rows[0], mode='edit')))
        if request.method == 'DELETE' and path.startswith(BASE + '/'):
            deleted.append(path)
            return route.fulfill(json=dict(code=0, data=dict(deleted=True)))
        if request.method != 'GET':
            errors.append('Unexpected mutation ' + path)
            return route.abort()
        if path.startswith('/v1/'):
            errors.append('Unexpected gateway request ' + path)
            return route.abort()
        return intercept(route, args.port, SETTINGS)

    context.route('**/*', respond)
    context.add_init_script(f"""
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('passion-ui.appearance.v1', '{json.dumps(dict(palette=palette))}');
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', '{json.dumps(USER)}');
      localStorage.setItem('user_guide_23_user_v4_interactive', 'true');
    """)
    page = context.new_page()
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.set_default_timeout(6000)
    page.goto(f'http://127.0.0.1:{args.port}/images')
    root = page.locator('.image-studio-shell')
    assert_support_toolbar_clearance(page, '.image-studio-shell', ('image-studio', width, theme))
    dialog = page.locator('dialog[open]').last

    def inspect(label):
        # Generation and recovery states may intentionally focus the failure/result
        # panel and scroll the workspace. Measure the page header from its normal
        # top-of-page position so the responsive alignment assertion tests layout,
        # rather than the current scroll offset.
        page.evaluate('window.scrollTo(0, 0)')
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1'), (width, theme, label)
        assert root.evaluate('e => e.scrollWidth <= e.clientWidth + 1'), (width, theme, label)
        if width <= 639:
            heading = root.locator('.p-page-title').bounding_box()
            actions = root.locator('[data-page-actions]').bounding_box()
            heading_center = heading['y'] + heading['height'] / 2
            action_center = actions['y'] + actions['height'] / 2
            assert abs(heading_center - action_center) <= 4, (width, label, heading, actions)
            heading_right = heading['x'] + heading['width']
            actions_right = actions['x'] + actions['width']
            assert actions_right <= width - 8 and actions['x'] > heading_right, (width, label, heading, actions)
        for card in root.locator('.image-studio-image-card').all():
            assert card.evaluate('e => e.scrollHeight <= e.clientHeight + 1'), (width, theme, 'history card clipping')
        for panel in page.locator('dialog[open]').all():
            assert panel.evaluate('e => e.scrollWidth <= e.clientWidth + 1'), (width, label, 'dialog')
        assert root.evaluate("e => e.closest('.passion-ui').dataset.palette") == palette
        assert root.evaluate("e => e.closest('.passion-ui').dataset.theme") == theme
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'images-{width}-{theme}-{label}.png', full_page=True)

    root.locator('.p-alert').get_by_role('button', name='重试').click()
    expect(root.locator('.image-studio-image-card')).to_have_count(4)
    expect(root.get_by_test_id('image-studio-current-preview').locator('img')).to_be_visible()
    expect(root.get_by_test_id('image-studio-model-select')).to_have_value(MODEL['label'])
    expect(page.locator('.floating-support .support-toolbar')).to_be_visible()
    inspect('overview')

    expected_focus_border = 'rgb(82, 82, 91)' if theme == 'light' else 'rgb(212, 212, 216)'

    def assert_neutral_focus(target, control, label):
        target.focus()
        styles = control.evaluate('''element => {
          const control = getComputedStyle(element)
          const focused = element.matches('textarea') ? element : element.querySelector('input[role="combobox"]')
          return {
            border: control.borderTopColor,
            shadow: control.boxShadow,
            outline: getComputedStyle(focused).outlineStyle,
          }
        }''')
        assert styles['border'] == expected_focus_border, (width, theme, label, styles)
        assert '0px 0px 0px 2px' not in styles['shadow'], (width, theme, label, styles)
        assert styles['outline'] == 'none', (width, theme, label, styles)

    prompt = root.get_by_test_id('image-studio-prompt')
    assert_neutral_focus(prompt, prompt, 'prompt focus')
    model = root.get_by_test_id('image-studio-model-select')
    assert_neutral_focus(model, model.locator('xpath=..'), 'model focus')
    model.click()
    model.fill('没有这个模型')
    expect(root.locator('.p-option-message')).to_be_visible()
    page.keyboard.press('Escape')
    expect(model).to_have_value(MODEL['label'])
    root.locator('.image-studio-quality-picker').locator('label').filter(has_text='4K').click()
    root.locator('.image-studio-count-picker').locator('label').filter(has_text='4').click()
    expect(root.locator('.image-studio-cost-preview strong')).to_contain_text('$0.64')
    ratio = root.get_by_role('combobox', name='图片比例')
    ratio.press('Enter')
    root.get_by_role('option', name='16:9', exact=False).click()
    prompt.fill('玻璃香氛瓶，日光下的产品摄影。')
    root.get_by_test_id('image-studio-generate-button').click()
    expect(root.get_by_test_id('image-studio-failure-panel')).to_be_visible()
    expect(page.locator('.toast-panel')).to_have_count(0)
    inspect('failure')
    state['submit_failure'] = False
    root.get_by_test_id('image-studio-retry-1k-button').click()
    expect(root.get_by_test_id('image-studio-current-result-grid').locator('img')).to_have_count(4)
    assert len(submissions) == 8 and submissions[-1]['quality'] == '1K'
    assert submissions[-1]['api_key_id'] == 15 and submissions[-1]['group_id'] == 9
    assert submissions[-1]['aspect_ratio'] == '16:9'
    root.locator('.image-studio-result-tile-preview').first.click()
    expect(dialog.locator('img')).to_be_visible()
    expect(dialog.get_by_test_id('image-studio-preview-position')).to_have_text('1 / 4')
    page.keyboard.press('ArrowRight')
    expect(dialog.get_by_test_id('image-studio-preview-position')).to_have_text('2 / 4')
    dialog.locator('summary').click()
    inspect('preview')
    dialog.get_by_test_id('image-studio-preview-delete').click()
    expect(page.locator('dialog[open]')).to_have_count(2)
    page.keyboard.press('Tab')
    expect(page.locator('dialog[open]')).to_have_count(2)
    inspect('delete')
    page.keyboard.press('Escape')
    expect(page.locator('dialog[open]')).to_have_count(1)
    expect(dialog.get_by_test_id('image-studio-preview-delete')).to_be_focused()
    assert not deleted
    dialog.get_by_test_id('image-studio-preview-reference').click()
    expect(page.locator('dialog[open]')).to_have_count(0)
    expect(root.get_by_test_id('image-studio-reference-preview')).to_have_count(1)
    root.get_by_role('button', name='移除', exact=True).click()
    root.locator('input[type=file]').set_input_files(dict(name='香氛瓶.png', mimeType='image/png', buffer=PNG))
    expect(root.get_by_test_id('image-studio-reference-preview')).to_have_count(1)
    root.locator('.image-studio-count-picker').locator('label').filter(has_text='1').click()
    inspect('edit')
    root.get_by_test_id('image-studio-generate-button').click()
    expect(root.get_by_test_id('image-studio-current-preview')).to_be_visible()
    assert len(edits) == 1 and b'name="image"' in edits[0]
    state['fail_history'] = True
    root.get_by_role('button', name='刷新', exact=True).click()
    expect(root.locator('.image-studio-gallery .p-alert')).to_be_visible()
    expect(root.locator('.image-studio-image-card')).to_have_count(4)
    state['fail_history'] = False
    root.locator('.image-studio-gallery .p-alert button').click()
    expect(root.locator('.image-studio-gallery .p-alert')).to_have_count(0)
    assert not errors, errors
    context.close()
    print(f'image-studio {width} {theme} {palette} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1280, 1440])
    parser.add_argument('--screenshots', type=Path)
    options = parser.parse_args()
    if options.screenshots:
        options.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
        for size in options.widths:
            for mode in ('light', 'dark'):
                check(browser, options, size, mode)
        browser.close()
