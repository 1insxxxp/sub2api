"""Check connection-test UI with synthetic streams and no real model calls."""
import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright
from check_admin import ADMIN, mock_api
from check_operations import MOCKS
from check_public import intercept
from workspace_assertions import assert_mobile_button_surfaces


MODELS = [dict(id='gpt-first', display_name='GPT-' + 'long-model-name-' * 6),
          dict(id='gpt-second', display_name='GPT Second'),
          dict(id='gpt-image-2', display_name='Image Preview')]
PIXEL = 'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAusB9Wl2nksAAAAASUVORK5CYII='
READ_POSTS = {'/admin/accounts/today-stats/batch', '/admin/accounts/usage/batch',
              '/admin/accounts/upstream-balances/refresh'}


def check(browser, args, width, theme):
    ctx = browser.new_context(viewport=dict(width=width, height=720 if width < 768 else 900),
                              has_touch=width < 1024, locale='zh-CN', service_workers='block',
                              reduced_motion='reduce' if theme == 'light' else 'no-preference')
    errors, probes = [], []

    def respond(route):
        req, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        path = url.path.removeprefix('/api/v1')
        if path == '/admin/accounts/3/models' and req.method == 'GET':
            return route.fulfill(json=dict(code=0, data=MODELS))
        if path == '/admin/accounts/3/test' and req.method == 'POST':
            body = req.post_data_json
            probes.append(body)
            model = body['model_id']
            events = [dict(type='test_start', model=model)]
            if model == 'gpt-second':
                events.append(dict(type='error', error='Synthetic upstream failure ' + 'long-error-' * 40))
            else:
                events.append(dict(type='content', text='Synthetic reply ' + 'long-content-' * 80))
                if model == 'gpt-image-2':
                    events.append(dict(type='image', image_url=PIXEL, mime_type='image/png'))
                events.append(dict(type='test_complete', success=True))
            return route.fulfill(content_type='text/event-stream',
                                 body=''.join('data: ' + json.dumps(event) + '\n\n' for event in events))
        if req.method != 'GET' and not (req.method == 'POST' and path in READ_POSTS):
            errors.append((req.method, path))
            return route.abort()
        if url.path.startswith('/api/'):
            return mock_api(route, args.port)
        if req.resource_type == 'document':
            return intercept(route, args.port, MOCKS['/settings/public'])
        return route.continue_()

    ctx.route('**/*', respond)
    ctx.add_init_script(f"""
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', JSON.stringify({json.dumps(ADMIN)}));
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
    """)
    page = ctx.new_page()
    page.set_default_timeout(8000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/admin/accounts')
    rows = page.locator('[data-mobile-table-row]' if width < 1024 else 'tbody tr[data-row-id]')
    expect(rows).to_have_count(3, timeout=15000)
    row = rows.last
    opener = row.get_by_role('button', name='测试连接', exact=True)
    if not opener.count():
        row.get_by_role('button', name='更多', exact=True).click()
        opener = page.get_by_role('menuitem', name='测试连接', exact=True)
    opener.click()
    panel = page.get_by_role('dialog', name='测试账号连接', exact=True)
    expect(panel).to_be_visible()
    page.mouse.move(0, 0)
    expected_field_edge = 'rgb(232, 232, 232)' if theme == 'light' else 'rgb(56, 56, 56)'
    expected_button_edge = 'rgb(235, 235, 235)' if theme == 'light' else 'rgb(51, 51, 51)'
    expect(panel.locator('.p-select-trigger').first).to_have_css('border-color', expected_field_edge)
    secondary_button = panel.locator('.batch-test-actions .p-button[data-variant="secondary"]').first
    button_edge = secondary_button.evaluate('''el => ({
      border: getComputedStyle(el).borderColor,
      token: getComputedStyle(el.closest('.passion-ui')).getPropertyValue('--p-color-button-border').trim(),
    })''')
    assert button_edge['border'] == expected_button_edge, (expected_button_edge, button_edge)
    expect(panel.get_by_text('准备测试。点击"开始测试"按钮开始...')).to_be_visible()
    assert not probes
    if width < 768:
        assert_mobile_button_surfaces(panel.locator('.batch-test-actions .p-button'))
    for button in panel.locator('.batch-test-actions button').all():
        expect(button).to_be_in_viewport(ratio=0.99)
        if width < 1024:
            assert button.bounding_box()['height'] >= 44
    page.screenshot(path=args.screenshots / f'account-test-idle-{width}-{theme}.png', animations='disabled')
    panel.get_by_role('button', name='测试全部模型', exact=True).click()
    expect(panel.locator('.batch-test-result')).to_have_count(3)
    expect(panel.locator('progress')).to_have_attribute('value', '3')
    success = panel.locator('.batch-test-result [data-tone="success"]')
    expect(success).to_have_count(2)
    for badge in success.all():
        expect(badge).to_have_css('color', 'rgb(5, 116, 73)' if theme == 'light' else 'rgb(74, 222, 153)')
        expect(badge.locator('span').first).to_have_css('background-color', badge.evaluate('el => getComputedStyle(el).color'))
    expect(panel.locator('.batch-test-error')).to_contain_text('Synthetic upstream failure')
    assert len(probes) == 3
    panel.locator('.modal-body').evaluate('el => el.scrollTop = el.scrollHeight')
    page.screenshot(path=args.screenshots / f'account-test-batch-{width}-{theme}.png', animations='disabled')
    assert panel.evaluate('el => el.scrollWidth <= el.clientWidth + 1')
    assert panel.locator('.modal-body').evaluate('el => el.scrollWidth <= el.clientWidth + 1')
    for summary in panel.locator('details summary').all():
        summary.click()
        expect(summary.locator('..')).to_contain_text('Synthetic reply')

    select = panel.get_by_role('combobox', name='选择测试模型', exact=True)
    select.click()
    page.get_by_role('option', name='Image Preview', exact=True).click()
    panel.get_by_role('button', name='开始测试', exact=True).click()
    image = panel.locator('button.account-test-image')
    expect(image).to_be_visible()
    image.press('Enter')
    lightbox = page.locator('dialog[open]')
    expect(lightbox.locator('img')).to_have_attribute('src', PIXEL)
    page.keyboard.press('Escape')
    expect(lightbox).to_have_count(0)
    expect(panel).to_be_visible()
    expect(image).to_be_focused()
    panel.get_by_role('button', name='关闭', exact=True).last.click()
    expect(panel).to_be_hidden()
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
    assert not errors, errors
    ctx.close()
    print(f'account test {width} {theme} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path, required=True)
    parser.add_argument('--chrome', default='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
    args = parser.parse_args()
    args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as pw:
        browser = pw.chromium.launch(executable_path=args.chrome)
        for width in (320, 390, 768, 1024, 1280, 1440):
            for theme in ('light', 'dark'):
                check(browser, args, width, theme)
        browser.close()
