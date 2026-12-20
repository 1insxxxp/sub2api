"""Exercise callback states with synthetic sessions and intercepted local API requests."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlencode, urlsplit

from playwright.sync_api import expect, sync_playwright

from check_public import intercept


EMAIL = 'fixture@example.invalid'
USER = dict(id=23, role='admin', username='Fixture', email=EMAIL, status='active')
SETTINGS = dict(site_name='Passion API', registration_enabled=True, invitation_code_enabled=True,
                turnstile_enabled=False, tencent_captcha_enabled=False, aliyun_captcha_enabled=False)
PROFILE = dict(adoption_required=True, suggested_display_name='LongDisplayName' * 5,
               suggested_avatar_url='/logo-passion-api-mark.png?fixture=' + 'a' * 70)
CONSENT = dict(response_type='code', client_id='test-desktop-' + 'x' * 64,
               redirect_uri='https://client.example.invalid/' + 'callback' * 10,
               resource='https://resource.example.invalid/api/v1/mcp', scope='mcp', state='a+b&c=d',
               code_challenge='x' * 43, code_challenge_method='S256')
PENDING = '/api/v1/auth/oauth/pending/'
MCP = '/api/v1/user/mcp/authorize'


def check(browser, args, width, mode):
    mobile = width < 1024
    palette = {768: 'teal', 1024: 'coral', 1280: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=690 if mobile else 900),
                                  has_touch=mobile, color_scheme=mode, locale='zh-CN', service_workers='block',
                                  reduced_motion='reduce' if mode == 'dark' else 'no-preference')
    errors, pending, submissions = [], [], []

    def respond(route):
        req = route.request
        url = urlsplit(req.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if req.method == 'GET' and url.path == '/api/v1/auth/me':
            return route.fulfill(json=dict(code=0, data=USER))
        if req.method == 'GET' and url.path == MCP:
            return route.fulfill(json=dict(code=0, data=dict(**CONSENT, client_name='Test Application')))
        if req.method == 'POST':
            if url.path == PENDING + 'exchange':
                pending.append(route)
                return
            submissions.append((url.path, req.post_data_json))
            if url.path == PENDING + 'bind-login':
                return route.fulfill(json=dict(code=0, data=dict(requires_2fa=True, temp_token='fixture',
                                                                  user_email_masked='u***@example.invalid')))
            if url.path == PENDING + 'send-verify-code':
                return route.fulfill(json=dict(code=0, data=dict(message='sent', countdown=60)))
            if url.path == MCP and req.post_data_json.get('approved'):
                return route.fulfill(status=403, json=dict(code=403, reason='STEP_UP_REQUIRED', message='Step up'))
            if url.path in (MCP, PENDING + 'create-account', '/api/v1/user/totp/step-up'):
                return route.fulfill(status=400, json=dict(code=400, message='Fixture rejected'))
            errors.append('Unexpected POST ' + url.path)
            return route.abort()
        return intercept(route, args.port, SETTINGS)

    context.route('**/*', respond)
    context.add_init_script(f"localStorage.setItem('passion-ui.appearance.v1', '{json.dumps({'palette': palette})}')")
    context.add_init_script("Object.defineProperty(navigator,'clipboard',{value:{writeText:async v=>{window.copied=v}}})")
    page = context.new_page()
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.set_default_timeout(7000)
    root = page.locator('.auth-shell')
    test = root.get_by_test_id

    def visit(path, completion=None):
        page.goto(f'http://127.0.0.1:{args.port}/{path}')
        expect(root).to_have_attribute('data-theme', mode, timeout=15000)
        expect(root).to_have_attribute('data-palette', palette)
        expect(root.locator('h1')).to_have_count(1)
        if completion is not None:
            expect(root.locator('.p-spinner-wrap')).to_be_visible()
            assert len(pending) == 1, (path, errors)
            pending.pop().fulfill(json=dict(code=0, data=completion))
            expect(root.locator('.p-spinner-wrap')).to_have_count(0)

    def capture(name):
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), (name, width, mode)
        assert root.locator('input:visible').evaluate_all('fields => fields.every(el => el.labels.length || el.hasAttribute("aria-label"))'), name
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'{name}-{width}-{mode}.png', full_page=True, animations='disabled')

    def activate(button):
        if mobile:
            expect(button).to_be_visible()
            height = button.evaluate('el => el.offsetHeight')
            assert height >= 44, (button, width, mode, height)
            button.tap()
        else:
            button.focus()
            page.keyboard.press('Enter')

    visit('auth/callback?code=fixture-code&state=fixture-state')
    expect(root.locator('input').first).to_have_value('fixture-code')
    activate(root.locator('.p-input button').first)
    page.wait_for_function("window.copied === 'fixture-code'")
    capture('copy')
    visit('auth/oauth/callback', dict(error='invitation_required', provider='google', resolved_email=EMAIL,
                                      invitation_required=True))
    expect(root.locator('input[type=email]')).to_have_value(EMAIL)
    expect(root.locator('input[type=password]')).to_have_count(2)
    expect(root.locator('.entry-submit')).to_be_disabled()
    capture('registration')
    visit('auth/oidc/callback', PROFILE)
    expect(root.locator('.profile-options input')).to_have_count(2)
    root.locator('input[type=checkbox]').first.uncheck()
    expect(root.locator('input[type=checkbox]').last).to_be_checked()
    expect(root.locator('details p')).to_be_hidden()
    root.locator('summary').click()
    expect(root.locator('details p')).to_have_text(PROFILE['suggested_avatar_url'])
    root.locator('summary').click()
    capture('profile')
    visit('auth/wechat/callback', dict(error='invitation_required', **PROFILE))
    expect(test('existing-account-email')).to_be_visible()
    invite = root.locator('.entry-submit')
    expect(invite).to_be_disabled()
    root.locator('input[type=text]').fill('invitation')
    expect(invite).to_be_enabled()
    capture('wechat')
    visit('auth/linuxdo/callback', dict(step='choose_account_action_required', email=EMAIL))
    capture('choice')
    activate(test('linuxdo-choice-bind-existing'))
    expect(test('linuxdo-bind-login-email')).to_have_value(EMAIL)
    activate(test('linuxdo-return-to-create'))
    expect(test('linuxdo-create-account-email')).to_have_value(EMAIL)
    activate(root.locator('form button').last)
    test('linuxdo-bind-login-password').fill('example-password')
    capture('bind')
    activate(test('linuxdo-bind-login-submit'))
    otp = test('linuxdo-bind-login-totp')
    expect(otp).to_be_visible()
    expect(test('linuxdo-bind-login-totp-submit')).to_be_disabled()
    otp.fill('001234')
    expect(test('linuxdo-bind-login-totp-submit')).to_be_enabled()
    capture('otp')
    visit('auth/dingtalk/callback', dict(step='email_completion'))
    assert urlsplit(page.url).path == '/auth/dingtalk/email-completion', (page.url, errors)
    test('dingtalk-create-account-email').fill(EMAIL)
    test('dingtalk-create-account-password').fill('fixture-password')
    activate(test('dingtalk-create-account-send-code'))
    expect(root.locator('.p-alert[data-tone=success]')).to_be_visible()
    expect(test('dingtalk-create-account-send-code')).to_be_disabled()
    test('dingtalk-create-account-verify-code').fill('012345')
    invitation = test('dingtalk-create-account-invitation-code')
    invitation.fill('invitation')
    capture('create')
    with page.expect_response('**/auth/oauth/pending/create-account'):
        if mobile:
            activate(test('dingtalk-create-account-submit'))
        else:
            invitation.press('Enter')
    expect(test('dingtalk-create-account-submit')).to_be_enabled()
    assert [path for path, _ in submissions] == [PENDING + name for name in ('bind-login', 'send-verify-code', 'create-account')]
    assert submissions[-1][1] == dict(email=EMAIL, password='fixture-password', verify_code='012345', invitation_code='invitation')
    visit('auth/wechat/payment/callback')
    expect(root.get_by_role('alert')).to_be_visible()
    capture('payment-error')
    context.add_init_script(f"""localStorage.setItem('auth_user', JSON.stringify({json.dumps(USER)}));
                                localStorage.setItem('auth_token', 'fixture-only')""")
    visit('auth/wechat/callback', dict(step='bind_login_required'))
    expect(test('existing-account-submit')).to_be_visible()
    expect(root.locator('input[type=password]')).to_have_count(0)
    visit('oauth/mcp/authorize')
    expect(root.get_by_role('alert')).to_be_visible()
    visit('oauth/mcp/authorize?' + urlencode(CONSENT))
    expect(test('redirect-uri')).to_have_text(CONSENT['redirect_uri'])
    for picker in root.get_by_role('combobox').all():
        activate(picker)
        options = root.get_by_role('option')
        expect(options).to_have_count(2)
        options.last.click()
    expect(test('admin-write-hint')).to_be_visible()
    expect(page.locator('.floating-support')).to_have_count(0)
    capture('consent')
    activate(test('approve'))
    dialog = page.get_by_role('dialog')
    expect(dialog.locator('input')).to_be_focused()
    assert submissions[-1] == (MCP, dict(authorization=CONSENT, approved=True, scope='admin', read_only=False))
    capture('step-up')
    dialog.locator('input').fill('001234')
    expect(dialog.locator('input')).to_have_value('')
    expect(dialog.locator('input')).to_be_focused()
    assert submissions[-1] == ('/api/v1/user/totp/step-up', dict(code='001234'))
    page.keyboard.press('Escape')
    expect(dialog).to_be_hidden()
    activate(test('deny'))
    expect(root.get_by_role('alert')).to_contain_text('Fixture rejected')
    assert submissions[-1] == (MCP, dict(authorization=CONSENT, approved=False, scope='user', read_only=True))
    assert not pending and not errors, errors
    context.close()
    print(f'callbacks {width} {mode} {palette} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--widths', type=int, nargs='+', default=[390, 1440, 320, 768, 1024, 1280])
    parser.add_argument('--chrome', default='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
    options = parser.parse_args()
    if options.screenshots:
        options.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        chrome = playwright.chromium.launch(executable_path=options.chrome)
        for size in options.widths:
            for theme in ('light', 'dark'):
                check(chrome, options, size, theme)
        chrome.close()
