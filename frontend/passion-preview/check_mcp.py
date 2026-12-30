"""Audit the MCP settings page with local synthetic API responses only."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_keys import USER, mock_api
from check_public import intercept


RESOURCE = 'https://api.example.invalid/api/v1/mcp'
GRANTS = [
    {
        'id': 'grant-active',
        'client_id': 'desktop-client-' + 'a' * 48,
        'client_name': 'Desktop assistant',
        'scope': 'user',
        'read_only': True,
        'created_at': '2026-12-20T08:00:00Z',
        'expires_at': '2099-12-20T08:00:00Z',
        'last_used_at': '2026-12-24T08:00:00Z',
        'revoked_at': None,
        'invalidated': False,
    },
    {
        'id': 'grant-revoked',
        'client_id': 'retired-client',
        'client_name': 'Retired integration',
        'scope': 'admin',
        'read_only': False,
        'created_at': '2026-11-20T08:00:00Z',
        'expires_at': '2026-12-20T08:00:00Z',
        'last_used_at': None,
        'revoked_at': '2026-12-21T08:00:00Z',
        'invalidated': False,
    },
]


def check(browser, args, width, theme):
    touch = width < 1024
    context = browser.new_context(
        viewport={'width': width, 'height': 900},
        has_touch=touch,
        locale='zh-CN',
        color_scheme=theme,
        reduced_motion='reduce',
        service_workers='block',
    )
    errors = []
    revoked = []
    settings = dict(site_name='PassionAPI', registration_enabled=True, custom_endpoints=[])

    def respond(route):
        request = route.request
        url = urlsplit(request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if request.resource_type == 'document':
            return intercept(route, args.port, settings)
        if url.path == '/api/v1/user/mcp/config' and request.method == 'GET':
            return route.fulfill(json={'code': 0, 'data': {'resource': RESOURCE}})
        if url.path == '/api/v1/user/mcp/grants' and request.method == 'GET':
            return route.fulfill(json={'code': 0, 'data': GRANTS})
        if url.path == '/api/v1/user/mcp/grants/grant-active' and request.method == 'DELETE':
            revoked.append(url.path)
            return route.fulfill(json={'code': 0, 'data': {}})
        return mock_api(route, args.port)

    context.route('**/*', respond)
    context.add_init_script(f"""
        localStorage.setItem('auth_token', 'fixture-only');
        localStorage.setItem('auth_user', JSON.stringify({json.dumps(USER)}));
        localStorage.setItem('theme', '{theme}');
        localStorage.setItem('user_guide_19_user_v4_interactive', 'true');
    """)
    page = context.new_page()
    page.set_default_timeout(8000)
    page.on('pageerror', lambda error: errors.append(error.stack or str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/settings/mcp')
    root = page.locator('main.user-page-shell .mcp-page')
    expect(page.locator('.app-header-page-title h1' if width < 768 else 'main [data-page-heading] h1')).to_be_visible()
    expect(root.locator('#mcp-endpoint')).to_have_value(RESOURCE)
    expect(root.locator('[data-grant-id="grant-active"]')).to_contain_text('Desktop assistant')
    expect(root.locator('[data-grant-id="grant-revoked"]')).to_contain_text('Retired integration')
    active_details = root.locator('[data-grant-id="grant-active"] dl')
    expect(active_details.locator('dt')).to_have_count(4)
    expect(active_details).to_contain_text('desktop-client-' + 'a' * 48)
    expect(active_details).to_contain_text('2026/12/20')
    expect(active_details.locator('.p-description-list__item--wide')).to_have_count(1)

    geometry = root.evaluate('''root => {
      const main = root.closest('main');
      const heading = root.querySelector('[data-page-heading]');
      const endpoint = root.querySelector('#mcp-endpoint');
      const copy = root.querySelector('[data-testid="copy-endpoint"]');
      const revoke = root.querySelector('[data-grant-id="grant-active"] .mcp-revoke');
      const size = element => {
        const rect = element.getBoundingClientRect();
        return { width: rect.width, height: rect.height, left: rect.left, right: rect.right };
      };
      return {
        root: size(root), main: size(main), heading: size(heading), endpoint: size(endpoint),
        copy: size(copy), revoke: size(revoke),
        overflow: Math.max(root.scrollWidth - root.clientWidth, main.scrollWidth - main.clientWidth),
        h1Count: main.querySelectorAll('h1').length,
        themeMismatch: getComputedStyle(root).getPropertyValue('--p-color-canvas')
          !== getComputedStyle(main).getPropertyValue('--p-color-canvas'),
      };
    }''')
    if geometry['overflow'] > 1 or geometry['h1Count'] != 1 or geometry['themeMismatch']:
        errors.append(('geometry', geometry))
    for key in ('copy', 'revoke'):
        if touch and geometry[key]['height'] < 44:
            errors.append((key + '-target', geometry[key]))

    if args.screenshots:
        page.screenshot(path=args.screenshots / f'mcp-{width}-{theme}.png', animations='disabled')

    root.locator('[data-grant-id="grant-active"] .mcp-revoke').click()
    dialog = page.get_by_role('dialog')
    expect(dialog).to_be_visible()
    dialog.locator('button').first.click()
    expect(dialog).to_have_count(0)
    root.locator('[data-grant-id="grant-active"] .mcp-revoke').click()
    page.get_by_test_id('confirm-revoke').click()
    expect(root.locator('[data-grant-id="grant-active"]')).to_contain_text('已撤销')
    expect(root.locator('[data-grant-id="grant-active"] .mcp-revoke')).to_have_count(0)
    assert revoked == ['/api/v1/user/mcp/grants/grant-active'] and not errors, (revoked, errors, geometry)
    context.close()
    print(width, theme, 'passed', geometry, flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1440])
    parser.add_argument('--themes', nargs='+', default=['light', 'dark'])
    args = parser.parse_args()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
        for width in args.widths:
            for theme in args.themes:
                check(browser, args, width, theme)
        browser.close()
