"""Exercise redeem and balance transfer against local fixtures without mutating accounts."""

import argparse
import json
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright

from check_orders import SETTINGS, USER
from check_public import intercept


def check(browser, args, width, theme):
    palette = {768: 'teal', 1024: 'coral', 1280: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=780), has_touch=width < 1024,
                                  locale='zh-CN', color_scheme=theme, reduced_motion='reduce', service_workers='block')
    user = dict(USER, balance=20.25, concurrency=3, balance_redeem_code_enabled=True)
    stamp = '2026-12-10T13:00:00Z'
    entry = dict(id=41, code='MOCK-1234567890', type='balance', value=3.25, notes='note' * 20,
                 status='unused', created_at=stamp, used_at=stamp)
    codes = [dict(entry, id=i, code=('DEMO' * 10) + str(i), source='user_balance_transfer',
                  used_at=None, single_use_per_user=True, threshold_exempt=True) for i in (1, 2)]
    errors, pages, submits = [], [], []

    def respond(route):
        request = route.request
        url = urlsplit(request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        def ok(data):
            return route.fulfill(json=dict(code=0, data=data))
        if request.method == 'POST' and url.path == '/api/v1/redeem':
            submits.append(request.post_data_json)
            return ok(dict(type='subscription', message='Accepted', group_name='Demo Group', value=30, validity_days=30))
        if request.method == 'POST' and url.path == '/api/v1/redeem/generate':
            submits.append(request.post_data_json)
            return ok(codes)
        if request.method != 'GET':
            errors.append(f'Unexpected {request.method} {url.path}')
            return route.abort()
        if url.path == '/api/v1/auth/me':
            return ok(user)
        if url.path == '/api/v1/redeem/history':
            current = int(parse_qs(url.query)['page'][0])
            pages.append(current)
            if len(pages) == 2:
                return route.fulfill(status=503, json=dict(code=503, message='Unavailable'))
            return ok(dict(items=[entry, dict(entry, id=42, type='empty_response', code='HIDDEN', value=0.25)],
                           page=current, total=22, page_size=10))
        if url.path == '/api/v1/lottery/history':
            return ok(dict(items=[dict(id=1, created_at=stamp, balance_amount=6, prize_type='balance', prize_name='Sample')]))
        if url.path == '/api/v1/redeem/generated':
            return ok(dict(items=codes, page=1, page_size=10, total=2))
        if url.path == '/api/v1/subscriptions/active':
            return ok([])
        return intercept(route, args.port, SETTINGS)

    context.route('**/*', respond)
    context.add_init_script(f"""
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('passion-ui.appearance.v1', '{json.dumps(dict(palette=palette))}');
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', '{json.dumps(user)}');
      localStorage.setItem('user_guide_23_user_v4_interactive', 'true');
    """)
    page = context.new_page()
    page.set_default_timeout(7000)
    page.on('pageerror', lambda error: errors.append(error.stack or str(error)))

    page.on('console', lambda msg: errors.append(msg.text) if 'Invalid prop:' in msg.text else None)
    page.set_default_timeout(10000)

    def inspect(root, name):
        assert root.evaluate("e => e.closest('.passion-ui').dataset.palette") == palette
        assert root.evaluate("e => e.closest('.passion-ui').dataset.theme") == theme
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1'), name
        assert root.evaluate('e => e.scrollWidth <= e.clientWidth + 1'), name
        assert root.evaluate('''e => [...e.querySelectorAll('button, input, textarea')].every(c => {
          const r = c.getBoundingClientRect()
          return !r.width || (r.left >= -1 && r.right <= innerWidth + 1)
        })'''), name
        if width < 1024 and name == 'redeem':
            toolbar_toggle = page.locator('[data-test="support-toolbar-toggle"]')
            before = root.bounding_box()
            if toolbar_toggle.get_attribute('aria-expanded') == 'false':
                toolbar_toggle.click()
                after = root.bounding_box()
                assert before and after and before['width'] == after['width'], (name, width, before, after)
                toolbar_toggle.click()
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'{name}-{width}-{theme}.png')

    page.goto(f'http://127.0.0.1:{args.port}/redeem')
    root = page.locator('.redeem-shell')
    expect(root).to_contain_text('$20.25')
    expect(root).to_contain_text('+$6.00')
    expect(root).to_contain_text('MOCK-123...')
    expect(root).not_to_contain_text('HIDDEN')
    expect(page.locator('.floating-support .support-toolbar')).to_be_visible()
    inspect(root, 'redeem')
    field = root.locator('#code')
    field.fill(' TEST-CARD ')
    root.locator('.p-pager-steps button').last.press('Enter')
    retry = root.locator('.p-error-state button')
    expect(retry).to_be_visible()
    expect(root).to_contain_text('MOCK-123...')
    retry.click()
    expect(root.locator('.p-pagination')).to_contain_text('11–20')
    assert pages == [1, 2, 2], pages
    expect(field).to_have_value(' TEST-CARD ')
    if width < 1024:
        root.locator('button[type=submit]').tap()
    else:
        field.press('Enter')
    dialog = page.locator('[data-test="subscription-redeem-guide"]')
    expect(dialog).to_contain_text('Demo Group')
    expect(dialog.locator('h2')).to_be_focused()
    inspect(dialog, 'guide')
    page.keyboard.press('Escape')
    expect(dialog).to_have_count(0)
    expect(field).to_have_value('')
    assert page.evaluate("localStorage.getItem('passionapi.subscriptionRedeemGuideSeen.23')") == '1'
    page.goto(f'http://127.0.0.1:{args.port}/balance-transfer')
    panel = page.locator('.balance-transfer-panel')
    lines = panel.locator('article')
    expect(lines).to_have_count(2)
    form = panel.locator('form')
    form.locator('input[type=number]').first.fill('2.50')
    form.locator('input[type=number]').nth(1).fill('2')
    form.locator('textarea').fill(' Note ')
    form.get_by_role('checkbox').last.check()
    expect(form).to_contain_text('$5.00')
    inspect(panel, 'transfer')
    form.get_by_role('button').click()
    expect(panel.locator('[data-test=workbench-generated-code]')).to_have_count(2)
    expect(form.get_by_role('checkbox').last).not_to_be_checked()
    assert submits == [dict(code='TEST-CARD'), dict(amount=2.5, count=2, expires_in_days=30, notes='Note',
        single_use_per_user=False, threshold_exempt=True)], submits
    select = panel.locator('[data-test=select-all-generated-codes]')
    lines.first.get_by_role('checkbox').check()
    assert select.evaluate('e => e.indeterminate')
    select.check()
    expect(panel.locator('article input:checked')).to_have_count(2)
    expect(panel.locator('[data-test=delete-selected-generated-codes]')).to_be_enabled()
    if width < 768:
        assert lines.first.locator('button').first.bounding_box()['height'] >= 44
    lines.first.scroll_into_view_if_needed()
    inspect(panel, 'generated')
    assert not errors, errors
    context.close()
    print(f'redeem {width} {theme} {palette} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1280, 1440])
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
