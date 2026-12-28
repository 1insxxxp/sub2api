"""Check legal documents, custom pages and MCP with local synthetic responses."""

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
GUIDE = '''# 模型接入指南

## 配置服务地址

将服务地址填入客户端，再选择可用的模型。

> 可在控制台查看当前分组及模型列表。

```json
{"endpoint":"https://api.example.invalid/'''+ 'long-path/' * 15 + '''"}
```

## 请求参数

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| model | string | 模型名称 |
| stream | boolean | 流式响应 |

<script>window.unsafe = true</script>
''' + '\n\n'.join('### 请求示例 ' + str(i) + '\n\n' + 'LongValue' * 12 for i in range(1, 10)) + '\n\n## 常见问题\n\n检查模型名称。'
MENUS = [dict(id=menu_id, label=label, url=url, visibility='user', sort_order=i, icon_svg='')
         for i, (menu_id, label, url) in enumerate([
             ('guide', '接入指南', 'md:guide'), ('embed', '嵌入文档', 'https://docs.example.invalid/help'),
             ('empty', '空白文档', 'md:empty'), ('invalid', '未配置', '')])]
SETTINGS = dict(site_name='Passion API', registration_enabled=True, mcp_enabled=True, custom_menu_items=MENUS,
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
    state = dict(connection='error', grants='success', revoke='error', guide='error')

    def respond(route):
        request = route.request
        url = urlsplit(request.url)
        if url.hostname == 'docs.example.invalid' and request.method == 'GET':
            return route.fulfill(content_type='text/html', body='<h1>Preview</h1>')
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if request.method == 'GET' and url.path == '/api/v1/pages/guide':
            if state['guide'] == 'error':
                return route.fulfill(status=503, body='')
            return route.fulfill(content_type='text/markdown; charset=utf-8', body=GUIDE)
        if request.method == 'GET' and url.path == '/api/v1/pages/empty':
            return route.fulfill(body='')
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
    page.goto(f'http://127.0.0.1:{args.port}/custom/guide')
    reader = page.locator('.custom-page-layout')
    expect(reader.get_by_role('alert')).to_contain_text('页面加载失败')
    state['guide'] = 'success'
    reader.get_by_role('alert').get_by_role('button').click()
    article = reader.locator('article')
    expect(article.locator('h1')).to_have_text('模型接入指南')
    assert page.evaluate('window.unsafe === undefined')
    assert article.bounding_box()['width'] <= 760
    article_layout = article.evaluate('''el => ({
      clientWidth: el.clientWidth,
      scrollWidth: el.scrollWidth,
      top: el.getBoundingClientRect().top,
      bottom: el.getBoundingClientRect().bottom,
      viewportHeight: innerHeight,
      clientHeight: el.clientHeight,
      scrollHeight: el.scrollHeight,
      overflowY: getComputedStyle(el).overflowY,
    })''')
    assert article_layout['scrollWidth'] <= article_layout['clientWidth'] and article_layout['bottom'] <= article_layout['viewportHeight'], (width, theme, article_layout)
    assert article.locator('pre').evaluate('el => el.scrollWidth > el.clientWidth')
    assert article.evaluate('el => getComputedStyle(el).fontSize') == '16px'
    expect(page.locator('.floating-support .support-toolbar')).to_be_visible()
    toc = reader.locator('nav')
    toggle = reader.locator('.toc-toggle-btn')
    expect(toggle).to_have_attribute('aria-expanded', 'false' if width < 1024 else 'true')
    capture('guide')
    if width < 1024:
        assert toggle.bounding_box()['height'] >= 44
        toggle.tap()
        assert toc.bounding_box()['y'] + toc.bounding_box()['height'] <= article.bounding_box()['y']
        capture('guide-toc')
    toc.locator('a').first.focus()
    page.keyboard.press('Escape')
    expect(toggle).to_be_focused()
    expect(toc).to_be_hidden()
    page.keyboard.press('Enter')
    expect(toc).to_be_visible()
    if width < 1024:
        toc.locator('a').last.tap()
        expect(toc).to_be_hidden()
    else:
        toc.locator('a').last.press('Enter')
        expect(toc.locator('a').last).to_have_attribute('aria-current', 'location')
    expect(article.get_by_role('heading', name='常见问题')).to_be_focused()
    assert article.evaluate('el => el.scrollTop > 0')
    article.locator('.copy-btn').click()
    expect(article.locator('.copy-btn')).to_have_text('已复制')
    assert page.evaluate('window.copied') == article.locator('pre code').text_content()
    page.goto(f'http://127.0.0.1:{args.port}/custom/empty')
    expect(reader.locator('.p-empty')).to_contain_text('暂无页面内容')
    page.goto(f'http://127.0.0.1:{args.port}/custom/invalid')
    expect(reader.locator('.p-empty')).to_contain_text('页面链接未配置')
    page.goto(f'http://127.0.0.1:{args.port}/custom/embed')
    expect(reader.locator('iframe')).to_have_attribute('title', '嵌入文档')
    fab = reader.locator('.custom-open-fab')
    expect(fab).to_be_visible()
    assert fab.get_attribute('href') == reader.locator('iframe').get_attribute('src')
    initial = fab.bounding_box()
    page.mouse.move(initial['x'] + 10, initial['y'] + 10)
    page.mouse.down()
    page.mouse.move(initial['x'] - 65, initial['y'] + 125, steps=8)
    page.mouse.up()
    assert fab.bounding_box()['y'] > initial['y'] + 80 and len(context.pages) == 1
    capture('custom-embed')
    page.goto(f'http://127.0.0.1:{args.port}/settings/mcp')
    expect(page.locator('.floating-support')).to_have_attribute('data-tucked', 'false')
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
