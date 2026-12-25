"""Check API credential forms using synthetic sessions and blocked writes."""
import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright
from check_admin import ACCOUNTS, ADMIN, mock_api
from check_account_menu import READ_POSTS
from check_account_basics import assert_neutral_focus
from check_operations import MOCKS
from check_public import intercept


def check(browser, args, width, theme, language):
    context = browser.new_context(viewport=dict(width=width, height=760 if width < 768 else 900),
                                  has_touch=width < 1024, locale=language, service_workers='block',
                                  reduced_motion='reduce' if theme == 'light' else 'no-preference')
    errors, writes = [], []
    fixtures = []
    for index, platform in enumerate(('openai', 'opencode_go', 'zhipu')):
        credentials = dict(base_url='https://saved.example.invalid/v1')
        if platform != 'openai':
            credentials.update(account_mode='zen' if platform == 'opencode_go' else 'payg', api_protocol='adaptive',
                               api_base_urls=dict(chat_completions='https://saved.example.invalid/v1',
                                                  anthropic='https://saved.example.invalid/anthropic',
                                                  responses='https://saved.example.invalid/responses'))
        fixtures.append(dict(ACCOUNTS[0], id=101 + index, name=f'Credential fixture {platform}', platform=platform,
                             type='apikey', credentials=credentials, extra={}, group_ids=[], groups=[],
                             credentials_status=dict(has_api_key=True, has_wallet_access_token=True)))

    def respond(route):
        request, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        path = url.path.removeprefix('/api/v1')
        if request.method != 'GET' and not (request.method == 'POST' and path in READ_POSTS):
            writes.append((request.method, path))
            return route.abort()
        if url.path.startswith('/api/'):
            if path == '/admin/accounts':
                return route.fulfill(json=dict(code=0, data=dict(items=fixtures, total=3, page=1, page_size=20, pages=1)))
            account = next((item for item in fixtures if path == f'/admin/accounts/{item["id"]}'), None)
            if account:
                return route.fulfill(json=dict(code=0, data=account))
            return mock_api(route, args.port)
        if request.resource_type == 'document':
            return intercept(route, args.port, MOCKS['/settings/public'])
        return route.continue_()

    context.route('**/*', respond)
    context.add_init_script(f"""
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', JSON.stringify({json.dumps(ADMIN)}));
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('locale', '{language}');
      localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
    """)
    page = context.new_page()
    page.set_default_timeout(8000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/admin/accounts')
    rows = page.locator('[data-mobile-table-row]' if width < 1024 else 'tbody tr[data-row-id]')
    expect(rows).to_have_count(3, timeout=15000)
    opener = page.locator('.account-create-action')
    opener.click()
    panel = page.get_by_role('dialog').filter(has=page.locator('#create-account-form'))
    name = panel.locator('[data-tour="account-form-name"]')
    name.fill('Credential draft')
    platform_picker = panel.locator('[data-tour="account-form-platform"]')

    def geometry(fields):
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
        regions = fields.locator(':scope > .p-field, :scope > .p-radio-field, .account-api-endpoints')
        for region in regions.all():
            assert region.evaluate('el => el.scrollWidth <= el.clientWidth + 1')
            assert 'admin.accounts.' not in region.inner_text()
        for control in regions.locator('input:not([type="radio"])').all():
            assert control.evaluate('el => el.labels.length === 1')
            assert control.get_attribute('id')
            described = control.get_attribute('aria-describedby')
            if described:
                assert page.locator(f'[id="{described}"]').inner_text().strip()
            control.focus()
            control.scroll_into_view_if_needed()
            assert_neutral_focus(control)
            box = control.bounding_box()
            assert box and box['height'] >= 34 and box['x'] >= 0 and box['x'] + box['width'] <= width + 1, box
            if width < 1024:
                assert control.evaluate('el => parseFloat(getComputedStyle(el).fontSize) >= 16')
                assert control.locator('xpath=..').bounding_box()['height'] >= 44
            if control.get_attribute('type') == 'password':
                assert control.evaluate('el => getComputedStyle(el).fontFamily.includes("monospace")')

    def radio_check(group):
        expect(group).to_have_attribute('role', 'radiogroup')
        radios = group.get_by_role('radio')
        expect(group.locator('input[tabindex="0"]')).to_have_count(1)
        for label in group.locator('label').all():
            label.scroll_into_view_if_needed()
            assert label.bounding_box()['height'] >= 44
        radios.first.check()
        radios.first.press('ArrowLeft')
        expect(radios.last).to_be_checked()
        expect(radios.last).to_be_focused()
        radios.last.press('ArrowRight')
        expect(radios.first).to_be_checked()
        expect(radios.first).to_be_focused()
        if width < 640:
            expect(group.locator('.p-radio-options')).to_have_css('flex-direction', 'column')

    for platform in ('OpenAI', 'Gemini', 'Kimi'):
        platform_picker.get_by_role('combobox').fill(platform)
        platform_picker.get_by_role('option', name=platform, exact=True).click()
        category = panel.locator('[data-tour="account-form-type"] input[value="apikey"]')
        if category.count():
            category.check()
        fields = page.get_by_test_id('create-api-credentials')
        secret = fields.locator('input[type="password"]').first
        expect(secret).to_have_attribute('required', '')
        secret.fill('synthetic-secret')
        if platform == 'OpenAI':
            radio_check(page.get_by_test_id('create-openai-image-protocol'))
        elif platform == 'Gemini':
            tier = page.get_by_test_id('gemini-apikey-tier')
            tier.click()
            page.get_by_role('option', name='Google AI Pay-as-you-go', exact=True).click()
            expect(tier).to_contain_text('Google AI Pay-as-you-go')
        else:
            endpoints = page.get_by_test_id('create-api-endpoints')
            expect(endpoints.locator('legend')).to_be_visible()
            endpoint = page.get_by_test_id('cn-adaptive-base-url-chat_completions')
            endpoint.fill('https://draft.example.invalid/v1')
            panel.locator('[data-tour="account-form-protocol"] input[value="chat_completions"]').check()
            panel.locator('[data-tour="account-form-protocol"] input[value="adaptive"]').check()
            expect(endpoint).to_have_value('https://draft.example.invalid/v1')
        geometry(fields)
        expect(secret).to_have_value('synthetic-secret')
        expect(name).to_have_value('Credential draft')
        secret.scroll_into_view_if_needed()
        page.screenshot(path=args.screenshots / f'create-{platform.lower()}-{width}-{theme}-{language}.png', animations='disabled')
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()
    expect(opener).to_be_focused()

    for index, fixture in enumerate(fixtures):
        edit = rows.nth(index).get_by_role('button', name='编辑' if language == 'zh' else 'Edit', exact=True)
        edit.click()
        panel = page.get_by_role('dialog').filter(has=page.locator('#edit-account-form'))
        fields = page.get_by_test_id('edit-api-credentials')
        secrets = fields.locator('input[type="password"]')
        expect(secrets).to_have_count(2)
        for secret in secrets.all():
            expect(secret).to_have_value('')
            expect(secret).to_have_attribute('autocomplete', 'new-password')
        secrets.first.fill('replacement-fixture')
        if fixture['platform'] == 'openai':
            radio_check(page.get_by_test_id('edit-openai-image-protocol'))
        else:
            radio_check(page.get_by_test_id('edit-opencode-account-mode' if fixture['platform'] == 'opencode_go' else 'edit-cn-account-mode'))
            endpoints = page.get_by_test_id('edit-api-endpoints')
            expect(endpoints).to_be_visible()
            radio_check(page.get_by_test_id('edit-api-protocol'))
            expect(page.get_by_test_id('edit-adaptive-base-url-chat_completions')).to_have_value('https://saved.example.invalid/v1')
        geometry(fields)
        expect(secrets.first).to_have_value('replacement-fixture')
        secrets.first.scroll_into_view_if_needed()
        page.screenshot(path=args.screenshots / f'edit-{fixture["platform"]}-{width}-{theme}-{language}.png', animations='disabled')
        page.keyboard.press('Escape')
        expect(panel).to_be_hidden()
        expect(edit).to_be_focused()

    assert not writes, writes
    assert not errors, errors
    context.close()
    print(f'Account credentials {width} {theme} {language} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path, required=True)
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1280, 1440])
    parser.add_argument('--themes', nargs='+', default=['light', 'dark'])
    parser.add_argument('--languages', nargs='+', default=['zh', 'en'])
    args = parser.parse_args()
    args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(channel='chrome')
        for width in args.widths:
            for theme in args.themes:
                for language in args.languages:
                    check(browser, args, width, theme, language)
        browser.close()
