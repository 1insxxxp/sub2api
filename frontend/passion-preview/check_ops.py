"""Verify Ops panels and request details with synthetic API fixtures."""

import argparse
from copy import deepcopy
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
    '/admin/ops/advanced-settings': dict(display_alert_events=True, display_openai_token_stats=True,
        auto_refresh_enabled=False, auto_refresh_interval_seconds=60,
        data_retention=dict(cleanup_enabled=True, cleanup_schedule='0 2 * * *', error_log_retention_days=30,
            minute_metrics_retention_days=7, hourly_metrics_retention_days=90),
        aggregation=dict(aggregation_enabled=True),
        openai_account_quota_auto_pause=dict(default_threshold_5h=0.825, default_threshold_7d=0),
        ignore_count_tokens_errors=False, ignore_context_canceled=True, ignore_no_available_accounts=False,
        ignore_invalid_api_key_errors=False, ignore_insufficient_balance_errors=False),
    '/admin/ops/runtime/alert': dict(evaluation_interval_seconds=30,
        distributed_lock=dict(enabled=True, key='fixture-lock', ttl_seconds=30),
        silencing=dict(enabled=False, global_until_rfc3339='', global_reason='', entries=[]), thresholds={}),
    '/admin/ops/email-notification/config': dict(
        alert=dict(enabled=True, recipients=['admin@example.invalid'], min_severity='warning',
            rate_limit_per_hour=20, batching_window_seconds=30, include_resolved_alerts=True),
        report=dict(enabled=True, recipients=[], daily_summary_enabled=True, daily_summary_schedule='0 9 * * *',
            weekly_summary_enabled=False, weekly_summary_schedule='0 9 * * 1', error_digest_enabled=True,
            error_digest_schedule='0 * * * *', error_digest_min_count=5, account_health_enabled=True,
            account_health_schedule='0 8 * * *', account_health_error_rate_threshold=10)),
    '/admin/ops/settings/metric-thresholds': dict(sla_percent_min=99, ttft_p99_ms_max=3000,
        request_error_rate_percent_max=3, upstream_error_rate_percent_max=2),
    '/admin/ops/request-errors': paged(),
    '/admin/ops/request-errors/27': dict(id=27, created_at=STAMP, phase='upstream',
        error_owner='provider', status_code=429, upstream_status_code=429,
        request_id='fixture-request-error-27', message='Rate limit exceeded',
        model='fixture-model', requested_model='fixture-client-model-' * 4, upstream_model='fixture-provider-model-' * 4,
        account_id=6, account_name='Fixture channel with a longer account name',
        user_id=4, user_email='fixture-with-a-long-email@example.invalid',
        group_id=12, group_name='Fixture group with a longer group name', request_type=2,
        inbound_endpoint='/v1/chat/completions', upstream_endpoint='/v1beta/models/fixture:streamGenerateContent',
        error_body=json.dumps(dict(error=dict(message='Literal <script>window.injected=true</script> text', code=429))),
        upstream_error_message='Synthetic upstream rate limit explanation',
        upstream_errors=json.dumps([dict(account_id=6, account_name='Fixture channel',
            reported_headers={'x-gateway-user-id': 'fixture-user-4'})])),
    '/admin/ops/request-errors/27/upstream-errors': dict(items=[dict(id=39, created_at=STAMP,
        phase='upstream', status_code=429, request_id='fixture-correlated-request-39',
        account_id=6, account_name='Fixture upstream account', type='rate_limit',
        message='Synthetic correlated rate limit', error_body='{"error":"synthetic response"}')], total=1),
    '/admin/accounts': paged(dict(id=6, name='Fixture channel')),
    '/admin/groups/all': [dict(id=12, name='Gemini primary', platform='gemini')],
}

ALERT_ROWS = [dict(id=i, rule_id=42, severity='P1', status='firing', title=f'Fixture alert {i}',
    description='Synthetic availability threshold event', created_at=STAMP, fired_at=STAMP,
    resolved_at=None, email_sent=True, metric_value=0, threshold_value=99,
    dimensions=dict(platform='gemini', group_id=12, region='local')) for i in range(1, 13)]
ALERT_RULE = dict(id=42, name='Fixture existing rule', description='Synthetic error threshold', enabled=True,
    metric_type='error_rate', operator='>', threshold=1, window_minutes=1, sustained_minutes=2,
    severity='P1', cooldown_minutes=10, notify_email=True, filters=dict(platform='gemini', group_id=12), updated_at=STAMP)
SETTINGS_PATHS = ['/admin/ops/runtime/alert', '/admin/ops/email-notification/config',
                  '/admin/ops/advanced-settings', '/admin/ops/settings/metric-thresholds']
SUMMARY = dict(total_errors=22, group_count=1, latest_at=STAMP, groups_truncated=False, groups=[
    dict(group_id=12, group_name='Gemini primary with a longer group name', error_count=22,
         model_count=1, account_count=1, latest_at=STAMP, total_models=1, models_truncated=False,
         models=[dict(model='fixture-model-with-a-long-name-' * 2, error_count=22, latest_at=STAMP,
            status_codes={'502': 22}, total_accounts=1, accounts_truncated=False,
            accounts=[dict(account_id=6, account_name='Fixture upstream account with a long display name',
                error_count=22, latest_at=STAMP, latest_status_code=502, total_reasons=11, reasons_truncated=False,
                reasons=[dict(message=f'fixture summary reason {i} with a readable explanation', error_type='upstream',
                    status_code=502, count=2, latest_at=(NOW + timedelta(minutes=i)).isoformat(),
                    representative_error_id=27+i, user_id=4,
                    user_email='fixture-with-a-long-email@example.invalid') for i in range(11)])])])])


