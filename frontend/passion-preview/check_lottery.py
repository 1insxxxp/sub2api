"""Verify lottery surfaces with isolated synthetic draws, grants and inventory."""

import argparse
import json
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright

from check_admin import ADMIN, mock_api
from check_operations import MOCKS
from check_public import intercept


ACTIVITY = dict(id=1, name='签到幸运抽奖', description='连续签到获得抽奖机会，奖品自动发放。', status='active', attempt_mode='daily', attempt_limit=0)
PRIZES = [dict(id=1, activity_id=1, name='账户余额奖励', description='奖励会自动加入账户余额。', type='balance', weight=3, balance_amount=1.25, enabled=True, sort_order=0, available_item_count=0),
          dict(id=2, activity_id=1, name='长名称兑换奖励 ' * 4, description='用于验证长名称和兑换内容的换行。', type='product', weight=1, balance_amount=None, enabled=True, sort_order=1, available_item_count=2),
          dict(id=3, activity_id=1, name='下一期奖品', description='奖品准备中。', type='product', weight=1, balance_amount=None, enabled=False, sort_order=2, available_item_count=0)]
DRAW = dict(id=7, prize_id=2, prize_name=PRIZES[1]['name'], prize_type='product', product_content='FIXTURE-' + 'code-content-' * 9, attempt_source='wallet', created_at='2026-12-21T00:00:00Z')
RECORD = dict(DRAW, user_id=11, user_email='long-fixture-address-for-wrapping@example.invalid', user_deleted=False)
BALANCE = dict(user_id=11, user_email=RECORD['user_email'], user_name='测试用户', user_status='active', total_remaining=3, reward_remaining=3, activity_remaining=0)


