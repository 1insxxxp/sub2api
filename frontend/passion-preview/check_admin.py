"""Check the real admin shell and account route with isolated synthetic responses."""

import argparse
import json
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright
from check_keys import GROUP, USER, mock_api as mock_user_api


ADMIN = {**USER, 'role': 'admin'}
ACCOUNTS = [dict(id=i, name=name, platform=platform, type='apikey', status=status,
                 schedulable=status == 'active', concurrency=10, priority=50, group_ids=[12],
                 groups=[GROUP], credentials={}, extra=dict(upstream_account_balance=dict(
                     status='ok', scope='wallet', source='newapi_wallet', balance=268.42 if i == 1 else 31.6, unit='usd',
                     updated_at='2026-12-20T10:00:00Z')),
                 current_concurrency=i, created_at='2026-12-01T10:00:00Z',
                 last_used_at='2026-12-20T10:00:00Z', updated_at='2026-12-20T10:00:00Z')
            for i, (name, platform, status) in enumerate([
                ('Gemini 主要线路', 'gemini', 'active'), ('Claude 备用线路', 'anthropic', 'inactive'),
                ('Production-' + 'long_account_' * 4, 'openai', 'active')], 1)]


def mock_api(route, port):
    url = urlsplit(route.request.url)
    if url.hostname != '127.0.0.1' or url.port != port:
        return route.abort()
    if not url.path.startswith('/api/'):
        return route.continue_()
    path = url.path.removeprefix('/api/v1')
    fixtures = {
        '/auth/me': ADMIN, '/admin/settings': {}, '/admin/payment/config': dict(enabled=False),
        '/admin/compliance': dict(required=False), '/admin/groups/all': [GROUP],
        '/admin/proxies/all': [], '/admin/accounts/upstream-billing-probe/settings': dict(enabled=False),
        '/admin/accounts/today-stats/batch': dict(stats={}),
        '/admin/accounts/usage/batch': dict(usage={}, errors={}),
        '/admin/accounts/upstream-balances/refresh': dict(items=[]),
        '/admin/users': dict(items=[], total=0, page=1, page_size=20, pages=0),
        '/admin/groups': dict(items=[], total=0, page=1, page_size=20, pages=0),
    }
    if path == '/admin/accounts':
        query = parse_qs(url.query)
        rows = [row for row in ACCOUNTS if query.get('search', [''])[0] in row['name']]
        return route.fulfill(json=dict(code=0, data=dict(items=rows, total=len(rows), page=1, page_size=20, pages=1)))
    if path in fixtures:
        return route.fulfill(json=dict(code=0, data=fixtures[path]))
    if path.startswith('/admin/accounts/') and path.split('/')[-1].isdigit():
        return route.fulfill(json=dict(code=0, data=ACCOUNTS[int(path.split('/')[-1]) - 1]))
    return mock_user_api(route, port)


def check_header_actions(page, width, mode):
    bell = page.locator('[data-test="announcement-drawer-trigger"]')
    toolbar = page.locator('.app-header-toolbar').bounding_box()
    center_y = toolbar['y'] + toolbar['height'] / 2
    buttons = page.locator('.app-header-actions .p-icon-button')
    hover = []
    for button in buttons.all():
        box = button.bounding_box()
        icon = button.locator('svg').bounding_box()
        size = 44 if width < 1024 else 36
        assert box['width'] == box['height'] == size and icon['width'] == icon['height'] == 18, (box, icon)
        assert abs(icon['x'] + 9 - box['x'] - size / 2) < 0.5 and all(
            abs(rect['y'] + rect['height'] / 2 - center_y) < 0.5 for rect in (box, icon)
        ), f'Header action misaligned at {width}/{mode}: {box}, {icon}, {center_y}'
        button.hover()
        hover.append(button.evaluate('''el => {
          const s = getComputedStyle(el);
          return [s.backgroundColor, s.color, s.borderColor, s.borderRadius, s.boxShadow];
        }'''))
    assert hover and all(style == hover[0] for style in hover), f'Header hover mismatch at {width}/{mode}: {hover}'
    assert hover[0][0] != 'rgba(0, 0, 0, 0)' and hover[0][2:] == ['rgba(0, 0, 0, 0)', '6px', 'none'], hover
    assert page.locator('.app-header-shell').bounding_box()['height'] == 52
    expect(page.locator('.announcement-unread-dot')).to_be_visible()
    if width < 1024:
        bell.tap()
    else:
        bell.press('Enter')
    drawer = page.get_by_role('dialog', name='公告', exact=True)
    expect(drawer.locator('header').get_by_text('公告', exact=True)).to_have_count(1)
    drawer.locator('.announcement-row').click()
    detail = page.get_by_role('dialog', name='版本更新通知', exact=True)
    expect(detail.locator('h2')).to_have_text('版本更新通知')
    expect(detail.locator('header').get_by_text('公告', exact=True)).to_have_count(0)
    expect(page.locator('.announcement-unread-dot')).to_have_count(0)
    page.keyboard.press('Escape')
    expect(drawer.locator('header').get_by_text('公告', exact=True)).to_have_count(1)
    expect(drawer.locator('.announcement-row')).to_be_focused()
    page.keyboard.press('Escape')
    expect(drawer).to_be_hidden()
    expect(bell).to_be_focused()


