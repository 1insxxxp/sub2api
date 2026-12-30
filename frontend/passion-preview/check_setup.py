"""Run the installer with synthetic credentials and intercept every setup write."""

import argparse
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_public import intercept


def check(browser, args, width, theme):
    palette = {320: 'teal', 768: 'coral', 1024: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=880), has_touch=width < 1024,
                                  locale='zh-CN', reduced_motion='reduce', service_workers='block')
    settings = dict(site_name='PassionAPI', registration_enabled=False, custom_endpoints=[])
    errors, writes = [], []
    installed, status_reads = False, 0
    fail_db = True

    def respond(route):
        nonlocal installed, status_reads, fail_db
        request, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if request.resource_type == 'document':
            return intercept(route, args.port, settings)
        if url.path == '/setup/status':
            if installed:
                status_reads += 1
            return route.fulfill(json=dict(code=0, data=dict(needs_setup=not installed or status_reads < 2)))
        if request.method == 'GET':
            if url.path.startswith('/api/'):
                return route.fulfill(json=dict(code=0, data=settings if url.path.endswith('/settings/public') else {}))
            return route.continue_()
        if request.method == 'POST' and url.path in ('/setup/test-db', '/setup/test-redis', '/setup/install'):
            data = request.post_data_json
            writes.append((url.path, data))
            if url.path == '/setup/test-db':
                assert data['port'] == 5432 and data['password'] == 'synthetic-db-only'
                if fail_db:
                    fail_db = False
                    return route.fulfill(status=400, json=dict(detail='Synthetic connection unavailable'))
            elif url.path == '/setup/test-redis':
                assert data['port'] == 6379 and data['db'] == 2 and data['enable_tls'] is True
            else:
                assert data['database']['host'] == 'db.local.invalid'
                assert data['redis']['password'] == 'synthetic-cache-only'
                assert data['admin'] == dict(email='admin@example.invalid', password='synthetic-admin-only')
                assert data['server'] == dict(host='0.0.0.0', port=args.port, mode='release')
                installed = True
            return route.fulfill(json=dict(code=0, data=dict(restart=True)))
        errors.append('Unexpected mutation ' + url.path)
        return route.abort()

    context.route('**/*', respond)
    context.add_init_script(f"""
        localStorage.setItem('theme', '{theme}');
        localStorage.setItem('sub2api_locale', 'zh');
        localStorage.setItem('passion-ui.appearance.v1', JSON.stringify({{palette:'{palette}'}}));
    """)
    page = context.new_page()
    page.set_default_timeout(9000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/setup')
    panel = page.locator('.setup-page')
    expect(panel).to_have_attribute('data-palette', palette)
    expect(panel).to_have_attribute('data-theme', theme)
    mark = panel.locator('header .gateway-mark')
    expect(mark).to_be_visible()
    assert mark.bounding_box()['width'] == mark.bounding_box()['height'] == 32
    expect(panel.locator('[role=switch]')).to_have_count(0)
    next_button = panel.locator('[data-test=setup-next]')
    expect(next_button).to_be_disabled()
    panel.locator('#database-password').fill('synthetic-db-only')
    panel.locator('[data-test=setup-test-db]').click()
    expect(panel.locator('[role=alert]')).to_contain_text('Synthetic connection unavailable')
    panel.locator('[data-test=setup-test-db]').click()
    expect(next_button).to_be_enabled()
    panel.locator('#database-host').fill('db.local.invalid')
    expect(next_button).to_be_disabled()
    panel.locator('[data-test=setup-test-db]').click()
    expect(next_button).to_be_enabled()

    def screenshot(name):
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth')
        assert panel.locator('input:visible, button:visible, fieldset').evaluate_all('nodes=>nodes.every(n=>n.scrollWidth<=n.clientWidth+1)')
        if width < 1024:
            assert panel.locator('.p-input:visible, button:visible').evaluate_all('nodes=>nodes.every(n=>n.offsetHeight>=44)')
            assert panel.locator('input:visible').evaluate_all('nodes=>nodes.every(n=>n.offsetHeight>=n.parentElement.clientHeight)')
        if args.screenshots:
            page.evaluate('window.scrollTo(0,0)')
            page.screenshot(path=args.screenshots / f'setup-{width}-{theme}-{name}.png', full_page=True, animations='disabled')

    screenshot('database')
    host = panel.locator('.p-input').first
    host.click(position=dict(x=2, y=2))
    expect(panel.locator('#database-host')).to_be_focused()
    next_button.click()
    expect(panel.locator('h2')).to_be_focused()
    panel.locator('[role=switch]').click()
    panel.locator('#redis-db').fill('2')
    panel.locator('#redis-password').fill('synthetic-cache-only')
    panel.locator('[data-test=setup-test-redis]').click()
    expect(next_button).to_be_enabled()
    screenshot('redis')
    next_button.press('Enter')
    panel.locator('#admin-email').fill('admin@example.invalid')
    panel.locator('#admin-password').fill('synthetic-admin-only')
    panel.locator('#admin-confirm').fill('wrong')
    expect(panel.locator('#admin-confirm')).to_have_attribute('aria-invalid', 'true')
    expect(next_button).to_be_disabled()
    panel.locator('#admin-confirm').fill('synthetic-admin-only')
    screenshot('admin')
    next_button.click()
    for secret in ('synthetic-db-only', 'synthetic-cache-only', 'synthetic-admin-only'):
        expect(panel).not_to_contain_text(secret)
        assert not page.evaluate('(value)=>JSON.stringify(localStorage).includes(value)||JSON.stringify(sessionStorage).includes(value)', secret)
    screenshot('review')
    panel.locator('[data-test=setup-back]').click()
    expect(panel.locator('#admin-password')).to_have_value('synthetic-admin-only')
    next_button.click()
    panel.locator('[data-test=setup-install]').click()
    expect(panel.locator('[data-test=setup-back]')).to_have_count(0)
    expect(panel.locator('[data-test=setup-install]')).to_have_count(0)
    page.wait_for_url('**/login', timeout=12000)
    assert [path for path, _ in writes].count('/setup/install') == 1
    assert status_reads == 2
    assert not errors, errors
    context.close()
    print('setup', width, theme, 'passed', flush=True)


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