def check_summaries(page, panel, width, mode, shots, requests, failures):
    variants = [('SLA 错误分组定位', '/admin/ops/request-errors/summary', 'ops-sla-summary', 0),
                ('上游错误分组定位', '/admin/ops/upstream-errors/summary', 'ops-summary', 1)]
    for title, path, prefix, position in variants:
        opener = panel.get_by_role('button', name='分组定位', exact=True).nth(position)
        opener.click()
        dialog = page.get_by_role('dialog', name=title, exact=True)
        expect(dialog).to_contain_text('Gemini primary with a longer group name')
        rows = dialog.locator(f'[data-testid^="{prefix}-row-"]')
        expect(rows).to_have_count(0)
        toggle = dialog.locator('button[aria-expanded="false"]')
        assert toggle.bounding_box()['height'] >= 44
        toggle.focus()
        toggle.press('Space')
        expect(rows).to_have_count(10)
        expect(dialog).to_contain_text('fixture summary reason 10')
        initial_calls = sum(endpoint == path for endpoint, _ in requests)
        dialog.locator('.p-pagination').get_by_role('button', name='下一页', exact=True).click()
        expect(rows).to_have_count(1)
        expect(dialog).to_contain_text('fixture summary reason 0')
        assert sum(endpoint == path for endpoint, _ in requests) == initial_calls
        failures.add(path)
        dialog.get_by_role('button', name='刷新', exact=True).click()
        expect(dialog.locator('.p-alert[data-tone="danger"]')).to_be_visible()
        expect(rows).to_have_count(1)
        dialog.get_by_role('button', name='重试', exact=True).click()
        expect(dialog.locator('.p-alert')).to_have_count(0)
        expect(rows).to_have_count(1)
        if width < 768:
            expect(dialog.locator('table')).to_have_count(0)
            expect(dialog.locator('.p-record')).to_have_count(1)
        else:
            expect(dialog.locator('tbody tr')).to_have_count(1)
        assert dialog.locator('.ops-summary').evaluate('el => el.scrollWidth <= el.clientWidth + 1'), width
        if shots:
            dialog.screenshot(path=shots / f'{prefix}-{width}-{mode}.png', animations='disabled')
        row_action = rows.get_by_role('button', name='查看明细', exact=True)
        row_action.click()
        expect(page.get_by_test_id('error-detail-back-to-list')).to_be_visible()
        current_calls = sum(endpoint == path for endpoint, _ in requests)
        page.get_by_test_id('error-detail-back-to-list').click()
        expect(rows).to_have_count(1)
        expect(row_action).to_be_focused()
        assert sum(endpoint == path for endpoint, _ in requests) == current_calls
        dialog.get_by_role('button', name='关闭', exact=True).click()
        expect(opener).to_be_focused()
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), width


def check_requests(page, panel, width, mode, shots, requests, failures):
    header = panel.locator('.ops-overview')
    opener = header.get_by_role('button', name='首 Token 延迟（毫秒）', exact=True)
    opener.click()
    dialog = page.get_by_role('dialog', name='首 Token 延迟（毫秒）', exact=True)
    expect(dialog).to_contain_text('fixture request page 1')
    expect(dialog).to_contain_text('321 ms')
    expect(dialog).to_contain_text('0 ms')
    expect(dialog).not_to_contain_text('9876 ms')
    assert any(path == '/admin/ops/requests' and query.get('kind') == ['success']
        and query.get('sort') == ['ttft_desc'] for path, query in requests)
    failures.add('/admin/ops/requests')
    dialog.get_by_role('button', name='刷新', exact=True).click()
    expect(dialog.locator('.p-alert[data-tone="danger"]')).to_be_visible()
    expect(dialog).to_contain_text('fixture request page 1')
    dialog.get_by_role('button', name='重试', exact=True).click()
    expect(dialog.locator('.p-alert')).to_have_count(0)
    page.evaluate("""window.__copiedRequest = ''; Object.defineProperty(navigator, 'clipboard', {
      configurable: true, value: {writeText: async value => {window.__copiedRequest = value}}});""")
    dialog.get_by_role('button', name='复制', exact=True).first.click()
    page.wait_for_function("window.__copiedRequest === 'fixture-request-1-1'")
    if shots:
        dialog.screenshot(path=shots / f'ops-requests-ttft-{width}-{mode}.png', animations='disabled')
    dialog.get_by_role('button', name='关闭', exact=True).click()
    expect(opener).to_be_focused()

    list_opener = header.get_by_role('button', name='请求明细', exact=True).first
    list_opener.click()
    dialog = page.get_by_role('dialog', name='请求明细', exact=True)
    expect(dialog).to_contain_text('9876 ms')
    dialog.locator('.p-pagination').get_by_role('button', name='下一页', exact=True).click()
    expect(dialog).to_contain_text('fixture request page 2')
    expect(dialog).to_contain_text('Fixture channel')
    assert dialog.locator('.ops-request-details').evaluate('el => el.scrollWidth <= el.clientWidth + 1'), width
    if width < 768:
        expect(dialog.locator('.p-record')).to_have_count(3)
        assert dialog.locator('dt').evaluate_all('''nodes => nodes.every(el => {
          const range = document.createRange(); range.selectNodeContents(el);
          return range.getClientRects().length === 1;
        })'''), 'Mobile field labels must remain on one line'
    else:
        expect(dialog.locator('tbody tr')).to_have_count(3)
    if shots:
        dialog.screenshot(path=shots / f'ops-requests-{width}-{mode}.png', animations='disabled')
    dialog.get_by_role('button', name='查看错误', exact=True).click()
    detail = page.get_by_role('dialog', name='错误 #27', exact=True)
    expect(detail).to_contain_text('fixture-request-error-27')
    count = sum(path == '/admin/ops/requests' for path, _ in requests)
    detail.get_by_test_id('error-detail-back-to-list').click()
    expect(dialog).to_contain_text('fixture request page 2')
    assert sum(path == '/admin/ops/requests' for path, _ in requests) == count
    dialog.get_by_role('button', name='关闭', exact=True).click()
    expect(list_opener).to_be_focused()
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), width


def check_error_lists(page, panel, width, mode, shots, requests, failures):
    for title, path in [('请求错误', '/admin/ops/request-errors'), ('上游错误', '/admin/ops/upstream-errors')]:
        opener = panel.locator('.ops-chart-actions').get_by_role('button', name=title, exact=True)
        opener.click()
        dialog = page.get_by_role('dialog', name=title, exact=True)
        expect(dialog).to_contain_text('fixture error page 1')
        search = dialog.get_by_role('searchbox')
        search.fill('  fixture search  ')
        dialog.get_by_role('combobox', name='状态码', exact=True).click()
        page.get_by_role('option', name='其他', exact=True).click()
        dialog.get_by_role('combobox', name='错误阶段', exact=True).click()
        page.get_by_role('option', name='认证', exact=True).click()
        dialog.get_by_role('combobox', name='责任方', exact=True).click()
        page.get_by_role('option', name='客户端', exact=True).click()
        dialog.get_by_role('combobox', name='记录范围', exact=True).click()
        page.get_by_role('option', name='排除项', exact=True).click()
        dialog.locator('.p-pagination').get_by_role('button', name='下一页', exact=True).click()
        expect(dialog).to_contain_text('fixture error page 2')
        assert any(endpoint == path and query.get('q') == ['fixture search']
            and query.get('status_codes_other') == ['1'] and query.get('phase') == ['auth']
            and query.get('error_owner') == ['client'] and query.get('view') == ['excluded']
            and query.get('page') == ['2'] for endpoint, query in requests)
        failures.add(path)
        dialog.get_by_role('button', name='刷新', exact=True).click()
        expect(dialog.locator('.p-alert')).to_be_visible()
        expect(dialog).to_contain_text('fixture error page 2')
        dialog.get_by_role('button', name='重试', exact=True).click()
        expect(dialog.locator('.p-alert')).to_have_count(0)
        assert dialog.locator('.ops-error-list').evaluate('el => el.scrollWidth <= el.clientWidth + 1'), width
        assert dialog.locator('.ops-error-filters').evaluate('''el => {
          const rects = [...el.children].map(x => x.getBoundingClientRect());
          return rects.every((a, i) => a.left >= 0 && a.right <= innerWidth && rects.slice(i+1).every(b =>
            a.right <= b.left+1 || b.right <= a.left+1 || a.bottom <= b.top+1 || b.bottom <= a.top+1));
        }'''), width
        if shots:
            dialog.screenshot(path=shots / f'ops-errors-{path.split("/")[-1]}-{width}-{mode}.png', animations='disabled')
        dialog.get_by_role('button', name='详情', exact=True).click()
        detail = page.get_by_role('dialog', name='错误 #27', exact=True)
        expect(detail).to_contain_text('fixture-request-error-27')
        count = sum(endpoint == path for endpoint, _ in requests)
        detail.get_by_test_id('error-detail-back-to-list').click()
        expect(dialog).to_contain_text('fixture error page 2')
        assert sum(endpoint == path for endpoint, _ in requests) == count
        dialog.get_by_role('button', name='重置', exact=True).click()
        expect(search).to_have_value('')
        expect(dialog).to_contain_text('fixture error page 1')
        dialog.get_by_role('button', name='关闭', exact=True).click()
        expect(opener).to_be_focused()
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), width