def check(browser, args, width, theme):
    palette = {320: 'teal', 768: 'coral', 1024: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=960), has_touch=width < 1024, locale='zh-CN', reduced_motion='reduce', service_workers='block')
    errors, mutations, queries = [], [], []
    failures = {'/lottery/state', '/admin/lottery/config', '/admin/lottery/attempts', '/admin/lottery/draws', '/admin/lottery/prizes/2/items'}
    requests = dict(draw=0, grant=0)

    def respond(route):
        request, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        settings = dict(MOCKS['/settings/public'], lottery_enabled=True)
        if request.resource_type == 'document':
            return intercept(route, args.port, settings)
        if not url.path.startswith('/api/'):
            return route.continue_()
        path = url.path.removeprefix('/api/v1')
        if path == '/settings/public':
            return route.fulfill(json=dict(code=0, data=settings))
        if path in failures:
            failures.remove(path)
            return route.fulfill(status=400, json=dict(code=400, message='Fixture retry'))
        query = parse_qs(url.query)
        def success(data):
            return route.fulfill(json=dict(code=0, data=data))
        if request.method == 'GET':
            if path == '/lottery/state':
                return success(dict(activity=ACTIVITY, prizes=PRIZES, attempts_used=0, attempts_remaining=3, reward_attempts_remaining=3))
            if path == '/lottery/history':
                return success(dict(items=[DRAW], total=11, page=int(query.get('page', [1])[0]), page_size=10, pages=2))
            if path == '/admin/lottery/config':
                return success(dict(activity=ACTIVITY, prizes=PRIZES))
            if path == '/admin/lottery/attempts':
                return success(dict(items=[BALANCE], total=1, page=1, page_size=10, pages=1))
            if path == '/admin/lottery/draws':
                queries.append(query)
                return success(dict(items=[RECORD], total=11, page=int(query.get('page', [1])[0]), page_size=10, pages=2))
            if path == '/admin/lottery/prizes/2/items':
                return success([dict(id=22, prize_id=2, content='FIXTURE-INVENTORY-' * 8, status='available')])
            if path in MOCKS:
                return success(MOCKS[path])
            return mock_api(route, args.port)
        payload = request.post_data_json if request.post_data else None
        mutations.append((path, payload))
        if path == '/lottery/draw':
            requests['draw'] += 1
            assert payload['attempt_key']
            return success(dict(draw=DRAW, attempts_used=1, attempts_remaining=2, reward_attempts_remaining=2))
        if path == '/admin/lottery/attempts/preview':
            return success(dict(count=12))
        if path == '/admin/lottery/attempts/grant':
            requests['grant'] += 1
            assert payload['target'] == 'active' and payload['active_days'] == 30 and payload['amount'] == 2
            assert payload['request_key'] == request.headers.get('idempotency-key')
            return success(dict(affected=12, total_granted=24))
        if path == '/admin/lottery/prizes':
            assert payload['balance_amount'] == 1.25
            return success(dict(PRIZES[0], id=4, name=payload['name']))
        errors.append('Unexpected mutation ' + path)
        return route.abort()

    context.route('**/*', respond)
    context.add_init_script(f"""
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', JSON.stringify({json.dumps(ADMIN)}));
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('sub2api_locale', 'zh');
      localStorage.setItem('passion-ui.appearance.v1', JSON.stringify({{palette:'{palette}'}}));
      localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
      localStorage.setItem('user_guide_19_user_v4_interactive', 'true');
    """)
    page = context.new_page()
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.set_default_timeout(10000)
    page.goto(f'http://127.0.0.1:{args.port}/lottery')
    panel = page.locator('.lottery-page')
    panel.locator('.p-error-state button').click()
    expect(panel).to_have_attribute('data-theme', theme)
    expect(panel).to_have_attribute('data-palette', palette)
    expect(panel.locator('.lottery-prize-card')).to_have_count(3)
    expect(panel.locator('[data-testid=lottery-slot-reel]')).to_have_count(3)
    for reel in panel.locator('[data-testid=lottery-slot-reel]').all():
        assert reel.bounding_box()['width'] > 45
    draw = panel.locator('.lottery-draw-button')
    draw.click()
    result = panel.locator('dialog[open]')
    expect(result).to_contain_text(DRAW['product_content'])
    assert requests['draw'] == 1
    result.get_by_role('button', name='复制', exact=True).click()
    expect(result).to_contain_text('已复制')
    result.get_by_role('button', name='关闭', exact=True).last.focus()
    page.keyboard.press('Tab')
    expect(result.get_by_role('button', name='关闭', exact=True).first).to_be_focused()
    page.keyboard.press('Escape')
    if result.is_visible():
        page.keyboard.press('Escape')
    expect(draw).to_be_focused()
    expect(panel.locator('.lottery-overview .p-stat')).to_contain_text('2')
    panel.locator('.p-pagination').get_by_role('button', name='下一页').click()
    expect(panel.locator('.p-pagination [aria-current]')).to_contain_text('2')
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth')
    if args.screenshots:
        page.evaluate('window.scrollTo(0,0)')
        page.screenshot(path=args.screenshots / f'lottery-user-{width}-{theme}.png', full_page=True, animations='disabled')

    page.goto(f'http://127.0.0.1:{args.port}/admin/lottery')
    panel = page.locator('.admin-lottery-page')
    panel.locator('.p-error-state button').first.click()
    balances = panel.locator('[data-test=lottery-attempt-balances]')
    balances.locator('.p-error-state button').click()
    records = panel.locator('[data-test=lottery-draw-records]')
    records.locator('.p-error-state button').click()
    expect(panel).to_have_attribute('data-theme', theme)
    panel.locator('.lottery-grant-target label').nth(2).click()
    expect(panel.locator('[data-test=lottery-grant-preview]')).to_contain_text('12')
    active = panel.locator('[data-test=lottery-grant-active-days]')
    active.click()
    panel.get_by_role('option', name='最近 30 天有调用', exact=True).click()
    panel.locator('[data-test=lottery-grant-amount]').fill('2')
    panel.locator('[data-test=lottery-grant-submit]').click()
    expect(panel.locator('[data-test=lottery-grant-result]')).to_contain_text('24')
    assert requests['grant'] == 1
    panel.get_by_role('button', name='添加奖品', exact=True).click()
    dialog = panel.locator('dialog[open]')
    dialog.locator('[data-test=lottery-prize-name]').fill('测试余额奖品')
    dialog.locator('[data-test=lottery-prize-balance-amount]').fill('1.25')
    dialog.locator('[data-test=lottery-save-prize]').click()
    expect(dialog).to_have_count(0)
    prize = panel.locator('.lottery-admin-prize').nth(1)
    prize.get_by_role('button', name='兑换码/产品库存', exact=True).click()
    prize.locator('.p-error-state button').click()
    expect(prize.locator('.lottery-inventory-list')).to_contain_text('FIXTURE-INVENTORY')
    prize.locator('input[type=checkbox]').check()
    expect(prize.get_by_role('button', name='删除选中 (1)', exact=True)).to_be_visible()
    records.locator('.lottery-record-mode label').nth(1).click()
    records.locator('[data-test=lottery-draw-user-filter]').fill('11')
    records.locator('[data-test=lottery-draw-prize-filter]').click()
    records.get_by_role('option', name='自定义产品', exact=True).click()
    records.locator('[data-test=lottery-draw-apply-filters]').click()
    expect(records.locator('.lottery-mobile-records' if width <= 760 else '.lottery-desktop-table')).to_be_visible()
    page.wait_for_function("document.querySelector('[data-test=lottery-draw-apply-filters]') !== null")
    assert any(query.get('user_id') == ['11'] and query.get('prize_type') == ['product'] and query.get('winners_only') == ['true'] for query in queries), queries
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), width
    assert panel.locator('input:not([type=radio]):not([type=checkbox]), .p-select-trigger').evaluate_all('''nodes => nodes.filter(n => n.getClientRects().length).every(n => {
      const r=n.getBoundingClientRect(); return r.left>=0 && r.right<=innerWidth+1;
    })''')
    if args.screenshots:
        page.evaluate('window.scrollTo(0,0)')
        page.screenshot(path=args.screenshots / f'lottery-admin-{width}-{theme}.png', full_page=True, animations='disabled')
    assert not errors, errors
    context.close()
    print('lottery', width, theme, 'passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=4317)
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1280, 1440])
    parser.add_argument('--themes', nargs='+', default=['light', 'dark'])
    parser.add_argument('--screenshots', type=Path)
    args = parser.parse_args()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
        for width in args.widths:
            for theme in args.themes:
                check(browser, args, width, theme)
        browser.close()

