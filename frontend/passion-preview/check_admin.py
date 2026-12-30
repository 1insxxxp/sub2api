"""Check the real admin shell and account route with isolated synthetic responses."""

import argparse
import json
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright
from check_keys import GROUP, USER, mock_api as mock_user_api
from workspace_assertions import assert_placeholder_typography, light_color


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
    bell = page.locator('.app-header-actions [data-test="announcement-drawer-trigger"]')
    toolbar = page.locator('.app-header-toolbar').bounding_box()
    center_y = toolbar['y'] + toolbar['height'] / 2
    buttons = page.locator('.app-header-actions .p-icon-button')
    hover = []
    for button in buttons.all():
        box = button.bounding_box()
        icon = button.locator('svg').bounding_box()
        size = 44 if width < 1024 else 36
        icon_size = 16 if width < 768 else 18
        assert box['width'] == box['height'] == size and icon['width'] == icon['height'] == icon_size, (box, icon)
        assert abs(icon['x'] + icon_size / 2 - box['x'] - size / 2) < 0.5 and all(
            abs(rect['y'] + rect['height'] / 2 - center_y) < 0.5 for rect in (box, icon)
        ), f'Header action misaligned at {width}/{mode}: {box}, {icon}, {center_y}'
        button.hover()
        hover.append(button.evaluate('''el => {
          const s = getComputedStyle(el);
          return [s.backgroundColor, s.color, s.borderColor, s.borderRadius, s.boxShadow];
        }'''))
    assert hover and all(style == hover[0] for style in hover), f'Header hover mismatch at {width}/{mode}: {hover}'
    assert hover[0][0] != 'rgba(0, 0, 0, 0)' and hover[0][2:] == ['rgba(0, 0, 0, 0)', '6px', 'none'], hover
    assert page.locator('.app-header-shell').bounding_box()['height'] == (56 if width < 768 and mode == 'light' else 52)
    expect(page.locator('.app-header-actions .announcement-unread-dot')).to_be_visible()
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
    shell_metrics = page.locator('.app-shell-main').evaluate('''el => ({
      marginLeft: parseFloat(getComputedStyle(el).marginLeft),
      width: el.getBoundingClientRect().width
    })''')
    # Passion's desktop shell uses the 248px expanded rail from the shared
    # token set. Keep this assertion tied to the current design system rather
    # than the legacy 256px sidebar width.
    expected_margin = 0 if width < 1024 else 248
    assert abs(shell_metrics['marginLeft'] - expected_margin) < 1, (
        f'Admin shell margin is wrong at {width}/{mode}: {shell_metrics}'
    )
    assert shell_metrics['width'] >= width - expected_margin - 1, (
        f'Admin shell is narrower than the available viewport at {width}/{mode}: {shell_metrics}'
    )
    scrollbar = page.locator('html').evaluate('''rootElement => {
      const probe = document.createElement('span');
      probe.style.color = 'var(--p-color-scrollbar-thumb)';
      document.body.append(probe);
      const expectedThumb = getComputedStyle(probe).color;
      probe.remove();
      const thumb = getComputedStyle(rootElement, '::-webkit-scrollbar-thumb');
      return {
        width: getComputedStyle(rootElement, '::-webkit-scrollbar').width,
        thumbColor: thumb.backgroundColor,
        expectedThumb,
        thumbRadius: thumb.borderRadius,
        thumbClip: thumb.backgroundClip,
        sidebarScrollbarWidth: getComputedStyle(document.querySelector('.sidebar-nav')).scrollbarWidth,
        sidebarScrollbarDisplay: getComputedStyle(document.querySelector('.sidebar-nav'), '::-webkit-scrollbar').display
      };
    }''')
    expected_scrollbar = '6px' if width < 1024 else '8px'
    assert scrollbar['width'] == expected_scrollbar, f'Wrong scrollbar size at {width}/{mode}: {scrollbar}'
    assert scrollbar['thumbColor'] == scrollbar['expectedThumb'], (
        f'Wrong scrollbar color at {width}/{mode}: {scrollbar}'
    )
    assert scrollbar['thumbRadius'] == '9999px' and scrollbar['thumbClip'] == 'padding-box', (
        f'Wrong scrollbar shape at {width}/{mode}: {scrollbar}'
    )
    assert scrollbar['sidebarScrollbarWidth'] == 'none' and scrollbar['sidebarScrollbarDisplay'] == 'none', (
        f'Hidden sidebar scrollbar became visible at {width}/{mode}: {scrollbar}'
    )
    inactive_nav = page.locator('.sidebar-link:not(.sidebar-link-active)').first
    nav_typography = inactive_nav.evaluate('''el => {
      const style = getComputedStyle(el.querySelector('.sidebar-label'));
      return {fontSize: style.fontSize, lineHeight: style.lineHeight, fontFamily: style.fontFamily,
        weight: style.fontWeight, color: style.color, icon: getComputedStyle(el.querySelector('svg')).color,
        height: el.getBoundingClientRect().height};
    }''')
    assert nav_typography['fontSize'] == '14px' and nav_typography['lineHeight'] == '20px', (
        f'Admin navigation typography drifted at {width}/{mode}: {nav_typography}'
    )
    assert 'Passion Geist' in nav_typography['fontFamily'], (
        f'Admin navigation font drifted at {width}/{mode}: {nav_typography}'
    )
    assert nav_typography['weight'] == '500' and nav_typography['height'] == (44 if width < 1024 else 36), nav_typography
    expected_nav_color = light_color('text') if mode == 'light' else 'rgb(164, 164, 164)'
    assert nav_typography['color'] == nav_typography['icon'] == expected_nav_color, (
        f'Admin navigation text color drifted at {width}/{mode}: {nav_typography}, expected {expected_nav_color}'
    )
    active_nav = page.locator('.sidebar-link-active').first
    active_metrics = active_nav.evaluate('''el => {
      const shell = el.closest('.sidebar');
      const tokens = {backgroundColor: '--workspace-nav-selected', color: '--workspace-nav-selected-text'};
      const expected = {};
      for (const [property, token] of Object.entries(tokens)) {
        const probe = document.createElement('span');
        probe.style[property] = `var(${token})`;
        shell.append(probe);
        expected[property] = getComputedStyle(probe)[property];
        probe.remove();
      }
      const style = getComputedStyle(el);
      const label = getComputedStyle(el.querySelector('.sidebar-label'));
      return {backgroundColor: style.backgroundColor, color: label.color, fontWeight: label.fontWeight,
        lineHeight: label.lineHeight, fontSize: label.fontSize, expected};
    }''')
    assert active_metrics['backgroundColor'] == active_metrics['expected']['backgroundColor'], (
        f'Active navigation background drifted at {width}/{mode}: {active_metrics}'
    )
    assert active_metrics['color'] == active_metrics['expected']['color'], (
        f'Active navigation text color drifted at {width}/{mode}: {active_metrics}'
    )
    assert (active_metrics['fontWeight'], active_metrics['fontSize'], active_metrics['lineHeight']) == ('500', '14px', '20px'), (
        f'Active navigation typography drifted at {width}/{mode}: {active_metrics}'
    )
    assert page.locator('.app-header-shell').evaluate("el => getComputedStyle(el).backgroundImage === 'none'")
    check_header_actions(page, width, mode)
    menu = page.locator('[data-test="header-sidebar-toggle"]')
    theme_toggle = page.locator('[data-test="header-theme-toggle"]')
    language = page.locator('[data-test="locale-switcher-trigger"]')
    expect(menu).to_be_visible()
    expect(page.locator('.app-header-actions .p-icon-button')).to_have_count(3)
    expect(language).to_have_accessible_name('English')
    expect(language.locator('svg')).to_have_count(1)
    assert language.inner_text().strip() == ''
    language.click()
    expect(page.locator('html')).to_have_attribute('lang', 'en')
    expect(language).to_have_accessible_name('中文')
    language.click()
    expect(page.locator('html')).to_have_attribute('lang', 'zh')
    theme_toggle.click()
    expect(root).to_have_attribute('data-theme', 'dark' if mode == 'light' else 'light')
    theme_toggle.click()
    expect(root).to_have_attribute('data-theme', mode)
    assert page.locator('.app-header-ambient').evaluate("el => getComputedStyle(el).display === 'none'")
    assert not page.locator('.passion-admin-shell > div > .pointer-events-none').count()
    toolbar = workspace.locator('.accounts-toolbar')
    query = toolbar.get_by_role('searchbox')
    assert_placeholder_typography(query)
    canvas = light_color('canvas') if mode == 'light' else 'rgb(0, 0, 0)'
    for selector in ('.sidebar', '.passion-workspace-shell'):
        expect(page.locator(selector)).to_have_css('background-color', canvas)
    header_color = 'rgb(255, 255, 255)' if width < 768 and mode == 'light' else canvas
    expect(page.locator('.app-header-shell')).to_have_css('background-color', header_color)
    if mode == 'light':
        search = toolbar.locator('.p-input').first
        face = search.evaluate("(el, pseudo) => getComputedStyle(el, pseudo).backgroundColor", '::before' if width < 768 else None)
        assert face == light_color('surface'), (width, mode, face)
    for focused in (False, True):
        if focused:
            query.focus()
        assert query.evaluate('''el => {
            const style = getComputedStyle(el);
            return ['Top', 'Right', 'Bottom', 'Left'].every(side =>
              parseFloat(style[`border${side}Width`]) === 0) &&
              style.backgroundColor === 'rgba(0, 0, 0, 0)' &&
              style.boxShadow === 'none' && style.outlineStyle === 'none';
        }'''), f'Composite search input has nested chrome at {width}, focused={focused}'
    query.blur()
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
        create_action = toolbar.locator('.account-create-action')
        create_metrics = create_action.evaluate('''el => {
          const rect = el.getBoundingClientRect();
          const text = [...el.querySelectorAll('span')].find(node =>
            node.children.length === 0 && node.getClientRects().length && node.textContent.trim());
          const range = document.createRange();
          if (text) range.selectNodeContents(text);
          return {
            width: rect.width,
            whiteSpace: getComputedStyle(el).whiteSpace,
            textLines: text ? range.getClientRects().length : 0,
            textScrollWidth: text ? text.scrollWidth : 0,
            textClientWidth: text ? text.clientWidth : 0
          };
        }''')
        assert create_metrics['width'] >= 60, f'Create action is too narrow at {width}: {create_metrics}'
        assert create_metrics['whiteSpace'] == 'nowrap', f'Create action can wrap at {width}: {create_metrics}'
        assert create_metrics['textLines'] <= 1, f'Create action text wrapped at {width}: {create_metrics}'
        assert create_metrics['textScrollWidth'] <= create_metrics['textClientWidth'] + 1, (
            f'Create action text overflows at {width}: {create_metrics}'
        )
        for target in (menu, language, theme_toggle, page.locator('.app-header-actions [data-test="announcement-drawer-trigger"]')):
            expect(target).to_be_visible()
            rect = target.bounding_box()
            assert min(rect['width'], rect['height']) >= 44, (
                f"Header touch target below 44px at {width}: {target.get_attribute('data-test')} {rect}"
            )
        header_title = page.locator('.app-header-page-title')
        expect(header_title).to_be_visible()
        toolbar_heading = page.locator('.app-shell-content [data-toolbar-heading]')
        expect(toolbar_heading).to_be_hidden()
        toolbar_heading.evaluate("el => el.setAttribute('data-page-heading', '')")
        expect(header_title).to_be_hidden()
        assert toolbar.locator('.p-controls button, .p-input').evaluate_all('''nodes => nodes
          .filter(n => n.getClientRects().length && !n.closest('.p-input button'))
          .every(n => {const r=n.getBoundingClientRect(); return r.width>=44 && r.height>=44;})''')
        assert rows.first.locator('.account-select-target').bounding_box()['width'] >= 44
        menu.click()
        expect(page.locator('.app-shell-main')).to_have_attribute('inert', '')
        expect(page.locator('#app-sidebar')).to_have_attribute('aria-modal', 'true')
    else:
        assert round(page.locator('#app-sidebar').bounding_box()['width']) == 248
        surface = 'rgb(255, 255, 255)' if mode == 'light' else 'rgb(10, 10, 10)'
        for index, color in enumerate((canvas if mode == 'light' else surface, surface)):
            expect(rows.nth(index)).to_have_css('background-color', color)
            expect(rows.nth(index).locator('.sticky-col').first).to_have_css('background-color', color)
    inactive_nav.hover()
    expect(inactive_nav).to_have_css('background-color', light_color('hover') if mode == 'light' else 'rgb(23, 23, 23)')
    expect(inactive_nav).to_have_css('color', 'rgb(23, 23, 23)' if mode == 'light' else 'rgb(237, 237, 237)')
    picker = page.locator('.admin-palette-picker')
    expected_palette = 'blue'
    initial_color = page.locator('.account-create-action').evaluate('el => getComputedStyle(el).backgroundColor')
    # Palette controls are optional in the current admin shell. The sidebar no
    # longer exposes a theme picker, so only exercise palette switching when a
    # registered picker is actually present in the page.
    if picker.count() and picker.locator('label').count() >= 4:
        for index, palette in enumerate(('blue', 'teal', 'coral', 'graphite')):
            picker.locator('label').nth(index).click()
            expect(root).to_have_attribute('data-palette', palette)
            if index:
                assert initial_color != page.locator('.account-create-action').evaluate('el => getComputedStyle(el).backgroundColor')
        picker.locator('label').nth(1).click()
        saved = page.evaluate("JSON.parse(localStorage.getItem('passion-ui.appearance.v1')).palette")
        assert saved == 'teal'
        expected_palette = 'teal'
    if width < 1024:
        # Native radio navigation participates in the drawer focus boundary
        # when an optional palette picker is present. The mobile branch must
        # still run when the picker is intentionally omitted from the shell.
        if picker.count() and picker.locator('input:checked').count():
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
        collapse_button = menu
        collapse_button.click()
        expect(picker).to_be_hidden()
        assert round(sidebar.bounding_box()['width']) in (64, 72)
        if width == 1440:
            page.set_viewport_size({'width': 390, 'height': 960})
            menu.click()
            if picker.count():
                expect(picker).to_be_visible()
            expect(page.locator('#app-sidebar .sidebar-brand')).not_to_have_attribute('aria-hidden', 'true')
            page.keyboard.press('Escape')
            page.set_viewport_size({'width': width, 'height': 960})
            expect(picker).to_be_hidden()
        collapse_button.click()
        if picker.count():
            expect(picker).to_be_visible()
    query.fill('Gemini')
    expect(rows).to_have_count(1)
    query.fill('')
    expect(rows).to_have_count(3)
    filter_toggle = toolbar.get_by_role('button', name='筛选', exact=True)
    filters_were_open = filter_toggle.get_attribute('aria-expanded') == 'true'
    if not filters_were_open:
        filter_toggle.click()
    if args.screenshots and width in (390, 1440) and mode == 'light':
        page.screenshot(path=args.screenshots / f'accounts-{width}-filters-open.png', animations='disabled')
    platform_filter = workspace.locator('.account-table-filters').get_by_role('combobox', name='全部平台')
    platform_filter.click()
    platform_filter.fill('Gemini')
    platform_options = workspace.locator('.account-table-filters .p-combobox [role="option"]')
    expect(platform_options).to_have_count(1)
    expect(platform_options.first).to_contain_text('Gemini')
    platform_options.first.click()
    expect(platform_filter).to_have_value('Gemini')
    platform_filter.click()
    platform_filter.fill('全部平台')
    platform_options = workspace.locator('.account-table-filters .p-combobox [role="option"]')
    expect(platform_options).to_have_count(1)
    platform_options.first.click()
    expect(platform_filter).to_have_value('全部平台')
    if not filters_were_open:
        filter_toggle.click()
    # Exercise existing portals and dialog chrome without submitting any changes.
    toolbar.get_by_role('button', name='自动刷新', exact=True).click()
    expect(page.locator('[data-test="auto-refresh-menu"]')).to_be_visible()
    page.locator('.app-header-toolbar').click()
    expect(page.locator('[data-test="auto-refresh-menu"]')).to_be_hidden()
    toolbar.locator('.account-create-action').click()
    expect(page.locator('.modal-content').last).to_be_visible()
    assert page.locator('.modal-content').last.evaluate('''el => {
        const probe = document.createElement('span');
        probe.style.backgroundColor = 'var(--dialog-form-surface)';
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
            expect(root).to_have_attribute('data-palette', expected_palette)
    # An administrator can use both sections without the workspace jumping.
    def workspace_geometry():
        return page.locator('.passion-workspace-shell').evaluate('''shell => {
          const read = (selector, props) => {
            const style = getComputedStyle(shell.querySelector(selector));
            return props.map(prop => style[prop]);
          };
          return {
            nav: read('.sidebar-link', ['fontSize', 'lineHeight', 'gap', 'minHeight', 'padding']),
            sidebar: read('.sidebar', ['width', 'backgroundColor']),
            toolbar: read('.app-header-toolbar', ['paddingInline', 'height']),
            content: read('.app-shell-content', ['padding', 'backgroundColor']),
            scrollbar: getComputedStyle(document.documentElement, '::-webkit-scrollbar').width,
          };
        }''')

    admin_geometry = workspace_geometry()
    page.evaluate("document.querySelector('#app-sidebar a[href=\"/keys\"]').click()")
    expect(page.locator('.keys-surface')).to_be_visible()
    expect(page.locator('html.workspace-console-theme.passion-ui:not(.admin-console-theme)')).to_have_count(1)
    expect(root).to_have_attribute('data-palette', expected_palette)
    expect(page.locator('.keys-surface')).to_have_attribute('data-palette', expected_palette)
    assert workspace_geometry() == admin_geometry, (admin_geometry, workspace_geometry())
    page.evaluate("() => document.querySelector('#app').__vue_app__.config.globalProperties.$router.push('/home')")
    expect(page.locator('.public-home')).to_be_visible()
    expect(page.locator('html.workspace-console-theme, html.admin-console-theme, html.passion-ui')).to_have_count(0)
    expect(page.locator('.public-home')).to_have_attribute('data-palette', expected_palette)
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