def check_error_detail(page, panel, width, mode, shots, requests, failures):
    list_opener = panel.locator('.ops-chart-actions').get_by_role('button', name='请求错误', exact=True)
    list_opener.click()
    listing = page.get_by_role('dialog', name='请求错误', exact=True)
    expect(listing).to_contain_text('fixture error page 1')
    failures.update(['/admin/ops/request-errors/27', '/admin/ops/request-errors/27/upstream-errors'])
    opener = listing.get_by_role('button', name='详情', exact=True)
    opener.click()
    detail = page.get_by_role('dialog', name='错误 #27', exact=True)
    expect(detail.get_by_test_id('error-detail-load-error')).to_be_visible()
    detail.locator('[data-action="retry-detail"]').click()
    expect(detail).to_contain_text('fixture-request-error-27')
    expect(detail).to_contain_text('fixture-with-a-long-email@example.invalid')
    expect(detail).to_contain_text('Synthetic upstream rate limit explanation')
    expect(detail.get_by_test_id('error-correlated-load-error')).to_be_visible()
    previous = sum(endpoint == '/admin/ops/request-errors/27' for endpoint, _ in requests)
    detail.locator('[data-action="retry-correlated"]').click()
    expect(detail).to_contain_text('fixture-correlated-request-39')
    assert sum(endpoint == '/admin/ops/request-errors/27' for endpoint, _ in requests) == previous
    assert detail.locator('.error-detail').evaluate('el => el.scrollWidth <= el.clientWidth + 1'), width
    assert detail.locator('.error-detail-fields').evaluate('''el => [...el.children].every(child => {
      const a=child.getBoundingClientRect(), b=el.getBoundingClientRect();
      return a.left>=b.left-1 && a.right<=b.right+1 && child.scrollWidth<=child.clientWidth+1;
    })'''), width
    assert page.evaluate('typeof window.injected') == 'undefined'
    page.evaluate("""window.__copiedDetail = ''; Object.defineProperty(navigator, 'clipboard', {
      configurable: true, value: {writeText: async value => {window.__copiedDetail = value}}});""")
    headers = detail.get_by_test_id('error-detail-reported-headers')
    headers.get_by_role('button', name='复制 x-gateway-user-id', exact=True).click()
    page.wait_for_function("window.__copiedDetail === 'x-gateway-user-id: fixture-user-4'")
    code = detail.locator('.p-code-block').first
    code.get_by_role('button', name='复制', exact=True).click()
    page.wait_for_function("window.__copiedDetail.includes('<script>window.injected=true</script>')")
    expect(code.locator('script')).to_have_count(0)
    code.locator('pre').focus()
    expect(code.locator('pre')).to_be_focused()
    if shots:
        detail.locator('.p-dialog-body').evaluate('el => el.scrollTop = 0')
        detail.screenshot(path=shots / f'ops-error-detail-top-{width}-{mode}.png', animations='disabled')
    toggle = detail.locator('.error-detail-event button[aria-expanded]')
    toggle.focus()
    toggle.press('Enter')
    expect(toggle).to_have_attribute('aria-expanded', 'true')
    expect(detail.locator('.error-detail-event .p-code-block')).to_contain_text('synthetic response')
    if shots:
        detail.locator('.error-detail-event').scroll_into_view_if_needed()
        detail.screenshot(path=shots / f'ops-error-detail-payload-{width}-{mode}.png', animations='disabled')
    detail.get_by_test_id('error-detail-back-to-list').click()
    expect(listing).to_contain_text('fixture error page 1')
    expect(opener).to_be_focused()
    listing.get_by_role('button', name='关闭', exact=True).click()
    expect(list_opener).to_be_focused()
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), width


def check_ip_lookup(page, panel, width, mode, shots, requests, failures):
    opener = panel.locator('.ops-chart-actions').get_by_role('button', name='请求错误', exact=True)
    opener.click()
    dialog = page.get_by_role('dialog', name='请求错误', exact=True)
    expect(dialog).to_contain_text('fixture error page 1')
    if width < 768:
        dialog.locator('.admin-record-details > summary').click()
    cell = dialog.locator('.ip-geo-cell')
    fetch = cell.get_by_role('button', name='获取地区', exact=True)
    expect(fetch).to_be_visible()
    if width < 1024:
        assert fetch.bounding_box()['height'] >= 44
    failures.add('/user/ip-geo')
    dialog.locator('.ip-geo-toolbar').get_by_role('button', name='批量获取地区', exact=True).click()
    expect(cell.get_by_role('button', name='获取失败', exact=True)).to_be_visible()
    expect(page.get_by_role('dialog')).to_have_count(1)
    cell.get_by_role('button', name='获取失败', exact=True).click()
    toggle = cell.get_by_role('button', name='ZZ · Fixture region · Synthetic city', exact=True)
    expect(toggle).to_be_visible()
    toggle.press('Enter')
    expect(toggle).to_have_attribute('aria-expanded', 'true')
    expect(cell.locator('.ip-geo-details')).to_contain_text('Etc/UTC')
    expect(cell.locator('.ip-geo-attribution')).to_have_attribute('referrerpolicy', 'no-referrer')
    assert '192.0.2.27' not in cell.locator('a').get_attribute('href')
    expect(page.get_by_role('dialog')).to_have_count(1)
    previous = sum(path == '/user/ip-geo' for path, _ in requests)
    refresh = cell.get_by_role('button', name='刷新地区信息', exact=True)
    refresh.click()
    expect(toggle).to_be_visible()
    assert sum(path == '/user/ip-geo' for path, _ in requests) == previous + 1
    expect(page.get_by_role('dialog')).to_have_count(1)
    assert cell.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), width
    if shots:
        cell.scroll_into_view_if_needed()
        if width >= 768:
            dialog.locator('.table-wrapper').evaluate('el => el.scrollLeft = el.scrollWidth')
        dialog.screenshot(path=shots / f'ops-ip-lookup-{width}-{mode}.png', animations='disabled')
    dialog.get_by_role('button', name='关闭', exact=True).click()
    expect(opener).to_be_focused()


