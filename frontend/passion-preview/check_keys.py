"""Exercise the local /keys route with synthetic API responses in a clean browser."""

import argparse
import json
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright

from workspace_assertions import assert_placeholder_typography, assert_workspace_surfaces, light_color


USER = dict(id=19, role='user', username='Demo', email='demo@example.invalid', balance=12, status='active')
GROUP = dict(id=12, name='Gemini Pro', platform='gemini', rate_multiplier=1, status='active')
KEYS = [dict(id=i, name=name, status=status, key=f'demo-{i}-private-fixture-{i:04}',
             group_id=12, group=GROUP, quota=100 if i == 1 else 0, quota_used=85,
             current_concurrency=i - 1, created_at='2026-12-01T10:00:00Z')
        for i, (name, status) in enumerate([('写作助手', 'active'), ('开发环境', 'inactive'),
                                          ('Studio-' + 'long_project_' * 6, 'expired')], 1)]


def mock_api(route, port):
    url = urlsplit(route.request.url)
    if url.hostname != '127.0.0.1' or url.port != port:
        return route.abort()
    if not url.path.startswith('/api/'):
        return route.continue_()
    path = url.path.removeprefix('/api/v1')
    data = {
        '/auth/me': USER,
        '/settings/public': dict(site_name='PassionAPI', api_base_url='https://api.example.invalid',
                                 custom_endpoints=[], registration_enabled=True),
        '/groups/available': [GROUP], '/groups/rates': {}, '/custom-groups': [],
        '/usage/dashboard/api-keys-usage': dict(stats={str(i): dict(today_actual_cost=1.2345, total_actual_cost=86.7)
                                                       for i in range(1, 4)}),
    }.get(path, [])
    if path == '/keys':
        query = parse_qs(url.query)
        search = query.get('search', [''])[0]
        rows = [row for row in KEYS if search in row['name'] and row['status'] in query.get('status', [row['status']])]
        data = dict(items=rows, total=len(rows), page=1, page_size=20, pages=1)
    route.fulfill(json=dict(code=0, message='ok', data=data))


def check_search_motion(page, trigger, panel):
    page.emulate_media(reduced_motion='no-preference')
    # Pause on the first frame after a real click so timing does not depend on the test runner.
    trigger.evaluate('''button => {
      button.addEventListener('click', () => requestAnimationFrame(() => {
        const dialog = button.nextElementSibling;
        for (const animation of dialog.getAnimations({ subtree: true })) animation.pause();
      }), { once: true });
    }''')
    trigger.click()
    frames = panel.evaluate('''async dialog => {
      await new Promise(requestAnimationFrame);
      const rect = el => {
        const { x, y, width, height } = el.getBoundingClientRect();
        return [x, y, width, height];
      };
      const start = rect(dialog.previousElementSibling);
      const list = dialog.querySelector('[role=listbox]');
      const animations = dialog.getAnimations({ subtree: true });
      const sample = time => {
        for (const animation of animations) animation.currentTime = time;
        return { box: rect(dialog), results: +getComputedStyle(list).opacity,
          shade: +getComputedStyle(dialog, '::backdrop').opacity,
          focus: document.activeElement === dialog.querySelector('input') };
      };
      const frames = [start, sample(0), sample(60), sample(300)];
      for (const animation of animations) animation.finish();
      return frames;
    }''')
    start, first, middle, last = frames
    assert all(abs(a - b) < 1 for a, b in zip(start, first['box'])), frames
    assert all(first['box'][i] < middle['box'][i] < last['box'][i] for i in (2, 3)), frames
    assert all(first[k] < middle[k] < last[k] for k in ('results', 'shade')), frames
    assert all(frame['focus'] for frame in (first, middle, last))
    page.keyboard.press('Escape')
    expect(panel).not_to_be_visible()
    page.emulate_media(reduced_motion='reduce')


