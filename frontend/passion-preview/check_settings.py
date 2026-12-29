"""Exercise the settings form without forwarding any API request to the backend."""
import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_admin import ADMIN, mock_api
from check_operations import MOCKS
from check_public import intercept


def settings_fixtures():
    backup = dict(status='completed', size_bytes=4096, triggered_by='manual', started_at='2026-11-15T00:00:00Z')
    parts = [dict(index=n, size_bytes=2048, url=f'https://example.invalid/part-{n}') for n in (1, 2)]
    return {
        '/settings/public': MOCKS['/settings/public'],
        '/admin/settings': dict(site_name='PassionAPI', site_subtitle='Demo', backend_mode_enabled=False,
                                api_base_url='https://example.invalid/v1', email_verify_enabled=True,
                                registration_enabled=True, payment_enabled=True, custom_menu_items=[],
                                default_subscriptions=[], registration_email_suffix_whitelist=[],
                                payment_recharge_bonus_tiers=[dict(min_amount=100, bonus_percent=20)],
                                payment_recharge_bonus_mode='bonus', payment_recharge_bonus_notice=''),
        '/admin/settings/admin-api-key': dict(exists=True, masked_key='demo...1234'),
        '/admin/groups/all': [dict(id=n, name=f'Team {n}') for n in range(1, 13)],
        '/admin/settings/admin-api-keys': dict(items=[dict(
            id='test-scope', name='Demo', key_prefix='demo', enabled=True, allowed_ips=[], description='Scoped access',
            policy=dict(global_permissions=[], rules=[dict(group_ids=[1], account_types=['oauth'], platforms=[],
                                                          all_groups=False, include_ungrouped=False, permissions=['accounts.read'])]),
        )], permissions=[dict(id=key, label='Demo', scope=scope, category='Demo') for key, scope in [
            ('accounts.read', 'account'), ('groups.models.read', 'group'), ('users.read', 'global'),
            ('users.balance.read', 'global'), ('users.balance.write', 'global')]]),
        '/admin/settings/beta-policy': dict(rules=[]),
        '/admin/settings/email-templates': dict(events=[], locales=[]),
        '/admin/settings/image-studio': dict(enabled=False, aspect_ratios=[], storage_driver='local'),
        '/admin/affiliates/rewards': [],
        '/admin/backups/image-storage': dict(config={}, secret_configured=False),
        '/admin/backups': dict(items=[
            dict(backup, id='daily', file_name='daily.sql.gz'),
            dict(backup, id='archive', file_name='archive-' + 'a' * 68 + '.sql.gz', triggered_by='scheduled',
                 monthly_archive=dict(dates=['2026-11-01', '2026-11-15'], retain_count=12)),
            dict(backup, id='split', file_name='split.sql.gz', parts=parts),
            dict(backup, id='running', file_name='pending.sql.gz', status='running', size_bytes=0),
        ]),
        '/admin/backups/split/download-url': dict(parts=parts),
        '/admin/backups/s3-config': dict(config={}, secret_configured=False),
        '/admin/backups/schedule': dict(enabled=False, retain_days=30, retain_count=5),
        '/admin/settings/web-search-emulation': dict(enabled=False, providers=[]),
        '/admin/settings/panel-rate-limit': dict(enabled=True, user_rpm=240, heavy_rpm=60, public_ip_rpm=300),
        '/admin/settings/registration-email-blacklist': dict(emails=['fixture@example.com'], max=20000),
        '/admin/payment/providers': [],
    }


