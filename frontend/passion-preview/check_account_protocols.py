"""Check model protocol rule forms with synthetic accounts and blocked writes."""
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
    fixture = dict(ACCOUNTS[0], id=101, name='Protocol rule fixture', platform='opencode_go', type='apikey',
                   group_ids=[], groups=[], extra={}, credentials_status=dict(has_api_key=True),
                   credentials=dict(account_mode='zen', api_protocol='adaptive',
                                    base_url='https://saved.example.invalid/v1',
                                    protocol_rules=[dict(pattern='saved-model-*', protocol='responses',
                                                         protocols=['responses', 'chat_completions'])]))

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
                return route.fulfill(json=dict(code=0, data=dict(items=[fixture], total=1, page=1, page_size=20, pages=1)))
            if path == '/admin/accounts/101':
                return route.fulfill(json=dict(code=0, data=fixture))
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
    expect(rows).to_have_count(1, timeout=15000)

    def exercise(panel, mode):
        editor = panel.locator('.account-protocol-rules')
        expect(editor).to_be_visible()
        expect(editor.locator('select')).to_have_count(0)
        assert page.locator(f'[id="{editor.get_attribute("aria-labelledby")}"]').inner_text().strip()
        assert page.locator(f'[id="{editor.get_attribute("aria-describedby")}"]').inner_text().strip()
        rules = editor.locator('.account-protocol-row')
        initial = rules.count()
        assert initial > 0
        if mode == 'edit':
            expect(rules.first.locator('input[type="text"]')).to_have_value('saved-model-*')
        add = editor.get_by_test_id('opencode-go-protocol-add-rule')
        add.click()
        expect(rules).to_have_count(initial + 1)
        added = rules.last
        pattern = added.locator('input[type="text"]')
        expect(pattern).to_be_focused()
        pattern.fill('tenant-very-long-model-name-for-responsive-check-' * 6 + '*')
        pattern_id = pattern.get_attribute('id')
        assert_neutral_focus(pattern)
        assert pattern.evaluate('el => el.labels.length === 1')
        if width < 1024:
            assert pattern.evaluate('el => parseFloat(getComputedStyle(el).fontSize) >= 16')
        primary = added.get_by_role('combobox')
        original = primary.inner_text()
        primary.press('Enter')
        primary.press('End')
        primary.press('Escape')
        expect(primary).to_have_attribute('aria-expanded', 'false')
        expect(primary).to_have_text(original)
        expect(panel).to_be_visible()
        primary.click()
        options = added.get_by_role('option')
        expect(options.first).to_be_visible()
        popup = added.get_by_role('listbox')
        box = popup.bounding_box()
        assert box and box['x'] >= 0 and box['x'] + box['width'] <= width + 1, box
        assert box['y'] >= 0 and box['y'] + box['height'] <= page.viewport_size['height'] + 1, box
        options.last.click()
        expect(primary).to_be_focused()
        extra = added.get_by_role('checkbox').first
        extra.check()
        expect(extra).to_be_checked()
        extras = added.locator('.account-protocol-extras')
        assert page.locator(f'[id="{extras.get_attribute("aria-describedby")}"]').inner_text().strip()
        assert editor.evaluate('el => el.scrollWidth <= el.clientWidth + 1')
        assert 'admin.accounts.' not in editor.inner_text()
        for field in added.locator('input[type="text"], [role="combobox"], .account-protocol-remove').all():
            control = field.bounding_box()
            assert control and control['x'] >= 0 and control['x'] + control['width'] <= width + 1, control
            if width < 1024:
                touch_height = field.evaluate('el => (el.closest(".p-input") || el).getBoundingClientRect().height')
                assert touch_height >= 44, (control, touch_height)
        if width < 640:
            assert primary.bounding_box()['y'] >= pattern.bounding_box()['y'] + pattern.bounding_box()['height'], (width, mode)
        pattern.scroll_into_view_if_needed()
        page.screenshot(path=args.screenshots / f'protocol-{mode}-{width}-{theme}-{language}.png', animations='disabled')

        rules.first.locator('.account-protocol-remove').click()
        expect(rules).to_have_count(initial)
        expect(editor.locator(f'[id="{pattern_id}"]')).to_be_visible()
        expect(rules.first.locator('input[type="text"]')).to_be_focused()
        while rules.count():
            rules.last.locator('.account-protocol-remove').click()
        expect(add).to_be_focused()
        expect(editor.get_by_test_id('opencode-go-protocol-fallback')).to_be_visible()
        editor.get_by_test_id('opencode-go-protocol-restore').click()
        expect(rules.first).to_be_visible()
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')

    opener = page.locator('.account-create-action')
    opener.click()
    panel = page.get_by_role('dialog').filter(has=page.locator('#create-account-form'))
    name = panel.locator('[data-tour="account-form-name"]')
    name.fill('Protocol draft')
    picker = panel.locator('[data-tour="account-form-platform"]')
    picker.get_by_role('combobox').fill('OpenCode')
    picker.get_by_role('option', name='OpenCode', exact=True).click()
    exercise(panel, 'create')
    expect(name).to_have_value('Protocol draft')
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()
    expect(opener).to_be_focused()

    edit = rows.first.get_by_role('button', name='编辑' if language == 'zh' else 'Edit', exact=True)
    edit.click()
    panel = page.get_by_role('dialog').filter(has=page.locator('#edit-account-form'))
    exercise(panel, 'edit')
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()
    expect(edit).to_be_focused()
    assert not errors, errors
    assert not writes, writes
    context.close()
    print(f'Account protocol rules {width} {theme} {language} passed', flush=True)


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
