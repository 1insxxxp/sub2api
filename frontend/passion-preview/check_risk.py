"""Check risk records, status and settings with local fixtures only."""
import argparse
import json
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright

from check_admin import ADMIN, mock_api
from check_operations import MOCKS
from check_public import intercept


def check(browser, args, width, theme):
    palette = {320: 'teal', 768: 'coral', 1024: 'graphite'}.get(width, 'blue')
    ctx = browser.new_context(viewport=dict(width=width, height=900), has_touch=width < 1024,
                              locale='zh-CN', reduced_motion='reduce', service_workers='block')
    settings = dict(MOCKS['/settings/public'], risk_control_enabled=True)
    config = dict(enabled=True, mode='pre_block', engine='openai', model='demo-filter', api_key_count=1,
                  api_key_configured=True, api_key_masks=['********1234'], api_key_statuses=[],
                  all_groups=True, group_ids=[], excluded_accounts=[], model_filter=dict(type='all', models=[]),
                  worker_count=6, queue_size=1000, sample_rate=100, record_non_hits=True, timeout_ms=3000)
    status = dict(enabled=True, risk_control_enabled=True, mode='pre_block', pre_block_checked=420, flagged_hash_count=17,
                  pre_block_allowed=378, pre_block_blocked=41, pre_block_errors=1, pre_block_avg_latency_ms=30,
                  pre_block_api_key_available_count=1, pre_block_api_key_total_calls=420, worker_count=6,
                  active_workers=2, idle_workers=4, queue_size=1000, queue_length=80, queue_usage_percent=8,
                  pre_block_api_key_loads=[dict(index=0, masked='********1234', status='ok', active=1,
                                                total=420, success=419, errors=1, avg_latency_ms=30, last_latency_ms=27)])
    row = dict(id=31, user_id=99, user_email='long.' + 'a' * 31 + '@example.invalid', group_name='Trial',
               api_key_name='demo-key', endpoint='/v1/chat/completions', provider='fixture', model='model-' * 8,
               action='block', highest_category='sample', highest_score=0.98, auto_banned=True, user_status='disabled',
               email_sent=True, violation_count=9, queue_delay_ms=0, upstream_latency_ms=12,
               created_at='2026-12-21T02:00:00Z', input_excerpt='Synthetic input ' + 'z' * 108)
    fixtures = {'/settings/public': settings, '/admin/risk-control/status': status, '/admin/risk-control/config': config,
                '/admin/risk-control/logs': dict(items=[row], total=1, page=1, pages=1, page_size=20),
                '/admin/settings/auth-ip-blacklist': dict(enabled=True, rules=['2001:db8:1234:5678:9abc:def0:1234:5678'],
                    auto_block=dict(enabled=True, window_minutes=10, register_threshold=10, login_failure_threshold=20,
                                    verify_code_threshold=5))}
    errors, queries = [], []

    def respond(route):
        req, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if req.resource_type == 'document':
            return intercept(route, args.port, settings)
        if req.method != 'GET':
            errors.append((url.path, req.method))
            return route.abort()
        path = url.path.removeprefix('/api/v1')
        if path == '/admin/risk-control/logs':
            queries.append(parse_qs(url.query))
        if path in fixtures:
            return route.fulfill(json=dict(code=0, data=fixtures[path]))
        return mock_api(route, args.port)

    ctx.route('**/*', respond)
    ctx.add_init_script(f"""
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', JSON.stringify({json.dumps(ADMIN)}));
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('passion-ui.appearance.v1', '{json.dumps(dict(palette=palette))}');
      localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
    """)
    page = ctx.new_page()
    page.set_default_timeout(8000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/admin/risk-control')

    def capture(name):
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1'), (width, name)
        overflow = page.locator('.risk-options:visible, .p-tab-panel:visible, .p-dialog-body:visible, '
                                '.p-record:visible, .ip-settings:visible, .risk-filters:visible').evaluate_all('''els =>
            els.filter(el => el.scrollWidth > el.clientWidth + 1).map(el => [el.className, el.clientWidth, el.scrollWidth])''')
        assert not overflow, (width, name, overflow)
        if args.screenshots and width in (320, 390, 1440):
            page.screenshot(path=args.screenshots / f'{name}-{width}-{theme}.png', full_page=name == 'workspace')

    root = page.locator('.risk-workspace')
    expect(root.locator('.p-table' if width >= 1024 else '.p-record')).to_be_visible(timeout=15000)
    expect(page.locator('html')).to_have_attribute('data-theme', theme)
    expect(page.locator('html')).to_have_attribute('data-palette', palette)
    capture('workspace')
    if width < 1024:
        root.locator('summary').tap()
        expect(root.locator('details')).to_contain_text('demo-key')
    detail = root.locator('tbody td:last-child button' if width >= 1024 else '.p-record-footer button:last-child')
    detail.click()
    expect(page.locator('dialog[open] pre')).to_contain_text('Synthetic input')
    capture('detail')
    page.keyboard.press('Escape')
    expect(detail).to_be_focused()
    search = root.locator('.p-query input')
    search.fill('filter')
    search.press('Enter')
    expect(detail).to_be_visible()
    assert queries[-1].get('search') == ['filter'], queries
    root.locator('.risk-filters [role=combobox]').first.click()
    page.get_by_role('option').nth(1).click()
    expect(detail).to_be_visible()
    assert queries[-1].get('result') == ['hit'], queries
    status['mode'] = 'observe'
    root.get_by_role('button', name='刷新状态', exact=True).click()
    expect(root.locator('.worker-stats')).to_be_visible()
    capture('workers')
    root.get_by_role('button', name='内容审计设置', exact=True).click()
    tabs = page.locator('.risk-options [role=tab]')
    expect(tabs).to_have_count(7)
    for index in range(7):
        tabs.nth(index).click()
        expect(tabs.nth(index)).to_have_attribute('aria-selected', 'true')
        capture(f'options-{index}')
        if index == 2:
            clear = page.get_by_role('button', name='一键清空', exact=True)
            clear.click()
            confirmation = page.locator('dialog.p-confirm-dialog[open]')
            expect(confirmation.locator('h2')).to_contain_text('17')
            expect(confirmation.locator('[data-confirm-cancel]')).to_be_focused()
            expect(page.locator('dialog[open]')).to_have_count(2)
            capture('nested-confirm')
            page.keyboard.press('Escape')
            expect(page.locator('dialog[open]')).to_have_count(1)
            expect(clear).to_be_focused()
    page.keyboard.press('Escape')
    expect(tabs).to_have_count(0)
    assert not errors, errors
    ctx.close()
    print(f'risk {width} {theme} {palette} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--chrome', default='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
    args = parser.parse_args()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as pw:
        browser = pw.chromium.launch(executable_path=args.chrome)
        for width in (320, 1440, 390, 768, 1024, 1280):
            for theme in ('light', 'dark'):
                check(browser, args, width, theme)
        browser.close()
