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
    '/admin/announcements': paged(dict(id=1, title='系统维护通知', content='示例', status='published',
                                      notify_mode='silent', created_at=NOW)),
    '/admin/audit-logs': paged(dict(id=6, actor_id=19, actor_email=ADMIN['email'], method='GET',
                                   status_code=200, path='/example', created_at=NOW, latency_ms=30)),
    '/admin/channel-monitors': paged(), '/admin/channels': paged(),
    '/admin/channel-monitor-v2/config': dict(enabled=True, platforms=[], group_ids=[], health_thresholds={},
                                             ignored_error_categories=[], refresh_interval_seconds=60),
    '/admin/checkins/risk/reviews': paged(),
    '/admin/checkins/config': dict(enabled=True, tiers=[]), '/admin/checkins/stats': {},
    '/admin/checkins/records': paged(), '/admin/checkins/blacklist': paged(),
    '/admin/checkins/campaigns': [], '/admin/checkins/risk': {},
    '/admin/groups': paged(dict(GROUP, account_count=0, created_at=NOW, subscription_type='standard')),
    '/admin/groups/all': [GROUP],
    '/admin/proxies': paged(dict(id=3, name='本地示例', protocol='http', host='example.invalid', port=8080,
                                 status='active', account_count=0, created_at=NOW)),
    '/admin/redeem-codes': paged(dict(id=4, code='EXAMPLE-ONLY', value=25, type='balance',
                                      status='unused', created_at=NOW)),
    '/admin/promo-codes': paged(dict(id=4, code='DEMO', bonus_amount=3, max_uses=20, used_count=2,
                                     status='active', created_at=NOW)),
    '/admin/subscriptions': paged(),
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
            if slug != 'checkins':
                expect(root.locator('.admin-record, .admin-table-empty, .admin-table-body tr:not(.admin-table-loading-row)').first).to_be_visible()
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
                    toggle.tap()
                    expect(root.locator('[data-test="admin-filter-panel"]')).to_be_visible()
                    assert root.evaluate('el => el.scrollWidth <= el.clientWidth + 2'), 'Filter overflow'
                    toggle.click()
                detail = root.locator('.admin-record-details summary:visible').first
                if detail.count():
                    detail.tap()
                    expect(root.locator('.admin-record-details[open]').first).to_be_visible()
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
