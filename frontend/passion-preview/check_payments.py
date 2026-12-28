"""Check the checkout UI in isolation. Never send payment or SDK traffic."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_orders import BASE, ROWS, SETTINGS, USER
from check_public import intercept


def check(browser, args, width, theme):
    palette = {768: 'teal', 1024: 'coral', 1280: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=850), has_touch=width < 1024,
                                  locale='zh-CN', color_scheme=theme, reduced_motion='reduce', service_workers='block')
    errors, mutations = [], []
    order = dict(ROWS[1], order_type='balance', out_trade_no='SAMPLE' * 10, user_id=USER['id'])

    def respond(route):
        request = route.request
        url = urlsplit(request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if request.method == 'POST' and url.path == BASE + '2/cancel':
            mutations.append(url.path)
            return route.fulfill(json=dict(code=0, data={}))
        if request.method != 'GET':
            errors.append(f'Unexpected {request.method} {url.path}')
            return route.abort()
        if url.path == BASE + '2':
            return route.fulfill(json=dict(code=0, data=order if order['status'] else None))
        if url.path == '/api/v1/auth/me':
            return route.fulfill(json=dict(code=0, data=USER))
        if url.path == '/api/v1/payment/checkout-info':
            return route.fulfill(json=dict(code=0, data=dict(methods={}, plans=[], global_min=0, global_max=0,
                balance_disabled=False, balance_recharge_multiplier=1, subscription_usd_to_cny_rate=0,
                recharge_fee_rate=0, help_text='', help_image_url='', stripe_publishable_key='')))
        if url.path == '/api/v1/subscriptions/active':
            return route.fulfill(json=dict(code=0, data=[]))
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
    page.on('pageerror', lambda error: errors.append(error.stack or str(error)))
    checkout = page.locator('.checkout')

    def visit(path):
        page.goto(f'http://127.0.0.1:{args.port}/payment/{path}')
        checkout.wait_for()

    def inspect(name):
        assert checkout.evaluate("e => e.closest('.passion-ui').dataset.palette") == palette
        assert checkout.evaluate("e => e.closest('.passion-ui').dataset.theme") == theme
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'{name}-{width}-{theme}.png')
        viewport_width = page.evaluate('innerWidth')
        page_width = page.evaluate('document.documentElement.scrollWidth')
        assert page_width <= viewport_width + 1, f'{name}: page {page_width}px wide at {viewport_width}px'
        checkout_widths = checkout.evaluate('''e => ({
          scroll: e.scrollWidth,
          client: e.clientWidth,
          items: ['.qr-payment-card', '.qr-payment-code-area', '.qr-payment-code-frame', 'canvas', '.qr-payment-countdown', '.qr-payment-actions', '.qr-payment-actions > *'].map(selector => {
            const node = e.querySelector(selector)
            if (!node) return [selector, null]
            const rect = node.getBoundingClientRect()
            const style = getComputedStyle(node)
            return [selector, {left: Math.round(rect.left), right: Math.round(rect.right), width: Math.round(rect.width), scroll: node.scrollWidth, client: node.clientWidth, box: style.boxSizing, cssWidth: style.width, maxWidth: style.maxWidth, inline: node.getAttribute('style')}]
          })
        })''')
        assert checkout_widths['scroll'] <= checkout_widths['client'] + 1, f'{name}: checkout {checkout_widths}'
        if width < 768:
            for button in checkout.locator('button:visible, a:visible').all():
                button.scroll_into_view_if_needed()
                assert button.bounding_box()['height'] >= 44, name
                assert button.evaluate('''e => {
                    const r = e.getBoundingClientRect()
                    return e.contains(document.elementFromPoint(r.x+r.width/2, r.y+r.height/2))
                }'''), name

    for status, title in [('COMPLETED', '支付成功'), ('PENDING', '支付处理中'),
                          ('FAILED', '支付失败'), ('', '支付结果待确认')]:
        order['status'] = status
        visit('result?order_id=2&status=success')
        expect(checkout.locator('h1')).to_have_text(title)
        if status == 'COMPLETED':
            for value in (order['out_trade_no'], '¥76.25', '+$2.00', '$12.00'):
                expect(checkout.locator('dl')).to_contain_text(value)
        inspect(status or 'unknown')
    order['status'] = 'PENDING'
    visit('qrcode?qr=sample&payment_type=alipay&order_id=2')
    expect(checkout.locator('.qr-payment-card')).to_be_visible()
    expect(checkout.locator('.qr-payment-heading')).to_contain_text('支付宝扫码支付')
    expect(checkout.get_by_role('progressbar')).to_be_visible()
    expect(checkout.get_by_role('timer')).to_be_visible()
    code_box = checkout.locator('canvas').bounding_box()
    assert code_box['height'] == code_box['width'] <= 256, code_box
    card = checkout.locator('.qr-payment-card').bounding_box()
    assert card['width'] <= min(width, 520) + 1, card
    page.wait_for_function('''() => {
      const c = document.querySelector('canvas.checkout-code')
      const d = c.getContext('2d').getImageData(0, 0, 256, 256).data
      return d.some((v, i) => i % 4 === 0 && v === 0) && d.some((v, i) => i % 4 === 0 && v === 255)
    }''')
    expect(page.locator('.floating-support .support-toolbar')).to_be_visible()
    inspect('qrcode')
    cancel = checkout.get_by_role('button')
    if width < 1024:
        cancel.tap()
    else:
        cancel.press('Enter')
    page.wait_for_url('**/purchase')
    assert mutations == [BASE + '2/cancel']
    visit('qrcode?qr=sample&expires_at=2020-01-01T00:00:00Z')
    expect(checkout.locator('.qr-payment-card')).to_be_visible()
    expect(checkout.locator('.p-alert')).to_contain_text('订单已过期')
    expect(checkout.locator('button')).to_have_count(2)
    expect(checkout.locator('canvas')).to_have_count(0)
    inspect('expired')
    for provider in ('airwallex', 'stripe'):
        visit(provider)
        expect(checkout.locator('.p-error-state')).to_contain_text('缺少')
        inspect(provider)
        checkout.get_by_role('button').press('Enter')
        page.wait_for_url('**/purchase')
    visit('stripe-popup?order_id=2&amount=76.25')
    expect(checkout.get_by_role('status').first).to_be_visible()
    expect(checkout).to_contain_text('¥76.25')
    page.evaluate("window.postMessage({type:'STRIPE_POPUP_INIT'}, location.origin)")
    expect(checkout).to_contain_text('缺少订单')
    inspect('popup')
    assert not errors, errors
    context.close()
    print(f'checkout {width} {theme} {palette} passed', flush=True)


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
