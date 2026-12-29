"""Verify payment reporting, order identities and refund safeguards using synthetic responses."""

import argparse
import json
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright

from check_admin import ADMIN, mock_api
from check_operations import MOCKS, paged
from check_orders import ROWS
from check_public import intercept


EMAIL = 'long_user_name_for_layout_tests_1234567890@example.invalid'
ORDERS = [dict(row, user_id=11, user_email=EMAIL, user_notes='备注示例', order_type='balance',
               expires_at='2026-12-15T11:03:00Z', refund_amount=0) for row in ROWS]
DASHBOARD = dict(today_amount={'CNY': 123.45, 'USD': 35}, total_amount={'CNY': 16932.45, 'USD': 2980.55},
                 avg_amount={'CNY': 11.22, 'USD': 2.45}, today_count=33, total_count=1625,
                 payment_methods=[dict(type='alipay', count=101, amount={'CNY': 1234.56}),
                                  dict(type='stripe', count=35, amount={'USD': 105.5})],
                 top_users={'CNY': [dict(user_id=11, email=EMAIL, amount=1234.56)],
                            'USD': [dict(user_id=12, email='fixture@example.invalid', amount=30.5)]})


def check(browser, port, width, mode, shots):
    palette = {320: 'teal', 768: 'coral', 1024: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=900), has_touch=width < 1024,
                                  locale='zh-CN', reduced_motion='reduce', color_scheme=mode, service_workers='block')
    errors, writes, queries, days = [], [], [], []
    fail_next = set()

    def respond(route):
        req = route.request
        url = urlsplit(req.url)
        if url.hostname != '127.0.0.1' or url.port != port:
            return route.abort()
        if req.resource_type == 'document':
            return intercept(route, port, MOCKS['/settings/public'])
        if not url.path.startswith('/api/'):
            return route.continue_()
        path = url.path.removeprefix('/api/v1')
        if path in fail_next:
            fail_next.remove(path)
            return route.fulfill(status=400, json=dict(code=400, message='fixture unavailable'))
        if req.method != 'GET':
            writes.append((path, req.post_data_json))
            if path == '/admin/payment/orders/2/refund':
                return route.fulfill(json=dict(code=0, data=dict(success=False, require_force=True, warning='二次确认示例')))
            return route.abort()
        if path == '/admin/payment/dashboard':
            count = int(parse_qs(url.query)['days'][0])
            days.append(count)
            series = [dict(date=f'2026-{1+i//28:02d}-{1+i%28:02d}', count=i % 8,
                           amount={'CNY': 10.25 + i % 6, 'USD': 2 + i % 5}) for i in range(count)]
            return route.fulfill(json=dict(code=0, data=dict(DASHBOARD, daily_series=series)))
        if path == '/admin/payment/orders':
            query = parse_qs(url.query)
            queries.append(query)
            return route.fulfill(json=dict(code=0, data=paged(*([] if query.get('keyword') else ORDERS))))
        if path == '/admin/payment/orders/2':
            return route.fulfill(json=dict(code=0, data=dict(order=ORDERS[1], audit_logs=[dict(id=1, action='FIXTURE',
                                detail='demo', created_at=ORDERS[1]['created_at'])])))
        if path in MOCKS:
            return route.fulfill(json=dict(code=0, data=MOCKS[path]))
        return mock_api(route, port)

    context.route('**/*', respond)
    context.add_init_script(f"""
        localStorage.setItem('auth_token', 'fixture-only');
        localStorage.setItem('auth_user', JSON.stringify({json.dumps(ADMIN)}));
        localStorage.setItem('theme', '{mode}');
        localStorage.setItem('passion-ui.appearance.v1', '{json.dumps(dict(palette=palette))}');
        localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
    """)
    page = context.new_page()
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.set_default_timeout(6000)

    def capture(name):
        page.evaluate('document.fonts.ready')
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), (width, name)
        if shots:
            page.screenshot(path=shots / f'{name}-{width}-{mode}.png', animations='disabled')
        assert not errors, errors

    base = f'http://127.0.0.1:{port}/admin/orders'
    page.goto(base + '/dashboard')
    panel = page.locator('.payment-overview')
    expect(panel.locator('h1')).to_have_text('支付概览')
    expect(panel.locator('.p-stat')).to_have_count(4)
    expect(panel.locator('.p-stat').first).to_contain_text('123.45')
    expect(panel.locator('.p-stat').first).to_contain_text('35.00')
    expect(page.locator('html')).to_have_attribute('data-palette', palette)
    expect(page.locator('html')).to_have_attribute('data-theme', mode)
    canvas = panel.locator('canvas')
    expect(canvas).to_be_visible()
    rail = page.locator('.support-toolbar')
    expect(rail).to_be_visible()
    # Chart.js resizes on the next frame after the async assistant mounts.
    page.wait_for_function('''() => {
      const plot = document.querySelector('.payment-overview .revenue-plot');
      return plot && plot.querySelector('canvas')?.clientWidth === plot.clientWidth;
    }''')
    assert canvas.evaluate('''c => {
      const p = c.getContext('2d').getImageData(0,0,c.width,c.height).data;
      let filled = 0;
      for (let i=3; i<p.length; i+=4) if (p[i] > 40) filled++;
      return filled > 600 && c.clientWidth > 200 && c.clientWidth <= innerWidth
    }''')
    sections = panel.locator('.payment-breakdown-section')
    expect(sections).to_have_count(2)
    expect(sections.first.locator('dt')).to_have_count(2)
    expect(sections.last.locator('li').first).to_contain_text(EMAIL)
    left, right = (section.bounding_box() for section in sections.all())
    if width < 960:
        assert right['y'] >= left['y'] + left['height']
    else:
        assert right['x'] >= left['x'] + left['width'] and right['y'] == left['y']
    capture('overview')
    panel.locator('summary').press('Enter')
    expect(panel.locator('tbody tr')).to_have_count(30)
    panel.get_by_role('radio').nth(1).press('ArrowLeft')
    expect(panel.locator('tbody tr')).to_have_count(7)
    assert days == [30, 7], days
    fail_next.add('/admin/payment/dashboard')
    panel.locator('header .p-icon-button').click()
    panel.locator('.p-error-state button').click()
    expect(canvas).to_be_visible()
    page.goto(base)
    orders = page.locator('.admin-orders')
    expect(orders.locator('.order-amount')).to_have_count(4)
    expect(orders.locator('.order-card')).to_have_count(4 if width < 1280 else 0)
    expect(orders).to_contain_text(EMAIL)
    expect(orders).to_contain_text('备注示例')
    expect(orders.locator('.order-amount').first).to_contain_text('¥76.25')
    expect(orders.locator('.order-amount').first).to_contain_text('$12.00')
    capture('orders')
    search = orders.get_by_role('searchbox')
    search.fill('empty')
    expect(orders.locator('.order-amount')).to_have_count(0)
    expect(orders).to_contain_text('暂无订单')
    assert queries[-1]['keyword'] == ['empty']
    orders.locator('.p-query-clear').click()
    expect(orders.locator('.order-amount')).to_have_count(4)
    if width < 768:
        orders.locator('.p-controls [aria-expanded]').first.tap()
    combo = orders.get_by_role('combobox').nth(1)
    combo.click()
    page.get_by_role('option', name='支付宝', exact=True).first.click()
    expect(orders.locator('.order-amount')).to_have_count(4)
    assert queries[-1].get('payment_type') == ['alipay'], queries[-1]
    actions = orders.locator('.order-actions').nth(1)
    actions.locator('button').first.click()
    expect(page.locator('.order-detail')).to_contain_text('FIXTURE')
    page.keyboard.press('Escape')
    expect(page.locator('.order-detail')).to_be_hidden()
    actions.locator('button').last.click()
    form = page.locator('#refund-form')
    expect(form.locator('#deduct-balance')).to_be_checked()
    form.locator('#refund-reason').fill('模拟退款')
    form.locator('#refund-amount').fill('5.25')
    capture('refund')
    submit = page.locator('button[form="refund-form"]')
    submit.click()
    expect(form.locator('#force-refund')).to_be_visible()
    expect(submit).to_be_disabled()
    form.locator('#force-refund').check()
    expect(submit).to_be_enabled()
    assert writes == [('/admin/payment/orders/2/refund', dict(amount=5.25, reason='模拟退款', deduct_balance=True, force=False))], writes
    assert not errors, errors
    context.close()
    print('payment', width, mode, 'passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1280, 1440])
    parser.add_argument('--themes', nargs='+', default=['light', 'dark'])
    args = parser.parse_args()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        chrome = playwright.chromium.launch(executable_path='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
        for size in args.widths:
            for theme in args.themes:
                check(chrome, args.port, size, theme, args.screenshots)
        chrome.close()
