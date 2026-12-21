"""Verify Ops overview and logging against isolated, synthetic API fixtures."""

import argparse
import json
from datetime import datetime, timedelta, timezone
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright

from check_admin import ADMIN, mock_api
from check_operations import MOCKS, paged
from check_public import intercept


NOW = datetime.now(timezone.utc).replace(second=0, microsecond=0)
STAMP = NOW.isoformat()
POINTS = [dict(bucket_start=(NOW - timedelta(minutes=5 * i)).isoformat(), request_count=120 + i,
               token_consumed=12600 + i * 120, qps=4 + i / 10, tps=420 + i * 4, switch_count=3,
               error_count_total=8, business_limited_count=2, error_count_sla=6,
               upstream_error_count_excl_429_529=3, upstream_429_count=1, upstream_529_count=0)
          for i in range(12, -1, -1)]
TREND = dict(bucket='5m', points=POINTS,
             by_platform=[dict(platform='gemini', request_count=1200, token_consumed=180000)],
             top_groups=[dict(group_id=12, group_name='Gemini primary', request_count=800, token_consumed=90000)])
METRICS = dict(id=1, created_at=STAMP, window_minutes=1, cpu_usage_percent=32.4,
               memory_used_mb=2048, memory_total_mb=8192, memory_usage_percent=25,
               db_ok=True, redis_ok=True, db_max_open_conns=64, redis_pool_size=32,
               redis_conn_total=12, redis_conn_idle=8, db_conn_active=14, db_conn_idle=6,
               db_conn_waiting=0, goroutine_count=1480, concurrency_queue_depth=3, account_switch_count=12)
OVERVIEW = dict(start_time=(NOW-timedelta(hours=1)).isoformat(), end_time=STAMP, platform='', group_id=None,
                health_score=96, success_count=1000, error_count_total=10, business_limited_count=2,
                error_count_sla=8, request_count_total=1010, request_count_sla=1008, token_consumed=1245000,
                sla=0.992, error_rate=0.008, upstream_error_rate=0.004, upstream_error_count_excl_429_529=4,
                upstream_429_count=2, upstream_529_count=0, qps=dict(current=4, peak=12, avg=7),
                tps=dict(current=240, peak=480, avg=320),
                output_tps=dict(p5=12.2, p10=18.3, p50=45.6, avg=52.4, sample_count=1000),
                duration=dict(p50_ms=3200, p90_ms=8600, p95_ms=14000, p99_ms=18000, avg_ms=6100, max_ms=22000),
                ttft=dict(p50_ms=320, p90_ms=620, p95_ms=940, p99_ms=1400, avg_ms=430, max_ms=2700),
                system_metrics=METRICS, job_heartbeats=[dict(job_name='fixture-cleanup', updated_at=STAMP,
                    last_run_at=STAMP, last_success_at=STAMP, last_result='ok', last_duration_ms=123)])
USE = dict(platform='gemini', current_in_use=8, max_capacity=20, load_percentage=40, waiting_in_queue=2)
AVAIL = dict(platform='gemini', total_accounts=8, available_count=6, rate_limit_count=1, error_count=1)
CONCURRENCY = dict(enabled=True, platform=dict(gemini=USE),
    group={'12': dict(USE, group_id=12, group_name='Gemini primary')},
    account={'6': dict(USE, account_id=6, account_name='Fixture channel', group_id=12, group_name='Gemini primary')})
AVAILABILITY = dict(enabled=True, platform=dict(gemini=AVAIL),
    group={'12': dict(AVAIL, group_id=12, group_name='Gemini primary')},
    account={'6': dict(account_id=6, account_name='Fixture channel', platform='gemini', group_id=12,
        group_name='Gemini primary', status='active', is_available=False, is_rate_limited=True,
        rate_limit_remaining_sec=90, is_overloaded=False, has_error=False)})