def check_access_keys(page, root, width, theme, screenshots):
    keys = root.locator('.access-keys')
    opener = keys.get_by_role('button', name='编辑权限')
    expect(opener).to_be_visible()
    if screenshots:
        page.screenshot(path=screenshots / f'keys-{width}-{theme}.png')
    opener.click()
    editor = page.locator('[role=dialog]').filter(has=page.locator('[data-test=access-editor]'))
    expect(editor).to_be_visible()
    expect(editor.locator('[data-test=name]')).to_have_value('Demo')
    expect(editor.locator('select[multiple]')).to_have_count(0)
    expect(editor.locator('.p-form-panel')).to_be_in_viewport()
    assert not editor.evaluate('el => !!el.closest("form")')
    expect(page.locator('.modal-enter-active')).to_have_count(0)
    if screenshots:
        page.screenshot(path=screenshots / f'key-editor-{width}-{theme}.png')
    switch = editor.locator('[data-test=full-access]')
    switch.check()
    confirm = page.locator('[data-test=full-access-confirm]')
    expect(confirm).to_be_disabled()
    page.locator('[data-test=full-access-phrase]').fill('wrong')
    expect(confirm).to_be_disabled()
    page.keyboard.press('Escape')
    expect(confirm).to_be_hidden()
    expect(switch).not_to_be_checked()
    expect(switch).to_be_focused()
    switch.check()
    expect(page.locator('[data-test=full-access-phrase]')).to_have_value('')
    page.locator('[data-test=full-access-cancel]').click()
    expect(confirm).to_be_hidden()
    expect(switch).not_to_be_checked()
    expect(switch).to_be_focused()
    groups = editor.locator('[data-test=groups-0]')
    expect(groups.locator('input[value="1"]')).to_be_checked()
    groups.get_by_role('searchbox').fill('Team 12')
    expect(groups.get_by_role('checkbox')).to_have_count(1)
    groups.get_by_role('checkbox').check()
    groups.get_by_role('searchbox').fill('')
    expect(groups.locator('input[value="1"]')).to_be_checked()
    expect(groups.locator('input[value="12"]')).to_be_checked()
    expect(editor.locator('input[value="accounts.read"]')).to_be_checked()
    editor.locator('input[value="users.balance.write"]').scroll_into_view_if_needed()
    expect(editor.locator('[data-test=save]')).to_be_in_viewport()
    assert editor.evaluate('''el => [...el.querySelectorAll('.p-field,.key-choices,.p-choice-grid,.modal-body,.modal-footer')]
        .every(item => item.scrollWidth <= item.clientWidth + 1)'''), (width, 'access key overflow')
    if width < 1024:
        assert editor.evaluate('''el => [...el.querySelectorAll('.p-check,footer button')].every(item=>item.offsetHeight>=44)''')
    if screenshots:
        page.screenshot(path=screenshots / f'key-scope-{width}-{theme}.png')
    editor.locator('[data-test=cancel-edit]').click()
    expect(editor).to_be_hidden()
    expect(opener).to_be_focused()
    legacy = root.locator('.settings-legacy-key')
    legacy.locator('summary').click()
    expect(legacy.locator('code')).to_have_text('demo...1234')
    expect(legacy.locator('button')).to_have_count(2)
    for action in legacy.locator('button').all():
        action.click()
        expect(page.locator('[data-confirm-cancel]')).to_be_focused()
        page.keyboard.press('Escape')
        expect(action).to_be_focused()
    assert legacy.evaluate('el => el.scrollWidth <= el.clientWidth + 1')
    if width < 1024:
        page.evaluate('scrollTo({top: 200, behavior: "instant"})')
        strip = root.locator('.settings-tabs > .p-tab-list')
        expect(strip).to_be_in_viewport()
        assert strip.evaluate('''el => {
          const style = getComputedStyle(el)
          return style.position === 'sticky' && style.backgroundColor.startsWith('rgb(') &&
            Math.abs(el.getBoundingClientRect().top - parseFloat(style.top)) <= 1
        }'''), (width, theme, 'sticky tabs must cover the scrolling controls')
    if screenshots:
        legacy.scroll_into_view_if_needed()
        page.screenshot(path=screenshots / f'key-legacy-{width}-{theme}.png')
    legacy.locator('summary').click()
    page.evaluate('scrollTo(0,0)')


