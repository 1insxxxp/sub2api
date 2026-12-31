"""Use local fixtures to check order browsing and both confirmation flows."""

import argparse
import json
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright

from check_public import intercept
from workspace_assertions import assert_mobile_button_surfaces


USER = dict(id=23, role='user', username='Fixture', email='fixture@example.invalid', status='active')
SETTINGS = dict(site_name='Passion API', payment_enabled=True, registration_enabled=True)
BASE = '/api/v1/payment/orders/'
ROWS = [dict(id=index, status=status, out_trade_no='DEMO' + str(index).zfill(26), currency='CNY',
             pay_amount=76.25, amount=12, fee_rate=2, bonus_amount=2, payment_type='alipay',
             provider_instance_id='eligible' if index == 2 else 'other', created_at='2026-12-14T11:03:00Z')
        for index, status in enumerate(['PENDING', 'COMPLETED', 'COMPLETED', 'REFUNDED'], start=1)]


def check(browser, args, width, theme):
    palette = {768: 'teal', 1024: 'coral', 1280: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=850), has_touch=width < 1024,
                                  locale='zh-CN', color_scheme=theme, reduced_motion='reduce', service_workers='block')
    errors, requests, mutations, pages = [], [], [], []
    invoice_rows = {'/api/v1/invoices': [], '/api/v1/invoices/orders': []}

    def respond(route):
        request = route.request
        url = urlsplit(request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if request.method == 'GET' and url.path == '/api/v1/auth/me':
            return route.fulfill(json=dict(code=0, data=USER))
        if request.method == 'GET' and url.path == BASE + 'my':
            status = parse_qs(url.query).get('status', [''])[0]
            requests.append(status)
            query = parse_qs(url.query)
            pages.append((query['page'][0], query['page_size'][0]))
            if len(requests) == 1:
                return route.fulfill(status=503, json=dict(code=503, message='Unavailable'))
            items = [row for row in ROWS if not status or row['status'] == status]
            return route.fulfill(json=dict(code=0, data=dict(items=items, total=85 if items else 0)))
        if request.method == 'GET' and url.path == BASE + 'refund-eligible-providers':
            return route.fulfill(json=dict(code=0, data=dict(provider_instance_ids=['eligible'])))
        if request.method == 'POST' and url.path in (BASE + '1/cancel', BASE + '2/refund-request'):
            mutations.append((url.path, request.post_data_json if request.post_data else None))
            return route.fulfill(json=dict(code=0, data={}))
        if request.method == 'GET' and url.path in invoice_rows:
            return route.fulfill(json=dict(code=0, data=invoice_rows[url.path]))
        if request.method == 'GET' and url.path == '/api/v1/subscriptions/active':
            return route.fulfill(json=dict(code=0, data=[]))
        if request.method != 'GET':
            errors.append(f'Unexpected request {request.method} {url.path}')
            return route.abort()
        return intercept(route, args.port, SETTINGS)

    context.route('**/*', respond)
    context.add_init_script(f"""
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('passion-ui.appearance.v1', '{json.dumps(dict(palette=palette))}');
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', '{json.dumps(USER)}');
      localStorage.setItem('user_guide_23_user_v4_interactive', 'true');
    """)
    page = context.new_page()
    page.set_default_timeout(7000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/orders')
    root = page.locator('.user-orders')
    root.locator('.p-error-state button').click()
    expect(root.locator('.order-amount')).to_have_count(4)
    expect(root.locator('.order-amount').first).to_contain_text('¥76.25')
    expect(root.locator('.order-amount').first).to_contain_text('$12.00')
    expect(root.locator('.order-amount').first).to_contain_text('$2.00')
    if width < 640:
        strip = root.locator('.orders-switch')
        # The mobile workspace overrides the default section spacing in light mode.
        expect(root).to_have_css('row-gap', '16px' if theme == 'light' else '24px')
        expect(root.locator('.order-results')).to_have_css('border-top-width', '0px')
        assert root.locator('.p-toolbar .p-controls').evaluate('''row => {
          const controls = [...row.querySelectorAll('button')];
          const y = controls[0].getBoundingClientRect().top;
          return controls.length === 3 && controls.every(el => {
            const box = el.getBoundingClientRect();
            const face = getComputedStyle(el, '::before');
            return box.height >= 44 && box.width >= 44 && Math.abs(box.top - y) <= 1 &&
              (!el.classList.contains('p-icon-button') || face.width === face.height) &&
              getComputedStyle(el).backgroundClip === 'content-box' &&
              parseFloat(face.top) >= 4 && parseFloat(face.bottom) >= 4;
          });
        }'''), ('compact toolbar', width, theme)
        assert strip.evaluate('''el => el.clientWidth >= el.parentElement.clientWidth - 1
          && el.scrollHeight <= el.clientHeight + 1 && el.scrollWidth <= el.clientWidth + 1
          && [...el.children].every(item => item.offsetHeight >= 44 && item.scrollWidth <= item.clientWidth + 1)
        '''), width
        for index, endpoint in [(1, '/invoices/orders'), (2, '/invoices')]:
            with page.expect_response(lambda response: urlsplit(response.url).path == '/api/v1' + endpoint):
                strip.locator('label').nth(index).click()
            expect(strip.locator('input').nth(index)).to_be_checked()
            expect(root.locator('.invoice-panel .p-empty')).to_be_visible()
            bar = root.locator('.invoice-bar')
            refresh = bar.get_by_role('button', name='刷新', exact=True)
            assert abs(refresh.bounding_box()['x'] + refresh.bounding_box()['width'] -
                       bar.bounding_box()['x'] - bar.bounding_box()['width']) < 2, (width, index)
            if args.screenshots:
                page.screenshot(path=args.screenshots / f'invoice-{index}-{width}-{theme}.png')
            row = dict(id=123456, currency='CNY', created_at=ROWS[1]['created_at'])
            if index == 1:
                row.update(paid_amount=120, credited_amount=600, bonus_amount=0)
            else:
                row.update(title='测试电子发票', taxpayer_id='91330100ABCDEFGHJK', status='pending',
                           recipient_email='accounting-team@example.invalid', order_ids=[123456],
                           invoice_amount=127.2, fee_amount=7.2, balance_deduction=36)
            invoice_rows['/api/v1' + endpoint].append(row)
            refresh.click()
            if index == 1:
                root.locator('.invoice-panel tbody label').first.click()
                expect(bar.locator('.invoice-selection')).to_contain_text('120.00')
                expect(bar.locator('button').first).to_be_enabled()
            else:
                expect(bar.locator('.invoice-count')).to_contain_text('1')
                amounts = root.locator('.invoice-record-summary dd')
                expect(amounts).to_have_text(['¥127.20 CNY', '¥7.20 CNY', '$36.00'])
                assert amounts.evaluate_all('''nodes => nodes.every(el => {
                  const box = el.getBoundingClientRect();
                  return Math.abs(box.right - nodes[0].getBoundingClientRect().right) < 1 &&
                    box.left >= el.previousElementSibling.getBoundingClientRect().right;
                })'''), ('invoice alignment', width, theme)
            assert root.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), (width, index, theme)
            if args.screenshots:
                page.screenshot(path=args.screenshots / f'invoice-{index}-filled-{width}-{theme}.png')
        strip.locator('label').first.click()
        expect(root.locator('.order-amount')).to_have_count(4)
    expect(root.locator('.order-amount').first).to_contain_text('2%')
    expect(root.locator('.order-card')).to_have_count(4 if width < 1280 else 0)
    expect(page.locator('.floating-support .support-toolbar')).to_be_visible()
    assert root.evaluate("e => e.closest('.passion-ui').dataset.palette") == palette
    assert root.evaluate("e => e.closest('.passion-ui').dataset.theme") == theme
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'orders-{width}-{theme}.png')
    if width >= 1280:
        table = root.locator('.table-wrapper')
        assert table.evaluate('e => e.scrollWidth <= e.clientWidth + 1'), width
        row = table.locator('tbody tr').nth(1)
        row.hover()
        hover_colors = row.evaluate('''el => {
          const sticky = el.querySelector('.sticky-col');
          const probe = document.createElement('span');
          probe.style.backgroundColor = 'var(--p-color-hover)';
          el.closest('.passion-user-shell').append(probe);
          const expected = getComputedStyle(probe).backgroundColor;
          probe.remove();
          return {actual: getComputedStyle(sticky).backgroundColor, expected};
        }''')
        assert hover_colors['actual'] == hover_colors['expected'], (
            f'Sticky user table cells must follow the neutral row hover at {width}/{theme}: {hover_colors}'
        )
    elif width >= 768:
        cards = root.locator('.order-card')
        assert cards.nth(0).bounding_box()['y'] == cards.nth(1).bounding_box()['y']
    assert root.evaluate('e => e.scrollWidth <= e.clientWidth + 1'), width
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
    assert root.evaluate("e => !!getComputedStyle(e).getPropertyValue('--p-color-brand')")
    pager = root.locator('.p-pagination')
    expect(pager).to_contain_text('1–20')
    assert pager.evaluate('e => e.scrollWidth <= e.clientWidth + 1')
    forward = pager.locator('.p-pager-steps button').last
    if width < 768:
        assert forward.bounding_box()['height'] >= 44
        expect(pager.locator('.p-pager-readout')).to_be_visible()
        expect(pager.locator('.p-pager-summary')).to_be_visible()
        if args.screenshots:
            pager.screenshot(path=args.screenshots / f'pager-{width}-{theme}.png')
        forward.tap()
    else:
        forward.press('Enter')
    expect(pager).to_contain_text('21–40')
    expect(root.locator('.order-amount')).to_have_count(4)
    pager.get_by_role('combobox').click()
    pager.get_by_role('option', name='50', exact=True).click()
    expect(pager).to_contain_text('1–50')
    expect(root.locator('.order-amount')).to_have_count(4)
    assert pages[2:] == [('2', '20'), ('1', '50')], pages
    select = root.locator('.p-toolbar .p-select-trigger')
    select.press('Enter')
    page.get_by_role('option').nth(3).click()
    root.locator('.p-empty button').click()
    expect(root.locator('.order-amount')).to_have_count(4)
    assert requests[-2:] == ['FAILED', ''], requests
    cancel = root.get_by_role('button', name='取消订单', exact=True)
    refund = root.get_by_role('button', name='申请退款', exact=True)
    expect(refund).to_have_count(1)
    cancel_dialog = page.get_by_role('dialog', name='取消订单')
    cancel.press('Enter')
    expect(cancel_dialog).to_contain_text('#1')
    if width < 768:
        assert_mobile_button_surfaces(cancel_dialog.locator('footer .p-button'))
    page.keyboard.press('Escape')
    expect(cancel_dialog).to_have_count(0)
    assert not mutations
    if width < 1024:
        refund.tap()
    else:
        refund.click()
    refund_dialog = page.get_by_role('dialog', name='申请退款')
    expect(refund_dialog).to_contain_text('#2')
    submit = refund_dialog.locator('footer button').last
    refund_dialog.locator('textarea').fill('   ')
    expect(submit).to_be_disabled()
    if width < 768:
        assert_mobile_button_surfaces(refund_dialog.locator('footer .p-button'))
    refund_dialog.locator('textarea').fill('  fixture  ')
    submit.click()
    expect(refund_dialog).to_have_count(0)
    cancel.click()
    cancel_dialog = page.get_by_role('dialog', name='取消订单')
    cancel_dialog.locator('footer button').last.click()
    expect(cancel_dialog).to_have_count(0)
    assert mutations == [(BASE + '2/refund-request', {'reason': 'fixture'}), (BASE + '1/cancel', None)], mutations
    assert not errors, errors
    context.close()
    print(f'orders {width} {theme} {palette} passed', flush=True)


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