FIXTURES = {
    '/admin/ops/runtime/logging': dict(level='info', persist_access_logs=False, enable_sampling=False,
        sampling_initial=100, sampling_thereafter=100, caller=True, stacktrace_level='error',
        retention_days=30, request_retention_days=90),
    '/admin/ops/system-logs/health': dict(queue_depth=0, queue_capacity=5000, dropped_count=0,
        write_failed_count=0, written_count=1400, avg_write_delay_ms=2),
    '/admin/ops/dashboard/snapshot-v2': dict(generated_at=STAMP, overview=OVERVIEW,
        throughput_trend=TREND, error_trend=dict(bucket='5m', points=POINTS)),
    '/admin/ops/dashboard/overview': OVERVIEW,
    '/admin/ops/dashboard/throughput-trend': TREND,
    '/admin/ops/dashboard/error-trend': dict(bucket='5m', points=POINTS),
    '/admin/ops/dashboard/latency-histogram': dict(start_time=STAMP, end_time=STAMP, platform='',
        total_requests=1000, buckets=[dict(range=name, count=count)
            for name, count in [('0-1s', 220), ('1-5s', 580), ('5-10s', 200)]]),
    '/admin/ops/dashboard/error-distribution': dict(total=10,
        items=[dict(status_code=500, total=6, sla=6, business_limited=0),
               dict(status_code=429, total=4, sla=2, business_limited=2)]),
    '/admin/ops/concurrency': CONCURRENCY, '/admin/ops/account-availability': AVAILABILITY,
    '/admin/ops/user-concurrency': dict(enabled=True, user={'4': dict(USE, user_id=4,
        user_email='fixture@example.invalid', username='Fixture user')}),
    '/admin/ops/realtime-traffic': dict(enabled=True, summary=dict(window='1min', start_time=STAMP,
        end_time=STAMP, platform='', group_id=None, qps=dict(current=4, peak=12, avg=7),
        tps=dict(current=240, peak=480, avg=320))),
    '/admin/ops/advanced-settings': dict(display_alert_events=False, display_openai_token_stats=True,
        auto_refresh_enabled=False, auto_refresh_interval_seconds=60),
    '/admin/ops/settings/metric-thresholds': dict(sla_percent_min=99, ttft_p99_ms_max=3000,
        request_error_rate_percent_max=3, upstream_error_rate_percent_max=2),
    '/admin/ops/requests': paged(), '/admin/ops/request-errors': paged(),
    '/admin/groups/all': [dict(id=12, name='Gemini primary', platform='gemini')],
}


def check_tokens(page, panel, width, mode, shots, requests, failures):
    stats = panel.locator('.ops-token-stats')
    expect(stats).to_contain_text('token page 1')
    expect(stats).to_contain_text('22.50')
    expect(stats).to_contain_text('123.45')
    stats.locator('.p-segment label').filter(has_text='分页').click()
    expect(stats.get_by_role('radio', name='分页', exact=True)).to_be_checked()
    expect(stats.locator('.p-pagination')).to_be_visible()
    stats.get_by_role('button', name='下一页', exact=True).click()
    expect(stats).to_contain_text('token page 2')
    stats.get_by_role('combobox', name='每页模型数', exact=True).click()
    page.get_by_role('option', name='50', exact=True).click()
    expect(stats).to_contain_text('token page 1')
    stats.get_by_role('combobox', name='时间范围', exact=True).click()
    page.get_by_role('option', name='近1小时', exact=True).click()
    expect(stats.get_by_role('combobox', name='时间范围', exact=True)).to_contain_text('近1小时')
    failures.add('/admin/ops/dashboard/openai-token-stats')
    stats.get_by_role('button', name='刷新', exact=True).click()
    expect(stats.locator('.p-alert')).to_be_visible()
    expect(stats).to_contain_text('token page 1')
    stats.get_by_role('button', name='重试', exact=True).click()
    expect(stats.locator('.p-alert')).to_have_count(0)
    assert any(path.endswith('/openai-token-stats') and query.get('time_range') == ['1h'] and query.get('page_size') == ['50'] for path, query in requests)
    assert stats.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), width
    if shots:
        stats.screenshot(path=shots / f'ops-tokens-{width}-{mode}.png', animations='disabled')