def check_sidebar_search(page, width, *, admin=False):
    trigger = page.locator('#app-sidebar .sidebar-find')
    panel = page.locator('#app-sidebar .sidebar-find-panel')
    if width < 1024:
        expect(trigger).to_have_count(0)
        expect(panel).to_have_count(0)
        return

    expect(trigger).to_be_visible()
    if width == 1440:
        check_search_motion(page, trigger, panel)
    trigger.click()
    expect(panel).to_have_css('animation-name', 'none')
    query = panel.get_by_role('combobox')
    options = panel.get_by_role('option')
    expect(query).to_be_focused()
    expect(options.first).to_have_attribute('aria-selected', 'true')
    page.keyboard.press('ArrowDown')
    expect(options.nth(1)).to_have_attribute('aria-selected', 'true')
    query.fill('/admin/channels/pricing')
    expect(options).to_have_count(1 if admin else 0)
    page.keyboard.press('Escape')
    expect(trigger).to_be_focused()
    page.keyboard.press('f')
    expect(query).to_be_focused()
    expect(query).to_have_value('')
    query.fill('/keys')
    expect(options).to_have_count(1)
    expect(options.first).to_have_attribute('href', '/keys')
    page.mouse.click(width - 20, 300)
    expect(panel).not_to_be_visible()


def check_sidebar(page, args, surface, width, mode, palette, suffix):
    root = page.locator('html.workspace-console-theme.passion-ui:not(.admin-console-theme)')
    expect(root).to_have_attribute('data-theme', mode)
    expect(root).to_have_attribute('data-palette', palette)
    assert root.evaluate('el => getComputedStyle(el).fontSize') == '16px'
    sidebar = page.locator('#app-sidebar')
    expect(sidebar.locator('.sidebar-logo .gateway-mark path')).to_have_count(1)
    header_height = 56 if width < 768 and mode == 'light' else 52
    assert page.locator('.app-header-shell').bounding_box()['height'] == sidebar.locator('.sidebar-header').bounding_box()['height'] == header_height
    menu = page.locator('[data-test="header-sidebar-toggle"]')
    expect(menu).to_be_visible()
    if width < 1024:
        menu.tap()
        expect(sidebar).to_have_attribute('aria-modal', 'true')
        expect(page.locator('.app-shell-main')).to_have_attribute('inert', '')
        assert sidebar.bounding_box()['width'] <= width - 32
    else:
        assert round(sidebar.bounding_box()['width']) == 248
    assert_workspace_surfaces(page, mode)
    check_sidebar_search(page, width)
    expect(sidebar.locator('.workspace-palette-picker')).to_have_count(0)
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'sidebar-{width}-{mode}{suffix}.png', animations='disabled')
    if width < 1024:
        page.keyboard.press('Escape')
        expect(menu).to_be_focused()
        expect(page.locator('.app-shell-main')).not_to_have_attribute('inert', '')
    elif width == 1440:
        menu.click()
        assert round(sidebar.bounding_box()['width']) == 64
        expect(sidebar.locator('.sidebar-find')).to_have_count(0)
        assert_workspace_surfaces(page, mode)
        page.set_viewport_size({'width': 390, 'height': 700})
        menu.click()
        expect(sidebar.locator('.sidebar-brand')).to_be_visible()
        page.keyboard.press('Escape')
        page.set_viewport_size({'width': width, 'height': 900})
        menu.click()
        expect(sidebar.locator('.sidebar-brand')).to_be_visible()


def check_mobile_toolbar(toolbar, width):
    controls = toolbar.locator('.p-controls')
    rows = controls.evaluate('''el => {
        const bounds = el.getBoundingClientRect();
        const items = [...el.querySelectorAll('.p-search, button, .keys-toolbar-selection')]
          .filter(n => !n.closest('.p-search button') && n.getClientRects().length)
          .map(n => {
            const r = n.getBoundingClientRect();
            return {left: r.left - bounds.left, right: bounds.right - r.right,
                    y: r.top - bounds.top, w: r.width, h: r.height};
          });
        return [items.filter(r => r.y < 1), items.filter(r => r.y >= 1)]
          .map(row => row.sort((a,b) => a.left - b.left));
    }''')
    assert [len(row) for row in rows] == [3, 5], (width, rows)
    for row in rows:
        assert abs(row[0]['left']) <= 1 and abs(row[-1]['right']) <= 1, (width, row)
        for item in row:
            assert item['w'] >= 44 and item['h'] == 44 and abs(item['y'] - row[0]['y']) <= 1, (width, item)
        for prev, item in zip(row, row[1:]):
            assert item['left'] - prev['left'] - prev['w'] >= 7.9, (width, row)
    assert rows[1][0]['y'] >= 52, (width, rows)
    groups = toolbar.locator('[data-test="keys-mobile-custom-groups"]')
    assert groups.evaluate('''el => el.clientWidth - el.querySelector('.p-button-content').offsetWidth <= 32
        && el.scrollWidth <= el.clientWidth + 1'''), f'Custom groups stretched or clipped at {width}'


