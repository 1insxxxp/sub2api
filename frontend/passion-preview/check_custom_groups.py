"""Verify both custom-group editors using local, synthetic API responses only."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_keys import USER, mock_api


def check(browser, args, width, mode, embedded):
    palette = {390: 'teal', 768: 'coral', 1440: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=790), has_touch=width < 1024,
                                  locale='zh-CN', reduced_motion='reduce', service_workers='block')
    sources = [dict(id=11, name='Claude', platform='anthropic', description='长上下文与对话',
                    models=['sonnet', 'opus', 'model-' + 'long' * 22] + [f'model-{i}' for i in range(16)]),
               dict(id=12, name='Gemini-' + 'extended-' * 9, platform='gemini', models=['gemini-flash'])]
    groups = [dict(id=21, name='日常写作', status='active', suspended_model_ids=[32], models=[
        dict(id=31, public_model='sonnet', source_model='sonnet', source_group_id=11)]),
        dict(id=22, name='开发测试', status='disabled', models=[])]
    errors, updates, deletes, attempts = [], [], [], []

    def respond(route):
        request = route.request
        url = urlsplit(request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if url.path == '/api/v1/custom-groups/candidates':
            attempts.append(True)
            if len(attempts) == 1:
                return route.fulfill(status=503, json=dict(code=503))
            return route.fulfill(json=dict(code=0, data=sources))
        if url.path == '/api/v1/custom-groups':
            return route.fulfill(json=dict(code=0, data=groups))
        if url.path == '/api/v1/custom-groups/21':
            if request.method == 'PUT':
                updates.append(request.post_data_json)
                return route.fulfill(json=dict(code=0, data=groups[0]))
            if request.method == 'DELETE':
                deletes.append(url.query)
                if not url.query:
                    return route.fulfill(status=409, json=dict(code=409, reason='CUSTOM_GROUP_IN_USE',
                                         metadata=dict(bound_api_key_count='2')))
                groups.pop(0)
                return route.fulfill(json=dict(code=0, data=dict(deleted=True, unbound_api_key_count=2)))
        if request.method != 'GET' and not url.path.startswith('/api/'):
            return route.abort()
        return mock_api(route, args.port)

    context.route('**/*', respond)
    context.add_init_script(f"""
        localStorage.setItem('auth_token', 'fixture-only');
        localStorage.setItem('auth_user', JSON.stringify({json.dumps(USER)}));
        localStorage.setItem('theme', '{mode}');
        localStorage.setItem('passion-ui.appearance.v1', JSON.stringify({{palette: '{palette}'}}));
        localStorage.setItem('user_guide_19_user_v4_interactive', 'true');
    """)
    page = context.new_page()
    page.set_default_timeout(8000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    path = 'keys' if embedded else 'custom-groups'
    page.goto(f'http://127.0.0.1:{args.port}/{path}')
    if embedded:
        page.locator('[data-test="custom-groups-entry"]:visible, [data-test="keys-mobile-custom-groups"]:visible').click()
    root = page.locator('[data-test="custom-groups-manager"]')
    expect(root).to_have_attribute('data-theme', mode, timeout=15000)
    expect(root).to_have_attribute('data-palette', palette)
    root.locator('[data-test="custom-groups-retry"]').click()
    edit = root.locator('[data-test="custom-groups-edit-21"]')
    expect(edit).to_be_visible()
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'{path}-{width}-{mode}-list.png')
    edit.click()
    root.locator('[data-test="custom-group-sources-toggle-all"]').click()
    alias = root.locator('input.font-mono').first
    expect(alias).to_have_value('sonnet')
    expect(root.locator('.model-row').last).to_be_attached()
    assert root.locator('.model-name input').evaluate_all('''items =>
        items.every(el => Math.abs(el.getBoundingClientRect().left - items[0].getBoundingClientRect().left) < 1)''')
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'{path}-{width}-{mode}-edit.png')
    assert root.evaluate('''el => [el, ...el.querySelectorAll('.group-scroll, .model-row, .source-heading')]
        .every(node => node.scrollWidth <= node.clientWidth + 1) && el.getBoundingClientRect().right <= innerWidth + 1''')
    submit = root.locator('button[type="submit"]')
    if embedded:
        assert root.locator('.group-scroll').evaluate('el => el.scrollHeight > el.clientHeight')
        expect(submit).to_be_in_viewport()
    alias.fill(' ')
    search = root.locator('input[type="search"]')
    search.fill('gemini')
    expect(submit).to_be_disabled()
    root.locator('button.alias-error').click()
    expect(alias).to_be_focused()
    alias.fill('daily')
    search.fill('gemini')
    root.locator('[data-test="custom-group-sources-select-all"] input').check()
    submit.click()
    expect(edit).to_be_visible()
    assert len(updates) == 1 and updates[0]['preserve_model_ids'] == [32]
    assert [item['public_model'] for item in updates[0]['models']] == ['daily', 'gemini-flash']
    remove = root.locator('[data-test="custom-groups-delete-21"]')
    remove.click()
    page.keyboard.press('Escape')
    expect(remove).to_be_focused()
    remove.click()
    confirm = root.locator('[data-test="confirm-removal"]')
    confirm.click()
    expect(root.locator('[role="alert"]')).to_contain_text('2 个 API 密钥')
    expect(root.locator('[data-test="cancel-removal"]')).to_be_focused()
    confirm.click()
    expect(edit).to_have_count(0)
    expect(root.locator('[data-test="custom-groups-edit-22"]')).to_be_visible()
    assert deletes == ['', 'force=true'] and not errors, (deletes, errors)
    print(path, width, mode, 'passed', flush=True)
    context.close()


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    args = parser.parse_args()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
        for embedded in (False, True):
            for width in (320, 390, 768, 1440):
                for mode in ('light', 'dark'):
                    check(browser, args, width, mode, embedded)
        browser.close()
