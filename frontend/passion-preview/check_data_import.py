"""Check account/proxy data import with synthetic files and intercepted writes."""
import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright
from check_admin import ADMIN, mock_api
from check_account_menu import READ_POSTS
from check_operations import MOCKS
from check_public import intercept


def check(browser, args, width, theme, kind):
    ctx = browser.new_context(viewport=dict(width=width, height=720 if width < 768 else 900),
                              has_touch=width < 1024, locale='zh-CN', service_workers='block',
                              reduced_motion='reduce')
    errors, writes = [], []
    endpoint = f'/admin/{kind}/data'
    long_name = 'synthetic-' + 'long-file-name-' * 9 + '.json'
    payload = dict(type='sub2api-data', version=1, proxies=[dict(proxy_key='fixture-proxy')], accounts=[dict(name='fixture-account')])

    def respond(route):
        req, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        path = url.path.removeprefix('/api/v1')
        if path == endpoint and req.method == 'POST':
            writes.append(req.post_data_json)
            if len(writes) == 1:
                return route.fulfill(status=503, json=dict(code=503, message='Synthetic import unavailable'))
            result = dict(proxy_created=1, proxy_reused=0, proxy_failed=1 if kind == 'proxies' else 0,
                          account_created=1 if kind == 'accounts' else 0, account_failed=1 if kind == 'accounts' else 0,
                          errors=[dict(kind=kind, name='synthetic-' + 'long-record-name-' * 6,
                                       message='<img src=x onerror=alert(1)> ' + 'long-error-' * 20)])
            return route.fulfill(json=dict(code=0, data=result))
        if req.method != 'GET' and not (req.method == 'POST' and path in READ_POSTS):
            errors.append((req.method, path))
            return route.abort()
        if url.path.startswith('/api/'):
            if path in MOCKS:
                return route.fulfill(json=dict(code=0, data=MOCKS[path]))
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
    page.goto(f'http://127.0.0.1:{args.port}/admin/{kind}')
    if kind == 'accounts':
        owner = page.get_by_role('button', name='更多操作', exact=True)
        owner.click()
        page.get_by_role('button', name='导入', exact=True).click()
    else:
        owner = page.get_by_role('button', name='导入', exact=True)
        owner.click()
    panel = page.get_by_role('dialog', name='导入数据' if kind == 'accounts' else '导入代理', exact=True)
    submit = panel.get_by_role('button', name='开始导入', exact=True)
    expect(submit).to_be_disabled()
    input_ = panel.locator('input[type=file]')
    files = [dict(name=long_name, mimeType='application/json', buffer=json.dumps(payload).encode())]
    if kind == 'accounts':
        files.append(dict(name='second.json', mimeType='application/json', buffer=json.dumps(dict(proxies=[], accounts=[dict(name='second')])).encode()))
    input_.set_input_files(files)
    expect(panel.locator('.data-import-files li')).to_have_count(len(files))
    expect(panel.get_by_text(long_name, exact=True)).to_be_visible()
    expect(submit).to_be_enabled()
    choose = panel.get_by_role('button', name='选择文件', exact=True)
    choose.focus()
    expect(choose).to_be_focused()
    with page.expect_file_chooser() as chooser:
        choose.press('Enter')
    chooser.value.set_files(files)
    if width < 1024:
        for command in [choose, submit, panel.get_by_test_id('data-import-close')]:
            box = command.bounding_box()
            assert box and min(box['width'], box['height']) >= 44, box
    assert panel.locator('.modal-body').evaluate('el => el.scrollWidth <= el.clientWidth + 1')
    page.screenshot(path=args.screenshots / f'import-{kind}-files-{width}-{theme}.png', animations='disabled')
    submit.click()
    expect(page.get_by_text('Synthetic import unavailable', exact=True)).to_be_visible()
    expect(panel.locator('.data-import-files li')).to_have_count(len(files))
    submit.click()
    expect(panel.locator('.p-code-block code')).to_contain_text('<img src=x onerror=alert(1)>')
    expect(panel.locator('.p-code-block img')).to_have_count(0)
    assert len(writes) == 2, writes
    for write in writes:
        if kind == 'accounts':
            assert write['skip_default_group_bind'] is True
            assert [account['name'] for account in write['data']['accounts']] == ['fixture-account', 'second']
        else:
            assert write == dict(data=payload), write
    assert panel.locator('.modal-body').evaluate('el => el.scrollWidth <= el.clientWidth + 1')
    expect(panel.get_by_test_id('data-import-close')).to_be_in_viewport(ratio=0.99)
    page.screenshot(path=args.screenshots / f'import-{kind}-result-{width}-{theme}.png', animations='disabled')
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()
    expect(owner).to_be_focused()
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
    assert not errors, errors
    ctx.close()
    print(f'data import {kind} {width} {theme} passed', flush=True)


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
                for kind in ('accounts', 'proxies'):
                    check(browser, args, width, theme, kind)
        browser.close()
