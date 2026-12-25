"""Verify the shared reauthorization dialog using synthetic accounts and blocked writes."""
import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright
from check_admin import ACCOUNTS, ADMIN, mock_api
from check_account_menu import READ_POSTS
from check_operations import MOCKS
from check_public import intercept


def check(browser, args, width, theme, language):
    ctx = browser.new_context(viewport=dict(width=width, height=720 if width < 768 else 900),
                              has_touch=width < 1024, locale=language, service_workers='block',
                              reduced_motion='reduce' if theme == 'light' else 'no-preference')
    errors = []
    fixtures = [dict(row, type='setup-token' if row['platform'] == 'anthropic' else 'oauth',
                     credentials={'oauth_type': 'google_one'} if row['platform'] == 'gemini' else {})
                for row in ACCOUNTS]

    def respond(route):
        req, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        path = url.path.removeprefix('/api/v1')
        if req.method != 'GET' and not (req.method == 'POST' and path in READ_POSTS):
            errors.append((req.method, path))
            return route.abort()
        if url.path == '/api/v1/admin/accounts':
            return route.fulfill(json=dict(code=0, data=dict(items=fixtures, total=3, page=1, page_size=20, pages=1)))
        if url.path.startswith('/api/v1/admin/accounts/') and path.split('/')[-1].isdigit():
            return route.fulfill(json=dict(code=0, data=fixtures[int(path.split('/')[-1]) - 1]))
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
    rows = page.locator('[data-mobile-table-row]' if width < 1024 else 'tbody tr[data-row-id]')
    expect(rows).to_have_count(3, timeout=15000)
    dialog = page.get_by_role('dialog').filter(has=page.get_by_test_id('reauth-identity'))
    for fixture in fixtures:
        platform = fixture['platform']
        row = rows.filter(has_text=fixture['name'])
        more = row.get_by_role('button', name='更多' if language == 'zh' else 'More', exact=True)
        more.click()
        page.get_by_role('menuitem', name='重新授权' if language == 'zh' else 'Re-Authorize', exact=True).click()
        identity = dialog.get_by_test_id('reauth-identity')
        expect(identity).to_contain_text(fixture['name'])
        expect(dialog.get_by_test_id('reauth-submit')).to_be_disabled()
        assert identity.evaluate('el => el.scrollWidth <= el.clientWidth + 1')
        assert dialog.evaluate('el => el.scrollWidth <= el.clientWidth + 1')
        assert 'admin.accounts.' not in dialog.inner_text()
        if platform == 'gemini':
            details = dialog.get_by_test_id('reauth-gemini')
            expect(details).to_contain_text('Google One')
            expect(details.locator('button, input')).to_have_count(0)
            expect(dialog.locator('input[type="radio"]')).to_have_count(0)
        elif platform == 'anthropic':
            methods = dialog.get_by_test_id('reauth-method')
            expect(methods.locator('input[value="setup-token"]')).to_be_checked()
            methods.locator('input[value="setup-token"]').press('ArrowLeft')
            expect(methods.locator('input[value="oauth"]')).to_be_checked()
            dialog.locator('input[value="cookie"]').check()
            expect(dialog.get_by_test_id('reauth-submit')).to_have_count(0)
            dialog.get_by_test_id('oauth-cookie-help').click()
            expect(dialog.get_by_test_id('oauth-cookie-help')).to_have_attribute('aria-expanded', 'true')
        else:
            dialog.locator('input[value="refresh_token"]').check()
            expect(dialog.get_by_test_id('reauth-submit')).to_have_count(0)
            expect(dialog.get_by_test_id('oauth-credential-submit')).to_be_disabled()
            expect(dialog.get_by_test_id('oauth-credential-submit')).to_have_text(
                '完成授权' if language == 'zh' else 'Complete Authorization')
            assert ('批量' if language == 'zh' else 'batch') not in dialog.inner_text().lower()
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
        identity.scroll_into_view_if_needed()
        page.screenshot(path=args.screenshots / f'{platform}-{width}-{theme}-{language}.png', animations='disabled')
        if platform == 'openai':
            page.keyboard.press('Escape')
        else:
            dialog.get_by_test_id('reauth-cancel').click()
        expect(dialog).to_be_hidden()
    assert not errors, errors
    ctx.close()
    print(f'Reauthorization {width} {theme} {language} passed', flush=True)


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
