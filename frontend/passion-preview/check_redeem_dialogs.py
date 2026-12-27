"""Exercise redemption dialogs with all API writes intercepted in the browser."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_operations import ADMIN, GROUP, MOCKS, intercept, mock_api, paged


def check(browser, args, width, theme):
    context = browser.new_context(viewport=dict(width=width, height=740), has_touch=width < 1024,
                                  locale='zh-CN', reduced_motion='reduce', color_scheme=theme, service_workers='block')
    item = dict(MOCKS['/admin/redeem-codes']['items'][0], code='DEMO-' + 'X' * 48,
                single_use_per_user=True, threshold_exempt=True)
    fixtures = {**MOCKS, '/admin/redeem-codes': paged(item),
                '/admin/groups/all': [dict(GROUP, subscription_type='subscription')]}
    writes, errors = [], []

    def respond(route):
        request = route.request
        url = urlsplit(request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        path = url.path.removeprefix('/api/v1')
        if request.method != 'GET':
            if request.method != 'POST' or path not in ('/admin/redeem-codes/generate', '/admin/redeem-codes/batch-update'):
                errors.append((request.method, path))
                return route.abort()
            writes.append((path, request.post_data_json))
            data = [item] if path.endswith('/generate') else dict(updated=1, message='ok')
            return route.fulfill(json=dict(code=0, data=data))
        if request.resource_type == 'document':
            return intercept(route, args.port, fixtures['/settings/public'])
        if path in fixtures:
            return route.fulfill(json=dict(code=0, data=fixtures[path]))
        return mock_api(route, args.port)

    context.route('**/*', respond)
    context.add_init_script(f"""
        localStorage.setItem('auth_token', 'fixture-only');
        localStorage.setItem('auth_user', JSON.stringify({json.dumps(ADMIN)}));
        localStorage.setItem('theme', '{theme}');
        localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
    """)
    page = context.new_page()
    page.set_default_timeout(5000)
    page.on('pageerror', lambda e: errors.append(str(e)))
    page.goto(f'http://127.0.0.1:{args.port}/admin/redeem')
    dialog = page.locator('dialog[open]')
    field = lambda name: page.locator(f'[data-test="{name}"]:visible').first

    def inspect(name):
        expect(dialog).to_have_count(1)
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), (width, name)
        assert dialog.locator('.p-dialog-body').evaluate('el => el.scrollWidth <= el.clientWidth + 1'), (width, name)
        assert dialog.locator('footer button').evaluate_all('''buttons => buttons.every(button => {
            const r = button.getBoundingClientRect()
            return r.bottom <= innerHeight + 1 && r.left >= 0 && r.right <= innerWidth && (innerWidth >= 768 || r.height >= 44)
        })'''), (width, name, 'footer')
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'redeem-{width}-{theme}-{name}.png', animations='disabled')

    field('generate-codes-open').click()
    inspect('generate')
    submit = dialog.locator('button[type=submit]')
    numbers = dialog.locator('.p-number input')
    numbers.first.fill('1.234')
    submit.click()
    assert not writes and not numbers.first.evaluate('el => el.validity.valid')
    numbers.first.fill('12.34')
    field('threshold-exempt').check()
    field('single-use-per-user').check()
    dialog.locator('.redeem-expiry-options label').last.click()
    numbers.nth(1).fill('14')
    numbers.last.fill('101')
    submit.click()
    assert not writes and not numbers.last.evaluate('el => el.validity.valid')
    numbers.last.fill('2')
    submit.click()
    expect(dialog.locator('textarea')).to_have_value(item['code'])
    assert dialog.locator('textarea').evaluate('el => el.scrollHeight <= el.clientHeight + 1'), (width, 'wrapped code')
    assert writes == [('/admin/redeem-codes/generate', dict(count=2, type='balance', value=12.34,
                      threshold_exempt=True, single_use_per_user=True, expires_in_days=14))], writes
    inspect('results')
    page.keyboard.press('Escape')
    expect(dialog).to_have_count(0)
    field('generate-codes-open').click()
    expect(field('threshold-exempt')).not_to_be_checked()
    field('generate-code-type').click()
    dialog.locator('[role=option]:visible').nth(2).click()
    field('generate-subscription-group').click()
    dialog.locator('[role=option]:visible').filter(has_text=GROUP['name']).click()
    numbers.first.fill('45')
    inspect('subscription')
    submit.click()
    expect(dialog.locator('textarea')).to_have_value(item['code'])
    assert writes[-1][1] == dict(type='subscription', count=2, value=12.34, group_id=GROUP['id'], validity_days=45,
                                 threshold_exempt=False, single_use_per_user=False), writes
    page.keyboard.press('Escape')
    field('select-row').check()
    field('batch-update-open').click()
    field('batch-field-notes').check()
    field('batch-notes-input').fill('fixture')
    dialog.locator('input[type=checkbox]').last.check()
    inspect('batch')
    submit.click()
    expect(dialog).to_have_count(0)
    assert writes[-1] == ('/admin/redeem-codes/batch-update', dict(ids=[item['id']], fields=dict(notes='fixture', group_id=None))), writes
    assert len(writes) == 3 and not errors, (writes, errors)
    context.close()
    print('redeem dialogs', width, theme, 'passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1440])
    parser.add_argument('--screenshots', type=Path)
    options = parser.parse_args()
    if options.screenshots:
        options.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        chrome = playwright.chromium.launch(executable_path='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
        for size in options.widths:
            for mode in ('light', 'dark'):
                check(chrome, options, size, mode)
        chrome.close()
