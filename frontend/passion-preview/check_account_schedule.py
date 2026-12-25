"""Exercise scheduled-test UI with synthetic plans and intercepted writes."""
import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright
from check_admin import ADMIN, mock_api
from check_account_menu import READ_POSTS
from check_operations import MOCKS
from check_public import intercept


def check(browser, args, width, theme):
    ctx = browser.new_context(viewport=dict(width=width, height=720 if width < 768 else 900),
                              has_touch=width < 1024, locale='zh-CN', service_workers='block',
                              reduced_motion='reduce' if theme == 'light' else 'no-preference')
    errors, writes = [], []
    long_model = 'synthetic-model-' + 'long-name-' * 9
    plan = dict(id=21, account_id=3, model_id=long_model, cron_expression='*/30 * * * *',
                enabled=True, auto_recover=True, max_results=100,
                last_run_at='2026-12-25T00:00:00Z', next_run_at='2026-12-25T00:30:00Z')
    state = dict(plans=[plan], fail_plans=True, fail_results=True, fail_create=True)
    endpoint = '/admin/scheduled-test-plans'

    def respond(route):
        req, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        path = url.path.removeprefix('/api/v1')
        if path == '/admin/accounts/3/models':
            return route.fulfill(json=dict(code=0, data=[dict(id=long_model, display_name=long_model), dict(id='model-two', display_name='Model Two')]))
        if path == '/admin/accounts/3/scheduled-test-plans':
            if state['fail_plans']:
                state['fail_plans'] = False
                return route.fulfill(status=503, json=dict(code=503, message='Synthetic plans unavailable'))
            return route.fulfill(json=dict(code=0, data=state['plans']))
        if path.endswith('/results') and path.startswith(endpoint):
            if state['fail_results']:
                state['fail_results'] = False
                return route.fulfill(status=503, json=dict(code=503, message='Synthetic results unavailable'))
            return route.fulfill(json=dict(code=0, data=[dict(id=31, plan_id=21, status='failed', latency_ms=850,
                started_at=plan['last_run_at'], error_message='<img src=x onerror=alert(1)> ' + 'long-error-' * 25),
                dict(id=32, plan_id=21, status='success', latency_ms=120,
                     started_at=plan['last_run_at'], response_text='Synthetic response text')]))
        if path.startswith(endpoint) and req.method in ('POST', 'PUT', 'DELETE'):
            writes.append((req.method, path, req.post_data_json if req.method != 'DELETE' else None))
            if req.method == 'POST':
                if state['fail_create']:
                    state['fail_create'] = False
                    return route.fulfill(status=503, json=dict(code=503, message='Synthetic create unavailable'))
                result = dict(req.post_data_json, id=22)
                state['plans'].append(result)
            elif req.method == 'PUT':
                index = next(i for i, row in enumerate(state['plans']) if row['id'] == int(path.rsplit('/', 1)[1]))
                state['plans'][index].update(req.post_data_json)
                result = state['plans'][index]
            else:
                state['plans'] = [row for row in state['plans'] if row['id'] != int(path.rsplit('/', 1)[1])]
                result = None
            return route.fulfill(json=dict(code=0, data=result))
        if req.method != 'GET' and not (req.method == 'POST' and path in READ_POSTS):
            errors.append((req.method, path))
            return route.abort()
        if url.path.startswith('/api/'):
            return mock_api(route, args.port)
        if req.resource_type == 'document':
            return intercept(route, args.port, MOCKS['/settings/public'])
        return route.continue_()

    ctx.route('**/*', respond)
    ctx.add_init_script(f"""
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', JSON.stringify({json.dumps(ADMIN)}));
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
    """)
    page = ctx.new_page()
    page.set_default_timeout(8000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/admin/accounts')
    rows = page.locator('[data-mobile-table-row]' if width < 1024 else 'tbody tr[data-row-id]')
    expect(rows).to_have_count(3, timeout=15000)
    more = rows.last.get_by_role('button', name='更多', exact=True)
    more.click()
    page.get_by_role('menuitem', name='定时测试', exact=True).click()
    panel = page.get_by_role('dialog', name='定时测试', exact=True)
    expect(panel.get_by_role('alert')).to_contain_text('Synthetic plans unavailable')
    panel.get_by_role('button', name='重试', exact=True).click()
    heading = panel.get_by_test_id('scheduled-plan-expand')
    expect(heading).to_have_count(1)
    if width < 1024:
        for target in [heading, panel.get_by_role('switch'),
                       panel.get_by_role('button', name='编辑计划 ' + long_model, exact=True),
                       panel.get_by_role('button', name='删除计划 ' + long_model, exact=True)]:
            box = target.bounding_box()
            assert box and box['height'] >= 44, (width, box)
    assert panel.locator('.modal-body').evaluate('el => el.scrollWidth <= el.clientWidth + 1')
    page.screenshot(path=args.screenshots / f'account-schedule-plans-{width}-{theme}.png', animations='disabled')
    heading.click()
    expect(panel.get_by_role('alert')).to_contain_text('Synthetic results unavailable')
    panel.get_by_role('button', name='重试', exact=True).click()
    expect(panel.locator('.scheduled-test-result')).to_have_count(2)
    detail = panel.get_by_role('button', name='错误', exact=True)
    detail.focus()
    page.keyboard.press('Enter')
    expect(panel.locator('.p-code-block code')).to_contain_text('<img src=x onerror=alert(1)>')
    expect(panel.locator('.p-code-block img')).to_have_count(0)
    panel.get_by_role('button', name='响应', exact=True).click()
    expect(panel.locator('.p-code-block code').last).to_have_text('Synthetic response text')
    assert panel.locator('.modal-body').evaluate('el => el.scrollWidth <= el.clientWidth + 1')
    page.screenshot(path=args.screenshots / f'account-schedule-results-{width}-{theme}.png', animations='disabled')

    panel.get_by_test_id('scheduled-add').click()
    add = panel.get_by_role('region', name='添加计划', exact=True)
    model = add.get_by_role('combobox', name='模型', exact=True)
    model.fill('Model Two')
    page.get_by_role('option', name='Model Two', exact=True).click()
    cron = add.get_by_label('Cron 表达式', exact=False)
    cron.fill('0 * * * *')
    add.get_by_label('最大结果数', exact=True).fill('50')
    add.get_by_role('switch', name='自动恢复', exact=True).click()
    add.locator('summary').first.click()
    expect(add.get_by_text('*/30 * * * *：每 30 分钟运行一次', exact=True)).to_be_visible()
    assert panel.locator('.modal-body').evaluate('el => el.scrollWidth <= el.clientWidth + 1')
    panel.locator('.modal-body').evaluate('el => el.scrollTop = 0')
    page.screenshot(path=args.screenshots / f'account-schedule-form-{width}-{theme}.png', animations='disabled')
    add.get_by_role('button', name='创建', exact=True).click()
    expect(panel.get_by_role('alert')).to_contain_text('Synthetic create unavailable')
    expect(cron).to_have_value('0 * * * *')
    add.get_by_role('button', name='创建', exact=True).click()
    expect(panel.get_by_test_id('scheduled-plan-expand')).to_have_count(2)
    expected = dict(account_id=3, model_id='model-two', cron_expression='0 * * * *', max_results=50, enabled=True, auto_recover=True)
    assert writes[0] == ('POST', endpoint, expected) and writes[1] == writes[0], writes

    created = panel.locator('[data-plan-id="22"]')
    created.get_by_role('button', name='编辑计划 model-two', exact=True).click()
    edit = created.get_by_role('region', name='编辑计划', exact=True)
    edit.get_by_label('Cron 表达式', exact=False).fill('0 9 * * *')
    edit.get_by_role('button', name='保存', exact=True).click()
    expect(created.get_by_test_id('scheduled-plan-expand')).to_contain_text('0 9 * * *')
    created.get_by_role('switch', name='启用 model-two', exact=True).click()
    expect(created.get_by_role('switch')).to_have_attribute('aria-checked', 'false')
    created.get_by_role('button', name='删除计划 model-two', exact=True).click()
    confirm = page.get_by_role('dialog', name='删除计划', exact=True)
    expect(confirm).to_be_visible()
    page.keyboard.press('Escape')
    expect(confirm).to_be_hidden()
    expect(panel).to_be_visible()
    expect(created.get_by_role('button', name='删除计划 model-two', exact=True)).to_be_focused()
    created.get_by_role('button', name='删除计划 model-two', exact=True).click()
    confirm.get_by_role('button', name='删除', exact=True).click()
    expect(panel.get_by_test_id('scheduled-plan-expand')).to_have_count(1)
    assert len(writes) == 5, writes
    panel.get_by_role('button', name='关闭', exact=True).last.click()
    expect(panel).to_be_hidden()
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
    assert not errors, errors
    ctx.close()
    print(f'account schedule {width} {theme} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path, required=True)
    parser.add_argument('--chrome', default='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
    args = parser.parse_args()
    args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as pw:
        browser = pw.chromium.launch(executable_path=args.chrome)
        for width in (320, 390, 768, 1024, 1280, 1440):
            for theme in ('light', 'dark'):
                check(browser, args, width, theme)
        browser.close()
