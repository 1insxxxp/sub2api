"""Verify workbench navigation with synthetic permissions and no real writes."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_admin import ADMIN, mock_api
from check_operations import MOCKS
from check_public import intercept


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
            '/admin/trials': dict(items=[], total=0, pending_count=3, page=1, page_size=20),
            '/admin/trials/review-policy': dict(causes=[], rules={}),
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
    tabs = root.get_by_role('tab')
    balance = root.locator('[role=tab][data-value=balance-transfer]')
    expect(balance).to_have_attribute('aria-selected', 'true')
    expect(root.locator('[data-value=trials] .p-tab-count')).to_have_text('3')
    expect(root.locator('[data-value=trials]')).to_have_accessible_name('试吃管理 3 条待审核')

    form = root.locator('[data-test=workbench-transfer-form]')
    expect(page.locator('.floating-support')).to_have_attribute('data-tucked', 'true')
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

    for name in ('user-support', 'trials', 'qq-model-monitor', 'balance-transfer'):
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
