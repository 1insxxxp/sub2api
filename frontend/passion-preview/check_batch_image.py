"""Local batch-image fixtures. Never forward a gateway call or a mutation."""

import argparse
import base64
import json
import re
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright

from check_orders import SETTINGS, USER
from check_public import intercept


BASE = '/v1/images/batches'
MODEL = 'gemini-3-pro-image-preview'
PNG = base64.b64decode('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=')


def check(browser, args, width, theme):
    palette = {768: 'teal', 1024: 'coral', 1280: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=880), has_touch=width < 1024,
                                  locale='zh-CN', color_scheme=theme, reduced_motion='reduce', service_workers='block')
    group = dict(id=7, name='创意设计', platform='gemini', allow_batch_image_generation=True)
    key = dict(id=3, name='工作室', status='active', key='synthetic', group=group)
    keys = [key, dict(key, id=8, name='无权限', group=dict(group, allow_batch_image_generation=False))]
    job = dict(id='one', task_name='春季产品图', model=MODEL, created_at=1797816000, success_count=1, fail_count=1,
               item_count=2, actual_cost=1.25, hold_amount=1.5, estimated_cost=1.5, status='completed')
    jobs = [job, dict(job, id='child', parent_batch_id='one', task_name='补图', success_count=1, fail_count=0, item_count=1),
            dict(job, id='two', status='running', success_count=0, fail_count=0, actual_cost=None, task_name='无边界' + 'W' * 60),
            dict(job, id='three', status='failed', task_name='夏季海报', success_count=0, fail_count=2)]
    item = dict(custom_id='hero', status='succeeded', image_count=1, prompt_preview='彩色的风筝和浅蓝色的天空。' * 30)
    items = [item, dict(item, custom_id='tagline', status='failed', image_count=0)]
    errors, queries, submissions, pending = [], [], [], []

    def respond(route):
        request = route.request
        url = urlsplit(request.url)
        path = url.path
        if url.hostname != '127.0.0.1' or url.port != args.port:
            errors.append('External request: ' + path)
            return route.abort()
        if request.method == 'POST' and path == BASE:
            submissions.append(request.post_data_json)
            return route.fulfill(json=dict(jobs[2], id='fixture-created', task_name='本地草稿'))
        if request.method != 'GET':
            errors.append('Unexpected mutation: ' + path)
            return route.abort()
        if path == '/api/v1/auth/me':
            return route.fulfill(json=dict(code=0, data=USER))
        if path == '/api/v1/keys':
            return route.fulfill(json=dict(code=0, data=dict(items=keys, total=len(keys), pages=1)))
        if path == BASE + '/models':
            return route.fulfill(json=dict(data=[dict(id=MODEL), dict(id='gemini-flash-image')]))
        if path == BASE:
            queries.append(parse_qs(url.query))
            if len(queries) == 1:
                return route.fulfill(status=503, json=dict(error=dict(message='Unavailable')))
            q = queries[-1]
            rows = [j for j in jobs if q.get('task_name', [''])[0] in j['task_name'] and j['status'] in q.get('status', [j['status']])]
            first_page = q.get('cursor', ['0'])[0] == '0'
            return route.fulfill(json=dict(data=rows if first_page else [jobs[2]], has_more=first_page))
        if path.startswith(BASE + '/'):
            if path in (BASE + '/two', BASE + '/two/items'):
                pending.append(route)
                return
            if path.endswith('/items'):
                rows = [dict(item, custom_id='tagline_retry_aa')] if '/child/' in path else items
                return route.fulfill(json=dict(data=rows))
            if path.endswith('/content'):
                return route.fulfill(content_type='image/png', body=PNG)
            if path == BASE + '/one':
                return route.fulfill(json=job)
        if path.startswith('/v1/'):
            errors.append('Unexpected gateway request: ' + path)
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
    page.set_default_timeout(5500)
    root = page.locator('.batch-workspace')
    dialog = page.locator('dialog[open]').last

    def activate(control):
        if width < 1024:
            control.tap()
        else:
            control.press('Enter')

    def inspect(name):
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'batch-{width}-{theme}-{name}.png')
        assert root.evaluate("e => e.closest('.passion-ui').dataset.palette") == palette
        assert root.evaluate("e => e.closest('.passion-ui').dataset.theme") == theme
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1'), name
        for element in [root, page.locator('.p-dialog-body').last, root.locator('.p-table-scroll')]:
            if element.count():
                assert element.evaluate('e => e.scrollWidth <= e.clientWidth + 1'), name
                assert element.locator('button:visible').evaluate_all('''buttons => buttons.every(e =>
                  e.getBoundingClientRect().right <= innerWidth + 1 && (innerWidth > 640 || e.offsetHeight >= 44))'''), name

    page.goto(f'http://127.0.0.1:{args.port}/batch-image')
    activate(root.get_by_role('button', name='重试'))
    titles = root.locator('.job-title')
    expect(titles).to_have_count(3)
    expect(root.locator('.p-record')).to_have_count(0 if width >= 1280 else 3)
    expect(root.locator('.job-counts').first).to_contain_text('成功 2')
    inspect('list')
    activate(root.get_by_role('button', name='展开 1 个子任务'))
    expect(titles).to_have_count(4)
    root.get_by_role('checkbox', name='全选').check()
    expect(root.locator('.selection-bar')).to_contain_text('已选择 4 个任务')
    activate(root.get_by_role('button', name='删除记录'))
    expect(dialog).to_contain_text('账务记录仍会保留')
    page.keyboard.press('Escape')
    root.get_by_role('checkbox', name='全选').uncheck()
    menu = root.get_by_role('button', name='更多操作').last
    menu.focus()
    menu.press('Enter')
    expect(root.locator('#batch-more button').first).to_be_focused()
    expect(root.locator('#batch-more')).to_contain_text('重试失败项')
    page.keyboard.press('Escape')
    expect(menu).to_be_focused()
    activate(titles.nth(2))
    expect(dialog).to_be_visible()
    with page.expect_response(lambda response: response.url.endswith('/two/items')):
        page.keyboard.press('Escape')
        expect(page.locator('dialog[open]')).to_have_count(0)
        assert len(pending) == 2
        for route in pending:
            route.fulfill(json=dict(data=items) if route.request.url.endswith('/items') else jobs[2])
    expect(page.locator('dialog[open]')).to_have_count(0)
    activate(titles.first)
    expect(dialog.locator('.item-list li')).to_have_count(3)
    expect(dialog).to_contain_text('已补成功')
    activate(dialog.get_by_role('button', name='加载压缩预览').first)
    zoom = dialog.get_by_role('button', name='放大压缩预览 hero')
    expect(zoom).to_be_visible()
    inspect('details')
    activate(zoom)
    expect(dialog.locator('.preview-image')).to_be_visible()
    assert dialog.locator('.preview-image').evaluate('img => img.naturalWidth > 0')
    page.keyboard.press('Escape')
    expect(page.locator('dialog[open]')).to_have_count(1)
    activate(dialog.locator('.prompt-trigger').first)
    expect(dialog.locator('.prompt-popup')).to_be_visible()
    inspect('prompt')
    activate(dialog.get_by_role('button', name='关闭'))
    activate(root.get_by_role('button', name='筛选'))
    activate(root.get_by_role('combobox', name='状态', exact=True))
    root.get_by_role('option', name='生成中').click()
    expect(titles).to_have_count(1)
    assert queries[-1]['status'] == ['running']
    activate(root.get_by_role('button', name='重置'))
    expect(titles).to_have_count(4)
    root.get_by_role('searchbox').fill('没有结果')
    expect(root.locator('.p-empty')).to_be_visible()
    activate(root.locator('.p-empty button'))
    expect(titles).to_have_count(4)
    activate(root.locator('.page-controls button').last)
    expect(titles).to_have_count(1)
    assert queries[-1]['cursor'] == queries[-1]['limit']
    activate(root.get_by_role('button', name='使用说明'))
    expect(dialog.locator('textarea')).to_have_value(re.compile('sub2api-batch-image'))
    page.keyboard.press('Escape')
    activate(root.get_by_role('button', name='创建批量任务'))
    expect(dialog.get_by_role('combobox', name='模型')).to_have_value(MODEL)
    dialog.get_by_role('textbox', name='任务名称').fill('本地草稿')
    dialog.locator('textarea').fill('草稿一')
    activate(dialog.get_by_role('combobox', name='每条生成张数'))
    dialog.get_by_role('option', name='3 张').click()
    dialog.locator('input[type=file]').set_input_files(dict(name='reference.png', mimeType='image/png', buffer=PNG))
    expect(dialog.locator('.reference')).to_be_visible()
    expect(page.locator('.estimated-count')).to_contain_text('3 张 / 1 条')
    inspect('create')
    activate(dialog.locator('.reference'))
    expect(page.get_by_role('dialog', name='图片预览').locator('.preview-image')).to_be_visible()
    page.keyboard.press('Escape')
    activate(dialog.get_by_role('button', name='移除参考图'))
    activate(dialog.get_by_role('button', name='添加', exact=True))
    dialog.locator('textarea').fill('草稿二')
    expect(page.locator('.estimated-count')).to_contain_text('4 张 / 2 条')
    activate(dialog.get_by_role('button', name='提交任务'))
    expect(dialog.locator('.job-details')).to_contain_text('本地草稿')
    activate(dialog.get_by_role('button', name='取消任务'))
    expect(page.locator('dialog[open]')).to_have_count(2)
    page.keyboard.press('Escape')
    expect(dialog.locator('.job-details')).to_contain_text('本地草稿')
    assert len(submissions) == 1 and submissions[0]['items'] == [dict(custom_id='img_001', prompt='草稿一', output_count=3),
                                                                  dict(custom_id='img_002', prompt='草稿二')]
    assert submissions[0]['image_size'] == '1K' and submissions[0]['model'] == MODEL
    assert not errors, errors
    context.close()
    print(f'batch-image {width} {theme} {palette} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1280, 1440])
    parser.add_argument('--screenshots', type=Path)
    options = parser.parse_args()
    if options.screenshots:
        options.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        chrome = playwright.chromium.launch(executable_path='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
        for size in options.widths:
            for mode in ('light', 'dark'):
                check(chrome, options, size, mode)
        chrome.close()