def check_settings(page, panel, width, mode, shots, failures, writes):
    opener = panel.get_by_role('button', name='运维监控设置', exact=True)
    failures.add('/admin/ops/runtime/alert')
    opener.click()
    dialog = page.get_by_role('dialog', name='运维监控设置', exact=True)
    expect(dialog.locator('.p-alert')).to_be_visible()
    expect(dialog.get_by_role('button', name='保存', exact=True)).to_be_disabled()
    dialog.get_by_role('button', name='重试', exact=True).click()
    evaluation = dialog.get_by_label('评估间隔（秒）', exact=True)
    evaluation.fill('-')
    expect(dialog.get_by_role('button', name='保存', exact=True)).to_be_disabled()
    evaluation.fill('45')
    recipient = dialog.get_by_role('textbox', name='预警接收邮箱', exact=True)
    recipient.fill('invalid')
    recipient.press('Enter')
    expect(recipient).to_have_attribute('aria-invalid', 'true')
    recipient.fill('SECOND@EXAMPLE.INVALID')
    recipient.press('Enter')
    expect(dialog.locator('.ops-recipients')).to_contain_text('second@example.invalid')
    dialog.get_by_role('combobox', name='最低级别', exact=True).click()
    page.get_by_role('option', name='严重', exact=True).click()
    if shots:
        dialog.locator('.p-dialog-body').evaluate('el => el.scrollTop = 0')
        dialog.screenshot(path=shots / f'ops-settings-{width}-{mode}.png', animations='disabled')
    dialog.locator('summary').press('Enter')
    quota = dialog.get_by_label('默认 5h 用量阈值 (%)', exact=True)
    expect(quota).to_have_value('82.5')
    quota.fill('100.1')
    expect(dialog.get_by_role('button', name='保存', exact=True)).to_be_disabled()
    quota.fill('65.5')
    dialog.get_by_label('默认 7d 用量阈值 (%)', exact=True).fill('')
    dialog.get_by_label('错误日志保留天数', exact=True).fill('')
    expect(dialog.get_by_role('button', name='保存', exact=True)).to_be_disabled()
    dialog.get_by_label('错误日志保留天数', exact=True).fill('42')
    assert dialog.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), width
    assert dialog.locator('form').evaluate('el => el.scrollWidth <= el.clientWidth + 1'), width
    if shots:
        quota.scroll_into_view_if_needed()
        dialog.screenshot(path=shots / f'ops-settings-advanced-{width}-{mode}.png', animations='disabled')
    failures.add('/admin/ops/runtime/alert')
    dialog.get_by_role('button', name='保存', exact=True).click()
    expect(dialog.locator('.p-alert[data-tone="danger"]')).to_contain_text('部分设置未保存')
    expect(dialog.locator('.ops-settings-errors')).to_contain_text('fixture temporarily unavailable')
    expect(dialog.locator('.ops-settings-feedback')).to_be_focused()
    expect(quota).to_have_value('65.5')
    dialog.get_by_role('button', name='保存', exact=True).click()
    expect(dialog).to_have_count(0)
    expect(opener).to_be_focused()
    saved = {path: payload for path, payload in writes if path in SETTINGS_PATHS}
    assert saved['/admin/ops/runtime/alert']['evaluation_interval_seconds'] == 45
    assert saved['/admin/ops/advanced-settings']['openai_account_quota_auto_pause'] == dict(
        default_threshold_5h=0.655, default_threshold_7d=0)
    assert saved['/admin/ops/advanced-settings']['data_retention']['error_log_retention_days'] == 42
    assert saved['/admin/ops/email-notification/config']['alert']['min_severity'] == 'critical'
    assert saved['/admin/ops/email-notification/config']['report']['enabled'] is False
    assert saved['/admin/ops/email-notification/config']['report']['error_digest_enabled'] is True
    opener.click()
    dialog.locator('summary').press('Enter')
    expect(dialog.get_by_label('默认 5h 用量阈值 (%)', exact=True)).to_have_value('65.5')
    page.keyboard.press('Escape')
    expect(opener).to_be_focused()


