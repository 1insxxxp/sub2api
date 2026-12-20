"""Check legal reading and MCP connection management using local synthetic responses."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_public import intercept


USER = dict(id=23, role='user', username='Fixture', email='fixture@example.invalid', status='active')
ENDPOINT = 'https://resource.example.invalid/' + 'configured-endpoint/' * 8
DOCUMENT = dict(id='privacy', title='隐私政策与数据处理说明', content_md='''## 数据处理

这是一份合成文档，用于检查阅读布局、链接、引用与表格。实际协议仍由管理员配置。

> 隐私与数据安全

[服务首页](/home)

| 项目 | 说明 |
| --- | --- |
| 注册 | 仅演示排版 |
| 数据 | 不读取真实用户资料 |

```json
{"fixture": "long-config-value-without-wrapping-for-horizontal-code-scrolling"}
```

<script>window.fixtureUnsafe = true</script>
<img src="/logo-passion-api-mark.png" onerror="window.fixtureUnsafe = true">
''')
SETTINGS = dict(site_name='Passion API', registration_enabled=True, mcp_enabled=True,
                login_agreement_updated_at='2026-12-21', login_agreement_documents=[DOCUMENT])
GRANTS = [dict(id=f'grant-{i}', client_id='client-' + 'identifier' * 12, client_name=name,
               scope='admin' if i == 2 else 'user', read_only=i != 2,
               created_at='2026-12-20T10:10:00+08:00', expires_at='2099-12-20T10:10:00+08:00',
               last_used_at=None, revoked_at='2026-12-21T10:10:00+08:00' if i == 3 else None,
               invalidated=i == 2) for i, name in enumerate([
                   'Desktop assistant', 'LongApplicationName' * 8, '已变更权限的管理应用', '已撤销应用'])]


def check(browser, args, width, theme):
    palette = {768: 'teal', 1024: 'coral', 1280: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=850), has_touch=width < 1024,
                                  color_scheme=theme, locale='zh-CN', service_workers='block', reduced_motion='reduce')
    errors, mutations, pending = [], [], []
    state = dict(connection='error', grants='success', revoke='error')

    def respond(route):
        request = route.request
        url = urlsplit(request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if request.method == 'GET' and url.path == '/api/v1/auth/me':
            return route.fulfill(json=dict(code=0, data=USER))
        if request.method == 'GET' and url.path == '/api/v1/user/mcp/config':
            if state['connection'] == 'error':
                return route.fulfill(status=503, json=dict(code=503, message='Fixture endpoint unavailable'))
            return route.fulfill(json=dict(code=0, data=dict(resource=ENDPOINT)))
        if request.method == 'GET' and url.path == '/api/v1/user/mcp/grants':
            if state['grants'] == 'error':
                return route.fulfill(status=503, json=dict(code=503, message='Fixture grants unavailable'))
            return route.fulfill(json=dict(code=0, data=[] if state['grants'] == 'empty' else GRANTS))
        if request.method == 'DELETE' and url.path == '/api/v1/user/mcp/grants/grant-0':
            mutations.append((request.method, url.path))
            if state['revoke'] == 'pending':
                pending.append(route)
                return
            return route.fulfill(status=503, json=dict(code=503, message='Fixture revoke unavailable'))
        if request.method != 'GET':
            errors.append(f'Unexpected mutation {request.method} {url.path}')
            return route.abort()
        return intercept(route, args.port, SETTINGS)

    context.route('**/*', respond)
    context.add_init_script(f"""
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('passion-ui.appearance.v1', '{json.dumps(dict(palette=palette))}');
      localStorage.setItem('user_guide_23_user_v4_interactive', 'true');
      Object.defineProperty(navigator, 'clipboard', {{value: {{writeText: async v => {{window.copied = v}}}}}});
    """)
    page = context.new_page()
    page.set_default_timeout(8000)
    page.on('pageerror', lambda error: errors.append(str(error)))

    def capture(name):
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), (name, width, theme)
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'{name}-{width}-{theme}.png', full_page=True, animations='disabled')

    page.goto(f'http://127.0.0.1:{args.port}/legal/privacy')
    legal = page.locator('.legal-page')
    expect(legal).to_have_attribute('data-theme', theme)
    expect(legal).to_have_attribute('data-palette', palette)
    expect(legal.locator('article > header h1')).to_have_text(DOCUMENT['title'])
    assert legal.locator('.legal-reading').bounding_box()['width'] <= 760
    expect(legal.locator('.legal-document-content script')).to_have_count(0)
    assert page.evaluate('window.fixtureUnsafe === undefined')
    capture('legal')
    page.goto(f'http://127.0.0.1:{args.port}/legal/admin-compliance')
    expect(legal.locator('.legal-document-content')).to_contain_text('部署与运营合规承诺')
    legal.locator('.public-preferences button').first.click()
    expect(legal.locator('.legal-document-content')).to_contain_text('Deployment and Operation Compliance')
    legal.locator('.public-preferences button').last.click()
    expect(legal).to_have_attribute('data-theme', 'light' if theme == 'dark' else 'dark')
    legal.locator('.public-preferences button').last.click()
    legal.locator('.public-preferences button').first.click()
    capture('compliance')
    page.goto(f'http://127.0.0.1:{args.port}/legal/not-found')
    expect(legal.locator('.p-empty')).to_be_visible()
    context.add_init_script(f"""localStorage.setItem('auth_token', 'fixture-only');
                                localStorage.setItem('auth_user', '{json.dumps(USER)}');""")
    page.goto(f'http://127.0.0.1:{args.port}/settings/mcp')
    root = page.locator('.mcp-page')
    expect(root.locator('[data-grant-id]')).to_have_count(4)
    expect(root.get_by_test_id('copy-endpoint')).to_be_disabled()
    expect(root.locator('.mcp-connection-error')).to_contain_text('Fixture endpoint unavailable')
    state['connection'] = 'success'
    root.get_by_test_id('retry-connection').click()
    expect(root.locator('#mcp-endpoint')).to_have_value(ENDPOINT)
    expect(root.locator('label[for=mcp-endpoint]')).to_be_visible()
    root.get_by_test_id('copy-endpoint').click()
    page.wait_for_function('window.copied === ' + json.dumps(ENDPOINT))
    expect(root.locator('[data-grant-id=grant-3] button')).to_have_count(0)
    capture('connections')
    trigger = root.locator('[data-grant-id=grant-0] button')
    trigger.click()
    dialog = page.get_by_role('dialog')
    expect(dialog.locator('h2')).to_be_focused()
    assert not mutations
    page.keyboard.press('Escape')
    expect(dialog).to_be_hidden()
    expect(trigger).to_be_focused()
    trigger.click()
    dialog.get_by_test_id('confirm-revoke').click()
    expect(dialog.get_by_role('alert')).to_contain_text('Fixture revoke unavailable')
    capture('revoke-error')
    state['revoke'] = 'pending'
    dialog.get_by_test_id('confirm-revoke').click()
    expect(dialog.get_by_test_id('confirm-revoke')).to_be_disabled()
    expect(root.get_by_test_id('refresh-grants')).to_be_disabled()
    page.keyboard.press('Escape')
    expect(dialog).to_be_visible()
    assert len(pending) == 1
    pending.pop().fulfill(json=dict(code=0, data=None))
    expect(dialog).to_be_hidden()
    expect(root.locator('[data-grant-id=grant-0] button')).to_have_count(0)
    assert mutations == [('DELETE', '/api/v1/user/mcp/grants/grant-0')] * 2
    state['grants'] = 'error'
    root.get_by_test_id('refresh-grants').click()
    expect(root.locator('.p-error-state')).to_contain_text('Fixture grants unavailable')
    state['grants'] = 'empty'
    root.get_by_test_id('refresh-grants').click()
    expect(root.locator('.mcp-grants .p-empty')).to_be_visible()
    capture('connections-empty')
    assert not errors and not pending, errors
    context.close()
    print(f'documents and connections {width} {theme} {palette} passed', flush=True)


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
