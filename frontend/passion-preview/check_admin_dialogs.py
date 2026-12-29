"""Check the real account, group and settings dialogs with isolated data."""
import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_admin import ADMIN, GROUP, mock_api
from check_operations import MOCKS
from check_public import intercept
from check_settings import settings_fixtures


GROUPS = [dict(id=i, name=name, platform='anthropic', enabled=i == 1) for i, name in enumerate(
    ['Claude', 'Long-' + 'production_' * 6, 'Backup', 'Example', 'Archive'], 1)]
DAYS = [dict(date=f'2026-12-{i:02}', label=f'12/{i}', requests=i * 117, tokens=i * 2305,
             cost=i * 12, actual_cost=i * 12, user_cost=i * 13, upstream_errors=i % 3) for i in range(1, 22)]
BREAKDOWN = dict(requests=3897, total_tokens=67890, cost=586, actual_cost=342, input_tokens=35670, output_tokens=32220)
STATS = dict(history=DAYS, summary=dict(
    days=30, actual_days_used=21, total_cost=123456.78, total_user_cost=154000, total_standard_cost=185000,
    total_requests=1873456, total_tokens=5983200400, avg_daily_cost=5878.9, avg_daily_user_cost=7333,
    avg_daily_requests=89212, avg_daily_tokens=284914300, avg_duration_ms=12700, total_upstream_errors=21,
    today_upstream_errors=0, today=DAYS[-1], highest_cost_day=DAYS[-1], highest_request_day=DAYS[-1]),
    models=[dict(BREAKDOWN, model='claude-' + 'long_model_' * 5)],
    endpoints=[dict(BREAKDOWN, endpoint='/v1/chat/completions')],
    upstream_endpoints=[dict(BREAKDOWN, endpoint='/v1/messages')])
BASE = '/admin/category-default-groups'
CATALOG = f"/admin/groups/{GROUP['id']}/client-models"
MODEL_NAMES = ['gemini/public-name', 'long-' + 'model_' * 10, 'failed-test']
RULE_NAME = 'Capacity-' + 'long_rule_' * 6
FALLBACK = dict(status=502, code='temporary', message='Please try again.')
FIXTURES = {
    **MOCKS,
    **settings_fixtures(),
    '/admin/settings/public-gateway-errors': dict(
        fallback=FALLBACK, bad_request_fallback=dict(status=400, code='bad_request', message='Invalid request.'),
        rules=[dict(id='capacity', name=RULE_NAME, priority=1, enabled=True, upstream_statuses=[429, 503],
                    pattern='(?i)capacity', status=503, code='busy', message='retry_' * 20)]),
    '/admin/error-passthrough-rules': [dict(id=17, priority=1, name=RULE_NAME, enabled=True,
        description='Description-' * 6, error_codes=[429, 503], keywords=['capacity'], platforms=['gemini'],
        match_mode='any', passthrough_code=True, passthrough_body=False, custom_message='Try again.',
        response_code=None, skip_monitoring=True)],
    CATALOG: dict(object='list', data=[dict(id=name) for name in MODEL_NAMES]),
    '/admin/trials/config': dict(enabled=True, amount=15, ai_base_url='https://example.test/api',
                                 ai_model='example', ai_key_configured=True),
    '/admin/accounts/3/stats': STATS,
    '/admin/model-probes/config/groups': dict(items=GROUPS),
    BASE: [dict(group_id=30, category='anthropic', revision=7, enabled=True, source_group_ids=[1],
                models=[], models_count=2)],
    BASE + '/anthropic/candidates': [dict(group={**GROUP, **group}, models=['example'], models_count=1)
                                       for group in GROUPS],
}
READ_POSTS = {'/admin/accounts/today-stats/batch', '/admin/accounts/usage/batch',
              '/admin/accounts/upstream-balances/refresh'}


