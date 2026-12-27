"""Check plugin management with synthetic packages and an isolated local iframe."""

import argparse
import copy
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_admin import ADMIN, mock_api
from check_operations import MOCKS
from check_public import intercept


PLUGIN = dict(id=7, plugin_key='local.fixture.transport', name='OpenAI OAuth 出站传输', version='1.0.0',
              description='独立的传输插件测试夹具。', author='PassionAPI fixture', manifest={},
              binary_sha256='fixture', signature_status='trusted', state='disabled', last_error='',
              installed_at='2026-12-21T00:00:00Z', updated_at='2026-12-21T00:00:00Z',
              runtime_healthy=False, runtime_message='等待启用',
              bindings=[dict(id=1, plugin_id=7, capability='openai.oauth.outbound_transport.v1',
                             platform='openai', account_type='oauth', enabled=False, rollout_percent=100)],
              compatibility=dict(compatible=True, tested=True, status='compatible', message='',
                                 current_sub2api_version='0.2.4', required_sub2api_version='>=0.2.0',
                                 recommended_sub2api_version='0.2.4', plugin_protocol=1, transport_api=1, ui_bridge=1))

FRAME = '''<!doctype html><html lang="en"><meta charset="utf-8"><title>Fixture plugin</title>
<style>body{font:14px system-ui;margin:16px;overflow-wrap:anywhere}button{min-height:44px;margin:4px}pre{white-space:pre-wrap}</style>
<h1>Fixture plugin</h1><button id="load">Load configuration</button><button id="save">Save configuration</button>
<button id="status">Read status</button><button id="resize">Resize</button><pre id="result"></pre>
<script>
let counter=0;
const token=new URLSearchParams(location.hash.slice(1)).get('bridge_token');
function send(type,extra={}){parent.postMessage({source:'sub2api-plugin-ui',bridge_token:token,type,request_id:'fixture-'+(++counter),...extra},'*')}
document.querySelector('#load').onclick=()=>send('config.load');
document.querySelector('#save').onclick=()=>send('config.save',{config:{mode:'fixture'}});
document.querySelector('#status').onclick=()=>send('plugin.status');
document.querySelector('#resize').onclick=()=>send('ui.resize',{height:900});
addEventListener('message',event=>{if(event.source===parent&&event.data.source==='sub2api-plugin-host'&&event.data.bridge_token===token)document.querySelector('#result').textContent=JSON.stringify(event.data)});
send('sub2api.plugin.ready');
</script></html>'''


