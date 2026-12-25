"""Exercise admin user forms with local responses only; reject unexpected writes."""
import argparse
import json
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright

from check_admin import ADMIN, mock_api
from check_public import intercept


USER = dict(id=88, email='desk@example.invalid', username='Desk', role='sub_admin', status='active',
            balance=40, concurrency=3, created_at='2026-12-03T10:00:00Z', subscriptions=[],
            allowed_groups=[1], restrict_public_groups=True, group_rates={1: 0.8})
SOURCE = dict(id=49, type='admin_balance', amount=26.125, refunded_amount=6, refundable_amount=20.125,
              rebate_amount=2.6125, rebate_status='known', refundable=True, used_at='2026-12-21T12:30:00Z',
              notes='Reference' * 6)
GROUPS = [
    dict(id=1, name='Alpha', platform='openai', is_exclusive=True, status='active', subscription_type='standard',
         rate_multiplier=1, description='Private workspace'),
    dict(id=2, name='Public Beta', platform='gemini', is_exclusive=False, status='active', subscription_type='standard',
         rate_multiplier=1.1, description='Public workspace', tag='Test', peak_rate_enabled=True,
         peak_start='10:00', peak_end='21:00', peak_rate_multiplier=1.2),
    dict(id=3, name='Exclusive-' + 'long-group-name-' * 3, platform='anthropic', is_exclusive=True,
         status='active', subscription_type='standard', rate_multiplier=1.5),
    dict(id=4, name='Monthly', platform='gemini', is_exclusive=True, status='active', subscription_type='subscription', rate_multiplier=1),
    dict(id=5, name='Disabled', platform='gemini', is_exclusive=True, status='inactive', subscription_type='standard', rate_multiplier=1),
]
FIXTURES = {
    '/admin/users': dict(items=[USER], total=1, pages=1, page=1, page_size=20),
    '/admin/users/88/attributes': [dict(attribute_id=44, value='keep')],
    '/admin/user-attributes': [dict(id=44, type='text', name='备注属性', required=False, enabled=True, key='memo')],
    '/admin/users/88/workbench-access': dict(commission=False, affiliate_leaderboard=False, user_support=True),
    '/admin/users/88/refundable-recharges': dict(items=[
        dict(SOURCE, id=48, refundable=False, rebate_status='pending'), SOURCE
    ], total=2, pages=1, page=1, page_size=15),
    '/admin/users/88/platform-quotas': dict(platform_quotas=[
        dict(platform='anthropic', daily_limit_usd=45, daily_usage_usd=12.5, weekly_usage_usd=17, monthly_usage_usd=32),
        dict(platform='future_' * 6, daily_limit_usd=0, monthly_limit_usd=312.5),
    ]),
    '/admin/users/88/balance-history': dict(items=[
        dict(id=201, type='checkin_reward', value=2, status='used', created_at='2026-12-20T10:00:00Z',
             used_at='2026-12-20T10:00:00Z', notes='check-in reward'),
        dict(id=202, type='empty_response', value=0.19, status='used', created_at='2026-12-21T10:00:00Z',
             used_at='2026-12-21T10:00:00Z', notes='empty response compensation for usage log #202'),
        dict(id=203, type='admin_balance', value=-1.25, status='used', created_at='2026-12-22T10:00:00Z',
             used_at='2026-12-22T10:00:00Z', notes='manual adjustment ' + 'reference' * 7),
        dict(id=204, type='subscription', value=30, validity_days=30, status='used', created_at='2026-12-23T10:00:00Z',
             used_at='2026-12-23T10:00:00Z', group=GROUPS[2]),
        *[dict(id=205+i, type='balance', value=1, created_at='2026-12-23T11:00:00Z') for i in range(11)],
    ], total=16, page=1, page_size=15, pages=2, total_recharged=42.5),
    '/admin/users/88/api-keys': dict(items=[
        dict(id=301, user_id=88, name='Desk key', key='sk-live-example-key-0123456789abcdef', status='active',
             group_id=1, created_at='2026-12-20T10:00:00Z', group=dict(id=1, name='Alpha', platform='openai',
             subscription_type='standard', rate_multiplier=1, peak_rate_enabled=False)),
        dict(id=302, user_id=88, name='long-key-name-' * 4, key='shortfixture', status='expired',
             group_id=None, created_at='2026-12-23T12:00:00Z'),
    ], total=2, page=1, page_size=20),
    '/admin/groups/all': GROUPS[:-1],
    '/admin/groups': dict(items=GROUPS, total=len(GROUPS), pages=1, page=1, page_size=1000),
}
READ_BATCH = {'/admin/dashboard/users-usage': dict(stats={}), '/admin/user-attributes/batch': dict(attributes={}),
              '/admin/users/platform-quotas/batch': dict(platform_quotas={})}


