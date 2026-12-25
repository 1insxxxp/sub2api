"""Verify Gemini OAuth fields using synthetic accounts and blocked writes."""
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
    state = dict(enabled=False)

    def respond(route):
        req, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        path = url.path.removeprefix('/api/v1')
        if req.method != 'GET' and not (req.method == 'POST' and path in READ_POSTS):
            errors.append((req.method, path))
            return route.abort()
        if path == '/admin/gemini/oauth/capabilities':
            return route.fulfill(json=dict(code=0, data=dict(ai_studio_oauth_enabled=state['enabled'], required_redirect_uris=[])))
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
    platform.get_by_role('combobox').fill('Gemini')
    platform.get_by_role('option', name='Gemini', exact=True).click()
    group = panel.get_by_test_id('gemini-oauth-type')
    tier = panel.get_by_test_id('gemini-oauth-tier')
    toggle = panel.get_by_test_id('gemini-oauth-advanced')
    expect(group.get_by_role('radio')).to_have_count(2)
    expect(group.locator('input[value="google_one"]')).to_be_checked()
    expect(group.locator('input[tabindex="0"]')).to_have_count(1)
    expect(group.locator('label a')).to_have_count(0)
    toggle.click()
    expect(toggle).to_have_attribute('aria-expanded', 'true')
    expect(toggle).to_have_css('color', group.locator('legend').evaluate('el => getComputedStyle(el).color'))
    expect(toggle).to_have_css('border-color', 'rgba(0, 0, 0, 0)')
    custom = group.locator('input[value="ai_studio"]')
    expect(custom).to_be_disabled()
    expect(panel.get_by_test_id('gemini-oauth-unavailable')).to_be_visible()
    expect(panel.get_by_test_id('gemini-gcp-project-link')).to_have_attribute('target', '_blank')
    group.locator('input[value="google_one"]').press('ArrowUp')
    expect(group.locator('input[value="code_assist"]')).to_be_checked()
    expect(group.locator('input[value="code_assist"]')).to_be_focused()
    group.locator('input[value="code_assist"]').press('ArrowDown')
    expect(group.locator('input[value="google_one"]')).to_be_checked()

    def geometry():
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
        assert group.evaluate('el => el.scrollWidth <= el.clientWidth + 1')
        for label in group.locator('label').all():
            assert label.bounding_box()['height'] >= 44
            assert label.evaluate('el => el.scrollWidth <= el.clientWidth + 1')
        assert tier.get_by_role('combobox').get_attribute('id') == tier.locator('label').get_attribute('for')
        assert tier.get_by_role('combobox').get_attribute('aria-describedby') == tier.locator('.p-help').get_attribute('id')
        assert 'admin.accounts.' not in panel.locator('.account-gemini-oauth').inner_text()

    geometry()
    panel.get_by_test_id('gemini-oauth-unavailable').scroll_into_view_if_needed()
    page.screenshot(path=args.screenshots / f'gemini-unavailable-{width}-{theme}-{language}.png', animations='disabled')

    state['enabled'] = True
    category = panel.locator('[data-tour="account-form-type"]')
    category.locator('input[value="apikey"]').check()
    expect(panel.get_by_test_id('gemini-apikey-note')).to_be_visible()
    category.locator('input[value="oauth-based"]').check()
    expect(custom).to_be_enabled()
    saved = {}
    for value, index in [('google_one', 2), ('code_assist', 1), ('ai_studio', 1)]:
        group.locator(f'input[value="{value}"]').check()
        trigger = tier.get_by_role('combobox')
        trigger.click()
        options = tier.get_by_role('option')
        options.nth(index).click()
        saved[value] = trigger.inner_text()
        geometry()
    expect(toggle).to_have_count(0)
    group.locator('input[value="google_one"]').check()
    expect(tier.get_by_role('combobox')).to_have_text(saved['google_one'])
    toggle.click()
    expect(custom).to_have_count(0)
    toggle.click()
    for value in ['code_assist', 'ai_studio']:
        group.locator(f'input[value="{value}"]').check()
        expect(tier.get_by_role('combobox')).to_have_text(saved[value])
    expect(name).to_have_value('Synthetic OAuth draft')
    tier.scroll_into_view_if_needed()
    tier.get_by_role('combobox').press('ArrowDown')
    expect(tier.get_by_role('combobox')).to_have_attribute('aria-expanded', 'true')
    page.screenshot(path=args.screenshots / f'gemini-tier-{width}-{theme}-{language}.png', animations='disabled')
    page.keyboard.press('Escape')
    expect(tier.get_by_role('combobox')).to_be_focused()
    expect(panel).to_be_visible()
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()
    expect(opener).to_be_focused()
    assert not errors, errors
    ctx.close()
    print(f'Gemini OAuth {width} {theme} {language} passed', flush=True)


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