def check_rules(page, panel, width, mode, shots, failures, writes):
    close_shared_announcement_drawer(page)
    failures.add('/admin/ops/alert-rules')
    panel.get_by_role('button', name='告警规则', exact=True).click()
    rules = page.get_by_role('dialog', name='告警规则', exact=True)
    expect(rules.locator('.p-alert')).to_be_visible()
    rules.get_by_role('button', name='重试', exact=True).click()
    expect(rules).to_contain_text('Fixture existing rule')
    rules.get_by_role('button', name='新建规则', exact=True).click()
    editor = page.get_by_role('dialog', name='新建告警规则', exact=True)
    editor.get_by_role('textbox', name='名称', exact=True).fill('Fixture created rule')
    editor.get_by_label('描述', exact=True).fill('Synthetic availability rule')
    editor.get_by_role('combobox', name='指标', exact=True).click()
    page.get_by_role('option', name='分组可用账号数', exact=True).click()
    editor.get_by_role('combobox', name='分组（group_id）', exact=True).fill('Gemini')
    page.get_by_role('option', name='Gemini primary', exact=True).click()
    threshold = editor.get_by_label('阈值', exact=True)
    threshold.fill('-')
    count = len(writes)
    editor.get_by_role('button', name='保存', exact=True).click()
    expect(threshold).to_have_value('-')
    assert len(writes) == count
    threshold.fill('1.25')
    editor.get_by_label('连续样本数（每分钟）', exact=True).fill('1.5')
    count = len(writes)
    editor.get_by_role('button', name='保存', exact=True).click()
    expect(editor).to_contain_text('连续样本数必须在 1 到 1440 之间')
    assert len(writes) == count
    editor.get_by_label('连续样本数（每分钟）', exact=True).fill('2')
    editor.get_by_role('switch', name='发送邮件通知', exact=True).click()
    failures.add('/admin/ops/alert-rules')
    editor.get_by_role('button', name='保存', exact=True).click()
    expect(editor.locator('.p-alert[data-tone="danger"]')).to_be_visible()
    expect(editor.get_by_role('textbox', name='名称', exact=True)).to_have_value('Fixture created rule')
    if shots:
        editor.screenshot(path=shots / f'ops-rule-editor-{width}-{mode}.png', animations='disabled')
    editor.get_by_role('button', name='保存', exact=True).click()
    expect(editor).to_have_count(0)
    expect(rules).to_contain_text('Fixture created rule')
    assert any(path == '/admin/ops/alert-rules' and data['threshold'] == 1.25 and data['filters'] == dict(group_id=12)
        and data['notify_email'] is False for path, data in writes)
    rules.get_by_role('button', name='编辑 Fixture existing rule', exact=True).click()
    editor = page.get_by_role('dialog', name='编辑告警规则', exact=True)
    editor.get_by_label('阈值', exact=True).fill('2.5')
    editor.get_by_role('button', name='保存', exact=True).click()
    expect(editor).to_have_count(0)
    assert any(path == '/admin/ops/alert-rules/42' and data['threshold'] == 2.5 and data['filters']['platform'] == 'gemini' for path, data in writes)
    rules.get_by_role('button', name='删除 Fixture created rule', exact=True).click()
    confirmation = page.get_by_role('dialog', name='确认删除该规则？', exact=True)
    expect(confirmation.get_by_role('button', name='取消', exact=True)).to_be_focused()
    failures.add('/admin/ops/alert-rules/43')
    confirmation.get_by_role('button', name='删除', exact=True).click()
    expect(confirmation.locator('.p-alert')).to_be_visible()
    confirmation.get_by_role('button', name='删除', exact=True).click()
    expect(confirmation).to_have_count(0)
    expect(rules).not_to_contain_text('Fixture created rule')
    expect(rules.locator('#ops-alert-rules-heading')).to_be_focused()
    expect(rules).not_to_contain_text('admin.ops.')
    if shots:
        rules.screenshot(path=shots / f'ops-rules-{width}-{mode}.png', animations='disabled')
    rules.get_by_role('button', name='关闭', exact=True).click()
    expect(rules).to_have_count(0)
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), width


def check_alerts(page, panel, width, mode, shots, requests, failures, writes):
    close_shared_announcement_drawer(page)
    events = panel.locator('.ops-alert-events')
    expect(events).to_contain_text('Fixture alert 1')
    expect(events).not_to_contain_text('admin.ops.')
    events.get_by_role('combobox', name='级别', exact=True).click()
    page.get_by_role('option', name='P1', exact=True).click()
    expect(events.get_by_role('combobox', name='级别', exact=True)).to_contain_text('P1')
    events.locator('.ops-alert-more').get_by_role('button', name='加载更多', exact=True).click()
    expect(events).to_contain_text('Fixture alert 12')
    assert any(path.endswith('/alert-events') and query.get('severity') == ['P1'] for path, query in requests)
    assert any(path.endswith('/alert-events') and query.get('before_id') == ['10'] for path, query in requests)
    failures.add('/admin/ops/alert-events')
    events.locator('.ops-alert-heading').first.get_by_role('button', name='刷新', exact=True).click()
    expect(events.locator(':scope > .p-alert')).to_be_visible()
    expect(events).to_contain_text('Fixture alert 1')
    events.locator(':scope > .p-alert').get_by_role('button', name='重试', exact=True).click()
    expect(events.locator(':scope > .p-alert')).to_have_count(0)
    events.get_by_role('button', name='Fixture alert 1', exact=True).click()
    dialog = page.get_by_role('dialog')
    expect(dialog).to_contain_text('0.00 / 99.00')
    assert dialog.get_by_role('link', name='查看规则').get_attribute('href') == '/admin/ops?open_alert_rules=1&alert_rule_id=42'
    failures.add('/admin/ops/alert-events')
    dialog.get_by_role('combobox', name='时间范围', exact=True).click()
    page.get_by_role('option', name='近30天', exact=True).click()
    expect(dialog.locator('.ops-alert-history .p-alert')).to_be_visible()
    dialog.locator('.ops-alert-history').get_by_role('button', name='重试', exact=True).click()
    expect(dialog.locator('.ops-alert-history .p-alert')).to_have_count(0)
    expect(dialog).to_contain_text('0.00 / 99.00')
    dialog.get_by_role('combobox', name='忽略此告警', exact=True).click()
    page.get_by_role('option', name='近24小时', exact=True).click()
    dialog.get_by_role('button', name='忽略此告警', exact=True).click()
    expect(dialog).to_contain_text('已静默该告警')
    assert any(path == '/admin/ops/alert-silences' and data['rule_id'] == 42 and data['platform'] == 'gemini'
        and data['group_id'] == 12 and data['region'] == 'local' for path, data in writes)
    failures.add('/admin/ops/alert-events/1/status')
    dialog.get_by_role('button', name='标记为已解决', exact=True).click()
    expect(dialog.locator('.p-alert[data-tone="danger"]')).to_be_visible()
    dialog.get_by_role('button', name='标记为已解决', exact=True).click()
    expect(dialog).to_contain_text('已标记为手动解决')
    expect(dialog.locator('.ops-alert-badges')).to_contain_text('手动已解决')
    assert any(path == '/admin/ops/alert-events/1/status' and data == dict(status='manual_resolved') for path, data in writes)
    bounds = dialog.bounding_box()
    assert bounds['x'] >= 0 and bounds['x'] + bounds['width'] <= width + 1, bounds
    expect(dialog).not_to_contain_text('admin.ops.')
    if shots:
        dialog.screenshot(path=shots / f'ops-alert-detail-{width}-{mode}.png', animations='disabled')
    dialog.get_by_role('button', name='关闭', exact=True).click()
    expect(dialog).to_have_count(0)
    expect(events.get_by_role('button', name='Fixture alert 1', exact=True)).to_be_focused()
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), width
    if shots:
        events.screenshot(path=shots / f'ops-alerts-{width}-{mode}.png', animations='disabled')


