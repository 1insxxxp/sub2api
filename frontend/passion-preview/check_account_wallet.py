"""Check wallet-token fill using synthetic previews and intercepted writes."""
import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright
from check_admin import ADMIN, mock_api
from check_account_menu import READ_POSTS
from check_operations import MOCKS
from check_public import intercept


def check(browser, args, width, theme):
    ctx = browser.new_context(viewport=dict(width=width, height=720 if width < 768 else 900),
                              has_touch=width < 1024, locale='zh-CN', service_workers='block',
                              reduced_motion='reduce' if theme == 'light' else 'no-preference')
    errors, submissions = [], []
    state = dict(mode='normal', fail_save=True, preview_attempts=0)
    endpoint = '/admin/accounts/3/wallet-token-fill'

    def respond(route):
        req, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        path = url.path.removeprefix('/api/v1')
        if path == endpoint + '/preview' and req.method == 'GET':
            state['preview_attempts'] += 1
            if state['mode'] == 'error':
                state['mode'] = 'normal'
                return route.fulfill(status=503, json=dict(code=503, message='Synthetic preview unavailable'))
            empty = state['mode'] == 'empty'
            return route.fulfill(json=dict(code=0, data=dict(account_id=3,
                base_url='https://synthetic.example/' + 'long-path/' * 8 + 'v1?token=fixture-hidden',
                matched_count=3, blank_count=0 if empty else 2, existing_count=3 if empty else 1)))
        if path == endpoint and req.method == 'POST':
            submissions.append(req.post_data_json)
            if state['fail_save']:
                state['fail_save'] = False
                return route.fulfill(status=503, json=dict(code=503, message='Synthetic save unavailable'))
            return route.fulfill(json=dict(code=0, data=dict(updated_count=2, skipped_count=1)))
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
      localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
    """)
    page = ctx.new_page()
    page.set_default_timeout(8000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/admin/accounts')
    rows = page.locator('[data-mobile-table-row]' if width < 1024 else 'tbody tr[data-row-id]')
    expect(rows).to_have_count(3, timeout=15000)
    more = rows.last.get_by_role('button', name='更多', exact=True)

    def open_panel():
        more.click()
        page.get_by_test_id('wallet-token-fill').click()
        panel = page.get_by_role('dialog', name='填写钱包令牌', exact=True)
        expect(panel).to_be_visible()
        return panel

    panel = open_panel()
    expect(panel.locator('.wallet-token-counts dl')).to_have_count(3)
    expect(panel.get_by_test_id('wallet-token-base-url')).not_to_contain_text('fixture-hidden')
    field = panel.get_by_test_id('wallet-token-input')
    expect(field).to_have_attribute('type', 'password')
    submit = panel.get_by_test_id('wallet-token-submit')
    expect(submit).to_be_disabled()
    field.fill('synthetic-wallet-token')
    field.focus()
    assert field.evaluate('el => getComputedStyle(el).boxShadow === "none"')
    submit.click()
    expect(panel.get_by_role('alert')).to_contain_text('Synthetic save unavailable')
    expect(field).to_have_value('synthetic-wallet-token')
    page.screenshot(path=args.screenshots / f'account-wallet-error-{width}-{theme}.png', animations='disabled')
    submit.click()
    expect(panel.get_by_role('status')).to_contain_text('已更新')
    expect(field).to_have_value('')
    assert len(submissions) == 2 and all(s == dict(token='synthetic-wallet-token') for s in submissions)
    assert panel.locator('.modal-body').evaluate('el => el.scrollWidth <= el.clientWidth + 1')
    expect(panel.get_by_role('button', name='关闭', exact=True).last).to_be_in_viewport(ratio=0.99)
    page.screenshot(path=args.screenshots / f'account-wallet-success-{width}-{theme}.png', animations='disabled')
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()
    expect(more).to_be_focused()

    state['mode'] = 'empty'
    panel = open_panel()
    expect(panel.locator('.wallet-token-counts dl')).to_have_count(3)
    expect(panel.get_by_test_id('wallet-token-input')).to_have_count(0)
    expect(panel.get_by_test_id('wallet-token-submit')).to_have_count(0)
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()

    state['mode'] = 'error'
    panel = open_panel()
    expect(panel.get_by_role('alert')).to_contain_text('Synthetic preview unavailable')
    panel.get_by_role('button', name='重试', exact=True).click()
    expect(panel.get_by_test_id('wallet-token-input')).to_be_visible()
    assert state['preview_attempts'] == 4
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
    assert not errors, errors
    ctx.close()
    print(f'account wallet {width} {theme} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path, required=True)
    parser.add_argument('--chrome', default='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
    args = parser.parse_args()
    args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as pw:
        browser = pw.chromium.launch(executable_path=args.chrome)
        for width in (320, 390, 768, 1024, 1280, 1440):
            for theme in ('light', 'dark'):
                check(browser, args, width, theme)
        browser.close()
