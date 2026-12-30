"""Check profile settings using synthetic identities and intercepted local requests."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from workspace_assertions import light_color

from check_orders import SETTINGS, USER
from check_public import intercept


def check(browser, args, width, theme, variant='standard'):
    palette = {768: 'teal', 1024: 'coral', 1440: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=900), has_touch=width < 1024,
                                  locale='zh-CN', reduced_motion='reduce', service_workers='block')
    errors, mutations = [], []
    state = dict(totp_calls=0, key_calls=0, totp=False, rename_calls=0)
    user = dict(USER, email='fixture@example.com', email_bound=True, balance=10.5, concurrency=6,
                username='Long profile name for responsive wrapping ' * 2, avatar_url=None,
                created_at='2026-01-01T00:00:00Z', balance_notify_enabled=True,
                balance_notify_threshold=5, balance_notify_extra_emails=[dict(
                    email='long-notification-address-at-an-example-host@example.invalid',
                    disabled=False, verified=True)], profile_sources=dict(avatar='linuxdo', username='linuxdo'),
                auth_bindings=dict(email=dict(bound=True), linuxdo=dict(bound=True, display_name='Fixture LinuxDo')))
    keys = [dict(id=7, name='Laptop with a longer name ' * 3, backup=True,
                 created_at='2026-12-01', last_used_at='2026-12-21')]
    settings = dict(SETTINGS, passkey_enabled=variant != 'disabled', account_deletion_enabled=True,
                    balance_low_notify_enabled=True, balance_low_notify_threshold=5,
                    linuxdo_oauth_enabled=True, dingtalk_oauth_enabled=True, oidc_oauth_enabled=True,
                    oidc_oauth_provider_name='ExampleID', contact_info='support@example.invalid')

    def respond(route):
        request, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()

        def success(data):
            return route.fulfill(json=dict(code=0, data=data))

        if request.method == 'GET':
            if url.path in ('/api/v1/auth/me', '/api/v1/user/profile'):
                return success(user)
            if url.path == '/api/v1/subscriptions/active':
                return success([])
            if url.path == '/api/v1/user/totp/status':
                state['totp_calls'] += 1
                if state['totp_calls'] <= 2:
                    return route.fulfill(status=503, json=dict(code=503, message='Fixture unavailable'))
                return success(dict(feature_enabled=variant != 'disabled', enabled=state['totp']))
            if url.path == '/api/v1/user/totp/verification-method':
                return success(dict(method='password'))
            if url.path == '/api/v1/user/passkeys':
                state['key_calls'] += 1
                if state['key_calls'] <= 2:
                    return route.fulfill(status=503, json=dict(code=503, message='Fixture unavailable'))
                return success(keys)
            return intercept(route, args.port, settings)
        body = request.post_data_json if request.post_data else None
        mutations.append((request.method, url.path, body))
        if request.method == 'PATCH' and url.path == '/api/v1/user/passkeys/7':
            state['rename_calls'] += 1
            if state['rename_calls'] == 1:
                return route.fulfill(status=400, json=dict(code=400, message='Fixture retry'))
            keys[0]['name'] = body['name']
            return success({})
        if request.method == 'DELETE' and url.path == '/api/v1/user/passkeys/7':
            keys.clear()
            return success({})
        if request.method == 'POST' and url.path == '/api/v1/user/totp/setup':
            return success(dict(secret='SYNTHETICSECRET', qr_code_url='otpauth://totp/Fixture?secret=JBSWY3DPEHPK3PXP', setup_token='fixture-only'))
        if request.method == 'POST' and url.path == '/api/v1/user/totp/enable':
            state['totp'] = True
            return success(dict(success=True))
        if request.method == 'POST' and url.path == '/api/v1/user/totp/disable':
            state['totp'] = False
            return success(dict(success=True))
        if request.method == 'PUT' and url.path == '/api/v1/user':
            user.update(body)
            return success(user)
        errors.append(f'Unexpected mutation {request.method} {url.path}')
        return route.abort()

    context.route('**/*', respond)
    context.add_init_script(f"""
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', JSON.stringify({json.dumps(user)}));
      localStorage.setItem('user_guide_23_user_v4_interactive', 'true');
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('sub2api_locale', 'zh');
      localStorage.setItem('passion-ui.appearance.v1', JSON.stringify({{palette: '{palette}'}}));
    """)
    if variant == 'unsupported':
        context.add_init_script('window.PublicKeyCredential = undefined')
    page = context.new_page()
    page.set_default_timeout(8000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/profile/security')
    expect(page).to_have_url(f'http://127.0.0.1:{args.port}/settings#settings-security')
    page.goto(f'http://127.0.0.1:{args.port}/settings')
    root = page.locator('.profile-account-shell')
    expect(page.locator('.app-header-page-title')).to_be_visible()
    expect(page.locator('.app-header-page-title h1')).to_have_text('设置')
    expect(root.locator('.p-page-header, [data-page-heading]')).to_have_count(0)
    expect(page.locator('.floating-support .support-toolbar')).to_be_visible()
    rail = page.locator('.floating-support .support-toolbar')
    initial_layout = root.evaluate('''el => {
      const rect = el.getBoundingClientRect();
      return { left: rect.left, width: rect.width };
    }''')
    rail_metrics = rail.evaluate('''el => {
      const rect = el.getBoundingClientRect();
      return {
        collapsed: el.dataset.collapsed === 'true',
        visibleWidth: Math.max(0, Math.min(innerWidth, rect.right) - Math.max(0, rect.left)),
      };
    }''')
    assert rail_metrics['visibleWidth'] >= (24 if rail_metrics['collapsed'] else 46), (width, theme, rail_metrics)
    toggle = rail.locator('[data-test="support-toolbar-toggle"]')
    toggle.click()
    after_toggle = root.evaluate('''el => {
      const rect = el.getBoundingClientRect();
      return { left: rect.left, width: rect.width };
    }''')
    assert abs(initial_layout['left'] - after_toggle['left']) < 0.5 and abs(initial_layout['width'] - after_toggle['width']) < 0.5, (width, theme, initial_layout, after_toggle)
    toggle.click()
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1'), (width, theme, 'toolbar caused horizontal overflow')
    expect(root).to_have_attribute('data-theme', theme)
    expect(root).to_have_attribute('data-palette', palette)
    if width < 640:
        expect(root.locator('.profile-avatar-frame:visible')).to_have_count(1)
        assert root.locator('.user-settings-nav').evaluate('''nav =>
          nav.scrollWidth <= nav.clientWidth + 1 && [...nav.children].every(link => link.offsetHeight >= 44)
        '''), width
    root.get_by_test_id('profile-avatar-delete').click()
    toast = page.locator('.toast-stack .p-toast').filter(has_text='当前没有可删除的头像')
    expect(toast).to_be_visible()
    expect(toast.get_by_role('status')).to_have_text('当前没有可删除的头像')
    expect(toast.locator('[data-tone=danger]')).to_have_count(1)
    expect(toast.locator('.toast-progress, .toast-icon-shell')).to_have_count(0)
    expect(toast).to_be_in_viewport(ratio=0.99)
    assert toast.evaluate('''el => {
        const r = el.closest('.toast-viewport').getBoundingClientRect(), s = getComputedStyle(el);
        const header = document.querySelector('.app-header-shell').getBoundingClientRect();
        return s.backgroundImage === 'none' && el.scrollWidth <= el.clientWidth &&
          (innerWidth < 640 ? r.top >= header.bottom && r.top <= header.bottom + 12 : innerHeight - r.bottom <= 20);
    }'''), (theme, width)
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'toast-{width}-{theme}.png', animations='disabled')
    toast.get_by_role('button', name='关闭').click()
    expect(toast).to_have_count(0)
    section_nav = root.get_by_role('navigation', name='设置导航')
    expect(section_nav.get_by_role('link')).to_have_count(4)
    expect(root.locator('.user-settings-layout')).to_be_visible()
    expect(root.locator('.p-settings:not([data-layout="panel"])')).to_have_count(0)
    assert root.locator('.user-settings-layout').bounding_box()['width'] <= 1080
    nav_metrics = section_nav.evaluate('''el => ({
      top: el.getBoundingClientRect().top,
      width: el.getBoundingClientRect().width,
      scrollWidth: el.scrollWidth,
      clientWidth: el.clientWidth,
      linkHeights: [...el.querySelectorAll('a')].map(link => link.getBoundingClientRect().height),
    })''')
    if width < 1024:
        assert min(nav_metrics['linkHeights']) >= 44, (width, theme, nav_metrics)
        assert nav_metrics['width'] <= width + 1, (width, theme, nav_metrics)
    else:
        assert nav_metrics['top'] >= 0, (width, theme, nav_metrics)
    expect(root.locator('.profile-summary .p-stat')).to_have_count(3)
    expect(root.locator('.profile-sources p')).to_have_count(2)
    provider_icon = root.locator('.profile-provider-icon').first
    provider_style = provider_icon.evaluate('''el => {
      const style = getComputedStyle(el);
      return {
        background: style.backgroundColor,
        border: style.borderTopColor,
        color: style.color,
        width: style.width,
        height: style.height,
      };
    }''')
    expected_provider = {
        'background': 'rgb(21, 21, 21)' if theme == 'dark' else light_color('surfaceMuted'),
        'border': 'rgb(38, 38, 38)' if theme == 'dark' else light_color('borderSubtle'),
        'color': 'rgb(164, 164, 164)' if theme == 'dark' else light_color('textSecondary'),
        'width': '32px',
        'height': '32px',
    }
    assert provider_style == expected_provider, (width, theme, provider_style)
    role_status = root.locator('[data-testid="profile-overview-hero"] .p-status').first
    expect(role_status).to_have_attribute('data-tone', 'neutral')
    errors_ui = root.locator('.p-error-state')
    expect(errors_ui).to_have_count(1 if variant == 'disabled' else 2)
    while errors_ui.count():
        errors_ui.first.get_by_role('button', name='重试').click()
    expect(root.locator('.p-status').filter(has_text='未启用')).to_have_count(0 if variant == 'disabled' else 1)

    for legacy_path, section_hash in (
        ('/profile', ''),
        ('/profile/connections', '#settings-profile'),
        ('/profile/notifications', '#settings-notifications'),
        ('/profile/account', '#settings-account'),
    ):
        page.goto(f'http://127.0.0.1:{args.port}{legacy_path}')
        expect(page).to_have_url(f'http://127.0.0.1:{args.port}/settings{section_hash}')
    page.goto(f'http://127.0.0.1:{args.port}/settings')
    expect(root.locator('.user-settings-layout')).to_be_visible()

    if width < 640:
        expect(root.get_by_test_id('profile-avatar-save')).to_be_hidden()
        root.get_by_test_id('profile-avatar-file-input').set_input_files({
            'name': 'preview.gif', 'mimeType': 'image/gif',
            'buffer': bytes.fromhex('47494638396101000100800000000000ffffff2c00000000010001000002024401003b'),
        })
        expect(root.get_by_test_id('profile-avatar-preview')).to_be_visible()
        expect(root.get_by_test_id('profile-avatar-save')).to_be_enabled()
        assert root.evaluate('el => el.scrollWidth <= el.clientWidth + 1')
        page.reload()
        expect(root.locator('.user-settings-layout')).to_be_visible()

    def overflow_check():
        bounds = root.evaluate('''el => {
          const rect = el.getBoundingClientRect();
          return {left: rect.left, right: rect.right};
        }''')
        assert bounds['left'] >= -1 and bounds['right'] <= width + 1, (width, theme, bounds)
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1'), (width, theme)
        for field in page.locator('dialog[open]').all():
            box = field.bounding_box()
            assert box['x'] >= 0 and box['x'] + box['width'] <= width + 1, box
            assert field.evaluate('el => el.scrollWidth <= el.clientWidth + 1')

    root.get_by_test_id('profile-binding-email-toggle').click()
    expect(root.get_by_test_id('profile-binding-email-form')).to_be_visible()
    root.get_by_test_id('profile-binding-email-input').fill('draft@example.invalid')
    root.get_by_test_id('profile-binding-email-toggle').click()
    root.get_by_test_id('profile-binding-email-toggle').click()
    expect(root.get_by_test_id('profile-binding-email-input')).to_have_value('draft@example.invalid')
    overflow_check()
    if args.screenshots:
        page.evaluate('window.scrollTo({top: 0, behavior: "instant"})')
        page.screenshot(path=args.screenshots / f'profile-{width}-{theme}-{variant}.png', full_page=True)
    root.get_by_test_id('profile-binding-email-toggle').click()

    if variant == 'standard':
        edit = root.locator('.profile-passkey-row button[aria-label="编辑"]')
        edit.click()
        dialog = page.locator('dialog.p-form-dialog:visible')
        expect(dialog.get_by_role('textbox')).to_be_focused()
        dialog.get_by_role('textbox').fill('Desktop')
        dialog.get_by_role('button', name='保存', exact=True).click()
        expect(dialog).to_be_visible()
        dialog.get_by_role('button', name='保存', exact=True).click()
        expect(dialog).not_to_be_visible()
        expect(root.locator('.profile-passkey-row strong')).to_have_text('Desktop')
        expect(edit).to_be_focused()
        root.locator('.profile-passkey-row button[aria-label="删除"]').click()
        dialog.locator('input').fill('fixture-password')
        expect(dialog.locator('button[type="submit"]')).to_be_enabled()
        overflow_check()
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'profile-delete-{width}-{theme}.png')
        page.keyboard.press('Escape')
        expect(dialog).not_to_be_visible()

        enable = root.get_by_role('button', name='启用', exact=True)
        enable.click()
        dialog.locator('input').fill('fixture-password')
        dialog.get_by_role('button', name='下一步').click()
        expect(dialog.locator('img')).to_be_visible()
        page.wait_for_function("document.querySelector('dialog[open] img')?.naturalWidth > 0")
        expect(dialog.locator('code')).to_have_text('SYNTHETICSECRET')
        dialog.get_by_role('button', name='下一步').click()
        digits = dialog.locator('input[maxlength="1"]')
        for index in range(6):
            digits.nth(index).fill(str(index + 1))
        overflow_check()
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'profile-totp-{width}-{theme}.png')
        dialog.locator('button[type="submit"]').click()
        expect(dialog).not_to_be_visible()
        root.get_by_role('button', name='禁用', exact=True).click()
        dialog.locator('input[type="password"]').fill('fixture-password')
        dialog.locator('button[type="submit"]').click()
        expect(dialog).not_to_be_visible()
        expect(enable).to_be_visible()

    if variant == 'unsupported':
        expect(root).to_contain_text('不支持')
        expect(root.locator('.profile-start-action')).to_have_count(0)
    if variant == 'disabled':
        expect(root).to_contain_text('功能未开放')
        expect(root.locator('.profile-start-action')).to_have_count(0)

    root.get_by_test_id('account-delete-open').click()
    expect(root.get_by_test_id('account-delete-form')).to_be_visible()
    root.get_by_test_id('account-delete-form').get_by_role('button', name='取消').click()
    expect(root.get_by_test_id('account-delete-form')).to_have_count(0)
    assert not errors, errors
    if variant == 'standard':
        assert mutations == [
            ('PATCH', '/api/v1/user/passkeys/7', dict(name='Desktop')),
            ('PATCH', '/api/v1/user/passkeys/7', dict(name='Desktop')),
            ('POST', '/api/v1/user/totp/setup', dict(password='fixture-password')),
            ('POST', '/api/v1/user/totp/enable', dict(totp_code='123456', setup_token='fixture-only')),
            ('POST', '/api/v1/user/totp/disable', dict(password='fixture-password'))
        ], mutations
    else:
        assert not mutations, mutations
    print('profile', width, theme, variant, 'passed', flush=True)
    context.close()


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    args = parser.parse_args()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
        for width in (320, 390, 768, 1024, 1440):
            for theme in ('light', 'dark'):
                check(browser, args, width, theme)
        for variant in ('unsupported', 'disabled'):
            check(browser, args, 390, 'light', variant)
        browser.close()
