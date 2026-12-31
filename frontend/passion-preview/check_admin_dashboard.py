"""Check the administrator dashboard using isolated synthetic API responses."""

import argparse
import json
from datetime import datetime, timedelta
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright

from workspace_assertions import assert_workspace_surfaces

from check_admin import ADMIN, mock_api
from check_operations import MOCKS
from check_public import intercept


STATS = dict(total_users=9302, today_new_users=37, active_users=315, hourly_active_users=60,
             total_api_keys=18692, active_api_keys=7432, total_accounts=416, normal_accounts=395,
             error_accounts=21, total_requests=9132682, today_requests=136241,
             total_tokens=39814203186, today_tokens=845136284, total_cost=163952.23,
             total_actual_cost=53296.86, total_account_cost=30215.62, today_cost=1392.26,
             today_actual_cost=621.43, today_account_cost=364.29, rpm=153, tpm=1362834,
             average_duration_ms=18650, stats_updated_at='2026-12-21T00:00:00Z', stats_stale=False)
MODEL = dict(model='fixture/gemini-pro-with-a-long-model-name', requests=142,
             input_tokens=4100, output_tokens=1100, cache_creation_tokens=720, cache_read_tokens=1800,
             total_tokens=7720, cost=6.25, actual_cost=4.18, account_cost=2.35)


def assert_metric_colors(panel):
    def color(token):
        value = panel.evaluate("(el, name) => getComputedStyle(el).getPropertyValue('--p-color-' + name).trim()", token)
        return 'rgb(%d, %d, %d)' % tuple(bytes.fromhex(value.removeprefix('#')))

    active = color('success')
    accent = color('brand')
    expect(panel.locator('.p-stat').filter(has_text='API 密钥').locator('.p-help')).to_have_css('color', active)
    expect(panel.locator('.dashboard-metric-detail span').first).to_have_css('color', active)
    expect(panel.locator('.dashboard-metric-error')).to_have_css('color', color('danger'))
    expect(panel.locator('.p-stat').filter(has_text='今日新增用户').locator('dd').first).to_have_css('color', accent)
    expect(panel.locator('.p-help').filter(has_text='TPM')).to_have_css('color', accent)
    for period in ('today', 'total'):
        costs = panel.locator(f'[data-test={period}-costs]')
        for label, token in [('实际消费', 'success'), ('账号成本', 'warning'), ('标准费用', 'text-secondary')]:
            amount = costs.locator('div').filter(has_text=label).locator('dd')
            expect(amount).to_have_css('color', color(token))


