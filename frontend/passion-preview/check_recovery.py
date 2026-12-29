"""Check recovery and missing-page flows with synthetic local responses only."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_public import intercept


EMAIL = 'fixture@example.invalid'
SETTINGS = dict(site_name='Passion API', registration_enabled=True, password_reset_enabled=True,
                turnstile_enabled=False, tencent_captcha_enabled=False, aliyun_captcha_enabled=False)
PAYLOADS = {
    '/api/v1/auth/forgot-password': dict(email=EMAIL),
    '/api/v1/auth/reset-password': dict(email=EMAIL, token='fixture-only', new_password='fixture-password'),
}


def check(browser, args, width, mode):
    palette = {768: 'teal', 1024: 'coral', 1280: 'graphite'}.get(width, 'blue')
    mobile = width < 1024
    context = browser.new_context(viewport=dict(width=width, height=640 if mobile else 900),
                                  has_touch=mobile, color_scheme=mode, locale='zh-CN', service_workers='block',
                                  reduced_motion='reduce' if mode == 'dark' else 'no-preference')
    pending = []
    errors = []

    def respond(route):
        url = urlsplit(route.request.url)
        if (route.request.method == 'POST' and url.hostname == '127.0.0.1' and url.port == args.port
                and url.path in PAYLOADS):
            pending.append(route)
            return
        if url.path == '/api/v1/auth/me' and url.hostname == '127.0.0.1' and url.port == args.port:
            return route.fulfill(json=dict(code=0, data=user))
        return intercept(route, args.port, SETTINGS)

    user = dict(id=19, role='user', username='Fixture', email=EMAIL, status='active')
    context.route('**/*', respond)
    context.add_init_script(f"localStorage.setItem('passion-ui.appearance.v1', '{json.dumps({'palette': palette})}')")
    page = context.new_page()
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.set_default_timeout(7000)
    root = page.locator('.auth-shell')
    submit = root.locator('button[type=submit]')

    def visit(path):
        page.goto(f'http://127.0.0.1:{args.port}/{path}')
        expect(root).to_have_attribute('data-theme', mode, timeout=15000)
        expect(root).to_have_attribute('data-palette', palette)
        expect(root.locator('h1')).to_have_count(1)

    def capture(name):
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), (width, mode, name)
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'{name}-{width}-{mode}.png', full_page=True, animations='disabled')

    def activate(button):
        if mobile:
            assert button.bounding_box()['height'] >= 44
            button.tap()
        else:
            button.focus()
            page.keyboard.press('Enter')

    def exercise_submission(path):
        assert not pending
        for success in (False, True):
            with page.expect_request(lambda req: req.method == 'POST' and urlsplit(req.url).path == path):
                activate(submit)
            expect(submit).to_be_disabled()
            expect(root.locator('form')).to_have_attribute('aria-busy', 'true')
            expect(root.locator('form input:enabled')).to_have_count(0)
            assert len(pending) == 1
            route = pending.pop()
            assert route.request.post_data_json == PAYLOADS[path]
            if not success:
                route.fulfill(status=400, json=dict(code=400, message='Fixture service unavailable'))
                expect(root.get_by_role('alert')).to_contain_text('Fixture service unavailable')
                expect(submit).to_be_enabled()
                expect(root.locator('#email')).to_have_value(EMAIL)
            else:
                route.fulfill(json=dict(code=0, data=dict(message='ok')))
                expect(root.locator('.p-alert[data-tone=success]')).to_be_visible()
                expect(root.locator('form, .auth-description')).to_have_count(0)
                expect(root.locator('a[href="/login"]')).to_have_count(1)

    visit('email-verify')
    expect(root.locator('.p-alert[data-tone=warning]')).to_be_visible()
    expect(root.locator('form')).to_have_count(0)
    page.evaluate("""sessionStorage.setItem('register_data', JSON.stringify({
        email: 'longmail'.repeat(7) + '@example.invalid', password: 'fixture-password',
        verification_code_expires_at: Date.now() + 60000
    }))""")
    visit('email-verify')
    expect(root.locator('.auth-verify-code-cell')).to_have_count(6)
    expect(root.locator('#code')).to_have_attribute('autocomplete', 'one-time-code')
    expect(root.locator('.auth-verify-countdown')).to_be_visible()
    expect(root.locator('.auth-verify-change')).to_be_visible()
    expect(root.locator('.p-alert[data-tone=success]')).to_have_count(0)
    capture('verify')
    root.locator('#code').fill('123')
    page.keyboard.press('Enter')
    expect(root.locator('#code')).to_have_attribute('aria-invalid', 'true')
    expect(root.locator('#code-message')).to_have_attribute('role', 'alert')
    activate(root.locator('.auth-verify-change'))
    page.wait_for_url('**/register')
    expect(root.locator('#email')).to_be_visible()
    visit('forgot-password')
    capture('forgot')
    root.locator('#email').fill('local@invalid')
    activate(submit)
    expect(root.locator('#email')).to_have_attribute('aria-describedby', 'email-message')
    expect(root.locator('#email-message')).to_be_visible()
    root.locator('#email').fill(EMAIL)
    exercise_submission('/api/v1/auth/forgot-password')
    capture('sent')
    visit('reset-password')
    expect(root.locator('form')).to_have_count(0)
    expect(root.locator('a[href="/forgot-password"]')).to_be_visible()
    capture('invalid-link')
    visit(f'reset-password?email={EMAIL}&token=fixture-only')
    expect(root.locator('#email')).to_be_disabled()
    capture('reset')
    for name, value in [('password', 'fixture-password'), ('confirmPassword', 'mismatch')]:
        field = root.locator('#' + name)
        field.fill(value)
        toggle = root.locator(f'button[aria-controls="{name}"]')
        activate(toggle)
        expect(field).to_have_attribute('type', 'text')
        activate(toggle)
        expect(field).to_have_attribute('type', 'password')
    activate(submit)
    expect(root.locator('#confirmPassword-message')).to_be_visible()
    root.locator('#confirmPassword').fill('fixture-password')
    exercise_submission('/api/v1/auth/reset-password')
    capture('success')
    # The wildcard route follows the router's default sign-in requirement.
    context.add_init_script(f"""localStorage.setItem('auth_user', JSON.stringify({json.dumps(user)}));
                               localStorage.setItem('auth_token', 'fixture-only');""")
    visit('missing-page-fixture')
    expect(root.locator('.missing-code')).to_have_text('404')
    expect(root.locator('a[href="/dashboard"]')).to_be_visible()
    capture('missing')
    support = root.locator('.support')
    activate(support)
    expect(page.get_by_role('dialog')).to_be_visible()
    page.wait_for_function("document.querySelector('dialog img')?.naturalWidth > 0")
    page.keyboard.press('Escape')
    expect(page.get_by_role('dialog')).to_be_hidden()
    activate(root.locator('.missing-actions button'))
    page.wait_for_url('**/reset-password?*')
    assert not errors and not pending, errors
    context.close()
    print(f'recovery and 404 {width} {mode} {palette} passed', flush=True)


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
