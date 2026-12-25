"""Verify account authorization using synthetic accounts and blocked writes."""
import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright
from check_admin import ADMIN, mock_api
from check_account_menu import READ_POSTS
from check_operations import MOCKS
from check_public import intercept


def check(browser, args, width, theme, language):
    ctx = browser.new_context(viewport=dict(width=width, height=720 if width < 768 else 900),
                              has_touch=width < 1024, locale=language, service_workers='block',
                              reduced_motion='reduce' if theme == 'light' else 'no-preference')
    errors = []
    generated = []
    url_fixture = 'https://example.invalid/authorize?state=fixture&redirect_uri=' + 'a' * 200

    def respond(route):
        req, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        path = url.path.removeprefix('/api/v1')
        if req.method == 'POST' and path == '/admin/openai/generate-auth-url':
            generated.append(path)
            return route.fulfill(json=dict(code=0, data=dict(auth_url=url_fixture, session_id='fixture')))
        if req.method != 'GET' and not (req.method == 'POST' and path in READ_POSTS):
            errors.append((req.method, path))
            return route.abort()
        if url.path.startswith('/api/'):
            return mock_api(route, args.port)
        if req.resource_type == 'document':
            return intercept(route, args.port, MOCKS['/settings/public'])
        return route.continue_()

    ctx.route('**/*', respond)
    ctx.add_init_script(f"""
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', JSON.stringify({json.dumps(ADMIN)}));
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('locale', '{language}');
      localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
    """)
    ctx.add_init_script("Object.defineProperty(navigator, 'clipboard', {value: {writeText: async text => window.fixtureCopy = text}})")
    page = ctx.new_page()
    page.set_default_timeout(8000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/admin/accounts')
    opener = page.locator('.account-create-action')
    opener.click()
    panel = page.get_by_role('dialog').filter(has=page.locator('#create-account-form'))
    name = panel.locator('[data-tour="account-form-name"]')
    name.fill('Synthetic OAuth draft')
    platform = panel.locator('[data-tour="account-form-platform"]')
    platform.get_by_role('combobox').fill('OpenAI')
    platform.get_by_role('option', name='OpenAI', exact=True).click()
    panel.locator('[data-tour="account-form-type"] input[value="oauth-based"]').check()
    steps = page.get_by_test_id('account-create-steps')
    expect(steps.locator('li').first).to_have_attribute('aria-current', 'step')
    panel.locator('[data-tour="account-form-submit"]').click()
    expect(steps.locator('li').last).to_have_attribute('aria-current', 'step')
    assert steps.evaluate('el => el.scrollWidth <= el.clientWidth + 1')
    expect(page.get_by_test_id('account-authorization-exchange')).to_be_disabled()
    flow = page.locator('.oauth-flow')
    methods = flow.get_by_test_id('oauth-input-method')
    expect(methods).to_be_visible()
    expect(methods.locator('input[tabindex="0"]')).to_have_count(1)
    if language == 'zh':
        expect(methods.locator('legend')).to_have_text('输入方式')

    def geometry():
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
        assert flow.evaluate('el => el.scrollWidth <= el.clientWidth + 1')
        assert 'admin.accounts.' not in flow.inner_text()
        for label in methods.locator('label').all():
            assert label.bounding_box()['height'] >= 44
        assert flow.locator('textarea').evaluate('el => el.labels.length === 1')
        for button in flow.get_by_role('button').all():
            assert button.evaluate('el => el.scrollWidth <= el.clientWidth + 1')

    geometry()
    flow.get_by_test_id('oauth-generate').click()
    field = flow.get_by_test_id('oauth-auth-url')
    expect(field).to_have_value(url_fixture)
    expect(field).not_to_be_editable()
    flow.get_by_test_id('oauth-copy-url').click()
    assert page.evaluate('window.fixtureCopy') == url_fixture
    expect(flow.locator('[role="status"][aria-live="polite"]')).to_have_text('已复制' if language == 'zh' else 'Copied')
    expect(page.locator('.p-toast')).to_have_count(0)
    geometry()
    methods.scroll_into_view_if_needed()
    page.screenshot(path=args.screenshots / f'manual-{width}-{theme}-{language}.png', animations='disabled')
    code = flow.get_by_test_id('oauth-auth-code')
    code.fill('http://localhost/callback?code=fixture%2Bcode&state=fixture')
    expect(code).to_have_value('fixture+code')
    flow.get_by_test_id('oauth-regenerate').click()
    expect(code).to_have_value('')
    expect(field).to_have_value(url_fixture)
    methods.locator('input[value="manual"]').press('ArrowRight')
    expect(methods.locator('input[value="refresh_token"]')).to_be_checked()
    submit = flow.get_by_test_id('oauth-credential-submit')
    expect(submit).to_be_disabled()
    draft = flow.locator('textarea')
    draft.fill('synthetic-one\nsynthetic-two')
    expect(submit).to_be_enabled()
    expect(flow.locator('.p-badge')).to_contain_text('2')
    for method in ['codex_session', 'agent_identity', 'codex_pat', 'mobile_refresh_token']:
        methods.locator(f'input[value="{method}"]').check()
        geometry()
    methods.locator('input[value="refresh_token"]').check()
    expect(draft).to_have_value('synthetic-one\nsynthetic-two')
    draft.focus()
    draft.scroll_into_view_if_needed()
    page.screenshot(path=args.screenshots / f'draft-{width}-{theme}-{language}.png', animations='disabled')
    assert len(generated) == 2, generated
    expect(page.get_by_test_id('account-authorization-exchange')).to_have_count(0)
    page.get_by_test_id('account-authorization-back').click()
    expect(steps.locator('li').first).to_have_attribute('aria-current', 'step')
    expect(name).to_have_value('Synthetic OAuth draft')
    page.keyboard.press('Escape')
    expect(flow).to_be_hidden()
    expect(opener).to_be_focused()
    assert not errors, errors
    ctx.close()
    print(f'Authorization {width} {theme} {language} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path, required=True)
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1280, 1440])
    parser.add_argument('--themes', nargs='+', default=['light', 'dark'])
    parser.add_argument('--languages', nargs='+', default=['zh', 'en'])
    args = parser.parse_args()
    args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as pw:
        browser = pw.chromium.launch(channel='chrome')
        for width in args.widths:
            for theme in args.themes:
                for language in args.languages:
                    check(browser, args, width, theme, language)
        browser.close()
