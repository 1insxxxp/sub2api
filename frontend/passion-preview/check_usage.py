"""Check the usage workspace against local fixtures without sending any mutations."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_public import intercept

USER = dict(id=23, role='user', username='Fixture', email='fixture@example.invalid', status='active')
SETTINGS = dict(site_name='Passion API', registration_enabled=True, allow_user_view_error_requests=True)
MODEL = 'gemini-3.1-pro-preview'
METRICS = dict(requests=12, input_tokens=1200, output_tokens=800, cache_creation_tokens=150,
               cache_read_tokens=450, total_tokens=2600, cost=0.052, total_cost=0.052, actual_cost=0.026)
LOG = dict(id=42, user_id=23, group_id=1, api_key_id=1, api_key=dict(id=1, name='Demo'),
           group=dict(id=1, name='Gemini'), request_id='usage-demo', model=MODEL, request_type='stream',
           duration_ms=1680, first_token_ms=213, billing_type=0, rate_multiplier=0.5, stream=True,
           input_cost=0.01, output_cost=0.02, cache_creation_cost=0.012, cache_read_cost=0.01,
           created_at='2026-12-14T11:03:00Z', inbound_endpoint='/v1/chat/completions', **METRICS)
ERROR = dict(id=27, model='demo-error-model', key_name='Demo', request_id='demo-request-uuid',
             endpoint='/v1/chat/completions', status_code=429, category='rate_limit',
             created_at=LOG['created_at'], message='Request rate limit exceeded')
CLAIM = dict(usage_log_id=42, status='claimable', estimated_refund=0.01675, model=MODEL,
             actual_cost=0.026, created_at=LOG['created_at'], output_tokens=0, input_tokens=1200)


def paged(item):
    return dict(items=[item], total=1, page_size=20, page=1, pages=1)


DATA = {
    'auth/me': USER, 'subscriptions/active': [], 'keys': paged(LOG['api_key']), 'groups/available': [LOG['group']],
    'usage': paged(LOG), 'usage/errors': paged(ERROR), 'usage/errors/27': ERROR,
    'usage/empty-responses': paged(CLAIM),
    'usage/stats': dict(total_requests=12, total_actual_cost=0.026, total_cost=0.052, total_tokens=2600,
                        total_input_tokens=1200, total_output_tokens=800, average_duration_ms=1680,
                        total_cache_creation_tokens=150, total_cache_read_tokens=450, total_cache_tokens=600,
                        endpoints=[dict(endpoint='/v1/chat/completions', **METRICS)]),
    'usage/dashboard/models': dict(models=[dict(model=MODEL, **METRICS)]),
    'usage/dashboard/snapshot-v2': dict(groups=[dict(group_id=1, group_name='Gemini', **METRICS)],
                                        trend=[dict(date='2026-12-14', **METRICS)]),
}


def check(browser, args, width, theme):
    palette = {768: 'teal', 1024: 'coral', 1280: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=850), has_touch=width < 1024,
                                  locale='zh-CN', color_scheme=theme, reduced_motion='reduce', service_workers='block')
    errors, requests = [], []

    def respond(route):
        request = route.request
        url = urlsplit(request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if request.method != 'GET':
            errors.append(f'Unexpected request {request.method} {url.path}')
            return route.abort()
        name = url.path.removeprefix('/api/v1/')
        if name in DATA:
            requests.append(name)
            if name in ('usage', 'usage/errors/27') and requests.count(name) == 1:
                return route.fulfill(status=503, json=dict(code=503, message='Unavailable'))
            if name == 'usage/stats' and width == 320:
                endpoint = dict(DATA[name]['endpoints'][0])
                del endpoint['cost']
                return route.fulfill(json=dict(code=0, data=dict(DATA[name], endpoints=[endpoint])))
            return route.fulfill(json=dict(code=0, data=DATA[name]))
        return intercept(route, args.port, SETTINGS)

    context.route('**/*', respond)
    context.add_init_script(f"""
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('passion-ui.appearance.v1', '{json.dumps(dict(palette=palette))}');
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', '{json.dumps(USER)}');
      localStorage.setItem('user_guide_23_user_v4_interactive', 'true');
    """)
    page = context.new_page()
    page.set_default_timeout(7000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/usage')
    root = page.locator('.user-usage-workspace')

    def snapshot(name):
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'usage-{width}-{theme}-{name}.png')
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), name
        assert root.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), (name, width, root.evaluate(
            'el => [...el.querySelectorAll("*")].filter(e=>e.scrollWidth>e.clientWidth+1 && e.clientWidth).map(e=>[e.className, e.clientWidth, e.scrollWidth]).slice(0,8)'))

    try:
        records = root.locator('.usage-records-section')
        records.locator('.p-error-state button').click()
        expect(records.get_by_text(MODEL, exact=True).first).to_be_visible()
        expect(root.get_by_test_id('usage-stats-grid')).to_contain_text('0.0260')
        assert requests.count('usage') == 2
        expect(root).to_have_attribute('data-palette', palette)
        root.locator('h1').evaluate('el => el.scrollIntoView({block: "center", behavior: "instant"})')
        page.wait_for_function('document.querySelector(".user-usage-workspace h1").getBoundingClientRect().top > 0')
        snapshot('overview')
        date = root.locator('.date-picker-trigger')
        date.click()
        popup = page.locator('.passion-date-picker:is(.date-picker-dropdown, .date-picker-mobile-sheet)')
        expect(popup).to_have_attribute('data-palette', palette)
        expect(popup).to_have_attribute('data-theme', theme)
        popup.locator('.date-picker-preset').first.wait_for()
        snapshot('date')
        popup.locator('.date-picker-preset').first.click()
        page.keyboard.press('Escape')
        expect(popup).to_have_count(0)
        expect(date).to_be_focused()
        assert requests.count('usage') == 2
        calendar = root.locator('.p-range-calendar-trigger')
        calendar.click()
        grid = popup.get_by_role('grid')
        expect(grid).to_be_visible()
        day = grid.locator('[data-date][tabindex="0"]')
        expect(day).to_be_focused()
        initial = day.get_attribute('data-date')
        page.keyboard.press('Shift+PageUp')
        assert int(day.get_attribute('data-date')[:4]) == int(initial[:4]) - 1
        page.keyboard.press('PageUp')
        page.keyboard.press('Enter')
        page.keyboard.press('ArrowLeft')
        page.keyboard.press('Enter')
        dates = popup.locator('input[type=date]').evaluate_all('els => els.map(el => el.value)')
        assert dates[0] < dates[1], dates
        snapshot('calendar')
        bounds = popup.bounding_box()
        assert -1 <= bounds['x'] and bounds['x'] + bounds['width'] <= width + 1, bounds
        assert bounds['y'] >= -1 and bounds['y'] + bounds['height'] <= 851, bounds
        if width < 640:
            assert abs(bounds['y'] + bounds['height'] - 850) < 1 and bounds['width'] == width, bounds
        assert requests.count('usage') == 2
        with page.expect_request('**/api/v1/usage?*') as filtered:
            popup.locator('.date-picker-apply').click()
        assert f'start_date={dates[0]}' in filtered.value.url and f'end_date={dates[1]}' in filtered.value.url
        expect(popup).to_have_count(0)
        expect(calendar).to_be_focused()
        expect(records.get_by_text(MODEL, exact=True).first).to_be_visible()
        assert requests.count('usage') == 3
        filters = records.locator('.p-controls button[aria-expanded]').first
        filters.click()
        selects = records.locator('.usage-filter-grid .select-trigger')
        assert selects.count() >= 6
        assert all(label and label != 'Select option' for label in selects.evaluate_all('els => els.map(e=>e.getAttribute("aria-label"))'))
        selects.nth(1).click()
        menu = page.locator('.passion-select.select-dropdown-portal')
        expect(menu).to_have_attribute('data-palette', palette)
        expect(menu).to_have_attribute('data-theme', theme)
        snapshot('filter')
        page.keyboard.press('Escape')
        expect(menu).to_have_count(0)
        filters.click()
        cache = root.locator('summary').first
        cache.click()
        expect(cache.locator('..')).to_contain_text('450')
        expect(cache.locator('..')).to_contain_text('150')
        cache.click()
        if width < 1024:
            toggle = root.locator('.usage-analytics-toggle')
            expect(toggle).to_have_attribute('aria-expanded', 'false')
            toggle.click()
            expect(root.locator('.usage-analytics-content')).to_be_visible()
            snapshot('charts')
            toggle.click()
        trigger = records.get_by_test_id('usage-column-settings')
        trigger.click()
        page.keyboard.press('Tab')
        assert page.evaluate('document.activeElement.closest("#usage-column-menu") !== null')
        page.keyboard.press('Escape')
        expect(trigger).to_be_focused()
        records.evaluate('el => el.scrollIntoView({block: "start", behavior: "instant"})')
        snapshot('records')
        tabs = records.get_by_test_id('usage-record-tabs').get_by_role('button')
        tabs.nth(1).click()
        records.get_by_text('demo-error-model', exact=True).first.click()
        dialog = page.locator('dialog[open].usage-error-detail')
        dialog.locator('.p-error-state button').click()
        expect(dialog).to_contain_text(ERROR['request_id'])
        snapshot('error')
        page.keyboard.press('Escape')
        expect(dialog).to_have_count(0)
        tabs.nth(2).click()
        claims = records.get_by_test_id('empty-response-mobile-list' if width < 1024 else 'empty-response-table-scroll')
        expect(claims).to_be_visible()
        expect(claims).to_contain_text('0.016750')
        claims.evaluate('el => el.scrollIntoView({block: "center"})')
        snapshot('claims')
        assert not errors, errors
    except Exception:
        print(requests, errors, page.locator('body').inner_text()[-1200:])
        raise
    finally:
        context.close()
    print(f'usage {width} {theme} {palette} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1280, 1440])
    parser.add_argument('--screenshots', type=Path)
    options = parser.parse_args()
    if options.screenshots:
        options.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        chrome = playwright.chromium.launch(executable_path='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
        for size in options.widths:
            for mode in ('light', 'dark'):
                check(chrome, options, size, mode)
        chrome.close()