def check_backups(page, root, width, theme, screenshots):
    rows = root.locator('.backup-record')
    expect(rows).to_have_count(4)
    expect(rows.last.get_by_role('button')).to_have_count(0)
    if width < 1024:
        assert rows.evaluate_all('''rows => rows.every(row =>
          row.getBoundingClientRect().right <= innerWidth && row.scrollWidth <= row.clientWidth + 1 &&
          [...row.cells].every(cell => cell.dataset.label && cell.scrollWidth <= cell.clientWidth + 1) &&
          [...row.querySelectorAll('button')].every(b => b.getBoundingClientRect().height >= 44))'''), width
    if screenshots:
        rows.first.scroll_into_view_if_needed()
        page.screenshot(path=screenshots / f'backup-list-{width}-{theme}.png')

    def opened(key):
        dialog = page.locator(f'dialog[open][data-test="backup-{key}"]')
        expect(dialog).to_be_visible()
        assert dialog.evaluate('''el => el.closest('.passion-ui').dataset.theme === document.documentElement.dataset.theme &&
          el.scrollWidth <= el.clientWidth + 1 && el.getBoundingClientRect().right <= innerWidth'''), (width, key)
        return dialog

    def dismiss(dialog, trigger):
        page.keyboard.press('Escape')
        expect(dialog).to_have_count(0)
        expect(trigger).to_be_focused()

    guide = root.get_by_role('button', name='Cloudflare R2', exact=True).first
    guide.click()
    dismiss(opened('guide'), guide)
    download = rows.nth(2).locator('[data-test="backup-download"]')
    download.click()
    parts = opened('parts')
    expect(parts.get_by_role('link')).to_have_count(2)
    dismiss(parts, download)
    delete = rows.nth(1).locator('[data-test="backup-delete"]')
    delete.click()
    confirm = opened('confirm')
    expect(confirm.locator('.backup-target')).to_have_text('archive-' + 'a' * 68 + '.sql.gz')
    expect(confirm.locator('[data-confirm-cancel]')).to_be_focused()
    dismiss(confirm, delete)
    restore = rows.first.locator('[data-test="backup-restore"]')
    for _ in range(2):
        restore.click()
        opened('confirm').locator('.p-confirm-actions button').last.click()
        password = opened('password')
        field = password.locator('input[type=password]')
        expect(field).to_be_focused()
        expect(field).to_have_value('')
        expect(password.locator('button[type=submit]')).to_be_disabled()
        assert field.evaluate('el => el.form && !el.form.parentElement.closest("form")')
        field.fill('fixture only')
        expect(password.locator('button[type=submit]')).to_be_enabled()
        dismiss(password, restore)