def check_logs(page, panel, width, mode, shots, requests, failures, writes):
    logs = panel.locator('.ops-logs')
    expect(logs).to_contain_text('fixture log page 1')
    expect(logs.locator('.ops-log-metrics')).to_contain_text('1400')
    expect(logs.locator('#ops-log-filters')).to_have_count(0)
    logs.locator('button[aria-controls="ops-log-filters"]').click()
    logs.get_by_label('Host', exact=True).fill('fixture-node-2')
    logs.get_by_role('button', name='搜索', exact=True).click()
    expect(logs.locator('.ops-log-table, .ops-log-records')).to_contain_text('fixture-node-2')
    assert any(path.endswith('/system-logs') and query.get('host') == ['fixture-node-2'] for path, query in requests)
    logs.locator('.p-pagination').get_by_role('button', name='下一步', exact=True).click()
    expect(logs).to_contain_text('fixture log page 2')
    failures.add('/admin/ops/system-logs')
    logs.locator('.ops-logs-heading').first.get_by_role('button', name='刷新', exact=True).click()
    expect(logs).to_contain_text('加载系统日志失败')
    expect(logs).to_contain_text('fixture log page 2')
    logs.get_by_role('button', name='重试', exact=True).click()
    expect(logs.get_by_role('button', name='重试', exact=True)).to_have_count(0)

    logs.get_by_role('button', name='清理当前筛选结果', exact=True).click()
    dialog = page.get_by_role('dialog')
    expect(dialog).to_contain_text('此操作不可撤销')
    assert dialog.evaluate('el => {const r=el.getBoundingClientRect(); return r.left>=0 && r.right<=innerWidth && r.top>=0 && r.bottom<=innerHeight}'), width
    dialog.get_by_role('button', name='取消', exact=True).click()
    expect(logs.get_by_role('button', name='清理当前筛选结果', exact=True)).to_be_focused()
    assert not writes
    logs.get_by_role('button', name='清理当前筛选结果', exact=True).click()
    failures.add('/admin/ops/system-logs/cleanup')
    dialog.get_by_role('button', name='确认', exact=True).click()
    expect(dialog.locator('.p-alert')).to_be_visible()
    dialog.get_by_role('button', name='确认', exact=True).click()
    expect(dialog).to_have_count(0)
    expect(logs).to_contain_text('fixture log page 1')
    assert writes[-1][1]['host'] == 'fixture-node-2'

    runtime = logs.locator('.ops-log-runtime')
    runtime.locator('summary').press('Enter')
    expect(runtime.get_by_role('switch', name='将访问日志写入数据库')).to_have_attribute('aria-checked', 'false')
    runtime.get_by_role('combobox', name='运维日志保留天数', exact=True).click()
    page.get_by_role('option', name='7 天', exact=True).click()
    runtime.get_by_role('combobox', name='请求日志保留天数', exact=True).click()
    page.get_by_role('option', name='永久保留', exact=True).click()
    runtime.get_by_role('button', name='保存并应用', exact=True).click()
    assert writes[-1][1]['retention_days'] == 7
    assert writes[-1][1]['request_retention_days'] == 0
    runtime.get_by_role('button', name='重置默认值', exact=True).click()
    failures.add('/admin/ops/runtime/logging/reset')
    dialog.get_by_role('button', name='确认', exact=True).click()
    expect(dialog.locator('.p-alert')).to_be_visible()
    dialog.get_by_role('button', name='确认', exact=True).click()
    expect(dialog).to_have_count(0)
    expect(runtime.get_by_role('button', name='重置默认值', exact=True)).to_be_focused()
    expect(runtime.get_by_role('combobox', name='运维日志保留天数', exact=True)).to_contain_text('30 天')
    expect(runtime.get_by_role('combobox', name='请求日志保留天数', exact=True)).to_contain_text('90 天')
    runtime.get_by_role('combobox', name='运维日志保留天数', exact=True).click()
    page.get_by_role('option', name='自定义天数', exact=True).click()
    runtime.get_by_label('运维日志保留天数 · 自定义天数', exact=True).fill('42')
    runtime.get_by_role('button', name='保存并应用', exact=True).click()
    assert writes[-1][1]['retention_days'] == 42
    expect(logs).not_to_contain_text('admin.ops.')
    assert logs.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), width
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), width
    for close in page.locator('.toast-close').all():
        close.click()
    expect(page.locator('.toast-panel')).to_have_count(0)
    logs.locator('button[aria-controls="ops-log-filters"]').click()
    if shots:
        runtime.screenshot(path=shots / f'ops-log-settings-{width}-{mode}.png', animations='disabled')
    runtime.locator('summary').press('Enter')
    if shots:
        logs.screenshot(path=shots / f'ops-logs-{width}-{mode}.png', animations='disabled')