def check_page(browser, args, width, mode):
    context = browser.new_context(viewport={'width': width, 'height': 960}, has_touch=width < 1024,
                                  locale='zh-CN', reduced_motion='reduce', service_workers='block')
    context.route('**/*', lambda route: mock_api(route, args.port))
    context.add_init_script(f"""
        localStorage.setItem('auth_token', 'fixture-only');
        localStorage.setItem('auth_user', JSON.stringify({json.dumps(ADMIN)}));
        localStorage.setItem('theme', '{mode}');
        localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
    """)
    page = context.new_page()
    page.route(lambda url: urlsplit(url).path == '/api/v1/announcements', lambda route: route.fulfill(json=dict(code=0, data=[
        dict(id=1, title='版本更新通知', content='维护已完成。', notify_mode='silent',
             created_at='2026-12-24T11:00:00Z', updated_at='2026-12-24T11:00:00Z'),
    ])))
    errors = []
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.set_default_timeout(6000)
    page.goto(f'http://127.0.0.1:{args.port}/admin/accounts')
    workspace = page.locator('.accounts-admin-page')
    rows = workspace.locator('[data-mobile-table-row]' if width < 1024 else 'tbody tr[data-row-id]')
    expect(rows).to_have_count(3, timeout=15000)
    root = page.locator('html')
    expect(root).to_have_attribute('data-theme', mode)
    expect(root).to_have_attribute('data-palette', 'blue')
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), f'Page overflow at {width}'
    assert page.locator('.app-header-shell').evaluate("el => getComputedStyle(el).backgroundImage === 'none'")
    check_header_actions(page, width, mode)
    assert page.locator('.app-header-ambient').evaluate("el => getComputedStyle(el).display === 'none'")
    assert not page.locator('.passion-admin-shell > div > .pointer-events-none').count()
    toolbar = workspace.locator('.accounts-toolbar')
    assert toolbar.evaluate('''el => {
        const nodes = [...el.querySelectorAll('.p-controls button, .p-input')]
          .filter(n => !n.closest('.p-input button') && n.getClientRects().length);
        const rects = nodes.map(n => n.getBoundingClientRect());
        return rects.every((a,i) => a.left>=0 && a.right<=innerWidth && rects.slice(i+1).every(b =>
          a.right<=b.left+1 || b.right<=a.left+1 || a.bottom<=b.top+1 || b.bottom<=a.top+1));
    }'''), f'Toolbar overflow at {width}'
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'accounts-{width}-{mode}.png', animations='disabled')
    if width < 1024:
        expect(rows.first.locator('[data-field="upstream_balance"]')).to_be_visible()
        assert toolbar.locator('.p-controls button, .p-input').evaluate_all('''nodes => nodes
          .filter(n => n.getClientRects().length && !n.closest('.p-input button'))
          .every(n => {const r=n.getBoundingClientRect(); return r.width>=44 && r.height>=44;})''')
        assert rows.first.locator('.account-select-target').bounding_box()['width'] >= 44
        menu = page.get_by_role('button', name='Toggle Menu', exact=True)
        menu.click()
        expect(page.locator('.app-shell-main')).to_have_attribute('inert', '')
        expect(page.locator('#app-sidebar')).to_have_attribute('aria-modal', 'true')
    else:
        assert round(page.locator('#app-sidebar').bounding_box()['width']) == 216
        assert rows.first.locator('.sticky-col').first.evaluate('''el =>
          getComputedStyle(el).backgroundColor === getComputedStyle(el.closest('tbody')).backgroundColor''')
    picker = page.locator('.admin-palette-picker')
    initial_color = page.locator('.account-create-action').evaluate('el => getComputedStyle(el).backgroundColor')
    for index, palette in enumerate(('blue', 'teal', 'coral', 'graphite')):
        picker.locator('label').nth(index).click()
        expect(root).to_have_attribute('data-palette', palette)
        if index:
            assert initial_color != page.locator('.account-create-action').evaluate('el => getComputedStyle(el).backgroundColor')
    picker.locator('label').nth(1).click()
    saved = page.evaluate("JSON.parse(localStorage.getItem('passion-ui.appearance.v1')).palette")
    assert saved == 'teal'
    theme_toggle = page.locator('#app-sidebar').get_by_role('button', name='深色模式' if mode == 'light' else '浅色模式', exact=True)
    theme_toggle.click()
    expect(root).to_have_attribute('data-theme', 'dark' if mode == 'light' else 'light')
    page.locator('#app-sidebar').get_by_role('button', name='浅色模式' if mode == 'light' else '深色模式', exact=True).click()
    expect(root).to_have_attribute('data-theme', mode)
    if width < 1024:
        # Native radio navigation participates in the drawer focus boundary.
        picker.locator('input:checked').focus()
        page.keyboard.press('Tab')
        assert page.evaluate('document.querySelector("#app-sidebar").contains(document.activeElement)')
        page.locator('#app-sidebar button').last.focus()
        page.keyboard.press('Tab')
        assert page.evaluate('document.querySelector("#app-sidebar").contains(document.activeElement)')
        page.keyboard.press('Escape')
        expect(page.locator('.app-shell-main')).not_to_have_attribute('inert', '')
        expect(menu).to_be_focused()
    else:
        sidebar = page.locator('#app-sidebar')
        sidebar.get_by_role('button', name='收起', exact=True).click()
        expect(picker).to_be_hidden()
        assert round(sidebar.bounding_box()['width']) == 64
        if width == 1440:
            page.set_viewport_size({'width': 390, 'height': 960})
            page.get_by_role('button', name='Toggle Menu', exact=True).click()
            expect(picker).to_be_visible()
            expect(page.locator('#app-sidebar .sidebar-brand')).not_to_have_attribute('aria-hidden', 'true')
            page.keyboard.press('Escape')
            page.set_viewport_size({'width': width, 'height': 960})
            expect(picker).to_be_hidden()
        sidebar.get_by_title('展开', exact=True).click()
        expect(picker).to_be_visible()
    query = toolbar.get_by_role('searchbox')
    query.fill('Gemini')
    expect(rows).to_have_count(1)
    query.fill('')
    expect(rows).to_have_count(3)
    # Exercise existing portals and dialog chrome without submitting any changes.
    toolbar.get_by_role('button', name='自动刷新', exact=True).click()
    expect(page.locator('[data-test="auto-refresh-menu"]')).to_be_visible()
    page.locator('.app-header-page-title').click()
    toolbar.locator('.account-create-action').click()
    expect(page.locator('.modal-content').last).to_be_visible()
    assert page.locator('.modal-content').last.evaluate('''el => {
        const probe = document.createElement('span');
        probe.style.backgroundColor = 'var(--p-color-surface-raised)';
        el.append(probe);
        const matches = getComputedStyle(el).backgroundColor === getComputedStyle(probe).backgroundColor;
        probe.remove();
        return matches && getComputedStyle(el).backgroundImage === 'none';
    }''')
    page.keyboard.press('Escape')
    expect(page.locator('.modal-content')).to_have_count(0)
    if width == 1440:
        for path in ('/admin/users', '/admin/groups'):
            page.evaluate('(path) => document.querySelector(`#app-sidebar a[href="${path}"]`).click()', path)
            expect(page).to_have_url(f'http://127.0.0.1:{args.port}{path}')
            expect(page.locator('.passion-admin-shell')).to_be_visible()
            expect(root).to_have_attribute('data-palette', 'teal')
    # Keep the workspace palette when leaving admin. The public page owns its own scope.
    page.evaluate("document.querySelector('#app-sidebar a[href=\"/keys\"]').click()")
    expect(page.locator('.keys-surface')).to_be_visible()
    expect(page.locator('html.workspace-console-theme.passion-ui:not(.admin-console-theme)')).to_have_count(1)
    expect(root).to_have_attribute('data-palette', 'teal')
    expect(page.locator('.keys-surface')).to_have_attribute('data-palette', 'teal')
    page.evaluate("() => document.querySelector('#app').__vue_app__.config.globalProperties.$router.push('/home')")
    expect(page.locator('.public-home')).to_be_visible()
    expect(page.locator('html.workspace-console-theme, html.admin-console-theme, html.passion-ui')).to_have_count(0)
    expect(page.locator('.public-home')).to_have_attribute('data-palette', 'teal')
    assert not errors, errors
    context.close()
    print(f'admin {width} {mode} passed', flush=True)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--chrome', default='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
    args = parser.parse_args()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        for width in (390, 1440, 320, 768, 1024, 1280):
            browser = playwright.chromium.launch(executable_path=args.chrome)
            for mode in ('light', 'dark'):
                check_page(browser, args, width, mode)
            browser.close()


if __name__ == '__main__':
    main()
