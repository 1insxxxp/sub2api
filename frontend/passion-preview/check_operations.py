"""Exercise admin list routes with local, non-persistent fixtures."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_admin import ADMIN, GROUP, USER, mock_api
from check_public import intercept


ROUTES = ['announcements', 'audit-logs', 'channels/monitor', 'channels/pricing', 'checkins', 'groups', 'orders/plans', 'promo-codes', 'proxies', 'redeem', 'subscriptions', 'users']
NOW = '2026-12-21T10:00:00Z'


def paged(*rows):
    return dict(items=rows, total=len(rows), page=1, page_size=20, pages=1)


MOCKS = {
    '/settings/public': dict(site_name='PassionAPI', payment_enabled=True, registration_enabled=True,
                             channel_monitor_enabled=True, subscription_enabled=True),
    '/admin/payment/config': dict(enabled=True),
    '/admin/payment/plans': [dict(id=1, group_id=12, name='Gemini Pro', price=25, currency='USD',
                                  validity_days=30, features=[], for_sale=True)],
    '/admin/announcements': paged(dict(id=1, title='系统维护通知', content='示例', status='active',
                                      notify_mode='silent', created_at=NOW)),
    '/admin/audit-logs': paged(dict(id=6, actor_id=19, actor_email=ADMIN['email'], method='GET',
                                   status_code=200, path='/example', created_at=NOW, latency_ms=30)),
    '/admin/channel-monitors': paged(), '/admin/channels': paged(),
    '/admin/channel-monitor-v2/config': dict(enabled=True, platforms=[], group_ids=[], health_thresholds={},
                                             ignored_error_categories=[], refresh_interval_seconds=60),
    '/admin/checkins/risk/reviews': paged(),
    '/admin/checkins/config': dict(
        enabled=True, min_total_usage_usd=5, min_total_recharge_usd=20, min_daily_usage_count=5,
        min_daily_usage_bypass_weekdays=[6, 7], whitelist=['checkin@example.invalid'],
        tiers=[dict(amount=0.1, probability=50, sort_order=1),
               dict(amount=0.5, probability=40, sort_order=2),
               dict(amount=1, probability=10, sort_order=3)],
        streak_enabled=True, streak_rules=[dict(day=7, lottery_attempts=1), dict(day=30, lottery_attempts=3)],
        usage_rebate_enabled=True, usage_rebate_rate_percent=8, usage_rebate_cap=8, total_reward_cap=10,
        probability_total=100, preview=dict(min_reward=0.1, max_reward=1, average_reward=0.35)),
    '/admin/checkins/stats': dict(today_count=12, today_reward_total=8.5, seven_day_count=120,
                                 seven_day_reward_total=85, thirty_day_count=480, thirty_day_reward_total=340,
                                 active_blacklist_count=1, current_checkin_day='2026-12-21'),
    '/admin/checkins/records': paged(dict(
        id=7, user_id=USER['id'], user_email=USER['email'], username='Example', checkin_date='2026-12-21',
        reward_amount=1.5, base_reward_amount=0.5, previous_day_usage_amount=10, usage_rebate_amount=0.8,
        bonus_reward_amount=0.2, lottery_attempts_reward=1, reward_cap_adjustment=0, total_reward_amount=1.5,
        balance_before=10, balance_after=11.5, created_at=NOW)),
    '/admin/checkins/blacklist': paged(),
    '/admin/checkins/campaigns': [], '/admin/checkins/risk': {},
    '/admin/groups': paged(dict(GROUP, account_count=0, created_at=NOW, subscription_type='standard')),
    '/admin/groups/all': [GROUP],
    '/admin/proxies': paged(dict(id=3, name='本地示例', protocol='http', host='example.invalid', port=8080,
                                 status='active', account_count=0, created_at=NOW)),
    '/admin/redeem-codes': paged(dict(id=4, code='EXAMPLE-ONLY', value=25, type='balance',
                                      status='unused', created_at=NOW)),
    '/admin/promo-codes': paged(dict(id=4, code='DEMO', bonus_amount=3, max_uses=20, used_count=2,
                                     status='active', created_at=NOW)),
    '/admin/subscriptions': paged(dict(
        id=10, user_id=USER['id'], user=USER, group_id=GROUP['id'],
        group=dict(GROUP, daily_limit_usd=None, weekly_limit_usd=None, monthly_limit_usd=None),
        starts_at=NOW, expires_at='2099-12-21T10:00:00Z', status='active',
        daily_usage_usd=0, weekly_usage_usd=0, monthly_usage_usd=0, created_at=NOW, updated_at=NOW)),
    '/admin/users': paged(dict(USER, created_at=NOW, concurrency=2, allowed_groups=[12])),
}


def check(browser, args, width, mode):
    palette = {320: 'teal', 768: 'coral', 1024: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=900), has_touch=width < 1024,
                                  locale='zh-CN', reduced_motion='reduce', color_scheme=mode, service_workers='block')
    errors, paths = [], []

    def respond(route):
        url = urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if route.request.resource_type == 'document':
            return intercept(route, args.port, MOCKS['/settings/public'])
        if url.path.startswith('/api/'):
            path = url.path.removeprefix('/api/v1')
            paths.append(path)
            if route.request.method != 'GET':
                errors.append(('Unexpected write', path, route.request.method))
                return route.abort()
            if path in MOCKS and route.request.method == 'GET':
                return route.fulfill(json=dict(code=0, data=MOCKS[path]))
        return mock_api(route, args.port)

    context.route('**/*', respond)
    context.add_init_script(f"""
        localStorage.setItem('auth_token', 'fixture-only');
        localStorage.setItem('auth_user', JSON.stringify({json.dumps(ADMIN)}));
        localStorage.setItem('theme', '{mode}');
        localStorage.setItem('passion-ui.appearance.v1', '{json.dumps(dict(palette=palette))}');
        localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
    """)
    page = context.new_page()
    page.set_default_timeout(5000)
    page.on('pageerror', lambda error: errors.append(error.stack[:320]))
    failures = []
    for slug in args.routes:
        paths.clear()
        errors.clear()
        page.goto(f'http://127.0.0.1:{args.port}/admin/{slug}')
        root = page.locator('.app-shell-content .admin-operations').first
        try:
            expect(root).to_be_visible(timeout=8000)
            expect(page.locator('html')).to_have_attribute('data-palette', palette)
            expect(page.locator('html')).to_have_attribute('data-theme', mode)
            if slug == 'users':
                search = root.locator('.p-query').get_by_role('searchbox')
                expect(search).to_be_visible()
                search.fill('sample-user')
                with page.expect_request(lambda req: '/admin/users?' in req.url and 'search=sample-user' in req.url):
                    search.press('Enter')
                with page.expect_request(lambda req: '/admin/users?' in req.url and 'search=' not in req.url):
                    root.locator('.p-query-clear').click()
                expect(search).to_have_value('')
                expect(search).to_be_focused()
                if width < 1024:
                    sort = root.locator('.users-mobile-sort-trigger')
                    expect(sort).to_be_visible()
                    sort.tap()
                    expect(root.locator('.users-mobile-sort-menu')).to_be_visible()
                    sort.tap()
                    sizes = root.locator('.users-list-actions button:visible').evaluate_all('els => els.map(el => [el.offsetWidth, el.offsetHeight])')
                    assert len(sizes) >= 5 and all(min(size) >= 44 for size in sizes), sizes
            if slug == 'audit-logs':
                search = root.locator('.p-query').get_by_role('searchbox')
                search.fill('route-probe')
                with page.expect_request(lambda req: '/admin/audit-logs?' in req.url and 'q=route-probe' in req.url):
                    search.press('Enter')
                if width < 1024:
                    audit_filter_toggle = root.locator('[data-test="admin-filter-toggle"]')
                    expect(audit_filter_toggle).to_have_attribute('aria-expanded', 'false')
                    if args.screenshots:
                        page.screenshot(path=args.screenshots / f'audit-filters-collapsed-{width}-{mode}.png', animations='disabled')
                    audit_filter_toggle.tap()
                    expect(root.locator('[data-test="admin-filter-panel"]')).to_be_visible()
                actor_email = root.get_by_label('操作者邮箱')
                actor_email.fill('audit@example.invalid')
                with page.expect_request(lambda req: '/admin/audit-logs?' in req.url and 'actor_email=audit%40example.invalid' in req.url):
                    actor_email.press('Enter')
                method = root.get_by_role('combobox', name='请求方法')
                method.click()
                with page.expect_request(lambda req: '/admin/audit-logs?' in req.url and 'method=POST' in req.url):
                    root.get_by_role('option', name='POST', exact=True).click()
                range_selector = root.get_by_role('combobox', name='时间范围')
                range_selector.click()
                root.get_by_role('option', name='自定义', exact=True).click()
                custom_range = page.get_by_role('dialog')
                expect(custom_range).to_be_visible()
                custom_range.get_by_role('button', name='取消', exact=True).click()
                expect(custom_range).to_be_hidden()
                if width < 1024:
                    expect(audit_filter_toggle).to_contain_text('2')
                assert root.evaluate('el => el.scrollWidth <= el.clientWidth + 2'), 'Audit filter overflow'
            if slug == 'checkins':
                records = root.locator('[data-test="checkin-records-section"]')
                if width < 1024:
                    checkin_filter_toggle = records.locator('[data-test="admin-filter-toggle"]')
                    expect(checkin_filter_toggle).to_have_attribute('aria-expanded', 'false')
                    checkin_filter_toggle.tap()
                    expect(records.locator('[data-test="admin-filter-panel"]')).to_be_visible()
                search = records.locator('.p-query').get_by_role('searchbox')
                search.fill('alice@example.invalid')
                with page.expect_request(lambda req: '/admin/checkins/records?' in req.url and 'search=alice%40example.invalid' in req.url):
                    search.press('Enter')
                date = records.locator('input[type="date"]')
                date.fill('2026-12-20')
                with page.expect_request(lambda req: '/admin/checkins/records?' in req.url and 'date=2026-12-20' in req.url):
                    date.dispatch_event('change')
                if width < 1024:
                    expect(checkin_filter_toggle).to_contain_text('1')
            if slug == 'channels/monitor':
                tabs = root.get_by_role('tab')
                tabs.first.click()
                expect(tabs.first).to_have_attribute('aria-selected', 'true')
                switch = root.get_by_role('switch').first
                expect(switch).to_have_accessible_name('启用 V2 汇总')
                switch.press('Space')
                expect(switch).to_have_attribute('aria-checked', 'false')
                switch.press('Space')
                expect(switch).to_have_attribute('aria-checked', 'true')
                interval = root.get_by_role('radio')
                interval.first.press('ArrowRight')
                expect(interval.nth(1)).to_be_checked()
                interval.nth(1).press('ArrowLeft')
                expect(interval.first).to_be_checked()
                if args.screenshots:
                    page.screenshot(path=args.screenshots / f'monitor-settings-{width}-{mode}.png')
                tabs.first.press('ArrowRight')
                expect(tabs.nth(1)).to_be_focused()
                expect(tabs.nth(1)).to_have_attribute('aria-selected', 'true')
            if slug == 'checkins':
                expect(root.locator('.checkins-grid-panel input')).to_have_count(6)
                expect(root.locator('.checkins-streak-card')).to_have_count(2)
                surfaces = root.locator('.checkins-stat-card, .checkins-summary-strip, .checkins-grid-panel, .checkins-streak-card')
                assert surfaces.evaluate_all('els => els.every(el => getComputedStyle(el).backgroundImage === "none" && getComputedStyle(el).boxShadow === "none")'), 'Decorative check-in surface'
                rows = root.locator('.checkins-grid-panel > div')
                assert rows.evaluate_all('els => els.every(el => el.scrollWidth <= el.clientWidth + 1)'), 'Reward row overflow'
                if width < 1024:
                    for action in root.locator('[data-test="remove-reward-tier"], [data-test="remove-streak-rule"]').all():
                        bounds = action.bounding_box()
                        assert bounds['width'] >= 44 and bounds['height'] >= 44, ('Small reward action', bounds)
                if args.screenshots:
                    for name, selector in [('rewards', '.checkins-grid-panel'), ('streak', '.checkins-streak-card')]:
                        root.locator(selector).first.scroll_into_view_if_needed()
                        page.screenshot(path=args.screenshots / f'checkins-{name}-{width}-{mode}.png', animations='disabled')
                    page.evaluate('scrollTo(0, 0)')
            if slug == 'subscriptions':
                expect(root.locator('.subscriptions-unlimited').first).to_be_visible()
                assert root.locator('.subscriptions-unlimited').first.evaluate('el => getComputedStyle(el).backgroundImage === "none"')
            if slug != 'checkins':
                expect(root.locator('.admin-record, [data-mobile-table-row], .admin-table-empty, .admin-table-body tr:not(.admin-table-loading-row), .p-data-table .admin-data-table-body tr:not(.admin-table-loading-row)').first).to_be_visible()
            page.evaluate('document.fonts.ready')
            page.evaluate('() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))')
            if args.screenshots:
                page.screenshot(path=args.screenshots / f"{slug.replace('/', '-')}-{width}-{mode}.png", animations='disabled')
            assert not errors, errors
            assert root.evaluate('el => el.scrollWidth <= el.clientWidth + 2'), root.evaluate(
                'el => [...el.querySelectorAll("*")].filter(x => x.clientWidth && x.scrollWidth > x.clientWidth + 2).slice(0,5).map(x => [x.className,x.scrollWidth,x.clientWidth])')
            assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), 'Page overflow'
            if width < 1024:
                toggle = root.locator('[data-test="admin-filter-toggle"]:visible')
                if toggle.count():
                    if toggle.get_attribute('aria-expanded') != 'true':
                        toggle.tap()
                    expect(root.locator('[data-test="admin-filter-panel"]')).to_be_visible()
                    assert root.evaluate('el => el.scrollWidth <= el.clientWidth + 2'), 'Filter overflow'
                    toggle.click()
                detail = root.locator('.admin-record-details summary:visible').first
                if detail.count():
                    detail.tap()
                    expect(root.locator('.admin-record-details[open]').first).to_be_visible()
            if slug == 'channels/pricing':
                root.get_by_role('button', name='创建渠道', exact=True).first.click()
                dialog = page.get_by_role('dialog')
                expect(dialog.get_by_placeholder('输入渠道名称')).to_be_visible()
                expect(dialog.locator('.channel-tab-active')).to_have_text('基础设置')
                assert dialog.locator('.channel-tab-strip').evaluate('el => getComputedStyle(el).backgroundImage === "none"')
                assert dialog.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), 'Channel dialog overflow'
                if args.screenshots:
                    page.screenshot(path=args.screenshots / f'channel-editor-{width}-{mode}.png', animations='disabled')
                page.keyboard.press('Escape')
                expect(dialog).to_be_hidden()
            print(slug, width, mode, 'passed', flush=True)
        except Exception as error:
            failures.append(slug)
            print(slug, width, mode, str(error)[:270], errors[:1], paths[-12:], page.url, flush=True)
    context.close()
    assert not failures, failures


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--routes', nargs='+', default=ROUTES)
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1440])
    parser.add_argument('--themes', nargs='+', default=['light', 'dark'])
    options = parser.parse_args()
    if options.screenshots:
        options.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        chrome = playwright.chromium.launch(executable_path='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
        for size in options.widths:
            for theme in options.themes:
                check(chrome, options, size, theme)
        chrome.close()