def check(browser, port, width, mode, shots):
    palette = {320: 'teal', 768: 'coral', 1024: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=960), has_touch=width < 1024,
        locale='zh-CN', color_scheme=mode, reduced_motion='reduce', service_workers='block')
    errors, writes, requests = [], [], []
    failures = set()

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
        requests.append((path, parse_qs(url.query)))
        if path in failures:
            failures.remove(path)
            return route.fulfill(status=400, json=dict(code=400, message='fixture temporarily unavailable'))
        if request.method != 'GET':
            payload = request.post_data_json
            writes.append((path, payload))
            if path == '/admin/ops/system-logs/cleanup':
                return route.fulfill(json=dict(code=0, data=dict(deleted=1)))
            if path == '/admin/ops/runtime/logging':
                return route.fulfill(json=dict(code=0, data=payload))
            if path == '/admin/ops/runtime/logging/reset':
                return route.fulfill(json=dict(code=0, data=FIXTURES['/admin/ops/runtime/logging']))
            return route.abort()
        if path == '/admin/ops/system-logs':
            query = parse_qs(url.query)
            current = query.get('page', ['1'])[0]
            host = query.get('host', ['fixture-node-1'])[0]
            row = dict(id=1, created_at=STAMP, host=host, level='warn', component='http.access',
                message=f'fixture log page {current}', request_id='fixture-request',
                extra=dict(status_code=429, latency_ms=950, method='POST', path='/v1/messages'))
            return route.fulfill(json=dict(code=0, data=dict(items=[row], total=42, page=int(current), page_size=20)))
        if path == '/admin/ops/dashboard/openai-token-stats':
            query = parse_qs(url.query)
            current = int(query.get('page', ['1'])[0])
            item = dict(model=f'token page {current}', request_count=12, avg_tokens_per_sec=22.5,
                avg_first_token_ms=123.45, total_output_tokens=1234, avg_duration_ms=321, requests_with_first_token=10)
            return route.fulfill(json=dict(code=0, data=dict(items=[item], total=60, page=current,
                page_size=int(query.get('page_size', ['20'])[0]), time_range=query.get('time_range', ['30d'])[0],
                start_time=STAMP, end_time=STAMP)))
        if path in FIXTURES:
            return route.fulfill(json=dict(code=0, data=FIXTURES[path]))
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
    page.set_default_timeout(10000)
    page.goto(f'http://127.0.0.1:{port}/admin/ops')
    panel = page.locator('.ops-dashboard')
    expect(panel.locator('.ops-health-score')).to_contain_text('96')
    expect(panel).not_to_contain_text('admin.ops.')
    expect(panel.locator('.ops-chart canvas')).to_have_count(5)
    expect(page.locator('html')).to_have_attribute('data-theme', mode)
    expect(page.locator('html')).to_have_attribute('data-palette', palette)
    for canvas in panel.locator('.ops-chart canvas').all():
        expect(canvas).to_be_visible()
        assert canvas.evaluate('''c => {
          const data=c.getContext('2d').getImageData(0,0,c.width,c.height).data;
          let count=0; for(let i=3;i<data.length;i+=4) if(data[i]>40) count++;
          return count>100 && c.clientWidth>100 && c.clientWidth<=innerWidth;
        }''')
    for chart in panel.locator('.ops-chart').all():
        chart.locator('summary').press('Enter')
        assert chart.locator('tbody tr').count() > 0
        chart.locator('summary').press('Enter')
    concurrency = panel.locator('.ops-concurrency')
    expect(concurrency.locator('h3')).to_have_text('GEMINI')
    concurrency.get_by_role('switch').click()
    expect(concurrency.locator('h3')).to_have_text('Fixture user')
    concurrency.get_by_role('switch').click()
    expect(concurrency.locator('h3')).to_have_text('GEMINI')
    failures.add('/admin/ops/concurrency')
    concurrency.get_by_role('button', name='刷新', exact=True).click()
    expect(concurrency.locator('.p-alert')).to_be_visible()
    expect(concurrency.locator('h3')).to_have_text('GEMINI')
    concurrency.get_by_role('button', name='重试', exact=True).click()
    expect(concurrency.locator('.p-alert')).to_have_count(0)
    header = panel.locator('.ops-overview')
    filters = header.locator('.ops-filters [role=combobox]')
    filters.nth(0).click()
    page.get_by_role('option', name='Gemini', exact=True).click()
    expect(concurrency.locator('h3')).to_have_text('Gemini primary')
    filters.nth(1).click()
    page.get_by_role('option', name='Gemini primary', exact=True).click()
    expect(concurrency.locator('h3')).to_have_text('Fixture channel')
    expect(concurrency.locator('article')).to_contain_text('限流 1m')
    header.get_by_role('button', name='后台任务', exact=True).click()
    dialog = page.get_by_role('dialog')
    expect(dialog).to_contain_text('fixture-cleanup')
    page.keyboard.press('Escape')
    filters.nth(2).click()
    page.get_by_role('option', name='自定义', exact=True).click()
    dialog.get_by_label('开始时间').fill('2026-12-21T10:00')
    dialog.get_by_label('结束时间').fill('2026-12-21T09:00')
    dialog.get_by_role('button', name='确认', exact=True).click()
    expect(dialog.locator('.p-alert')).to_be_visible()
    dialog.get_by_label('结束时间').fill('2026-12-21T11:00')
    dialog.get_by_role('button', name='确认', exact=True).click()
    expect(dialog).to_have_count(0)
    expect(filters.nth(2)).to_contain_text('12-21')
    page.wait_for_function("document.querySelector('.ops-refresh-state .p-status').textContent.includes('就绪')")
    assert any(query.get('start_time') for path, query in requests if path.endswith('/snapshot-v2'))
    header.get_by_role('button', name='进入全屏', exact=True).click()
    expect(page.locator('.ops-fullscreen')).to_be_visible()
    expect(panel.locator('.ops-chart canvas')).to_have_count(5)
    panel.get_by_role('button', name='退出全屏', exact=True).click()
    expect(page.locator('.ops-fullscreen')).to_have_count(0)
    expect(panel.locator('.ops-health-score')).to_contain_text('96')
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), width
    assert header.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), width
    assert panel.locator('.ops-filters').evaluate('''el => {
      const rs=[...el.children].map(x=>x.getBoundingClientRect());
      return rs.every((a,i)=>a.left>=0 && a.right<=innerWidth && rs.slice(i+1).every(b=>
        a.right<=b.left+1 || b.right<=a.left+1 || a.bottom<=b.top+1 || b.bottom<=a.top+1));
    }'''), width
    page.evaluate('window.scrollTo(0,0)')
    if shots:
        page.screenshot(path=shots / f'ops-{width}-{mode}.png', full_page=True, animations='disabled')
    assert not errors, errors
    assert not writes, writes
    check_tokens(page, panel, width, mode, shots, requests, failures)
    check_logs(page, panel, width, mode, shots, requests, failures, writes)
    assert not errors, errors
    assert all(path in ['/admin/ops/system-logs/cleanup', '/admin/ops/runtime/logging', '/admin/ops/runtime/logging/reset'] for path, _ in writes)
    context.close()
    print('ops overview and logging', width, mode, 'passed', flush=True)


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
        for width in args.widths:
            for mode in args.themes:
                check(chrome, args.port, width, mode, args.screenshots)
        chrome.close()
