"""Check audit list, configuration and dialogs against local fixtures only."""
import argparse
import json
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright
from check_admin import ADMIN, mock_api
from check_operations import MOCKS
from check_public import intercept


def event(index):
    snapshot = dict(request_id=f'trial-{index}', username='Demo', user_email='member.'+'a'*42+'@example.test',
                    api_key_name='测试密钥', group_name='试用组', model='demo/model-'+('test-'*6), protocol='chat',
                    stage='http', endpoint='/v1/chat/completions', prompt_hash='a'*64,
                    redacted_preview='请汇总 [已隐藏] 的邮件记录', full_prompt='only-in-details-'+'x'*96)
    return dict(id=index, job_id=index, decision='flag', action='Warn', risk_level='high', categories=['pii'],
                matched_scanners=['pii'], scanner_scores={'pii': 1}, scanner_evidence={'pii': 'PII'},
                scanner_backend='demo', scanner_version='v1', guard_endpoint_id='test-1', policy_id='priority',
                policy_version=1, config_version=1, chunk_total=1, latency_ms=20, issue_summaries=[],
                snapshot=snapshot, created_at='2026-12-21T02:00:00Z')


def check(browser, args, width, theme):
    palette = {320: 'teal', 768: 'coral', 1024: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=900), has_touch=width < 1024,
                                  locale='zh-CN', reduced_motion='reduce', service_workers='block')
    settings = dict(MOCKS['/settings/public'], risk_control_enabled=True)
    endpoint = dict(id='test-1', name='Guard One', protocol='openai_compatible', base_url='https://example.test/guard',
                    model='demo/guard', timeout_ms=3000, input_limit=4000, enabled=True, has_token=True, token_status='configured')
    config = dict(enabled=True, blocking_enabled=False, blocking_latest_turn_only=False, store_pass_events=False,
                  effective_mode='async_audit', strategy='priority', worker_count=4, queue_capacity=100,
                  scanners=['pii'], all_groups=False, group_ids=[7, 99], endpoints=[endpoint], config_version=7,
                  updated_at='2026-12-21T11:00:00Z', updated_by=1, change_summary='')
    runtime = dict(process_status='running', effective_mode='async_audit', active_config_version=7,
                   expected_config_version=7, worker_total=4, worker_active=1, queue_capacity=100,
                   queue=dict(queued=0, processing=1, retry=0, done=105, failed=0, active=1), processed_total=105,
                   failed_total=0, enqueued_total=106, dropped_total=0, database_status='ok', redis_status='ok',
                   guard_metrics=dict(total=105, allowed=90, flagged=10, blocked=5, unavailable=0, timeouts=0,
                                      failovers=0, latency_p95_ms=42), endpoints={})
    rows = [event(i) for i in range(1, 4)]
    fixtures = {'/settings/public': settings, '/auth/me': ADMIN, '/admin/prompt-audit/config': config,
                '/admin/prompt-audit/runtime': runtime, '/admin/prompt-audit/events/1': rows[0],
                '/admin/prompt-audit/events': dict(items=rows, total=3, page=1, page_size=20, pages=1),
                '/admin/groups/all': [dict(id=7, name='测试分组', platform='openai', status='active')]}
    errors, queries, previews = [], [], []

    def respond(route):
        req, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if req.resource_type == 'document':
            return intercept(route, args.port, settings)
        if not url.path.startswith('/api/'):
            return route.continue_()
        path = url.path.removeprefix('/api/v1')
        if req.method == 'POST' and path == '/admin/prompt-audit/events/delete-preview':
            previews.append(req.post_data_json)
            return route.fulfill(json=dict(code=0, data=dict(matched_count=3, filter_summary={}, filter_hash='b'*64,
                snapshot_max_id=3, confirmation_token='mock-only', expires_at='2026-12-21T12:15:00Z')))
        if req.method != 'GET':
            errors.append((path, req.method))
            return route.abort()
        if path == '/admin/prompt-audit/events':
            queries.append(parse_qs(url.query))
        if path in fixtures:
            return route.fulfill(json=dict(code=0, data=fixtures[path]))
        return mock_api(route, args.port)

    context.route('**/*', respond)
    context.add_init_script(f"""
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', JSON.stringify({json.dumps(ADMIN)}));
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('passion-ui.appearance.v1', '{json.dumps(dict(palette=palette))}');
      localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
    """)
    page = context.new_page()
    page.set_default_timeout(8000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/admin/prompt-audit')
    root = page.locator('.audit-page')
    row = root.locator('[data-test="event-1"]')
    dialog = page.locator('dialog[open]')

    def capture(name):
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1'), name
        assert page.locator('.p-dialog-body:visible, .p-record:visible, .p-table-scroll:visible, .detail-panel:visible').evaluate_all(
            'nodes => nodes.every(e => e.scrollWidth <= e.clientWidth + 1)'), name
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'{name}-{width}-{theme}.png')

    expect(row).to_be_visible()
    expect(root.locator('.events')).not_to_contain_text('only-in-details')
    # EventWorkspace switches on its actual content container width. A 1280px
    # viewport still leaves less than 1000px after the admin sidebar and page
    # gutters, so viewport width alone is not the responsive breakpoint.
    content_width = root.evaluate('element => element.clientWidth')
    expect(root.locator('.p-record' if content_width < 1000 else '.p-table').first).to_be_visible()
    capture('events')
    row.get_by_role('checkbox').check()
    expect(root.get_by_text('删除选中项（1）')).to_be_visible()
    detail = row.locator('[aria-label$="#1"]').first
    detail.click()
    expect(dialog.locator('[data-test="summary-prompt-full"]')).to_contain_text('only-in-details')
    dialog.locator('[role="tab"][data-value="risks"]').click()
    expect(dialog.locator('[data-test="risk-guard-return"]')).to_contain_text('pii')
    capture('risks')
    page.keyboard.press('Escape')
    expect(detail).to_be_focused()
    root.locator('.p-controls button[aria-expanded]').click()
    root.locator('[data-test="filter-risk_level"]').click()
    page.get_by_role('option', name='高', exact=True).click()
    root.get_by_role('searchbox', name='关键词').fill('sample')
    root.get_by_role('searchbox', name='关键词').press('Enter')
    expect(row.get_by_role('checkbox')).not_to_be_checked()
    assert queries[-1]['risk_level'] == ['high'] and queries[-1]['keyword'] == ['sample']
    root.locator('[data-test="filter-delete"]').click()
    dialog.locator('[data-test="run-delete-preview"]').click()
    expect(dialog.locator('[data-test="delete-preview-result"]')).to_be_visible()
    assert previews[0]['risk_level'] == 'high' and previews[0]['keyword'] == 'sample'
    capture('preview')
    dialog.locator('[data-test="filter-risk_level"]').click()
    page.get_by_role('option', name='低', exact=True).click()
    expect(dialog.locator('[data-test="delete-preview-empty"]')).to_be_visible()
    page.keyboard.press('Escape')
    root.locator('[role="tab"][data-value="config"]').click()
    expect(root.locator('.runtime-stats').first).to_contain_text('运行中')
    capture('config')
    root.locator('[data-test="blocking-toggle"]').click()
    expect(dialog).to_contain_text('开启同步阻止')
    page.keyboard.press('Escape')
    expect(root.locator('[data-test="blocking-toggle"]')).to_have_attribute('aria-checked', 'false')
    root.locator('[aria-label$="Guard One"][title]').first.click()
    expect(dialog.locator('input[type="password"]')).to_have_value('')
    capture('endpoint')
    dialog.locator('input[inputmode="url"]').fill('https://mock.test/guard')
    dialog.locator('[data-test="save-endpoint"]').click()
    expect(root.locator('[data-test="save-config"]')).to_be_enabled()
    root.locator('[role="tab"][data-value="events"]').click()
    root.locator('[role="tab"][data-value="config"]').click()
    expect(root.locator('.endpoint-name')).to_contain_text('mock.test')
    root.locator('.policy-columns').scroll_into_view_if_needed()
    expect(root.locator('.policy-scanners input')).to_have_count(9)
    capture('policy')
    assert not errors, errors
    context.close()
    print('prompt audit', width, theme, 'passed', flush=True)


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
