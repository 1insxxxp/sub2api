"""Exercise local purchase views with synthetic prices and no outgoing payments."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_orders import BASE, ROWS, SETTINGS, USER
from check_public import intercept


def check(browser, args, width, theme):
    palette = {768: 'teal', 1024: 'coral', 1280: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=880), has_touch=width < 1024,
                                  locale='zh-CN', color_scheme=theme, reduced_motion='reduce', service_workers='block')
    errors = []
    user = dict(USER, username='测试账户', balance=1234.36)
    settings = dict(SETTINGS, subscription_enabled=True)
    methods = [dict(id=f'{i}:{name}', payment_type=name, currency='CNY', fee_rate=i, single_min=0, single_max=0,
                    available=i != 2) for i, name in enumerate(['alipay', 'wxpay', 'stripe'])]
    plans = [dict(id=i, group_id=1 if i < 3 else 2, name=name, description='按月订阅', price=10 * i,
                  original_price=20 * i, group_platform='openai', currency='USD', validity_unit='months',
                  validity_days=1, rate_multiplier=1, daily_limit_usd=100, features=['优先支持', '独立配额'])
             for i, name in enumerate(['标准版', '专业版', 'EnterpriseGlobalSubscription' * 4], 1)]
    checkout = dict(methods={}, plans=plans, payment_options=methods, global_min=0, global_max=0,
                    balance_disabled=False, balance_recharge_multiplier=1, subscription_usd_to_cny_rate=7.15,
                    balance_recharge_tiers=[dict(amount=v, multiplier=r) for v, r in
                                            [(10, 1), (20, 1), (100, 1.2), (200, 1.2), (500, 1.5), (3200, 1.25)]],
                    recharge_bonus_tiers=[dict(min_amount=100, bonus_percent=10)],
                    recharge_fee_rate=0, help_text=('## 支付帮助\n支付完成后余额或订阅通常会自动到账。'
                                                    '如支付成功后 5 分钟仍未到账，请保留商户订单号并联系客服。'
                                                    '请勿重复支付同一订单。'),
                    help_image_url='/favicon.ico',
                    stripe_publishable_key='')
    sub = dict(id=10, group_id=1, status='active', group=dict(name='已订阅分组', platform='openai', rate_multiplier=1))
    fixtures = {'/api/v1/auth/me': user, '/api/v1/payment/checkout-info': checkout,
                '/api/v1/subscriptions/active': [sub], BASE + '2': dict(ROWS[1], status='PENDING')}

    def respond(route):
        request = route.request
        url = urlsplit(request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port or request.method != 'GET':
            errors.append(f'Unexpected {request.method} {url.path}')
            return route.abort()
        if url.path in fixtures:
            return route.fulfill(json=dict(code=0, data=fixtures[url.path]))
        return intercept(route, args.port, settings)

    context.route('**/*', respond)
    context.add_init_script(f"""
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('passion-ui.appearance.v1', '{json.dumps(dict(palette=palette))}');
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', '{json.dumps(user)}');
      localStorage.setItem('user_guide_23_user_v4_interactive', 'true');
    """)
    page = context.new_page()
    page.set_default_timeout(6500)
    page.on('pageerror', lambda error: errors.append(error.stack or str(error)))
    root = page.locator('.purchase')
    url = f'http://127.0.0.1:{args.port}/purchase'

    def inspect(name):
        assert root.evaluate("e => e.closest('.passion-ui').dataset.palette") == palette
        assert root.evaluate("e => e.closest('.passion-ui').dataset.theme") == theme
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1'), name
        for target in [root, page.locator('dialog[open]')]:
            if not target.count():
                continue
            assert target.evaluate('e => e.scrollWidth <= e.clientWidth + 1'), name
            assert target.locator('button:visible').evaluate_all('''buttons => buttons.every(e =>
              e.scrollWidth <= e.clientWidth + 1 && (innerWidth > 640 || e.offsetHeight >= 44))'''), name
        if args.screenshots:
            page.evaluate('window.scrollTo(0, 0)')
            page.screenshot(path=args.screenshots / f'purchase-{width}-{theme}-{name}.png')

    def activate(control):
        if width < 1024:
            control.tap()
        else:
            control.press('Enter')

    page.goto(url)
    confirm = root.get_by_test_id('confirm-purchase')
    expect(confirm).to_be_disabled()
    if theme == 'light':
        expect(confirm).to_have_css('background-color', 'rgb(23, 23, 23)')
        expect(confirm).to_have_css('opacity', '1')
        expect(confirm).to_have_css('cursor', 'not-allowed')
        disabled_label = confirm.evaluate('e => getComputedStyle(e).color')
    else:
        expect(confirm).to_have_css('background-color', 'rgb(237, 237, 237)')
        expect(confirm).to_have_css('opacity', '0.55')
    large = root.get_by_test_id('quick-amount-3200')
    expect(large).to_contain_text('$3,200.00')
    page.evaluate('document.fonts.ready')
    first = root.get_by_test_id('quick-amount-10')
    expect(first.locator('.credit-parts')).to_have_text('基础 $10.00')
    bonus_color = 'rgb(22, 163, 74)' if theme == 'light' else 'rgb(74, 222, 128)'
    bonus = large.locator('.credit-parts .credit-bonus')
    expect(bonus).to_have_css('color', bonus_color)
    expect(bonus.locator('span')).to_have_css('color', bonus_color)
    expect(large.get_by_test_id('quick-amount-bonus-badge')).to_have_css('color', bonus_color)
    assert root.locator('.payment-help p').evaluate('''p => {
        const rect = p.getBoundingClientRect(), style = getComputedStyle(p)
        const grid = p.closest('.purchase').querySelector('.purchase-grid').getBoundingClientRect()
        const singleLine = rect.height <= parseFloat(style.lineHeight) + 1
        return Math.abs(rect.left - grid.left) < 1 && Math.abs(rect.right - grid.right) < 1
            && (grid.width > 520 || style.textAlign === 'justify')
            && (grid.width < 800 || singleLine) && p.scrollWidth <= p.clientWidth + 1
    }'''), 'Payment help must match the checkout width and fit on one line when space permits'
    assert large.locator('.credit-parts > span > span').evaluate_all('''amounts =>
        amounts.length === 2 && amounts.every(el => el.offsetHeight <= parseFloat(getComputedStyle(el).lineHeight) + 1)
    '''), 'A credited amount wrapped across lines'
    inspect('initial')
    activate(root.get_by_test_id('quick-amount-100'))
    expect(root.get_by_test_id('recharge-credited-row')).to_contain_text('$132.00')
    selected = root.get_by_test_id('quick-amount-100')
    expect(selected.locator('.credit-parts .credit-bonus')).to_have_css('color', bonus_color)
    expect(selected.locator('.credit-extra')).to_have_css('color', bonus_color)
    expect(root.get_by_test_id('recharge-bonus-row').locator('dd')).to_have_css('color', bonus_color)
    expect(root.get_by_test_id('quick-amount-500')).to_contain_text('$825.00')
    expect(confirm).to_be_enabled()
    if theme == 'light':
        expect(confirm).to_have_css('background-color', 'rgb(23, 23, 23)')
        expect(confirm).to_have_css('opacity', '1')
        expect(confirm).to_have_css('color', 'rgb(255, 255, 255)')
        assert disabled_label != 'rgb(255, 255, 255)', 'Disabled primary actions need a distinct label tone'
    expect(root.get_by_test_id('payment-method-grid').get_by_role('button').last).to_be_disabled()
    activate(root.get_by_role('button', name='微信支付'))
    expect(root.get_by_test_id('wechat-payment-hint')).to_have_count(0)
    expect(root.get_by_role('button', name='微信支付')).to_have_attribute('aria-pressed', 'true')
    expect(root.get_by_test_id('quick-amount-100')).to_have_attribute('aria-pressed', 'true')
    help_section = root.locator('.payment-help')
    expect(help_section.get_by_role('heading')).to_have_text('支付帮助')
    expect(help_section.get_by_role('button', name='查看订单')).to_have_count(0)
    expect(confirm).to_contain_text('101.00')
    expect(page.locator('.floating-support .support-toolbar')).to_be_visible()
    expect(root.locator('.summary dl')).to_contain_text('档位赠送+$20.00')
    expect(root.locator('.summary dl')).to_contain_text('活动赠送 (+10%)+$12.00')
    confirm.scroll_into_view_if_needed()
    assert confirm.evaluate('''e => {
        const r = e.getBoundingClientRect()
        return e.contains(document.elementFromPoint(r.x + r.width/2, r.y + r.height/2))
    }''')
    inspect('recharge')
    preview = root.get_by_role('button', name='支付帮助图片')
    preview.focus()
    preview.press('Enter')
    expect(page.get_by_role('dialog', name='支付帮助图片')).to_be_visible()
    page.keyboard.press('Escape')
    expect(preview).to_be_focused()
    root.get_by_role('radio', name='充值').press('ArrowRight')
    expect(root.locator('.plans .plan')).to_have_count(3)
    expect(root.locator('.subscriptions')).to_contain_text('已订阅分组')
    inspect('plans')
    activate(root.locator('.plan').first.get_by_role('button'))
    expect(confirm).to_contain_text('72.22')
    expect(root.locator('.plan')).to_contain_text('71.50')
    inspect('confirm')
    activate(root.get_by_role('button', name='取消'))
    expect(root.locator('.plans .plan')).to_have_count(3)
    page.goto(url + '?tab=subscription&group=1')
    dialog = page.locator('dialog[open]').filter(has=page.locator('.plan'))
    expect(dialog.locator('.plan')).to_have_count(2)
    inspect('renewal')
    activate(dialog.locator('.plan').last.get_by_role('button'))
    expect(dialog).to_have_count(0)
    expect(confirm).to_contain_text('143.00')
    page.evaluate('''() => localStorage.setItem('payment.recovery.current.23', JSON.stringify({orderId:2,
        amount:10, qrCode:'synthetic', expiresAt:new Date(Date.now()+600000).toISOString(), paymentType:'alipay',
        payUrl:'', clientSecret:'', outTradeNo:'DEMO'.repeat(14), payAmount:76.25, currency:'CNY', orderType:'balance',
        paymentMode:'qr', resumeToken:'', createdAt:Date.now()}))''')
    page.goto(url)
    expect(root.get_by_role('timer')).to_be_visible()
    page.wait_for_function('''() => {
      const c = document.querySelector('canvas.checkout-code')
      const d = c.getContext('2d').getImageData(0, 0, c.width, c.height).data
      return c.width === c.height && d.some((v, i) => i % 4 === 0 && v === 0) && d.some((v, i) => i % 4 === 0 && v === 255)
    }''')
    inspect('recovery')
    assert not errors, errors
    context.close()
    print(f'purchase {width} {theme} {palette} passed', flush=True)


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