def check(browser, port, width, mode, shots):
    palette = {320: 'teal', 768: 'coral', 1024: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=960), has_touch=width < 1024,
                                  locale='zh-CN', reduced_motion='reduce', color_scheme=mode, service_workers='block')
    errors, queries, writes = [], [], []
    failures = {'/admin/dashboard/snapshot-v2', '/admin/dashboard/users-trend'}
    date = datetime.now().replace(minute=0, second=0, microsecond=0)
    series = [dict(MODEL, date=(date - timedelta(hours=i)).strftime('%Y-%m-%d %H:00')) for i in range(24, -1, -1)]
    trends = [dict(date=point['date'], user_id=user_id, username='fixture-' + str(user_id), email='',
                   requests=20, tokens=12000 + index * user_id * 600, cost=6.25, actual_cost=4.18 + index / 10)
              for user_id in range(1, 13) for index, point in enumerate(series)]
    ranking = [dict(user_id=i, username='fixture-' + str(i), email='', actual_cost=12-i, requests=100, tokens=90000)
               for i in range(1, 4)]

    def respond(route):
        request = route.request
        url = urlsplit(request.url)
        if url.hostname != '127.0.0.1' or url.port != port:
            return route.abort()
        if request.resource_type == 'document':
            return intercept(route, port, MOCKS['/settings/public'])
        if not url.path.startswith('/api/'):
            return route.continue_()
        path = url.path.removeprefix('/api/v1')
        if request.method != 'GET':
            writes.append(path)
            return route.abort()
        if path in failures:
            failures.remove(path)
            return route.fulfill(status=400, json=dict(code=400, message='fixture unavailable'))
        data = None
        if path == '/admin/dashboard/snapshot-v2':
            data = dict(stats=STATS, trend=series, models=[MODEL])
        elif path == '/admin/dashboard/users-trend':
            queries.append(parse_qs(url.query))
            data = dict(trend=trends)
        elif path == '/admin/dashboard/users-ranking':
            data = dict(ranking=ranking, total_actual_cost=40, total_requests=400, total_tokens=400000)
        elif path == '/admin/dashboard/user-breakdown':
            data = []
        if data is not None:
            return route.fulfill(json=dict(code=0, data=data))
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
    page.set_default_timeout(8000)
    page.goto(f'http://127.0.0.1:{port}/admin/dashboard')
    panel = page.locator('.admin-dashboard')
    panel.locator('.p-error-state button').click()
    expect(panel.locator('.dashboard-metric')).to_have_count(8)
    assert_workspace_surfaces(page, mode)
    if mode == 'light':
        expect(panel).to_have_css('background-color', 'rgba(0, 0, 0, 0)')
        expect(panel.locator('.dashboard-metric').first).to_have_css('background-color', 'rgb(255, 255, 255)')
    expect(panel.locator('[data-test=today-costs]')).to_contain_text('实际消费')
    expect(panel.locator('[data-test=today-costs]')).to_contain_text('621.43')
    expect(panel.locator('[data-test=today-costs]')).to_contain_text('账号成本')
    expect(panel.locator('[data-test=today-costs]')).to_contain_text('364.29')
    expect(panel.locator('[data-test=today-costs]')).to_contain_text('标准费用')
    expect(panel.locator('[data-test=today-costs]')).to_contain_text('1.39K')
    expect(panel).to_have_attribute('data-theme', mode)
    expect(panel).to_have_attribute('data-palette', palette)
    assert_metric_colors(panel)
    user = panel.locator('.dashboard-user-trend')
    expect(user.locator('canvas')).to_be_visible()
    assert panel.locator('canvas').count() == 3
    ring = panel.locator('.usage-chart-ring').bounding_box()
    assert ring['width'] == ring['height'] == 132, ring
    for canvas in panel.locator('canvas').all():
        assert canvas.evaluate('''c => {
          const pixels = c.getContext('2d').getImageData(0,0,c.width,c.height).data;
          let count=0;
          for (let i=3; i<pixels.length; i+=4) if (pixels[i]>40) count++;
          return count>400 && c.clientWidth>120 && c.clientWidth<=innerWidth;
        }''')
    user.locator('summary').press('Enter')
    expect(user.locator('tbody tr')).to_have_count(25)
    expect(user.locator('thead th')).to_have_count(13)
    metric = user.get_by_role('radio').nth(1)
    user.locator('.p-segment label').nth(1).click()
    expect(metric).to_be_checked()
    expect(user.locator('tbody td').first).to_have_text('$4.18')
    assert queries[-1]['metric'] == ['actual_cost']
    user.locator('summary').press('Enter')
    failures.add('/admin/dashboard/users-trend')
    panel.locator('[data-test=dashboard-refresh]').click()
    user.locator('.p-error-state button').click()
    expect(user.locator('canvas')).to_be_visible()
    distribution = panel.locator('.usage-distribution')
    distribution.locator('.p-segment label').nth(1).click()
    expect(distribution.locator('tbody tr')).to_have_count(4)
    expect(distribution.locator('tbody button')).to_have_count(3)
    distribution.locator('tbody button').first.focus()
    expect(distribution.locator('tbody button').first).to_be_focused()
    distribution.get_by_role('radio').nth(1).press('ArrowLeft')
    controls = panel.locator('[data-test=dashboard-chart-actions]')
    controls.get_by_role('radio').nth(1).press('ArrowLeft')
    expect(controls.get_by_role('radio').first).to_be_checked()
    failures.add('/admin/dashboard/snapshot-v2')
    panel.locator('[data-test=dashboard-refresh]').click()
    expect(panel.locator('.p-alert')).to_contain_text('上次成功加载')
    panel.locator('.p-alert button').click()
    expect(panel.locator('.p-alert')).to_have_count(0)
    page.evaluate('document.fonts.ready')
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), width
    assert controls.evaluate('''el => {
      const r=[...el.children].map(n=>n.getBoundingClientRect());
      return r.every((a,i)=>a.left>=0 && a.right<=innerWidth && r.slice(i+1).every(b=>
        a.right<=b.left+1 || b.right<=a.left+1 || a.bottom<=b.top+1 || b.bottom<=a.top+1));
    }''')
    page.evaluate('window.scrollTo(0,0)')
    page.wait_for_function('window.scrollY === 0')
    if shots:
        page.screenshot(path=shots / f'dashboard-{width}-{mode}.png', full_page=True, animations='disabled')
    assert not errors, errors
    assert not writes, writes
    context.close()
    print('dashboard', width, mode, 'passed', flush=True)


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