def check_page(browser, args, width, mode, locale='zh'):
    context = browser.new_context(viewport={'width': width, 'height': 900}, has_touch=width < 1280,
                                  locale='zh-CN', reduced_motion='reduce', service_workers='block')
    context.route('**/*', lambda route: mock_api(route, args.port))
    palette = {768: 'teal', 1024: 'coral', 1280: 'graphite'}.get(width, 'blue')
    context.add_init_script(f"""
        localStorage.setItem('auth_token', 'fixture-only');
        localStorage.setItem('auth_user', JSON.stringify({json.dumps(USER)}));
        localStorage.setItem('theme', '{mode}');
        localStorage.setItem('sub2api_locale', '{locale}');
        localStorage.setItem('passion-ui.appearance.v1', JSON.stringify({{palette: '{palette}'}}));
        localStorage.setItem('user_guide_19_user_v4_interactive', 'true');
    """)
    page = context.new_page()
    errors = []
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.set_default_timeout(6000)
    page.goto(f'http://127.0.0.1:{args.port}/keys')
    workspace = page.locator('.keys-workspace')
    expect(workspace).to_be_visible()
    assert_workspace_surfaces(page, mode)
    if width < 768:
        expect(page.locator('.app-header-page-title h1')).to_be_visible()
        expect(workspace.locator('[data-page-heading]')).to_be_hidden()
        expect(workspace.locator('.layout-section-page-header')).to_be_hidden()
    first_row = workspace.locator('.keys-toolbar' if width < 768 else '[data-page-heading]')
    assert first_row.evaluate('''element => {
      const content = element.closest('.app-shell-content');
      return element.getBoundingClientRect().top <= content.getBoundingClientRect().top
        + parseFloat(getComputedStyle(content).paddingTop) + 2;
    }'''), f'Key page header was vertically displaced at {width}'
    support = page.locator('.floating-support .support-toolbar')
    expect(support).to_be_visible()
    assert support.evaluate('el => innerWidth - el.getBoundingClientRect().right <= 16')
    assert workspace.evaluate('el => el.getBoundingClientRect().right <= innerWidth'), f'Workspace overflow at {width}'
    expect(workspace.locator('.keys-usage').first).to_contain_text('1.2345', timeout=15000)
    rows = workspace.locator('.key-card' if width < 1280 else 'tbody tr[data-row-id]')
    if mode == 'light':
        for selector in ('.app-shell-content', '.keys-surface'):
            expect(page.locator(selector)).to_have_css('background-color', 'rgba(0, 0, 0, 0)')
        expect(workspace.locator('.admin-pagination-surface > .pagination-compact')).to_have_css('background-color', 'rgba(0, 0, 0, 0)')
    if width >= 1280 and mode == 'light':
        for i, color in enumerate((light_color('canvas'), 'rgb(255, 255, 255)')):
            expect(rows.nth(i).locator('td').first).to_have_css('background-color', color)
    expect(rows).to_have_count(3)
    surface = page.locator('.keys-surface')
    expect(surface).to_have_attribute('data-theme', mode)
    expect(surface).to_have_attribute('data-palette', palette)
    assert workspace.evaluate('(el) => el.scrollWidth <= el.clientWidth + 1')
    assert workspace.evaluate('''el => {
      const content = el.closest('.app-shell-content');
      const contentStyle = getComputedStyle(content);
      const expectedRight = content.getBoundingClientRect().right - parseFloat(contentStyle.paddingRight);
      const expectedLeft = content.getBoundingClientRect().left + parseFloat(contentStyle.paddingLeft);
      const rect = el.getBoundingClientRect();
      return Math.abs(rect.right - expectedRight) <= 1 && Math.abs(rect.left - expectedLeft) <= 1;
    }'''), f'Key content does not align to workspace padding at {width}'
    toolbar = workspace.locator('.p-toolbar')
    assert_placeholder_typography(toolbar.get_by_role('searchbox'))
    assert toolbar.evaluate('''el => {
        const nodes = [...el.querySelectorAll('.p-controls button, .p-input, .keys-toolbar-selection')]
          .filter(n => !n.closest('.p-input button') && n.getClientRects().length);
        const rects = nodes.map(n => n.getBoundingClientRect());
        return rects.every((a, i) => a.right <= innerWidth && a.left >= 0 && rects.slice(i+1).every(b =>
          a.right <= b.left + 1 || b.right <= a.left + 1 || a.bottom <= b.top + 1 || b.bottom <= a.top + 1));
    }'''), f'Overlapping controls at {width}'
    if width < 640:
        check_mobile_toolbar(toolbar, width)
    if width >= 1280:
        assert workspace.locator('thead').bounding_box()['height'] <= 48
        assert rows.last.bounding_box()['height'] <= 100
    else:
        undersized_targets = rows.first.locator('button, .key-card-select').evaluate_all('''nodes => nodes
          .map(node => {
            const style = getComputedStyle(node);
            return {
              label: node.getAttribute('aria-label') || node.className,
              width: Math.round(node.getBoundingClientRect().width),
              height: Math.round(node.getBoundingClientRect().height),
              minWidth: style.minWidth,
              minHeight: style.minHeight,
              touchTarget: style.getPropertyValue('--p-size-touch-target').trim(),
              classes: node.className,
              cardScope: [...(node.closest('.key-card')?.attributes || [])]
                .map(attribute => attribute.name).filter(name => name.startsWith('data-v-'))
            };
          })
          .filter(node => node.width < 44 || node.height < 44)''')
        assert not undersized_targets, f'Touch target at {width}: {undersized_targets}'
    assert 'private-fixture' not in workspace.inner_html()
    suffix = '' if locale == 'zh' else f'-{locale}'
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'keys-{width}-{mode}{suffix}.png', animations='disabled')
    if width < 640:
        selection = toolbar.locator('.keys-toolbar-selection')
        selection.tap()
        expect(workspace.locator('.key-card.is-selected')).to_have_count(3)
        selection.tap()
        expect(workspace.locator('.key-card.is-selected')).to_have_count(0)
        toolbar.locator('[data-test="keys-mobile-custom-groups"]').tap()
        groups_dialog = page.locator('.keys-groups-content')
        expect(groups_dialog).to_be_visible()
        page.keyboard.press('Escape')
        expect(groups_dialog).to_be_hidden()
        endpoints = toolbar.locator('[data-test="keys-endpoints-toggle"]')
        endpoints.tap()
        expect(page.locator('#keys-endpoint-popover')).to_be_visible()
        page.keyboard.press('Escape')
        expect(endpoints).to_be_focused()
    check_sidebar(page, args, surface, width, mode, palette, suffix)
    if width < 1280:
        rows.first.locator('.key-card-details-toggle').tap()
        expect(rows.first.locator('.key-card-details')).to_be_visible()
        rows.first.locator('.key-card-select').tap()
        expect(rows.first).to_have_class('p-record key-card is-selected')
        batch = workspace.locator('[data-test="bulk-edit-keys-mobile"]')
    else:
        rows.first.locator('input[type="checkbox"]').check()
        if mode == 'light':
            expect(rows.first.locator('td').first).to_have_css('background-color', light_color('active'))
        batch = workspace.locator('[data-test="bulk-edit-keys"]')
    expect(batch).to_be_visible()
    batch.click()
    bulk = page.locator('#bulk-edit-keys-form')
    expect(bulk).to_have_attribute('data-theme', mode)
    bulk.locator('[data-test="enable-group"]').check()
    group = bulk.locator('[data-test="group-input"]')
    group.fill('Gemini')
    bulk.get_by_role('option').first.click()
    expect(group).to_have_value('Gemini Pro')
    bulk.locator('[data-test="enable-quota"]').check()
    quota = bulk.locator('[data-test="quota-input"]')
    quota.fill('10.12')
    submit = page.locator('button[form="bulk-edit-keys-form"]')
    expect(submit).to_be_enabled()
    quota.fill('10.12x')
    expect(submit).to_be_disabled()
    quota.fill('0')
    expect(submit).to_be_enabled()
    bulk.locator('[data-test="enable-expiration"]').check()
    bulk.locator('[data-test="expiration-input"]').fill('2030-02-02T15:30')
    assert bulk.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), (width, 'bulk')
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'bulk-{width}-{mode}{suffix}.png', animations='disabled')
    page.keyboard.press('Escape')
    expect(bulk).to_be_hidden()
    toggle = toolbar.locator('.p-controls > button[aria-controls]')
    toggle.click()
    status = toolbar.get_by_role('combobox').last
    status.press('Enter')
    status.press('ArrowDown')
    status.press('Enter')
    expect(rows).to_have_count(1)
    if width < 640:
        check_mobile_toolbar(toolbar, width)
    expect(batch).to_be_hidden()
    toolbar.locator('[data-test="keys-clear-filters"]').click()
    expect(rows).to_have_count(3)
    query = toolbar.get_by_role('searchbox')
    query.fill('missing')
    query.press('Enter')
    expect(workspace.locator('.p-empty')).to_be_visible()
    workspace.locator('.p-empty button').click()
    expect(rows).to_have_count(3)
    toggle.click()
    if width < 640:
        more = toolbar.locator('[data-test="keys-more-toggle"]')
        more.tap()
        menu = page.locator('#keys-tools-menu')
        expect(menu).to_have_attribute('data-theme', mode)
        page.keyboard.press('Escape')
        expect(menu).to_be_hidden()
        expect(more).to_be_focused()
    rows.first.locator('[data-test="group-selector-trigger"]').click()
    panel = page.locator('.keys-group-dropdown')
    expect(panel).to_have_attribute('data-palette', palette)
    panel.locator('[data-test="group-selector-search"]').press('Escape')
    expect(panel).to_be_hidden()
    toolbar.locator('[data-test="keys-create-entry"]').click()
    expect(page.locator('#key-form')).to_be_visible()
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'create-{width}-{mode}{suffix}.png', animations='disabled')
    switches = page.locator('#key-form [role="switch"]')
    expect(switches).to_have_count(4)
    form = page.locator('#key-form')
    expect(form).to_have_attribute('data-theme', mode)
    for switch in switches.all():
        switch.click()
    daily = form.locator('[data-test="rate_limit_1d"]')
    assert_placeholder_typography(form.locator('textarea[placeholder]').first)
    daily.fill('2.00')
    daily.fill('2.001')
    expect(page.locator('[data-tour="key-form-submit"]')).to_be_disabled()
    daily.fill('2.20')
    expect(page.locator('[data-tour="key-form-submit"]')).to_be_enabled()
    assert form.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), (width, 'advanced')
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'advanced-{width}-{mode}{suffix}.png', animations='disabled')
    for switch in switches.all():
        switch.click()
    for switch in switches.all():
        switch.click()
        expect(switch).to_have_attribute('aria-checked', 'true')
        switch.click()
        expect(switch).to_have_attribute('aria-checked', 'false')
    page.keyboard.press('Escape')
    expect(page.locator('#key-form')).to_be_hidden()
    page.evaluate("document.documentElement.classList.toggle('dark')")
    next_mode = 'dark' if mode == 'light' else 'light'
    expect(surface).to_have_attribute('data-theme', next_mode)
    assert_workspace_surfaces(page, next_mode)
    assert not errors, errors
    context.close()
    print(f'{width} {mode} {locale} passed', flush=True)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--chrome', default='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
    args = parser.parse_args()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        for width in (390, 1440, 320, 360, 440, 768, 1024, 1280):
            browser = playwright.chromium.launch(executable_path=args.chrome)
            for mode in ('light', 'dark'):
                check_page(browser, args, width, mode)
            if width in (320, 390, 440):
                check_page(browser, args, width, 'light', 'en')
            browser.close()


if __name__ == '__main__':
    main()
