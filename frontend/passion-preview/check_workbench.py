"""Verify workbench navigation with synthetic permissions and no real writes."""

import argparse
import json
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright

from check_admin import ADMIN, mock_api
from check_operations import MOCKS
from check_public import intercept


MONTHLY_REPORT = '/admin/workbench/commission/monthly-report'
DAY_GROUPS = '/admin/workbench/commission/days/'


def monthly_report(month):
    names = ['Gemini 标准', 'Claude 按量', '通用推理', '多模态', '低延迟', '长上下文', 'example-' + 'group-' * 12]
    amounts = [93, 105, 109, 87, 112, 136, 124, 157, 151, 103, 112, 135, 146, 143, 183, 173, 137, 154, 177, 197, 169]
    days = [dict(date=f'{month}-{i:02}', actual_cost=v * 5, commission_amount=v, enabled=True)
            for i, v in enumerate(amounts, 1)]
    groups = [dict(group_id=i, group_name=name, days=[dict(day, actual_cost=day['actual_cost'] * share / 100,
                   commission_amount=day['commission_amount'] * share / 100) for day in days])
              for i, (name, share) in enumerate(zip(names, [34, 26, 17, 11, 8, 4, 0]), 1)]
    return dict(days=days, groups=groups)


def check_revenue(page, root, reads, args, width, theme):
    root.locator('[role=tab][data-value=commission]').click()
    panel = root.locator('[data-test=sub-admin-commission-panel]')
    expect(panel.locator('.group-row')).to_have_count(7)
    expect(panel.locator('[data-test=commission-group-1-share]')).to_have_text('34.0%')
    expect(panel.locator('[data-test=commission-group-7-share-bar]')).to_have_attribute('value', '0')
    assert panel.locator('.group-row').evaluate_all('rows=>rows.every(r=>r.scrollWidth<=r.clientWidth+1)')
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
    canvas = panel.locator('canvas')
    expect(canvas).to_be_visible()
    assert canvas.evaluate('''el => {
      const r = el.getBoundingClientRect(), parent = el.parentElement.getBoundingClientRect();
      return Math.abs(r.width - parent.width) <= 1 && Math.abs(r.height - parent.height) <= 1;
    }''')

    def has_series(token):
        page.wait_for_function('''token => {
          const el = document.querySelector('[data-test=commission-daily-chart] canvas');
          if (!el || el.width < 200 || el.height < 150) return false;
          const color = getComputedStyle(el).getPropertyValue('--p-color-' + token).trim();
          const rgb = parseInt(color.slice(1), 16);
          const pixels = el.getContext('2d').getImageData(0, 0, el.width, el.height).data;
          let matching = 0;
          for (let i = 0; i < pixels.length; i += 4) {
            if (pixels[i+3] > 230 && ((pixels[i]<<16) | (pixels[i+1]<<8) | pixels[i+2]) === rgb) matching++;
          }
          return matching > 50;
        }''', arg=token)

    has_series('chart1')
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'revenue-{width}-{theme}.png', animations='disabled')
    inspector = panel.locator('[data-test=commission-trend-inspector]')
    readout = panel.locator('[data-test=commission-trend-readout]')
    inspector.press('Home')
    expect(readout).to_contain_text('$93.00')
    panel.get_by_role('button', name='后一天').click()
    expect(readout).to_contain_text('$105.00')
    panel.locator('[data-test=commission-metric-actual]').click()
    has_series('chart3')
    expect(readout).to_contain_text('$525.00')
    assert not any(path.startswith(DAY_GROUPS) for path in reads)
    panel.locator('[data-test=commission-group-1]').click()
    expect(panel.locator('[data-test=commission-group-1]')).to_have_attribute('aria-pressed', 'true')
    trigger = panel.locator('[data-test=commission-calendar-toggle]')
    trigger.click()
    calendar = panel.locator('[data-test=commission-calendar-popover]')
    expect(calendar).to_be_visible()
    assert calendar.evaluate('el=>el.scrollWidth<=el.clientWidth+1 && el.getBoundingClientRect().left>=0')
    calendar.locator('[data-test$="-02"]').focus()
    expect(calendar.locator('.day-snapshot')).to_contain_text('$178.50')
    assert trigger.evaluate('''async button => {
      await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));
      const header = document.querySelector('.app-header-shell').getBoundingClientRect();
      return button.getBoundingClientRect().top >= header.bottom;
    }''')
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'calendar-{width}-{theme}.png', animations='disabled')
    page.keyboard.press('Enter')
    dialog = panel.get_by_role('dialog')
    expect(dialog.get_by_role('heading', level=2)).to_be_focused()
    expect(dialog.locator('li')).to_have_count(1)
    expect(dialog.locator('li')).to_contain_text('Gemini 标准')
    expect(dialog.locator('li')).to_contain_text('$178.50')
    assert page.evaluate('getComputedStyle(document.documentElement).overflowY === "hidden"')
    page.keyboard.press('Tab')
    expect(dialog.locator('header button')).to_be_focused()
    page.keyboard.press('Shift+Tab')
    expect(dialog.locator('header button')).to_be_focused()
    # A focused close button opens its own tooltip, dismissed before the dialog.
    page.keyboard.press('Escape')
    if dialog.is_visible() and dialog.locator('header button').evaluate('el => el === document.activeElement'):
        page.keyboard.press('Escape')
    expect(dialog).to_be_hidden()
    expect(trigger).to_be_focused()
    assert page.evaluate('getComputedStyle(document.documentElement).overflowY !== "hidden"')
    panel.locator('[data-test=commission-all-groups]').click()
    trigger.click()
    calendar.locator('[data-test$="-01"]').click()
    expect(dialog.locator('li')).to_have_count(7)
    assert dialog.locator('.p-dialog-body').evaluate('el=>el.scrollWidth<=el.clientWidth+1')
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'day-{width}-{theme}.png', animations='disabled')
    dialog.locator('header button').click()
    expect(trigger).to_be_focused()
    assert reads.count(MONTHLY_REPORT) == 1
    assert len([p for p in reads if p.startswith(DAY_GROUPS)]) == 2