def check_tokens(page, panel, width, mode, shots, requests, failures):
    close_shared_announcement_drawer(page)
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
    close_shared_announcement_drawer(page)
    logs = panel.locator('.ops-logs')
    expect(logs).to_contain_text('fixture log page 1')
    expect(logs.locator('.ops-log-metrics')).to_contain_text('1400')
    control_surfaces = logs.locator('.ops-log-toolbar .p-select-trigger, .ops-log-toolbar .p-input').evaluate_all('''elements => {
      const scope = document.querySelector('.ops-logs');
      const probe = document.createElement('span');
      scope.append(probe);
      const expected = token => {
        probe.style.backgroundColor = `var(${token})`;
        return getComputedStyle(probe).backgroundColor;
      };
      const surface = expected('--p-color-surface');
      const text = (() => {
        probe.style.backgroundColor = 'transparent';
        probe.style.color = 'var(--p-color-text)';
        return getComputedStyle(probe).color;
      })();
      probe.remove();
      return elements.map(element => ({
        className: element.className,
        background: getComputedStyle(element, element.matches('.p-input') && matchMedia('(max-width: 767px)').matches ? '::before' : null).backgroundColor,
        color: getComputedStyle(element).color,
        expectedSurface: surface,
        expectedText: text
      }));
    }''')
    assert control_surfaces and all(
        control['background'] == control['expectedSurface'] and control['color'] == control['expectedText']
        for control in control_surfaces
    ), f'System-log controls must use theme surface and text tokens at {width}/{mode}: {control_surfaces}'
    table = logs.locator('.ops-log-table')
    if width < 1024:
        expect(table.locator('.data-table-column-resizer')).to_have_count(0)
    else:
        splitters = table.locator('.data-table-column-resizer')
        expect(splitters).to_have_count(4)
        host_splitter = splitters.nth(1)
        default_width = host_splitter.get_attribute('aria-valuenow')
        assert default_width
        host_splitter.press('ArrowRight')
        resized_width = str(int(default_width) + 16)
        expect(host_splitter).to_have_attribute('aria-valuenow', resized_width)
        host_splitter.dispatch_event('dblclick')
        expect(host_splitter).to_have_attribute('aria-valuenow', default_width)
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
    runtime.locator('summary').click()
    expect(runtime).to_have_attribute('open', '')
    # PSwitch keeps the visible label in the button content. Use the stable
    # switch order here so the fixture remains independent of browser name
    # computation for mixed text-node labels.
    expect(runtime.locator('[role="switch"]').nth(2)).to_have_attribute('aria-checked', 'false')
    sample = runtime.get_by_label('采样初始条数', exact=True)
    count = len(writes)
    sample.fill('-')
    expect(sample).to_have_value('-')
    expect(runtime.get_by_role('button', name='保存并应用', exact=True)).to_be_disabled()
    sample.fill('1.5')
    expect(runtime.get_by_role('button', name='保存并应用', exact=True)).to_be_disabled()
    assert len(writes) == count
    sample.fill('100')
    runtime.get_by_role('combobox', name='运维日志保留天数', exact=True).click()
    page.get_by_role('option', name='7 天', exact=True).click()
    runtime.get_by_role('combobox', name='请求日志保留天数', exact=True).click()
    page.get_by_role('option', name='永久保留', exact=True).click()
    with page.expect_response(lambda response: urlsplit(response.url).path == '/api/v1/admin/ops/runtime/logging'
                              and response.request.method != 'GET'):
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
    retention = runtime.get_by_label('运维日志保留天数 · 自定义天数', exact=True)
    retention.fill('-')
    expect(retention).to_have_value('-')
    expect(runtime.get_by_role('button', name='保存并应用', exact=True)).to_be_disabled()
    retention.fill('42')
    with page.expect_response(lambda response: urlsplit(response.url).path == '/api/v1/admin/ops/runtime/logging'
                              and response.request.method != 'GET'):
        runtime.get_by_role('button', name='保存并应用', exact=True).click()
    assert writes[-1][1]['retention_days'] == 42
    expect(logs).not_to_contain_text('admin.ops.')
    assert logs.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), width
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), width
    # Toasts use the shared PIconButton adapter; the old toast-close class was
    # removed with the legacy notification surface. Keep draining the visible
    # queue because a newly revealed toast can mount after the previous click.
    toasts = page.locator('.toast-panel')
    close_buttons = page.locator('.toast-panel .p-icon-button')
    for _ in range(10):
        if toasts.count() == 0:
            break
        close_buttons.first.click()
        page.wait_for_timeout(50)
    expect(page.locator('.toast-panel')).to_have_count(0)
    logs.locator('button[aria-controls="ops-log-filters"]').click()
    if shots:
        runtime.screenshot(path=shots / f'ops-log-settings-{width}-{mode}.png', animations='disabled')
    runtime.locator('summary').press('Enter')
    if shots:
        logs.screenshot(path=shots / f'ops-logs-{width}-{mode}.png', animations='disabled')


def check_tooltips(page, panel, width, mode, shots):
    buttons = panel.locator('.p-page-header .p-actions > button')
    expect(buttons).to_have_count(4)
    tip = page.get_by_role('tooltip')
    for button in buttons.all():
        button.focus()
        expect(tip).to_be_visible()
        expect(tip).to_have_text(button.get_attribute('aria-label'))
        assert button.get_attribute('aria-describedby') == tip.get_attribute('id')
        button.press('Escape')
        expect(tip).to_have_count(0)
        expect(button).to_be_focused()
    settings = buttons.nth(2)
    settings.click()
    dialog = page.get_by_role('dialog', name='运维监控设置', exact=True)
    expect(dialog).to_be_visible()
    close = dialog.locator('header > button')
    close.focus()
    expect(tip).to_be_visible()
    assert tip.evaluate("el => el.matches(':popover-open')")
    if shots and width in [390, 1440]:
        page.screenshot(path=shots / f'ops-tooltip-dialog-{width}-{mode}.png')
    close.press('Escape')
    expect(tip).to_have_count(0)
    expect(dialog).to_be_visible()
    expect(close).to_be_focused()
    close.press('Escape')
    expect(dialog).to_have_count(0)
    expect(settings).to_be_focused()
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')


def close_shared_announcement_drawer(page):
    """Dismiss the async session announcement before page-level interactions."""
    backdrop = page.locator('[data-test="announcement-drawer-backdrop"]')
    if backdrop.is_visible():
        page.keyboard.press('Escape')
        expect(backdrop).to_have_count(0)