def check(browser, args, width, theme):
    palette = {320: 'teal', 768: 'coral', 1024: 'graphite'}.get(width, 'blue')
    ctx = browser.new_context(viewport=dict(width=width, height=720 if width < 768 else 900),
                              has_touch=width < 1024, locale='zh-CN', service_workers='block',
                              reduced_motion='reduce' if theme == 'light' else 'no-preference')
    errors = []
    requested_models = []

    def respond(route):
        req, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        path = url.path.removeprefix('/api/v1')
        if path == '/admin/groups/all' and urlsplit(req.frame.url).path == '/admin/accounts':
            return route.fulfill(json=dict(code=0, data=[GROUP]))
        if req.method == 'POST' and path == CATALOG + '/probe':
            model = req.post_data_json['model']
            requested_models.append(model)
            failed = model == 'failed-test'
            result = dict(group_id=GROUP['id'], model=model, status='failed' if failed else 'success',
                          started_at='2026-12-23T00:00:00Z', duration_ms=123)
            if not failed:
                result['source'] = dict(account_id=17, account_name='Demo account', platform='gemini',
                                        account_type='apikey', group_id=12, group_name='Source group',
                                        upstream_model='native-' + model)
            return route.fulfill(json=dict(code=0, data=result))
        if req.method == 'POST' and path in READ_POSTS:
            return mock_api(route, args.port)
        if req.method != 'GET':
            errors.append((req.method, path))
            return route.abort()
        if url.path.startswith('/api/'):
            if path in FIXTURES:
                return route.fulfill(json=dict(code=0, data=FIXTURES[path]))
            return mock_api(route, args.port)
        if req.resource_type == 'document':
            return intercept(route, args.port, MOCKS['/settings/public'])
        return route.continue_()

    ctx.route('**/*', respond)
    ctx.add_init_script(f"""
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', JSON.stringify({json.dumps(ADMIN)}));
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('passion-ui.appearance.v1', '{json.dumps(dict(palette=palette))}');
      localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
    """)
    page = ctx.new_page()
    page.set_default_timeout(7000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    panel = page.get_by_role('dialog')

    def capture(key):
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'{key}-{width}-{theme}.png', animations='disabled')

    def verify(key, opener):
        expect(page.locator('html')).to_have_attribute('data-theme', theme)
        expect(page.locator('html')).to_have_attribute('data-palette', palette)
        expect(panel).to_be_visible()
        assert not page.locator('.toast-panel:visible').all_inner_texts(), page.locator('.toast-message').all_inner_texts()
        capture(key)
        assert panel.evaluate('''el => [...el.querySelectorAll('.modal-content,.modal-footer,.modal-body,.p-dialog-body,footer')]
          .every(n => n.scrollWidth <= n.clientWidth + 1) && document.documentElement.scrollWidth <= innerWidth + 1'''), (key, width)
        actions = panel.locator('.modal-footer button, footer button')
        assert actions.count()
        for button in actions.all():
            expect(button).to_be_in_viewport(ratio=0.99)
            if width < 1024:
                assert button.bounding_box()['height'] >= 44, (key, button.inner_text(), width)
        if key == 'trial':
            amount = panel.get_by_role('spinbutton')
            save = panel.locator('[data-test=trial-config-save]')
            expect(amount).to_have_value('15')
            amount.fill('0')
            expect(save).to_be_disabled()
            expect(panel.locator('#trial-amount-error')).to_be_visible()
            amount.fill('1000')
            expect(save).to_be_enabled()
            password = panel.locator('[data-test=trial-config-key]')
            expect(password).to_have_value('')
            password.fill('fixture-only')
            panel.locator('[data-test=trial-config-clear-key]').check()
            expect(password).to_be_disabled()
            expect(password).to_have_value('')
        elif key == 'stats':
            chart = panel.locator('.account-statistics-chart canvas')
            chart.scroll_into_view_if_needed()
            expect(chart).to_be_in_viewport()
            assert chart.evaluate('''c => c.width > 100 && c.height > 100 && c.getContext('2d')
              .getImageData(0,0,c.width,c.height).data.some((v,i)=>i%4===3 && v>100)''')
            capture('trend')
            assert panel.locator('.account-statistics-metric > p:first-of-type').evaluate_all('''els =>
              els.every(el => el.offsetHeight <= parseFloat(getComputedStyle(el).lineHeight)+1)'''), ('split value', width)
        else:
            search = panel.get_by_role('searchbox')
            search.fill('Backup')
            options = panel.get_by_role('checkbox')
            expect(options).to_have_count(1)
            options.first.check()
            panel.locator('.p-query-clear').click()
            expect(search).to_have_value('')
            expect(options).to_have_count(len(GROUPS))
            expect(options.nth(2)).to_be_checked()
            expect(actions.last if key == 'probe' else page.get_by_test_id('category-default-preview')).to_be_enabled()
            expect(search).to_be_focused()
        page.keyboard.press('Escape')
        expect(panel).to_be_hidden()
        expect(opener).to_be_visible()
        expect(opener).to_be_focused()

    def check_rules():
        tools = page.get_by_role('button', name='更多操作', exact=True)
        tools.click()
        page.locator('.account-tools-menu-item').filter(has_text='错误处理规则').click()
        expect(panel.get_by_test_id('gateway-save')).to_be_disabled()
        gateway = panel.locator('[data-rule-id=capacity]')
        expect(gateway.get_by_role('switch')).to_have_attribute('aria-checked', 'true')
        expect(gateway).to_contain_text(RULE_NAME)
        capture('gateway-rules')
        gateway.get_by_role('switch').click()
        expect(panel.get_by_test_id('gateway-save')).to_be_enabled()
        panel.get_by_test_id('edit-rule-capacity').click()
        expect(page.get_by_test_id('gateway-rule-form')).to_be_visible()
        capture('gateway-editor')
        page.get_by_test_id('gateway-rule-cancel').click()
        expect(panel).to_have_count(1)
        picker = panel.get_by_test_id('gateway-preview-format')
        picker.click()
        page.get_by_role('option', name='Responses SSE').click()
        expect(picker).to_contain_text('Responses SSE')
        panel.get_by_role('tab').first.press('End')
        upstream = panel.locator('.passthrough-table')
        expect(upstream).to_be_visible()
        expect(upstream).to_contain_text(RULE_NAME)
        expect(upstream.get_by_role('switch')).to_have_attribute('aria-checked', 'true')
        capture('upstream-rules')
        overflow = panel.evaluate('''el => [...el.querySelectorAll('.modal-content,.modal-body,.p-tab-panel,.admin-record,.table-wrapper')]
          .filter(n => n.scrollWidth > n.clientWidth + 1)
          .map(n => ({selector: n.className, width: n.clientWidth, scrollWidth: n.scrollWidth,
            table: n.querySelector('table') && (() => { const t = n.querySelector('table'); const s = getComputedStyle(t);
              return {width: t.clientWidth, scrollWidth: t.scrollWidth, cssWidth: s.width, minWidth: s.minWidth,
                tableLayout: s.tableLayout, style: t.getAttribute('style')}; })(),
            text: (n.innerText || '').slice(0, 120)}))''')
        assert not overflow, ('rule overflow', width, overflow)
        if width < 1024:
            expect(upstream.locator('[data-mobile-table-row]')).to_be_visible()
            sizes = upstream.locator('button:visible').evaluate_all('els => els.map(el => [el.offsetWidth, el.offsetHeight])')
            assert len(sizes) >= 3 and all(min(size) >= 44 for size in sizes), sizes
        upstream.get_by_role('button', name='编辑规则').click()
        expect(page.locator('.rule-editor')).to_be_visible()
        capture('upstream-editor')
        assert page.locator('.rule-editor').evaluate('el => el.scrollWidth <= el.clientWidth + 1')
        page.keyboard.press('Escape')
        expect(panel).to_have_count(1)
        panel.get_by_role('tab').first.click()
        expect(gateway.get_by_role('switch')).to_have_attribute('aria-checked', 'false')
        gateway.get_by_role('switch').click()
        expect(panel.get_by_test_id('gateway-save')).to_be_disabled()
        panel.get_by_test_id('error-rules-close').click()
        expect(panel).to_be_hidden()
        expect(tools).to_be_focused()

    for section in ('groups', 'settings', 'accounts', 'rules'):
        if args.section and args.section != section:
            continue
        route = 'accounts' if section == 'rules' else section
        page.goto(f'http://127.0.0.1:{args.port}/admin/{route}')
        if section == 'rules':
            check_rules()
        elif section == 'groups':
            opener = page.get_by_test_id('category-default-configure')
            opener.click()
            expect(panel.get_by_role('checkbox')).to_have_count(len(GROUPS))
            verify('category', opener)
        elif section == 'settings':
            page.locator('[role=tab][data-value=management]').click()
            opener = page.locator('[data-test=probe-configure]')
            opener.click()
            expect(panel.get_by_role('checkbox')).to_have_count(len(GROUPS))
            verify('probe', opener)
            opener = page.locator('[data-test=trial-settings]')
            opener.click()
            expect(panel.get_by_role('spinbutton')).to_be_visible()
            verify('trial', opener)
        else:
            row = page.locator('[data-mobile-table-row]' if width < 1024 else 'tbody tr[data-row-id]').last
            opener = row.get_by_role('button', name='更多', exact=True)
            opener.scroll_into_view_if_needed()
            opener.press('ArrowUp')
            choices = page.locator('.action-menu-content').get_by_role('menuitem')
            expect(choices.last).to_be_focused()
            page.keyboard.press('Home')
            expect(choices.first).to_be_focused()
            page.keyboard.press('Escape')
            expect(opener).to_be_focused()
            opener.tap() if width < 1024 else opener.click()
            expect(page.locator('.action-menu-content')).to_be_in_viewport(ratio=0.99)
            assert choices.evaluate_all('els => els.every(el => el.offsetHeight >= (window.innerWidth < 1024 ? 44 : 32))')
            capture('account-actions')
            expect(opener).to_have_attribute('aria-expanded', 'true')
            opener.tap() if width < 1024 else opener.click()
            expect(choices).to_have_count(0)
            other = page.locator('[data-mobile-table-row]' if width < 1024 else 'tbody tr[data-row-id]').first.get_by_role('button', name='更多', exact=True)
            other.scroll_into_view_if_needed()
            other.press('ArrowDown')
            expect(choices.first).to_be_focused()
            expect(other).to_have_attribute('aria-expanded', 'true')
            expect(opener).to_have_attribute('aria-expanded', 'false')
            page.keyboard.press('Escape')
            expect(other).to_be_focused()
            opener.scroll_into_view_if_needed()
            opener.tap() if width < 1024 else opener.click()
            stats_action = page.locator('.action-menu-content').get_by_role('menuitem', name='查看统计')
            expect(stats_action).to_be_visible()
            if width >= 1024:
                # A delayed table scroll event must not dismiss a stationary sticky action.
                row.evaluate("el => el.closest('.table-wrapper').dispatchEvent(new Event('scroll'))")
            stats_action.click()
            expect(panel.locator('.account-statistics-metric')).to_have_count(4)
            verify('stats', opener)
            models_button = page.get_by_role('button', name='用户可见模型', exact=True)
            models_button.click()
            rows = panel.locator('.client-model-row')
            expect(rows).to_have_count(len(MODEL_NAMES))
            search = panel.get_by_role('searchbox')
            search.fill('gemini')
            expect(rows).to_have_count(1)
            rows.first.get_by_role('button').first.click()
            expect(rows.first).to_contain_text('Demo account')
            expect(rows.first).to_contain_text('native-gemini/public-name')
            expect(rows.first).not_to_contain_text('Source group')
            panel.locator('.p-query-clear').click()
            expect(rows).to_have_count(len(MODEL_NAMES))
            panel.locator('[data-test=client-probe-all]').click()
            expect(panel.get_by_role('progressbar')).to_have_attribute('aria-valuenow', str(len(MODEL_NAMES)))
            expect(rows.last.locator('[data-test=client-probe-error]')).to_be_visible()
            assert requested_models[0] == MODEL_NAMES[0] and sorted(requested_models[1:]) == sorted(MODEL_NAMES)
            assert panel.evaluate('''el => [...el.querySelectorAll('.client-models,.client-models-tools,.client-model-row,.client-probe-details')]
              .every(n => n.scrollWidth <= n.clientWidth + 1)'''), ('model overflow', width)
            if width < 1024:
                assert rows.locator('button').evaluate_all('els => els.every(el => el.offsetWidth >= 44 && el.offsetHeight >= 44)')
            capture('client-models')
            page.keyboard.press('Escape')
            expect(panel).to_be_hidden()
            expect(models_button).to_be_focused()
        assert not errors, errors
    ctx.close()
    print(f'admin dialogs {width} {theme} {palette} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--width', type=int)
    parser.add_argument('--section', choices=('groups', 'settings', 'accounts', 'rules'))
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--chrome', default='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
    args = parser.parse_args()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as pw:
        browser = pw.chromium.launch(executable_path=args.chrome)
        for width in ([args.width] if args.width else (320, 1440, 390, 768, 1024, 1280)):
            for theme in ('light', 'dark'):
                check(browser, args, width, theme)
        browser.close()