def check(browser, args, width, theme):
    palette = {320: 'teal', 768: 'coral', 1024: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=900), has_touch=width < 1024,
                                  locale='zh-CN', reduced_motion='reduce', service_workers='block')
    user = dict(ADMIN, balance=20.25)
    access = dict(commission=True, affiliate_leaderboard=True, user_support=True, balance_transfer=True)
    errors, reads = [], []
    fail_access = True
    leaderboard = '/admin/workbench/affiliates/leaderboard'
    leaders = [dict(inviter_id=i, inviter_email=f'user-{i}@example.test', inviter_username=f'Name {i}',
                    inviter_avatar_url='', invited_count=110-i, qualified_invitee_count=24-i,
                    total_rebate=330.45-i, last_invited_at='2026-11-16T09:30:00Z') for i in range(1, 21)]
    leaders[0].update(inviter_email='long.' + 'a'*72 + '@example.test', inviter_avatar_url='/avatar-broken.png')
    leaders[1].update(inviter_username='', last_invited_at=None)
    monitor_group = dict(group_id='12345678', group_name='示例交流群', enabled=True,
                         models=['test/alpha', 'test/beta', 'test/' + 'long-model-' * 8])
    probe_group = dict(id=77, name='演示分组', platform='gemini')
    probe_models = [dict(id=f'fixture/model-{i}') for i in range(8)]
    probe_models[0].update(display_name='测试模型', id='fixture/' + 'long-name-' * 8)
    probes = []
    account = dict(id=1093, email='support.' + 'sample'*12 + '@example.test', balance=15.521)
    model_names = ['demo/chat', 'demo/long-model-' + 'version-'*6, 'demo/older']
    usage = [dict(id=i, created_at='2026-12-19T12:40:22Z', model=model_names[i % 2], group_name='样本组',
                  input_tokens=20150, output_tokens=310, cache_read_tokens=0, cache_creation_tokens=256 if i == 0 else None,
                  charged_amount=0.00321, duration_ms=12100, first_token_ms=1202, output_tps=25.62, stream=i % 2 == 0,
                  status=['completed', 'interrupted', 'failed', 'empty', 'unknown'][i % 5]) for i in range(10)]
    support_error = dict(id=1, model=model_names[-1], created_at='2026-12-19T12:40:22Z', group_name='归档组',
                         status_code=429, original_message='RESOURCE_EXHAUSTED: Quota exceeded for project=*; retry after 30 seconds.',
                         error_kind='upstream', category='rate_limit')
    lookups = []
    causes = ['browser', 'registration_ip_24h', 'registration_burst', 'usage_ip_association', 'browser_missing', 'invitation']
    trials = [dict(id=i, user_id=i+100, email=f'reviewer-{i}@example.test', amount=15, status='pending',
                   created_at='2026-12-19T10:30:00Z', legacy=False, risk_reasons=causes[i-1:i+1]) for i in range(1, 4)]
    trials[0]['email'] = 'trial.' + 'sample'*12 + '@example.test'
    receipt = dict(trials[1], id=4, granted_at='2026-12-20T10:45:00Z', status='granted', legacy=True)
    trial_queries = []
    monitor_status = dict(group_id=monitor_group['group_id'], last_status='partial', last_run_at='2026-12-04T01:00:00Z',
                          model_results=[dict(model=m, status=s, duration_ms=1300) for m, s in zip(
                              monitor_group['models'], ['success', 'error', 'timeout'])])

    def respond(route):
        nonlocal fail_access
        request, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if request.resource_type == 'document':
            return intercept(route, args.port, MOCKS['/settings/public'])
        if url.path == '/avatar-broken.png':
            return route.fulfill(status=404, body='')
        if not url.path.startswith('/api/'):
            return route.continue_()
        path = url.path.removeprefix('/api/v1')
        if path == '/admin/user-support/search' and request.method == 'POST':
            return route.fulfill(json=dict(code=0, data=dict(items=[account])))
        if path == '/admin/user-support/lookup' and request.method == 'POST':
            payload = request.post_data_json
            lookups.append(payload)
            model = payload.get('model')
            data = dict(user=account, trial=dict(status='eligible', amount=15, legacy=False, granted_at=''),
                        models=model_names, errors=dict(status='ok', items=[support_error]),
                        usage=dict(status='ok', items=[row for row in usage if not model or row['model'] == model]))
            return route.fulfill(json=dict(code=0, data=data))
        if path == '/admin/model-probes/run' and request.method == 'POST':
            payload = request.post_data_json
            assert payload['group_id'] == 77 and payload['model'] in [item['id'] for item in probe_models]
            model = payload['model']
            probes.append(model)
            status = {'fixture/model-1': 'failed', 'fixture/model-2': 'timeout', 'fixture/model-3': 'unsupported'}.get(model, 'success')
            return route.fulfill(json=dict(code=0, data=dict(group_id=77, model=model, status=status, duration_ms=205,
                                                           message='Do not show this upstream detail')))
        if request.method != 'GET':
            errors.append(f'Unexpected mutation {request.method} {path}')
            return route.abort()
        reads.append(path)
        if path == MONTHLY_REPORT:
            return route.fulfill(json=dict(code=0, data=monthly_report(parse_qs(url.query)['month'][0])))
        if path.startswith(DAY_GROUPS) and path.endswith('/groups'):
            date = path.split('/')[-2]
            groups = monthly_report(date[:7])['groups']
            return route.fulfill(json=dict(code=0, data=[dict(group_id=row['group_id'], group_name=row['group_name'],
                **row['days'][int(date[-2:]) - 1]) for row in groups]))
        if path.startswith('/admin/workbench/commission/'):
            errors.append('Unexpected commission query: ' + path)
            return route.abort()
        if path == '/admin/trials':
            params = parse_qs(url.query)
            trial_queries.append(params)
            rows = [receipt] if params.get('receipts') == ['true'] else trials
            return route.fulfill(json=dict(code=0, data=dict(items=rows[:int(params['page_size'][0])],
                total=len(rows), pending_count=3, page=1, page_size=int(params['page_size'][0]))))
        if path == leaderboard:
            if reads.count(path) == 1:
                return route.fulfill(status=503, json=dict(code=503, message='Synthetic unavailable'))
            return route.fulfill(json=dict(code=0, data=dict(items=leaders)))
        if path == '/admin/workbench/access':
            if fail_access:
                fail_access = False
                return route.fulfill(status=503, json=dict(code=503, message='Synthetic unavailable'))
            return route.fulfill(json=dict(code=0, data=access))
        fixtures = {
            '/auth/me': user,
            '/admin/workbench/redeem/generated': dict(items=[], total=0, page=1, page_size=10, pages=0),
            '/admin/user-support/access': dict(enabled=True),
            '/admin/trials/1': trials[0],
            '/admin/trials/4': receipt,
            '/admin/trials/review-policy': dict(causes=causes, rules=dict(invitation='reject')),
            '/admin/trials/review-policy/preview': dict(approve=1, reject=1, amount=15, manual=1, token='synthetic'),
            '/admin/model-probes/groups': dict(items=[probe_group, dict(id=78, name='其他', platform='openai')]),
            '/admin/model-probes/groups/77/models': dict(group=probe_group, items=probe_models),
            '/admin/qq-model-monitor/config': dict(version='fixture', groups=[monitor_group,
                dict(group_id='ABCD1234567890F12345EF67', enabled=False, models=[])]),
            '/admin/qq-model-monitor/status': dict(version='fixture', groups=[monitor_status]),
        }
        if path in fixtures:
            return route.fulfill(json=dict(code=0, data=fixtures[path]))
        if path in MOCKS:
            return route.fulfill(json=dict(code=0, data=MOCKS[path]))
        return mock_api(route, args.port)

    context.route('**/*', respond)
    context.add_init_script(f"""
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', JSON.stringify({json.dumps(user)}));
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('passion-ui.appearance.v1', '{json.dumps(dict(palette=palette))}');
      localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
    """)
    page = context.new_page()
    page.set_default_timeout(9000)
    page.on('pageerror', lambda error: errors.append(error.stack or str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/admin/workbench?tab=balance-transfer')
    root = page.locator('.admin-workbench-console')
    root.locator('.p-message button').click()
    expect(root.get_by_role('tab')).to_have_count(7)
    expect(root).to_have_attribute('data-theme', theme)
    expect(root).to_have_attribute('data-palette', palette)
    intro = root.locator('[data-mobile-intro]')
    title = page.locator('.app-header-page-title h1')
    expect(page.get_by_role('heading', level=1)).to_have_count(1)
    if width < 768:
        expect(intro).to_be_hidden()
        expect(title).to_have_text('管理员页面')
        expect(title).to_be_visible()
        assert root.evaluate('''el => {
          const nav = el.querySelector('[data-test="workbench-navigation"]');
          return nav.getBoundingClientRect().top - el.getBoundingClientRect().top <= 16;
        }'''), ('empty heading space', width, theme)
    else:
        expect(intro).to_be_visible()
        expect(title).to_be_hidden()
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'workbench-heading-{width}-{theme}.png')
    tabs = root.get_by_role('tab')
    balance = root.locator('[role=tab][data-value=balance-transfer]')
    expect(balance).to_have_attribute('aria-selected', 'true')
    expect(root.locator('[data-value=trials] .p-tab-count')).to_have_text('3')
    expect(root.locator('[data-value=trials]')).to_have_accessible_name('试吃管理 3 条待审核')

    form = root.locator('[data-test=workbench-transfer-form]')
    expect(page.locator('.floating-support .support-toolbar')).to_be_visible()
    submit = form.locator('[type=submit]')
    submit.scroll_into_view_if_needed()
    assert submit.evaluate('''button => {
      const r = button.getBoundingClientRect()
      return [r.left + 6, r.right - 6, r.left + r.width / 2].every(x =>
        [r.top + 6, r.bottom - 6, r.top + r.height / 2].every(y => button.contains(document.elementFromPoint(x, y))))
    }''')
    form.locator('input[type=number]').first.fill('2.50')
    form.locator('textarea').fill('Unsaved synthetic note')
    count = reads.count('/admin/workbench/redeem/generated')
    assert count == 1
    balance.focus()
    balance.press('End')
    expect(tabs.last).to_be_focused()
    expect(balance).to_have_attribute('aria-selected', 'true')
    assert page.url.endswith('tab=balance-transfer')
    assert reads.count('/admin/workbench/redeem/generated') == count
    if width < 1024:
        box = tabs.last.bounding_box()
        boundary = root.locator('.p-tab-list').bounding_box()
        assert box['x'] >= boundary['x'] - 1 and box['x'] + box['width'] <= boundary['x'] + boundary['width'] + 1
        assert tabs.evaluate_all('nodes=>nodes.every(n=>n.offsetHeight>=44)')
    page.keyboard.press('Enter')
    expect(root.locator('[role=tab][data-value=model-probes]')).to_have_attribute('aria-selected', 'true')
    expect(page).to_have_url(f'http://127.0.0.1:{args.port}/admin/workbench?tab=model-probes')
    probe = root.locator('[data-test=model-probe-panel]')
    group = probe.get_by_role('combobox')
    expect(group).to_be_enabled()
    group.click()
    group.fill('演示')
    expect(probe.get_by_role('option')).to_have_count(1)
    assert '/admin/model-probes/groups/77/models' not in reads
    probe.get_by_role('option', name='演示分组').click()
    expect(probe.locator('article')).to_have_count(8)
    assert not probes
    probe.locator('[data-test=probe-all]').click()
    expect(probe.locator('[data-probe-status=success]')).to_have_count(5)
    expect(probe.get_by_role('progressbar')).to_have_attribute('value', '8')
    expect(probe).not_to_contain_text('Do not show this upstream detail')
    assert len(probes) == 8
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'probe-{width}-{theme}.png', full_page=True, animations='disabled')
    probe.locator('[data-test=probe-retry-failed]').click()
    expect(probe.locator('[data-test=probe-retry-failed]')).to_be_enabled()
    assert len(probes) == 11 and set(probes[8:]) == {'fixture/model-1', 'fixture/model-2', 'fixture/model-3'}
    balance.click()
    expect(form.locator('textarea')).to_have_value('Unsaved synthetic note')
    expect(form.locator('input[type=number]').first).to_have_value('2.5')
    assert reads.count('/admin/workbench/redeem/generated') == count

    check_revenue(page, root, reads, args, width, theme)
    root.locator('[role=tab][data-value=user-support]').click()
    support = root.locator('.support-panel')
    support.locator('[data-test=support-account]').fill('support')
    support.get_by_role('option').click()
    expect(support.locator('[data-test=support-usage-row]')).to_have_count(10)
    assert lookups == [dict(account='1093')]
    expect(support.locator('[data-test=support-grant]')).to_be_enabled()
    expect(support.locator('[data-field=cache-read] dd').first).to_have_text('0')
    expect(support.locator('[data-field=cache-write] dd').first).to_have_text('256')
    expect(support.locator('[data-field=cache-write] dd').nth(1)).to_have_text('—')
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'support-{width}-{theme}.png', animations='disabled')
    support.locator('[role=tab][data-value=usage]').focus()
    page.keyboard.press('ArrowRight')
    expect(support.locator('[role=tab][data-value=errors]')).to_be_focused()
    expect(support.locator('[data-test=support-error-status]')).to_contain_text('HTTP 429')
    expect(support.locator('[data-test=support-error-original]')).to_contain_text(support_error['original_message'])
    expect(support.locator('[data-test=support-error-chinese]')).to_contain_text('配额')
    support.locator('#support-model').click()
    support.locator('#support-model').fill('older')
    support.get_by_role('option', name='demo/older').click()
    expect(support.locator('[role=tab][data-value=errors]')).to_have_attribute('aria-selected', 'true')
    expect(support.locator('[data-test=support-usage]')).to_contain_text('暂无使用记录')
    assert lookups[-1] == dict(account='1093', model='demo/older')
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'support-error-{width}-{theme}.png', full_page=True, animations='disabled')
    root.locator('[role=tab][data-value=trials]').click()
    trial = root.locator('.trial-management')
    entries = trial.locator('tbody tr:visible, article:visible')
    expect(entries).to_have_count(3)
    expect(entries.first).to_contain_text(trials[0]['email'])
    expect(entries.first).to_contain_text('$15.00')
    expect(entries.first).to_contain_text('相同浏览器')
    expect(trial.get_by_role('button', name='筛选')).to_have_attribute('aria-expanded', str(width >= 1024).lower())
    if width >= 1280:
        expect(trial.get_by_role('table')).to_be_visible()
    if width < 768:
        expect(trial.locator('article')).to_have_count(3)
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'trial-{width}-{theme}.png', animations='disabled')
    detail = trial.locator('[data-test=trial-detail-1]')
    detail.click()
    modal = trial.get_by_role('dialog')
    expect(modal).to_contain_text('相同浏览器')
    expect(modal.locator('h2')).to_be_focused()
    modal.locator('[data-test=trial-approve]').click()
    expect(modal).to_have_accessible_name('确认发放试吃')
    expect(modal).to_contain_text(trials[0]['email'])
    modal.locator('textarea').fill('Synthetic note')
    page.keyboard.press('Escape')
    expect(modal).to_have_accessible_name('申请详情')
    page.keyboard.press('Escape')
    expect(detail).to_be_focused()
    policy = trial.locator('[data-test=trial-policy]')
    policy.click()
    expect(modal.locator('input:disabled')).to_have_count(8)
    modal.locator('[data-test=trial-preview]').click()
    expect(modal).to_contain_text('$15.00')
    expect(modal.locator('[data-test=trial-apply]')).to_be_enabled()
    assert modal.locator('.p-dialog-body').evaluate('el => el.scrollWidth <= el.clientWidth + 1')
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'policy-{width}-{theme}.png', animations='disabled')
    modal.get_by_role('radiogroup', name='浏览器身份缺失').get_by_text('自动拒绝').click()
    expect(modal.locator('[data-test=trial-apply]')).to_have_count(0)
    page.keyboard.press('Escape')
    expect(policy).to_be_focused()
    trial.get_by_text('领取列表', exact=True).first.click()
    expect(entries).to_have_count(1)
    expect(entries.first).to_contain_text('历史领取记录')
    assert trial_queries[-1]['from'] == trial_queries[-1]['to'] and trial_queries[-1]['status'] == ['granted']
    trial.locator('[data-test=trial-detail-4]').click()
    expect(modal).to_contain_text('已到账')
    expect(modal.locator('[data-test=trial-approve]')).to_have_count(0)
    page.keyboard.press('Escape')
    trial.get_by_text('审核列表', exact=True).first.click()
    expect(entries).to_have_count(3)
    assert trial_queries[-1]['status'] == ['pending']
    for name in ('qq-model-monitor', 'balance-transfer'):
        root.locator(f'[role=tab][data-value={name}]').click()
        expect(root.locator(f'[role=tab][data-value={name}]')).to_have_attribute('aria-selected', 'true')
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1'), name
    assert root.locator('.p-tab-list').evaluate('el=>getComputedStyle(el).overflowX') == 'auto'
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'workbench-{width}-{theme}.png', full_page=True, animations='disabled')

    board = root.locator('[data-test=affiliate-leaderboard-panel]')
    open_board = root.locator('[role=tab][data-value=affiliate-leaderboard]')
    open_board.click()
    board.get_by_role('alert').get_by_role('button').click()
    expect(board.locator('tbody tr')).to_have_count(20)
    records = board.locator('tbody tr:visible, article:visible')
    expect(records).to_have_count(20)
    expect(records.first).to_contain_text(leaders[0]['inviter_email'])
    expect(records.first).to_contain_text('$329.45')
    expect(records.first.locator('.p-avatar img')).to_have_count(0)
    expect(records.first.locator('.p-avatar')).to_have_text('N')
    expect(records.last).to_contain_text('user-20@example.test')
    expect(board.locator('a,button')).to_have_count(0)
    assert records.evaluate_all('rows=>rows.every(r=>r.scrollWidth<=r.clientWidth+1)')
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
    if width < 768:
        expect(board.locator('article:visible')).to_have_count(20)
        assert records.first.locator('dd').evaluate_all('''items=>{
          const [a,b,c] = items.map(n=>n.getBoundingClientRect()); return a.top === b.top && c.width > a.width && c.top > a.bottom
        }''')
    if width >= 1280:
        expect(board.get_by_role('table')).to_be_visible()
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'leaderboard-{width}-{theme}.png', animations='disabled')
    balance.click()
    expect(form.locator('textarea')).to_have_value('Unsaved synthetic note')
    leaders.clear()
    open_board.click()
    expect(board.locator('.p-empty')).to_be_visible()
    expect(board.locator('article, table')).to_have_count(0)

    access.update(commission=False, affiliate_leaderboard=False, user_support=False, balance_transfer=False)
    root.locator('[role=tab][data-value=qq-model-monitor]').click()
    expect(root.get_by_role('tab')).to_have_count(1)
    expect(root.locator('[data-test=workbench-balance-transfer-panel]')).to_have_count(0)
    expect(root.locator('[data-test=workbench-user-support-panel]')).to_have_count(0)
    expect(root.locator('[data-test=workbench-trials-panel]')).to_have_count(0)
    qq = root.locator('[data-test=qq-model-monitor-panel]')
    expect(qq.get_by_role('switch')).to_have_count(2)
    expect(qq.locator('.p-status')).to_have_text(['正常', '异常', '超时'])
    save = qq.locator('[data-test=save-monitor-config]')
    expect(save).to_be_disabled()
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'qq-{width}-{theme}.png', full_page=True, animations='disabled')
    second = qq.locator('article').last
    second.locator('summary').click()
    second.locator('input').fill('测试用群')
    expect(second.get_by_role('heading')).to_have_text('测试用群')
    second.get_by_role('switch').click()
    expect(save).to_be_disabled()
    second.locator('textarea').fill('fixture/a,fixture/b fixture/a')
    second.locator('textarea').press('Enter')
    expect(second.locator('li code')).to_have_text(['fixture/a', 'fixture/b'])
    second.get_by_role('button', name='移除模型 fixture/b').click()
    expect(second.locator('li code')).to_have_text(['fixture/a'])
    expect(save).to_be_enabled()
    if width < 1024:
        assert second.locator('button').evaluate_all('nodes => nodes.every(b=>b.offsetHeight>=44)')
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
    assert not errors, (errors, reads)
    context.close()
    print('workbench navigation', width, theme, 'passed', flush=True)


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