def check(browser, args, width, theme):
    palette = {320: 'teal', 768: 'coral', 1024: 'graphite'}.get(width, 'blue')
    ctx = browser.new_context(viewport=dict(width=width, height=860), has_touch=width < 1024,
                              locale='zh-CN', reduced_motion='reduce', service_workers='block')
    fixtures = settings_fixtures()
    public = fixtures['/settings/public']
    errors = []
    fail_first = width == 320 and theme == 'light'

    def respond(route):
        req, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if req.resource_type == 'document':
            return intercept(route, args.port, public)
        if req.method != 'GET':
            errors.append((url.path, req.method))
            return route.abort()
        path = url.path.removeprefix('/api/v1')
        if fail_first and path == '/admin/settings':
            return route.fulfill(status=500, json=dict(code=500, message='Fixture failure'))
        if path in fixtures:
            return route.fulfill(json=dict(code=0, data=fixtures[path]))
        return mock_api(route, args.port)

    ctx.route('**/*', respond)
    ctx.add_init_script(f"""
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', JSON.stringify({json.dumps(ADMIN)}));
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('passion-ui.appearance.v1', '{json.dumps(dict(palette=palette))}');
      localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
    """)
    page = ctx.new_page()
    page.set_default_timeout(10000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/admin/settings')
    root = page.locator('.settings-admin-page')
    if fail_first:
        expect(root.locator('.p-error-state')).to_be_visible()
        fail_first = False
        root.locator('.p-error-state button').click()
    sidebar = page.locator('#app-sidebar')
    menu = sidebar.locator('[data-test="section-menu-toggle"]')
    local_tabs = root.locator('.settings-tabs > [role=tablist]')
    rail = sidebar.locator('[role=tablist]')
    tabs = (rail if width >= 1024 else local_tabs).locator(':scope > [role=tab]')
    expect(tabs).to_have_count(11)
    expect(page.locator('.app-header-page-title h1')).to_be_visible()
    expect(page.locator('html')).to_have_attribute('data-theme', theme)
    expect(page.locator('html')).to_have_attribute('data-palette', palette)
    name = root.locator('#settings-site-name')
    expect(name).to_have_value('PassionAPI')
    name.fill('')
    name.press_sequentially('Editing')
    expect(name).to_be_focused()
    expect(name).to_have_value('Editing')
    save = root.locator('.settings-save-dock button')
    if width >= 1024:
        expect(local_tabs).to_have_count(0)
        expect(sidebar.locator('.sidebar-nav')).to_be_hidden()
        expect(rail).to_have_attribute('aria-orientation', 'vertical')
        balance = page.locator('[data-test="header-balance"]')
        expect(balance).to_be_visible()
        balance_node = balance.element_handle()
        # The sidebar search was intentionally removed from the current shell.
        # Keep this assertion aligned with the product navigation contract.
        expect(sidebar.get_by_role('searchbox')).to_have_count(0)
        menu.press('Enter')
        expect(sidebar.locator('.sidebar-nav')).to_be_visible()
        expect(local_tabs).to_have_attribute('aria-orientation', 'horizontal')
        expect(menu).to_have_attribute('aria-expanded', 'false')
        menu.click()
        expect(rail).to_be_visible()
        expect(sidebar.locator('.sidebar-nav')).to_be_hidden()
        expect(rail).to_be_visible()
        assert balance_node.evaluate('el => el.isConnected'), 'Sidebar menu changes remounted header balance'
        toggle = page.locator('[data-test="header-sidebar-toggle"]')
        toggle.click()
        expect(local_tabs).to_be_visible()
        toggle.click()
        expect(rail).to_be_visible()
        expect(name).to_have_value('Editing')
        if width == 1440:
            page.set_viewport_size(dict(width=390, height=840))
            expect(local_tabs).to_have_attribute('aria-orientation', 'horizontal')
            page.set_viewport_size(dict(width=width, height=860))
            expect(rail).to_be_visible()
            expect(name).to_have_value('Editing')
    else:
        expect(rail).to_have_count(0)
        expect(local_tabs).to_have_attribute('aria-orientation', 'horizontal')
    geometry = root.locator('.site-settings').evaluate('''section => {
      const box = section.getBoundingClientRect(), main = section.closest('main').getBoundingClientRect();
      const title = section.querySelector('h2'), style = getComputedStyle(title);
      return [box.width, Math.abs((box.left + box.right) - (main.left + main.right)),
        style.fontSize, style.lineHeight, style.fontWeight, getComputedStyle(section).borderRadius];
    }''')
    assert geometry[0] <= 928 and geometry[1] < 2 and geometry[2:] == ['20px', '26px', '600', '6px'], geometry

    def inspect(tab):
        expect(tab).to_have_attribute('aria-selected', 'true')
        expect(page.locator('h1:visible')).to_have_count(1)
        key = tab.get_attribute('data-value')
        expect(root.locator('.settings-panel')).to_have_attribute('id', tab.get_attribute('aria-controls'))
        if key in ('imageStudio', 'management', 'backup'):
            expect(save).to_be_hidden()
        else:
            expect(save).to_be_in_viewport(ratio=0.98)
            assert save.evaluate('''el => {const r=el.getBoundingClientRect();
                return el.contains(document.elementFromPoint(r.x+r.width/2, r.y+r.height/2))}'''), (width, key, 'covered')
        if key == 'backup':
            check_backups(page, root, width, theme, args.screenshots)
        if key == 'security':
            check_access_keys(page, root, width, theme, args.screenshots)
            blacklist = root.locator('[data-testid="email-blacklist-editor"]')
            expect(blacklist).to_be_visible()
            expect(blacklist.locator('.p-button')).to_have_count(2)
            expect(blacklist.locator('.btn, .input')).to_have_count(0)
            blacklist.locator('[data-testid="email-blacklist-edit"]').click()
            dialog = page.locator('[role="dialog"]').filter(has=page.locator('[data-testid="email-blacklist-bulk-input"]'))
            expect(dialog.locator('.p-textarea')).to_be_visible()
            expect(dialog.locator('.p-query')).to_be_visible()
            expect(dialog.locator('[data-testid="email-blacklist-row"]')).to_have_count(1)
            dialog.locator('[data-testid="email-blacklist-search"]').fill('missing')
            expect(dialog.locator('[data-testid="email-blacklist-row"]')).to_have_count(0)
            dialog.locator('[data-testid="email-blacklist-search"]').fill('')
            expect(dialog.locator('[data-testid="email-blacklist-row"]')).to_have_count(1)
            expect(dialog.locator('.btn, .input')).to_have_count(0)
            dialog.locator('.modal-header .p-icon-button').click()
            expect(dialog).to_be_hidden()
        if key == 'management':
            expect(root.locator('[data-test="trial-settings"]')).to_be_visible()
            assert not root.locator('[data-test="workbench-settings"]').evaluate('el => !!el.closest("form")')
        if key == 'imageStudio':
            matrix = root.locator('.image-studio-ratio-table')
            expect(matrix).to_be_visible()
            assert matrix.evaluate('el => getComputedStyle(el).backgroundImage === "none"')
            assert matrix.locator('.image-studio-ratio-row').evaluate_all('els => els.length > 0 && els.every(el => el.scrollWidth <= el.clientWidth + 1)'), 'Image size matrix overflow'
            assert matrix.locator('.image-studio-dimension').evaluate_all('''els => els.length > 0 && els.every(el => {
                const range = document.createRange(); range.selectNodeContents(el);
                return range.getClientRects().length === 1 && el.offsetWidth <= el.parentElement.clientWidth;
            })'''), ('Split image dimension', width)
            if args.screenshots:
                matrix.scroll_into_view_if_needed()
                page.screenshot(path=args.screenshots / f'image-matrix-{width}-{theme}.png')
        if key == 'payment':
            group = root.locator('.cancel-limit')
            expect(group.locator('input').first).to_be_disabled()
            group.get_by_role('switch').click()
            expect(group.locator('input').first).to_be_enabled()
            group.get_by_role('combobox').first.click()
            page.get_by_role('option').last.click()
            group.get_by_role('switch').click()
            bonus = root.locator('[data-testid="recharge-bonus-tier-editor"]')
            bonus.scroll_into_view_if_needed()
            assert bonus.evaluate('el => el.matches(".p-settings[data-layout=panel]")'), 'Recharge settings should use the panel layout'
            expect(bonus.locator('.p-segment')).to_be_visible()
            expect(bonus.locator('[data-testid="recharge-bonus-tier-row"]')).to_have_count(1)
            expect(bonus.locator('.p-input')).to_have_count(2)
            expect(bonus.locator('.btn')).to_have_count(0)
            bonus.locator('.p-segment label:has(input[value="discount"]) span').click()
            expect(bonus.locator('.p-segment input[value="discount"]')).to_be_checked()
            percent = bonus.locator('[data-testid="recharge-bonus-tier-percent-input"]')
            percent.fill('100')
            expect(bonus.locator('[data-testid="recharge-bonus-tier-error"]')).to_be_visible()
            percent.fill('25')
            expect(bonus.locator('[data-testid="recharge-bonus-tier-error"]')).to_have_count(0)
            bonus.locator('[data-testid="recharge-bonus-notice-input"]').fill('Preview only')
            page.evaluate('scrollTo(0, 0)')
        if args.screenshots and width in (320, 390, 1440):
            page.screenshot(path=args.screenshots / f'{key}-{width}-{theme}.png')
        overflow = root.evaluate('''root => {
          const right = root.getBoundingClientRect().right;
          return [...root.querySelectorAll('.settings-panel *')].filter(el => {
            if (el.getBoundingClientRect().right <= right+2 || !el.getClientRects().length) return false;
            for (let p=el.parentElement; p && p!==root; p=p.parentElement)
              if (['auto','hidden','scroll','clip'].includes(getComputedStyle(p).overflowX)) return false;
            return true
          }).slice(0,6).map(el=>[el.tagName,el.className,el.parentElement.className,el.getBoundingClientRect().right])
        }''')
        assert not overflow, (width, key, overflow)
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1'), (width, key)

    expect(page.get_by_text('Cannot read properties', exact=False)).to_have_count(0)
    if width == 320 and theme == 'light':
        expect(page.get_by_text('Fixture failure')).to_have_count(0, timeout=12000)
    inspect(tabs.first)
    page.evaluate('scrollTo(0, 800)')
    expect(tabs.first).to_be_in_viewport()
    expect(save).to_be_in_viewport()
    for index in range(1, 11):
        tab = tabs.nth(index)
        if width < 1024:
            tab.tap()
        else:
            tab.click()
        inspect(tab)
    tabs.last.press('Home')
    expect(tabs.first).to_be_focused()
    expect(name).to_have_value('Editing')
    inspect(tabs.first)
    assert not errors, errors
    ctx.close()
    print(f'settings {width} {theme} {palette} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--width', type=int)
    parser.add_argument('--chrome', default='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
    args = parser.parse_args()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as pw:
        browser = pw.chromium.launch(executable_path=args.chrome)
        for width in ([args.width] if args.width else (320, 1440, 390, 768, 1024, 1280)):
            for theme in ('light', 'dark'):
                check(browser, args, width, theme)
        browser.close()
