"""Exercise admin user forms with local responses only; reject unexpected writes."""
import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_admin import ADMIN, mock_api
from check_public import intercept


USER = dict(id=88, email='desk@example.invalid', username='Desk', role='sub_admin', status='active',
            balance=40, concurrency=3, created_at='2026-12-03T10:00:00Z', subscriptions=[])
SOURCE = dict(id=49, type='admin_balance', amount=26.125, refunded_amount=6, refundable_amount=20.125,
              rebate_amount=2.6125, rebate_status='known', refundable=True, used_at='2026-12-21T12:30:00Z',
              notes='Reference' * 6)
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
        if path in FIXTURES:
            return route.fulfill(json=dict(code=0, data=FIXTURES[path]))
        return mock_api(route, args.port)

    ctx.route('**/*', respond)
    ctx.add_init_script(f"""
        localStorage.setItem('auth_token', 'fixture-only');
        localStorage.setItem('auth_user', JSON.stringify({json.dumps(ADMIN)}));
        localStorage.setItem('theme', '{theme}');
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
          const footer = el.querySelector('.modal-footer'), buttons = [...footer.querySelectorAll('button')];
          const [first,last] = buttons.map(b=>b.getBoundingClientRect());
          return {width:rect.width, bottom:rect.bottom, radius:style.borderTopLeftRadius, color:style.backgroundColor,
            header:el.querySelector('.modal-header').offsetHeight,
            title:[title.fontSize,title.lineHeight], spaced:first.right < last.left && first.left-rect.left <= 13 && rect.right-last.right <= 13,
            overflow:[...el.querySelectorAll('.modal-body, .modal-footer, form, .quota-table, .quota-field, .p-field, .p-amount-lines, .p-form-row, .p-form-pair, .p-form-divider')]
              .filter(x=>x.scrollWidth>x.clientWidth+1).map(x=>x.className),
            sizes:buttons.map(b=>b.offsetHeight), footer:footer.offsetHeight,
            summary:footer.querySelector('.p-amount-lines')?.offsetHeight || 0};
        }''')
        assert not metrics['overflow'] and metrics['spaced'], (name, metrics)
        assert metrics['radius'] == '12px' and metrics['title'] == ['20px', '26px'], metrics
        assert metrics['header'] == 46, metrics
        assert metrics['color'] == ('rgb(0, 0, 0)' if theme == 'dark' else 'rgb(255, 255, 255)'), metrics
        if width < 640:
            assert metrics['width'] == width and metrics['bottom'] == height, metrics
        elif normal:
            assert metrics['width'] == 540, metrics
        assert min(metrics['sizes']) >= (44 if width < 1024 else 32), metrics
        if width >= 1024:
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

    def open_action(label):
        page.locator('.action-menu-trigger:visible').first.click()
        page.locator('.action-menu-content').get_by_role('button', name=label, exact=True).click()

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
