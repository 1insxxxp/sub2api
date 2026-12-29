"""Check affiliate tables using synthetic admin data without financial mutations."""

import argparse
import json
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright
from check_admin import ADMIN, mock_api


EMAIL = 'member@example.invalid'
SAMPLE = dict(inviter_id=2, inviter_email=EMAIL, inviter_username='Member', user_id=2, user_email=EMAIL,
              invitee_id=3, invitee_email='new@example.invalid', invitee_username='New', username='Member',
              invited_count=24, qualified_invitee_count=12, aff_code='LOCAL', qualified=True,
              total_rebate=20, available_quota=15, transferred_amount=5, rebate_record_count=8,
              automatic_level=1, effective_rebate_rate_percent=8, order_id=25, order_status='REFUNDED',
              out_trade_no='DEMO-20261215-001', order_amount=50, pay_amount=300, payment_type='alipay',
              rebate_amount=-4, amount=5, balance_after=20, action='withdraw', created_at='2026-12-15T12:10:00Z')


def check(browser, args, width, theme):
    palette = {768: 'teal', 1024: 'coral', 1280: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=900), has_touch=width < 1024,
                                  locale='zh-CN', reduced_motion='reduce', service_workers='block')
    errors, calls = [], []

    def respond(route):
        url = urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if url.path.startswith('/api/v1/admin/affiliates/'):
            if route.request.method != 'GET':
                errors.append('unexpected write')
                return route.abort()
            query = parse_qs(url.query)
            calls.append((url.path.split('/')[-1], query))
            if len(calls) == 1:
                return route.fulfill(status=503, json=dict(code=503, message='Unavailable'))
            rows = [] if query.get('search') == ['missing'] else [SAMPLE]
            size = int(query['page_size'][0])
            total = 85 if rows else 0
            data = dict(items=rows, total=total, page=int(query['page'][0]), page_size=size,
                        pages=(total + size - 1) // size)
            return route.fulfill(json=dict(code=0, data=data))
        return mock_api(route, args.port)

    context.route('**/*', respond)
    context.add_init_script(f"""
        localStorage.setItem('auth_token', 'fixture-only');
        localStorage.setItem('auth_user', JSON.stringify({json.dumps(ADMIN)}));
        localStorage.setItem('theme', '{theme}');
        localStorage.setItem('passion-ui.appearance.v1', '{json.dumps(dict(palette=palette))}');
        localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
    """)
    page = context.new_page()
    page.set_default_timeout(7500)
    page.on('pageerror', lambda error: errors.append(str(error)))
    base = f'http://127.0.0.1:{args.port}/admin/affiliates/'
    toolbar = page.locator('.aff-toolbar')
    row = page.locator('[data-mobile-table-row], tbody tr[data-row-id]').first

    def verify(name):
        expect(row).to_be_visible()
        expect(page.locator('html')).to_have_attribute('data-theme', theme)
        expect(page.locator('html')).to_have_attribute('data-palette', palette)
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1'), name
        assert toolbar.evaluate('e => e.scrollWidth <= e.clientWidth + 1'), name
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'{name}-{width}-{theme}.png')

    def check_pager():
        start = len(calls)
        pager = page.locator('.p-pagination')
        expect(pager).to_contain_text('1–20 / 85')
        forward = pager.locator('.p-pager-steps button').last
        forward.tap() if width < 1024 else forward.press('Enter')
        expect(pager).to_contain_text('21–40 / 85')
        expect(row).to_be_visible()
        pager.get_by_role('combobox').click()
        pager.get_by_role('option', name='50', exact=True).click()
        expect(pager).to_contain_text('1–50 / 85')
        expect(row).to_be_visible()
        assert [(q['page'][0], q['page_size'][0]) for _, q in calls[start:]] == [('2', '20'), ('1', '50')], calls
        assert pager.evaluate('e => e.scrollWidth <= e.clientWidth + 1')

    page.goto(base + 'summary')
    page.locator('.p-error-state button').click()
    verify('summary')
    check_pager()
    search = toolbar.locator('input[type=search]')
    search.fill('missing')
    search.press('Enter')
    page.locator('.p-empty button').click()
    expect(search).to_have_value('')
    page.locator('[data-test=view-invite-records]').click()
    expect(page).to_have_url(base + 'invites?search=member@example.invalid')
    expect(search).to_have_value(EMAIL)
    expect(row).to_be_visible()
    assert calls[-1][1]['search'] == [EMAIL]
    toggle = toolbar.locator('button[aria-expanded]')
    toggle.tap() if width < 1024 else toggle.click()
    date = toolbar.locator('input[type=date]').first
    date.fill('2026-12-12')
    expect(row).to_be_visible()
    assert calls[-1][1].get('start_at') == ['2026-12-12'], calls
    verify('invites')
    check_pager()
    assert calls[-1][1]['search'] == [EMAIL] and calls[-1][1]['start_at'] == ['2026-12-12']
    expect(row.locator('.aff-rates')).to_contain_text('实际返利比例 8%')
    expect(row.locator('.aff-rates')).to_contain_text('自定义覆盖 -')
    toolbar.locator('.p-filters button').click()
    expect(date).to_have_value('')
    expect(row).to_be_visible()
    assert 'start_at' not in calls[-1][1]
    page.goto(base + 'rebates')
    verify('rebates')
    expect(row).to_contain_text('-4.00')
    expect(row.locator('.aff-clawback')).to_be_visible()
    expect(row.locator('.aff-reversal')).to_be_visible()
    page.goto(base + 'transfers')
    verify('transfers')
    toolbar.locator('[data-test=affiliate-withdraw-open]').click()
    dialog = page.locator('.p-dialog[open]')
    expect(dialog).to_be_visible()
    expect(dialog.locator('[data-test=withdraw-user-search]')).to_be_visible()
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'transfers-withdraw-{width}-{theme}.png')
    dialog.get_by_role('button', name='取消', exact=True).click()
    expect(page.locator('.p-dialog[open]')).to_have_count(0)
    expect(row).to_contain_text('$5.00')
    assert not errors, errors
    context.close()
    print(f'affiliates {width} {theme} {palette} passed', flush=True)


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