def check(browser, port, width, mode, shots, section='all'):
    palette = {320: 'teal', 768: 'coral', 1024: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=960), has_touch=width < 1024,
        locale='zh-CN', color_scheme=mode, reduced_motion='reduce', service_workers='block')
    errors, writes, requests = [], [], []
    failures = set()
    resolved_alerts = set()
    alert_rules = [dict(ALERT_RULE)]
    settings = {path: deepcopy(FIXTURES[path]) for path in SETTINGS_PATHS}
    overview_sample = dict(OVERVIEW, upstream_error_rate=0.032, upstream_error_count_excl_429_529=32,
                           ttft=dict(OVERVIEW['ttft'], max_ms=None), system_metrics=dict(METRICS,
                           memory_usage_percent=87, memory_used_mb=7127, redis_ok=False))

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
            if path == '/user/ip-geo':
                assert not url.query
                assert payload == {'ips': ['192.0.2.27']}
                return route.fulfill(json=dict(code=0, data=[dict(ip='192.0.2.27', country_code='ZZ',
                    region='Fixture region', city='Synthetic city', organization='Fixture organization',
                    timezone='Etc/UTC', accuracy=0, latitude='0', longitude='0', source='dbip')]))
            if path in SETTINGS_PATHS:
                settings[path] = payload
                return route.fulfill(json=dict(code=0, data=payload))
            if path == '/admin/ops/system-logs/cleanup':
                return route.fulfill(json=dict(code=0, data=dict(deleted=1)))
            if path == '/admin/ops/runtime/logging':
                return route.fulfill(json=dict(code=0, data=payload))
            if path == '/admin/ops/runtime/logging/reset':
                return route.fulfill(json=dict(code=0, data=FIXTURES['/admin/ops/runtime/logging']))
            if path == '/admin/ops/alert-silences':
                return route.fulfill(json=dict(code=0, data=None))
            if path.startswith('/admin/ops/alert-events/') and path.endswith('/status'):
                resolved_alerts.add(int(path.split('/')[-2]))
                return route.fulfill(json=dict(code=0, data=None))
            if path == '/admin/ops/alert-rules':
                row = dict(payload, id=43, updated_at=STAMP)
                alert_rules.append(row)
                return route.fulfill(json=dict(code=0, data=row))
            if path.startswith('/admin/ops/alert-rules/'):
                rule_id = int(path.split('/')[-1])
                if request.method == 'DELETE':
                    alert_rules[:] = [row for row in alert_rules if row['id'] != rule_id]
                    return route.fulfill(json=dict(code=0, data=None))
                row = dict(payload, id=rule_id, updated_at=STAMP)
                alert_rules[:] = [row if item['id'] == rule_id else item for item in alert_rules]
                return route.fulfill(json=dict(code=0, data=row))
            return route.abort()
        # Keep the shared session overlay out of this page-focused fixture. The
        # announcement drawer has its own browser check and can otherwise cover
        # controls while its asynchronous popup queue is being populated.
        if path == '/announcements':
            return route.fulfill(json=[])
        if path in SETTINGS_PATHS:
            return route.fulfill(json=dict(code=0, data=settings[path]))
        if path in ['/admin/ops/request-errors/summary', '/admin/ops/upstream-errors/summary']:
            return route.fulfill(json=dict(code=0, data=SUMMARY))
        if path in ['/admin/ops/request-errors', '/admin/ops/upstream-errors']:
            current = int(parse_qs(url.query).get('page', ['1'])[0])
            row = dict(FIXTURES['/admin/ops/request-errors/27'], message=f'fixture error page {current}',
                group_id=12, group_name='Gemini primary', platform='gemini', user_id=4,
                user_email='fixture@example.invalid')
            if section == 'ip':
                row['client_ip'] = '192.0.2.27'
            return route.fulfill(json=dict(code=0, data=dict(items=[row], total=40, page=current, page_size=10)))
        if path == '/admin/ops/upstream-errors/27':
            return route.fulfill(json=dict(code=0, data=FIXTURES['/admin/ops/request-errors/27']))
        if path == '/admin/ops/requests':
            query = parse_qs(url.query)
            current = int(query.get('page', ['1'])[0])
            kind = query.get('kind', ['all'])[0]
            rows = [dict(kind='error' if kind != 'success' and i == 3 else 'success',
                created_at=STAMP, request_id=f'fixture-request-{current}-{i}' + ('-long-identifier' * 6 if i == 2 else ''), platform='gemini',
                model=f'fixture request page {current}', account_id=6,
                duration_ms=9876, first_token_ms=[321, 0, None][i-1],
                status_code=429 if i == 3 and kind != 'success' else 200,
                error_id=27 if i == 3 and kind != 'success' else None) for i in range(1, 4)]
            return route.fulfill(json=dict(code=0, data=dict(items=rows, total=23)))
        if path == '/admin/ops/alert-rules':
            return route.fulfill(json=dict(code=0, data=alert_rules))
        if path == '/admin/ops/alert-events':
            query = parse_qs(url.query)
            result = ALERT_ROWS[:3] if query.get('limit') == ['20'] else ALERT_ROWS[10:] if 'before_id' in query else ALERT_ROWS[:10]
            result = [dict(row, status='manual_resolved', resolved_at=STAMP) if row['id'] in resolved_alerts else row for row in result]
            return route.fulfill(json=dict(code=0, data=result))
        if path.startswith('/admin/ops/alert-events/'):
            row = ALERT_ROWS[int(path.split('/')[-1]) - 1]
            result = dict(row, status='manual_resolved', resolved_at=STAMP) if row['id'] in resolved_alerts else row
            return route.fulfill(json=dict(code=0, data=result))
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
        if section == 'overview' and path in ['/admin/ops/dashboard/snapshot-v2', '/admin/ops/dashboard/overview']:
            data = overview_sample if path.endswith('/overview') else dict(FIXTURES[path], overview=overview_sample)
            return route.fulfill(json=dict(code=0, data=data))
        if section == 'overview' and path == '/admin/ops/realtime-traffic' and overview_sample['request_count_total'] == 0:
            summary = dict(FIXTURES[path]['summary'], qps=overview_sample['qps'], tps=overview_sample['tps'])
            return route.fulfill(json=dict(code=0, data=dict(enabled=True, summary=summary)))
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
    # The shared session overlay may surface an unread announcement on first load.
    # Close it before interacting with the ops surface so the check covers the page
    # controls instead of depending on overlay timing.
    announcement_backdrop = page.locator('[data-test="announcement-drawer-backdrop"]')
    if announcement_backdrop.count():
        page.keyboard.press('Escape')
        expect(announcement_backdrop).to_have_count(0)
    header_icons = page.locator('.app-header-actions button svg')
    expect(header_icons).to_have_count(3)
    icon_sizes = header_icons.evaluate_all(
        "icons => icons.map(icon => { const rect = icon.getBoundingClientRect(); return [rect.width, rect.height] })"
    )
    icon_size = 16 if width < 768 else 18
    assert all(abs(width_px - icon_size) < 0.5 and abs(height_px - icon_size) < 0.5
        for width_px, height_px in icon_sizes), icon_sizes
    header_buttons = page.locator('.app-header-actions button:has(svg)')
    expect(header_buttons).to_have_count(3)
    button_sizes = header_buttons.evaluate_all(
        "buttons => buttons.map(button => { const rect = button.getBoundingClientRect(); return [rect.width, rect.height] })"
    )
    expected_button_size = 44 if width < 1024 else 36
    assert all(size == [expected_button_size, expected_button_size] for size in button_sizes), button_sizes
    panel = page.locator('.ops-dashboard')
    expect(panel.locator('.ops-health-score')).to_contain_text('96')
    if section == 'overview':
        close_shared_announcement_drawer(page)
        header = panel.locator('.ops-overview')
        expect(header.locator('.ops-upstream-errors .ops-value')).to_have_attribute('data-tone', 'danger')
        expect(header.locator('.ops-ttft dd').last).to_have_attribute('data-tone', 'neutral')
        expect(header.locator('.ops-resources strong').nth(1)).to_have_attribute('data-tone', 'warning')
        assert header.evaluate('''el => {
            const rgb = selector => getComputedStyle(el.querySelector(selector)).color.match(/[0-9]+/g).map(Number);
            const green = ([r, g, b]) => g > r && g > b;
            const red = ([r, g, b]) => r > g && r > b;
            return green(rgb('.ops-health-score')) && green(rgb('.ops-refresh-state .p-status')) &&
                green(rgb('.ops-resources strong')) && red(rgb('.ops-upstream-errors .ops-value')) &&
                red(rgb('.ops-resources strong[data-tone=danger]'));
        }'''), (width, mode)
        assert header.locator('.ops-metric, .ops-panel').evaluate_all('''cards => cards.length === 15 &&
            cards.every(el => el.scrollWidth <= el.clientWidth + 1 && getComputedStyle(el).borderTopWidth === '1px')'''), (width, mode)
        if shots:
            header.screenshot(path=shots / f'overview-{width}-{mode}.png', animations='disabled')
        summary = header.locator('.ops-health summary')
        summary.press('Enter')
        expect(header.locator('.ops-diagnosis')).to_be_visible()
        summary.press('Enter')
        active = overview_sample.copy()
        zero = dict(current=0, peak=0, avg=0)
        overview_sample.update(health_score=100, request_count_total=0, request_count_sla=0, success_count=0,
            sla=0, error_rate=0, upstream_error_rate=0, error_count_total=0, business_limited_count=0,
            upstream_error_count_excl_429_529=0, error_count_sla=0, upstream_429_count=0, token_consumed=0,
            ttft={}, duration={}, output_tps=dict(sample_count=0), qps=zero, tps=zero, system_metrics=METRICS)
        refresh = header.get_by_role('button', name='刷新', exact=True)
        refresh.click()
        expect(header.locator('.ops-health-label')).to_contain_text('待机')
        expect(header.locator('.ops-live-metrics dd')).to_have_text(['0.0', '0.0'])
        for selector in ['.ops-health-gauge', '.ops-sla .ops-value', '.ops-ttft .ops-value']:
            expect(header.locator(selector)).to_have_attribute('data-tone', 'neutral')
        expect(header.locator('.ops-request-errors .ops-value')).to_have_text('0.00%')
        if shots:
            header.screenshot(path=shots / f'idle-{width}-{mode}.png', animations='disabled')
        overview_sample.update(active)
        refresh.click()
        expect(header.locator('.ops-health-score')).to_contain_text('96')
    if section == 'header':
        assert not errors, errors
        context.close()
        print('ops header icon sizing', width, mode, 'passed', flush=True)
        return
    if section == 'tooltips':
        check_tooltips(page, panel, width, mode, shots)
        assert not errors, errors
        assert not writes, writes
        context.close()
        print('ops', section, width, mode, 'passed', flush=True)
        return
    if section == 'numeric':
        check_logs(page, panel, width, mode, shots, requests, failures, writes)
        check_rules(page, panel, width, mode, shots, failures, writes)
        assert not errors, errors
        context.close()
        print('ops', section, width, mode, 'passed', flush=True)
        return
    if section == 'settings':
        check_settings(page, panel, width, mode, shots, failures, writes)
        assert not errors, errors
        assert all(path in SETTINGS_PATHS for path, _ in writes), writes
        context.close()
        print('ops', section, width, mode, 'passed', flush=True)
        return
    if section == 'logs':
        check_logs(page, panel, width, mode, shots, requests, failures, writes)
        assert not errors, errors
        assert all(path in ['/admin/ops/system-logs/cleanup', '/admin/ops/runtime/logging',
            '/admin/ops/runtime/logging/reset'] for path, _ in writes), writes
        context.close()
        print('ops', section, width, mode, 'passed', flush=True)
        return
    if section in ['requests', 'errors', 'summaries', 'detail', 'ip']:
        check_section = {'requests': check_requests, 'errors': check_error_lists, 'summaries': check_summaries,
            'detail': check_error_detail, 'ip': check_ip_lookup}[section]
        check_section(page, panel, width, mode, shots, requests, failures)
        assert not errors, errors
        assert all(path == '/user/ip-geo' for path, _ in writes) if section == 'ip' else not writes, writes
        context.close()
        print('ops', section, width, mode, 'passed', flush=True)
        return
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
    close_shared_announcement_drawer(page)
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
    assert header.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), width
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
    if section == 'overview':
        context.close()
        print('ops overview', width, mode, 'passed', flush=True)
        return
    check_requests(page, panel, width, mode, shots, requests, failures)
    check_error_lists(page, panel, width, mode, shots, requests, failures)
    check_error_detail(page, panel, width, mode, shots, requests, failures)
    check_summaries(page, panel, width, mode, shots, requests, failures)
    check_tokens(page, panel, width, mode, shots, requests, failures)
    check_logs(page, panel, width, mode, shots, requests, failures, writes)
    check_alerts(page, panel, width, mode, shots, requests, failures, writes)
    check_rules(page, panel, width, mode, shots, failures, writes)
    check_settings(page, panel, width, mode, shots, failures, writes)
    assert not errors, errors
    assert all(path in ['/admin/ops/system-logs/cleanup', '/admin/ops/runtime/logging', '/admin/ops/runtime/logging/reset',
        '/admin/ops/alert-silences', '/admin/ops/alert-events/1/status', '/admin/ops/alert-rules',
        '/admin/ops/alert-rules/42', '/admin/ops/alert-rules/43', *SETTINGS_PATHS] for path, _ in writes)
    context.close()
    print('ops overview, logging, alerts and settings', width, mode, 'passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1280, 1440])
    parser.add_argument('--themes', nargs='+', default=['light', 'dark'])
    parser.add_argument('--section', choices=['all', 'overview', 'requests', 'errors', 'summaries', 'detail', 'ip', 'logs', 'settings', 'numeric', 'tooltips', 'header'], default='all')
    args = parser.parse_args()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        chrome = playwright.chromium.launch(executable_path='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
        for width in args.widths:
            for mode in args.themes:
                check(chrome, args.port, width, mode, args.screenshots, args.section)
        chrome.close()