def check(browser, args, width, theme):
    palette = {320: 'teal', 768: 'coral', 1024: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=900), has_touch=width < 1024,
                                  locale='zh-CN', reduced_motion='reduce', color_scheme=theme)
    plugins = [copy.deepcopy(PLUGIN), dict(copy.deepcopy(PLUGIN), id=8, name='Long-transport-' * 7,
               plugin_key='local.' + 'long_transport_identifier_' * 5, state='incompatible', signature_status='unsigned',
               last_error='fixture-error-' * 15,
               compatibility=dict(PLUGIN['compatibility'], status='incompatible', compatible=False, message='版本不兼容'))]
    errors, mutations = [], []
    control = dict(list_failure=True, session_failure=True, step_up=True)

    def respond(route):
        request, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if url.path == '/api/v1/plugin-ui/fixture/index.html':
            return route.fulfill(content_type='text/html', body=FRAME)
        settings = dict(MOCKS['/settings/public'], plugin_management_enabled=True)
        if request.resource_type == 'document':
            return intercept(route, args.port, settings)
        if not url.path.startswith('/api/'):
            return route.continue_()
        path = url.path.removeprefix('/api/v1')
        def success(data):
            return route.fulfill(json=dict(code=0, data=data))
        if path == '/settings/public':
            return success(settings)
        if path == '/admin/plugins' and request.method == 'GET':
            if control['list_failure']:
                control['list_failure'] = False
                return route.fulfill(status=400, json=dict(code=400, message='Fixture list unavailable'))
            return success(plugins)
        if path == '/admin/plugins/7/config' and request.method == 'GET':
            return success(dict(mode='fixture-load'))
        if path == '/admin/plugins/7/status':
            return success(dict(healthy=True, message='fixture-running'))
        if path.startswith('/admin/plugins/') or path == '/user/totp/step-up':
            payload = request.post_data_json if request.post_data and request.headers.get('content-type', '').startswith('application/json') else None
            mutations.append((request.method, path, payload))
            if path == '/admin/plugins/7/ui-session':
                if control['session_failure']:
                    control['session_failure'] = False
                    return route.fulfill(status=400, json=dict(code=400, message='Fixture session unavailable'))
                return success(dict(url='/api/v1/plugin-ui/fixture/index.html#bridge_token=fixture-bridge',
                                    bridge_token='fixture-bridge', ui_bridge_version=1, expires_at='2026-12-22T00:00:00Z'))
            if path == '/admin/plugins/7/config':
                if control['step_up']:
                    control['step_up'] = False
                    return route.fulfill(status=403, json=dict(code='STEP_UP_REQUIRED', message='Fixture verification required'))
                assert payload == dict(mode='fixture')
                return success(payload)
            if path == '/user/totp/step-up':
                return success({})
            if path == '/admin/plugins/7/enable':
                assert payload == dict(rollout_percent=37, accept_untested=False), payload
                plugins[0]['state'] = 'enabled'
                plugins[0]['bindings'][0]['enabled'] = True
                plugins[0]['bindings'][0]['rollout_percent'] = 37
                return success(plugins[0])
            if path == '/admin/plugins/7/disable':
                plugins[0]['state'] = 'disabled'
                plugins[0]['bindings'][0]['enabled'] = False
                return success(plugins[0])
            if path == '/admin/plugins/7/test':
                return success(dict(success=True, message='Fixture test passed', latency_ms=12))
            if path == '/admin/plugins/upload':
                assert 'fixture.s2plugin' in request.post_data
                return success(PLUGIN)
            if path == '/admin/plugins/7' and request.method == 'DELETE':
                plugins.pop(0)
                return success({})
            raise AssertionError((path, request.method))
        if request.method != 'GET':
            raise AssertionError(('Unexpected mutation', path))
        if path in MOCKS:
            return success(MOCKS[path])
        return mock_api(route, args.port)

    context.route('**/*', respond)
    context.add_init_script(f'''
      if (window === window.top) {{
      localStorage.setItem('auth_token','fixture-only');
      localStorage.setItem('auth_user',JSON.stringify({json.dumps(ADMIN)}));
      localStorage.setItem('theme','{theme}');
      localStorage.setItem('passion-ui.appearance.v1','{json.dumps(dict(palette=palette))}');
      localStorage.setItem('admin_guide_19_admin_v4_interactive','true');
      }}
    ''')
    page = context.new_page()
    page.set_default_timeout(8000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/admin/plugins')
    panel = page.locator('.plugins-page')
    panel.locator('[data-test=plugin-list-error] button').click()
    expect(panel.locator('.plugin-card')).to_have_count(2)
    expect(panel).to_have_attribute('data-theme', theme)
    expect(panel).to_have_attribute('data-palette', palette)
    panel.locator('.plugin-notes summary').click()
    expect(panel.locator('.plugin-notes')).to_have_attribute('open', '')
    panel.locator('.plugin-notes summary').click()
    card = panel.locator('[data-plugin-id="7"]')
    expect(panel.locator('[data-plugin-id="8"] [data-test=plugin-enable]')).to_be_disabled()
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth')
    assert panel.locator('.plugin-card button').evaluate_all('''nodes=>nodes.every(node=>{
      const r=node.getBoundingClientRect();return r.left>=0&&r.right<=innerWidth+1&&r.height>=36;
    })''')
    if width >= 1024:
        content_box = panel.locator('.plugin-grid').bounding_box()
        toolbar_box = page.locator('.floating-support .support-toolbar').bounding_box()
        assert content_box and toolbar_box
        assert content_box['x'] + content_box['width'] <= toolbar_box['x'] - 8, (
            f'plugin content overlaps floating toolbar at {width}px: {content_box=} {toolbar_box=}'
        )
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'plugins-{width}-{theme}.png', full_page=True, animations='disabled')
    card.locator('input[type=range]').fill('37')
    card.locator('[data-test=plugin-enable]').click()
    expect(card.locator('input[type=range]')).to_be_disabled()
    expect(card.locator('[data-test=plugin-uninstall]')).to_be_disabled()
    disable = card.locator('[data-test=plugin-disable]')
    disable.click()
    confirm = panel.locator('dialog.p-confirm-dialog[open]')
    expect(confirm.locator('h2')).to_contain_text(PLUGIN['name'])
    expect(confirm.locator('[data-confirm-cancel]')).to_be_focused()
    assert confirm.evaluate('''(el, width) => {
      const r = el.getBoundingClientRect(), buttons = el.querySelectorAll('.p-confirm-actions button');
      const [left, right] = [...buttons].map(b => b.getBoundingClientRect());
      return (width < 640 ? r.width === width && r.bottom === innerHeight : r.width === 480)
        && left.left < right.left && left.right <= right.left && left.height >= (width < 1024 ? 44 : 32)
        && right.height >= (width < 1024 ? 44 : 32) && right.right <= r.right && el.scrollWidth <= el.clientWidth;
    }''', width)
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'confirm-{width}-{theme}.png', animations='disabled')
    if width == 320:
        page.set_viewport_size(dict(width=width, height=180))
        expect(confirm.locator('[data-confirm-action]')).to_be_in_viewport(ratio=1)
        assert confirm.locator('.p-dialog-inner').evaluate('el => el.scrollHeight > el.clientHeight')
        expect(confirm.locator('[data-confirm-cancel]')).to_be_in_viewport(ratio=1)
        page.set_viewport_size(dict(width=width, height=900))
    page.keyboard.press('Escape')
    expect(disable).to_be_focused()
    assert not any(path.endswith('/disable') for _, path, _ in mutations)
    disable.click()
    confirm.locator('[data-confirm-action]').click()
    expect(card.locator('input[type=range]')).to_be_enabled()
    card.locator('[data-test=plugin-test]').click()
    configure = card.locator('[data-test=plugin-configure]')
    configure.click()
    dialog = panel.locator('dialog[open]')
    dialog.locator('.p-error-state button').click()
    frame = page.frame_locator('.plugin-ui-frame')
    expect(frame.get_by_role('heading', name='Fixture plugin')).to_be_visible()
    expect(dialog.locator('iframe')).to_have_attribute('sandbox', 'allow-scripts')
    expect(dialog.locator('iframe')).to_have_attribute('referrerpolicy', 'no-referrer')
    frame.get_by_role('button', name='Load configuration').click()
    expect(frame.locator('#result')).to_contain_text('fixture-load')
    frame.get_by_role('button', name='Save configuration').click()
    step_up = page.locator('dialog[open]').last
    expect(page.locator('dialog[open]')).to_have_count(2)
    step_up.locator('input').fill('123456')
    expect(page.locator('dialog[open]')).to_have_count(1)
    expect(frame.locator('#result')).to_contain_text('config.save.result')
    frame.get_by_role('button', name='Read status').click()
    expect(frame.locator('#result')).to_contain_text('fixture-running')
    frame.get_by_role('button', name='Resize', exact=True).click()
    expect(dialog.locator('.plugin-ui-container')).to_have_css('height', '900px')
    assert dialog.evaluate('node=>{const r=node.getBoundingClientRect();return r.left>=0&&r.right<=innerWidth&&r.top>=0&&r.bottom<=innerHeight}')
    dialog.get_by_role('button', name='关闭', exact=True).focus()
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'plugins-config-{width}-{theme}.png', animations='disabled')
    if dialog.get_by_role('tooltip').is_visible():
        page.keyboard.press('Escape')
        expect(dialog).to_be_visible()
    page.keyboard.press('Escape')
    expect(configure).to_be_focused()
    expect(dialog).to_have_count(0)
    control['list_failure'] = True
    panel.locator('[data-test=plugin-refresh]').click()
    expect(panel.locator('[data-test=plugin-list-error]')).to_be_visible()
    expect(panel.locator('.plugin-card')).to_have_count(2)
    panel.locator('[data-test=plugin-list-error] button').click()
    expect(panel.locator('[data-test=plugin-list-error]')).to_have_count(0)
    panel.locator('input[type=file]').set_input_files(dict(name='fixture.s2plugin', mimeType='application/zip', buffer=b'fixture'))
    expect(panel.locator('[data-test=plugin-upload]')).to_be_enabled()
    card.locator('[data-test=plugin-uninstall]').click()
    confirm.locator('[data-confirm-cancel]').click()
    assert not any(method == 'DELETE' for method, _, _ in mutations)
    card.locator('[data-test=plugin-uninstall]').click()
    confirm.locator('[data-confirm-action]').click()
    expect(panel.locator('.plugin-card')).to_have_count(1)
    assert any(path == '/admin/plugins/upload' for _, path, _ in mutations)
    assert not errors, errors
    context.close()
    print('plugins', width, theme, 'passed', flush=True)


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
