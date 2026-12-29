"""Exercise subscription plan editing with isolated requests and no persisted writes."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_admin import ADMIN, GROUP, mock_api
from check_operations import MOCKS
from check_public import intercept


PLAN = dict(id=1, group_id=12, name='Gemini Pro', description='Monthly subscription', price=25,
            original_price=30, currency='USD', validity_days=30, validity_unit='days',
            sort_order=2, features='First feature\nSecond feature', for_sale=True)
GROUPS = [dict(GROUP, subscription_type='subscription', daily_limit_usd=10,
               weekly_limit_usd=60, monthly_limit_usd=200)]
CONFIG = dict(enabled=True, subscription_usd_to_cny_rate=7, recharge_fee_rate=2)


def check(browser, args, width, theme):
    ctx = browser.new_context(viewport=dict(width=width, height=720 if width < 768 else 900),
                              has_touch=width < 1024, locale='zh-CN', service_workers='block',
                              reduced_motion='reduce' if theme == 'light' else 'no-preference')
    errors, writes = [], []
    state = dict(fail=True, plans=[PLAN.copy()])

    def respond(route):
        req, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        path = url.path.removeprefix('/api/v1')
        if url.path.startswith('/api/'):
            if path.startswith('/admin/payment/plans') and req.method in ('POST', 'PUT'):
                data = req.post_data_json
                writes.append(dict(method=req.method, path=path, data=data))
                if state['fail']:
                    return route.fulfill(status=503, json=dict(code=503, message='Fixture save failure'))
                saved = dict(PLAN, **data)
                state['plans'] = [saved]
                return route.fulfill(json=dict(code=0, data=saved))
            if req.method != 'GET':
                errors.append((req.method, path))
                return route.abort()
            fixtures = {**MOCKS, '/admin/payment/config': CONFIG,
                        '/admin/payment/plans': state['plans'], '/admin/groups/all': GROUPS}
            if path in fixtures:
                return route.fulfill(json=dict(code=0, data=fixtures[path]))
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
    page.set_default_timeout(7000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/admin/orders/plans')
    root = page.locator('.admin-operations')
    expect(root.get_by_text(PLAN['name'], exact=True).first).to_be_visible()
    expect(page.locator('html')).to_have_attribute('data-theme', theme)
    if width < 1024:
        expect(root.locator('.admin-record')).to_have_count(1)
        root.locator('.admin-record-details summary').click()
        expect(root.locator('.admin-record-details[open]')).to_be_visible()
    root.get_by_role('button', name='编辑', exact=True).click()
    dialog = page.get_by_role('dialog')
    expect(dialog).to_be_visible()
    expect(dialog.locator('#plan-name')).to_have_value(PLAN['name'])
    expect(dialog.locator('#plan-name')).to_have_accessible_name('套餐名称')
    expect(dialog.locator('#plan-price')).to_have_value('25')
    expect(dialog.get_by_label('功能特性', exact=True)).to_have_value(PLAN['features'])
    expect(dialog.locator('[data-test="plan-price-preview"]')).to_contain_text('178.50')
    expect(dialog.get_by_role('switch')).to_have_accessible_name('上架状态')

    def capture(key):
        assert dialog.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), (key, width)
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), (key, width)
        footer = dialog.locator('footer')
        for button in footer.get_by_role('button').all():
            expect(button).to_be_in_viewport(ratio=0.99)
            if width < 1024:
                assert button.bounding_box()['height'] >= 44, (key, width)
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'{key}-{width}-{theme}.png', animations='disabled')

    capture('edit')
    group = dialog.get_by_role('combobox', name='分组', exact=True)
    group.click()
    option = page.get_by_role('option').first
    expect(option).to_be_visible()
    assert option.evaluate('el => { const r=el.getBoundingClientRect(); return r.left>=0 && r.right<=innerWidth; }')
    page.keyboard.press('Escape')
    expect(group).to_be_focused()
    expect(dialog).to_be_visible()

    name = dialog.locator('#plan-name')
    name.fill('Updated plan')
    name.focus()
    focus_style = name.evaluate('el => { const s=getComputedStyle(el.closest(".p-input")); return [s.borderColor,s.boxShadow]; }')
    assert ('rgba(212, 212, 216, 0.18)' if theme == 'dark' else 'rgba(24, 24, 27, 0.14)') in focus_style[1], focus_style
    save = dialog.locator('footer').get_by_role('button', name='保存', exact=True)
    assert save.evaluate('el => getComputedStyle(el).backgroundColor') == (
        'rgb(237, 237, 237)' if theme == 'dark' else 'rgb(23, 23, 23)')
    save.click()
    expect(page.get_by_text('Fixture save failure', exact=True)).to_be_visible()
    expect(dialog).to_be_visible()
    expect(name).to_have_value('Updated plan')
    assert writes[-1]['method'] == 'PUT' and writes[-1]['path'].endswith('/1'), writes
    assert writes[-1]['data']['features'] == PLAN['features'], writes
    capture('failed-save')
    state['fail'] = False
    save.click()
    expect(dialog).to_be_hidden()
    expect(root.get_by_text('Updated plan', exact=True)).to_be_visible()

    root.get_by_role('button', name='创建套餐', exact=True).click()
    expect(dialog).to_be_visible()
    expect(dialog.locator('#plan-name')).to_have_value('')
    expect(dialog.locator('#plan-price')).to_have_value('0')
    capture('create')
    page.keyboard.press('Escape')
    expect(dialog).to_be_hidden()
    expect(root.get_by_role('button', name='创建套餐', exact=True)).to_be_focused()
    assert len(writes) == 2, writes
    assert not errors, errors
    ctx.close()
    print('plans', width, theme, 'passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--widths', nargs='+', type=int, default=[320, 390, 768, 1024, 1280, 1440])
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