def check(browser, args, width, theme):
    height = 720 if width < 768 else 900
    ctx = browser.new_context(viewport=dict(width=width, height=height), has_touch=width < 1024,
                              reduced_motion='reduce' if theme == 'light' else 'no-preference',
                              locale='zh-CN', service_workers='block')
    errors = []

    def respond(route):
        req, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if req.resource_type == 'document':
            return intercept(route, args.port, dict(site_name='PassionAPI', registration_enabled=True))
        path = url.path.removeprefix('/api/v1')
        if req.method == 'POST' and path in READ_BATCH:
            return route.fulfill(json=dict(code=0, data=READ_BATCH[path]))
        if req.method != 'GET':
            errors.append((req.method, path))
            return route.abort()
        if path == '/admin/users/88/balance-history':
            query, ledger = parse_qs(url.query), FIXTURES[path]
            if query.get('type'):
                items = [r for r in ledger['items'] if r['type'] == query['type'][0]]
                return route.fulfill(json=dict(code=0, data=dict(ledger, items=items, total=len(items), pages=1)))
            if query.get('page') == ['2']:
                return route.fulfill(json=dict(code=0, data=dict(ledger, items=[dict(ledger['items'][0], id=216, value=9)], page=2)))
        if path in FIXTURES:
            return route.fulfill(json=dict(code=0, data=FIXTURES[path]))
        return mock_api(route, args.port)

    ctx.route('**/*', respond)
    ctx.add_init_script(f"""
        localStorage.setItem('auth_token', 'fixture-only');
        localStorage.setItem('auth_user', JSON.stringify({json.dumps(ADMIN)}));
        localStorage.setItem('theme', '{theme}');
        localStorage.setItem('user-hidden-columns', '["notes","subscriptions","usage","concurrency","balance_platform_quota","registration_ip","last_login_ip"]');
        localStorage.setItem('user-column-settings-version', '4');
        localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
    """)
    page = ctx.new_page()
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.set_default_timeout(6000)
    page.goto(f'http://127.0.0.1:{args.port}/admin/users')
    try:
        expect(page.locator('.action-menu-trigger:visible').first).to_be_visible(timeout=18000)
    except AssertionError:
        print(page.url, errors, page.locator('body').inner_text()[:400])
        raise
    expect(page.locator('html')).to_have_attribute('data-theme', theme)
    panel = page.locator('.modal-content.p-form-panel:visible')
    close = panel.locator('.modal-header button')

    def inspect(name, normal=True):
        expect(panel).to_be_visible()
        expect(page.locator('.modal-overlay.modal-enter-active')).to_have_count(0)
        metrics = panel.evaluate('''el => {
          const rect = el.getBoundingClientRect(), style = getComputedStyle(el);
          const title = getComputedStyle(el.querySelector('.modal-title'));
          const footer = el.querySelector('.modal-footer:not(:has(.p-pagination))'), buttons = footer ? [...footer.querySelectorAll('button')] : [];
          const [first,last] = buttons.map(b=>b.getBoundingClientRect());
          return {width:rect.width, bottom:rect.bottom, radius:style.borderTopLeftRadius, color:style.backgroundColor,
            header:el.querySelector('.modal-header').offsetHeight,
            title:[title.fontSize,title.lineHeight], spaced:buttons.length < 2 || first.right < last.left && first.left-rect.left <= 13 && rect.right-last.right <= 13,
            overflow:[...el.querySelectorAll('.modal-body, .modal-footer, form, .quota-table, .quota-field, .p-field, .p-amount-lines, .p-form-row, .p-form-pair, .p-form-divider, .p-record-row, .member-identity, .key-option, .group-rate')]
              .filter(x=>x.scrollWidth>x.clientWidth+1).map(x=>x.className),
            sizes:buttons.map(b=>b.offsetHeight), footer:footer?.offsetHeight || 0,
            summary:footer?.querySelector('.p-amount-lines')?.offsetHeight || 0};
        }''')
        assert not metrics['overflow'] and metrics['spaced'], (name, metrics)
        assert metrics['radius'] == '12px' and metrics['title'] == ['20px', '26px'], metrics
        assert metrics['header'] == 46, metrics
        assert metrics['color'] == ('rgb(0, 0, 0)' if theme == 'dark' else 'rgb(255, 255, 255)'), metrics
        if width < 640:
            assert metrics['width'] == width and metrics['bottom'] == height, metrics
        elif normal:
            assert metrics['width'] == 540, metrics
        if metrics['sizes']:
            assert min(metrics['sizes']) >= (44 if width < 1024 else 32), metrics
        if width >= 1024 and metrics['footer']:
            assert metrics['footer'] == 56 + (8 + metrics['summary'] if metrics['summary'] else 0), metrics
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'{name}-{width}-{theme}.png', animations='disabled')

    opener = page.get_by_role('button', name='创建用户', exact=True).first
    opener.click()
    inspect('create')
    expect(close).to_be_focused()
    page.keyboard.press('Shift+Tab')
    expect(panel.locator('button[type=submit]')).to_be_focused()
    page.keyboard.press('Tab')
    expect(close).to_be_focused()
    email = panel.locator('input[type=email]')
    email.fill('example@example.invalid')
    combo = panel.get_by_role('combobox')
    combo.click()
    expect(panel.get_by_role('option')).to_have_count(3)
    page.keyboard.press('Escape')
    expect(combo).to_have_attribute('aria-expanded', 'false')
    expect(email).to_have_value('example@example.invalid')
    if width < 640:
        page.set_viewport_size(dict(width=width, height=290))
        panel.locator('button[type=submit]').scroll_into_view_if_needed()
        expect(panel.locator('button[type=submit]')).to_be_in_viewport()
        page.set_viewport_size(dict(width=width, height=height))
        expect(email).to_have_value('example@example.invalid')
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()
    expect(opener).to_be_focused()

    page.locator('.p-data-table').get_by_role('button', name='编辑', exact=True).first.click()
    expect(panel.get_by_label('备注属性')).to_have_value('keep')
    expect(panel.locator('[data-test=workbench-access-user_support]')).to_be_checked()
    inspect('edit')
    panel.get_by_role('button', name='生成随机密码').click()
    expect(panel.get_by_role('button', name='复制密码')).to_be_enabled()
    role = panel.get_by_role('combobox')
    role.click()
    expect(panel.get_by_role('option')).to_have_count(3)
    assert panel.get_by_role('option').first.bounding_box()['height'] >= (44 if width < 1024 else 36)
    page.keyboard.press('Escape')
    expect(role).to_be_focused()
    panel.locator('[data-test=workbench-access-commission]').check()
    expect(panel.locator('[data-test=support-access-save]')).to_be_enabled()
    panel.get_by_label('备注属性').scroll_into_view_if_needed()
    inspect('permissions')
    close.click()
    expect(panel).to_be_hidden()

    trigger = page.locator('.action-menu-trigger:visible').first
    menu = page.get_by_role('menu', name='更多', exact=True)
    trigger.focus()
    trigger.press('ArrowUp')
    expect(menu.get_by_role('menuitem').last).to_be_focused()
    expect(menu).to_have_attribute('data-keyboard', 'true')
    page.keyboard.press('Home')
    expect(menu.get_by_role('menuitem').first).to_be_focused()
    page.keyboard.press('Escape')
    expect(trigger).to_be_focused()
    expect(menu).to_be_hidden()

    def open_action(label):
        trigger.tap() if width < 1024 else trigger.click()
        expect(menu).to_be_in_viewport(ratio=0.99)
        expect(menu).to_have_attribute('data-keyboard', 'false')
        expect(menu.get_by_role('menuitem')).to_have_count(7)
        action = menu.get_by_role('menuitem', name=label, exact=True)
        assert action.bounding_box()['height'] >= (44 if width < 1024 else 32)
        if label == 'API密钥' and args.screenshots:
            page.screenshot(path=args.screenshots / f'actions-{width}-{theme}.png')
        action.tap() if width < 1024 else action.click()
        expect(menu).to_be_hidden()

    open_action('API密钥')
    expect(panel.locator('.p-record-row')).to_have_count(2)
    combo = panel.get_by_role('combobox').first
    expect(combo).to_have_value('Alpha')
    expect(panel).not_to_contain_text('shortfixture')
    inspect('api-keys', normal=False)
    combo.tap() if width < 1024 else combo.click()
    combo.fill('Beta')
    expect(panel.get_by_role('option')).to_have_count(1)
    expect(panel.get_by_role('option')).to_contain_text('Public workspace')
    popup = panel.locator('.p-options[data-open=true]')
    expect(popup).to_be_in_viewport(ratio=0.99)
    bounds = popup.bounding_box()
    assert bounds['x'] >= 7 and bounds['x'] + bounds['width'] <= width - 7, bounds
    inspect('key-search', normal=False)
    page.keyboard.press('Escape')
    expect(combo).to_be_focused()
    expect(combo).to_have_value('Alpha')
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()

    open_action('分组')
    expect(panel.locator('.p-record-row')).to_have_count(3)
    expect(panel.locator('[data-test=restrict-public]')).to_be_checked()
    inspect('allowed-groups', normal=False)
    rate = panel.locator('#group-custom-rate-1')
    expect(rate).to_have_value('0.8')
    rate.fill('0')
    save = panel.locator('footer [data-variant=primary]')
    expect(save).to_be_disabled()
    expect(rate).to_have_attribute('aria-invalid', 'true')
    rate.fill('')
    expect(save).to_be_enabled()
    panel.locator('[data-test=restrict-public]').uncheck()
    expect(panel.get_by_role('checkbox', name='Public Beta')).to_have_count(0)
    expect(save).to_be_in_viewport()
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()

    open_action('充值记录')
    expect(panel.locator('.ledger-entry')).to_have_count(15)
    expect(panel.locator('.ledger-entry').first).to_contain_text('签到奖励')
    expect(panel).to_contain_text('用量记录 #202')
    inspect('balance-history', normal=False)
    panel.get_by_role('button', name='下一页').click()
    expect(panel.locator('.ledger-value').first).to_contain_text('+$9.00')
    panel.get_by_role('combobox').click()
    panel.get_by_role('option', name='空响应补偿').click()
    expect(panel.locator('.ledger-value').first).to_contain_text('+$0.19')
    expect(panel.locator('.p-pagination')).to_have_count(0)
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()

    details = page.locator('[data-mobile-table-row] details:not([open]) > summary:visible')
    if details.count():
        details.first.click()
    page.locator('.p-data-table').get_by_text('专属', exact=True).first.click()
    page.locator('.p-data-table').get_by_role('button', name='Alpha', exact=True).first.click()
    panel.get_by_role('combobox').click()
    expect(panel.get_by_role('option')).to_have_count(1)
    panel.get_by_role('option').click()
    expect(panel.locator('.replacement-preview')).to_contain_text('Exclusive-')
    inspect('replace-group', normal=False)
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()

    open_action('充值')
    panel.locator('#balance-amount').fill('0.00125')
    expect(panel.locator('dd').last).to_have_text('$40.00125')
    inspect('deposit', normal=False)
    close.click()
    expect(panel).to_be_hidden()

    open_action('退款')
    expect(panel.locator('button[type=submit]')).to_be_disabled()
    picker = panel.locator('#refund-recharge')
    picker.click()
    expect(panel.get_by_role('option').first).to_have_attribute('aria-disabled', 'true')
    expect(panel.get_by_role('option').last).to_be_in_viewport()
    inspect('sources', normal=False)
    page.keyboard.press('Enter')
    expect(picker).to_contain_text('#49')
    panel.get_by_test_id('refund-all').click()
    expect(panel.locator('#balance-amount')).to_have_value('20.125')
    expect(panel.locator('dd').last).to_have_text('$19.875')
    expect(panel.locator('footer dd')).to_be_in_viewport()
    expect(panel.locator('button[type=submit]')).to_be_enabled()
    panel.locator('#balance-notes').scroll_into_view_if_needed()
    inspect('refund', normal=False)
    right_edges = panel.locator('dd').evaluate_all('(els) => els.map(x=>x.getBoundingClientRect().right)')
    assert len(right_edges) == 6 and max(right_edges) - min(right_edges) < 1, right_edges
    panel.locator('#balance-amount').fill('21')
    expect(panel.locator('button[type=submit]')).to_be_disabled()
    close.click()
    expect(panel).to_be_hidden()

    open_action('平台限额')
    fields = panel.locator('tbody input')
    expect(fields.first).to_have_value('45')
    inspect('quota', normal=False)
    fields.first.fill('21.5')
    reset = panel.locator('[data-quota-reset]').first
    reset.click()
    expect(page.locator('[data-confirm-cancel]')).to_be_focused()
    page.keyboard.press('Escape')
    expect(page.locator('.p-confirm-dialog[open]')).to_have_count(0)
    expect(reset).to_be_focused()
    expect(fields.first).to_have_value('21.5')
    fields.last.scroll_into_view_if_needed()
    expect(panel.locator('[data-quota-save]')).to_be_in_viewport()
    expect(close).to_be_in_viewport()
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()

    page.locator('.p-data-table tbody input[type=checkbox]:visible, .p-data-table [data-mobile-table-row] input[type=checkbox]:visible').first.check()
    page.locator('[data-test=bulk-edit-limits]').click()
    panel.locator('[data-test=enable-rpm-limit]').click()
    panel.locator('[data-test=rpm-limit-input]').fill('0')
    inspect('batch')
    panel.locator('[data-test=submit]').click()
    page.locator('[data-confirm-cancel]').click()
    expect(panel.locator('[data-test=rpm-limit-input]')).to_have_value('0')
    close.click()
    expect(panel).to_be_hidden()
    assert not errors, errors
    ctx.close()
    print(f'user forms {width} {theme} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--width', type=int)
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--chrome', default='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
    args = parser.parse_args()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as pw:
        browser = pw.chromium.launch(executable_path=args.chrome)
        for width in ([args.width] if args.width else [320, 1440, 390, 768, 1024, 1280]):
            for mode in ('light', 'dark'):
                check(browser, args, width, mode)
        browser.close()
