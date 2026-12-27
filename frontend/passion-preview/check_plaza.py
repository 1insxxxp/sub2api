"""Exercise the public and embedded price lists without using a live account."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_orders import SETTINGS, USER
from check_public import intercept
from workspace_assertions import assert_support_toolbar_clearance


MODEL = 'claude/sonnet-extended-context-long-model-id-preview-2026'


def catalog(workspace):
    prices = dict(input_price=3e-6, output_price=15e-6, cache_write_price=3.75e-6,
                  cache_write_1h_price=6e-6, cache_write_12h_price=12e-6, cache_read_price=.3e-6)
    tiers = [dict(prices, min_tokens=0, max_tokens=200000),
             dict(prices, min_tokens=200000, max_tokens=None, input_price=6e-6, output_price=22.5e-6)]
    timed = dict(timezone='Asia/Shanghai', weekdays_only=True,
                 periods=[dict(start_time='10:00', end_time='14:00', multiplier=.75)])
    models = [dict(name=MODEL, platform='anthropic', pricing=dict(prices, billing_mode='token', intervals=tiers),
                   official_pricing=dict(prices, intervals=tiers), time_pricing=timed),
              dict(name='claude-haiku', platform='anthropic', pricing=dict(prices, billing_mode='token'), official_pricing=prices),
              dict(name='image-preview', platform='gemini', pricing=dict(billing_mode='image', per_request_price=.04),
                   official_pricing=None)]
    first = dict(id=1, name='Claude', platform='anthropic', rate_multiplier=.8, models=models,
                 subscription_type='standard', is_exclusive=workspace, tag='chat', image_rate_independent=True,
                 image_rate_multiplier=.5, description='长上下文与图片生成')
    if workspace:
        first['user_rate_multiplier'] = .4
    other = dict(id=2, name='OpenAI-' + 'long-group-name-' * 5, platform='openai', rate_multiplier=1,
                 models=[dict(name='gpt-example', platform='openai', pricing=None, official_pricing=None)])
    return dict(description='', groups=[other, first])


def check(browser, args, width, theme, workspace):
    palette = {768: 'teal', 1024: 'coral', 1440: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=920), has_touch=width < 1024,
                                  locale='zh-CN', color_scheme=theme, service_workers='block', reduced_motion='reduce')
    errors, calls = [], []

    def respond(route):
        req = route.request
        url = urlsplit(req.url)
        if url.hostname != '127.0.0.1' or url.port != args.port or req.method != 'GET':
            return route.abort()
        if url.path == '/api/v1/model-plaza':
            calls.append(url.path)
            if len(calls) == 1:
                return route.fulfill(status=503, json=dict(code=503))
            return route.fulfill(json=dict(code=0, data=catalog(workspace)))
        if url.path == '/api/v1/auth/me':
            return route.fulfill(json=dict(code=0, data=USER))
        if url.path in ('/api/v1/subscriptions/active', '/api/v1/custom-groups'):
            return route.fulfill(json=dict(code=0, data=[]))
        return intercept(route, args.port, dict(SETTINGS, model_plaza_enabled=True))

    context.route('**/*', respond)
    context.add_init_script(f"""
        localStorage.setItem('theme', '{theme}');
        localStorage.setItem('passion-ui.appearance.v1', '{json.dumps(dict(palette=palette))}');
        Object.defineProperty(navigator, 'clipboard', {{value: {{writeText: async value => window.copied = value}}}});
    """)
    if workspace:
        context.add_init_script(f"""
            localStorage.setItem('auth_token', 'fixture-only');
            localStorage.setItem('auth_user', '{json.dumps(USER)}');
            localStorage.setItem('user_guide_23_user_v4_interactive', 'true');
        """)
    page = context.new_page()
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.set_default_timeout(7000)
    page.goto(f'http://127.0.0.1:{args.port}/model-plaza?embedded=1')
    root = page.locator('.plaza-content')
    expect(root).to_have_attribute('data-theme', theme, timeout=15000)
    if workspace:
        assert_support_toolbar_clearance(page, '.plaza-content', ('model-plaza', width, theme))
    expect(root).to_have_attribute('data-palette', palette)
    expect(page.locator('.plaza-nav-bar')).to_have_count(int(not workspace))
    root.locator('.p-error-state button').click()
    rows = root.locator('tbody tr')
    expect(rows).to_have_count(5)
    if width <= 639:
        cards = root.locator('.plaza-mobile-card')
        expect(cards).to_have_count(5)
        paid = cards.first.locator('.mobile-price-side.paid')
        official = cards.first.locator('.mobile-price-side.official')
        expect(paid).to_contain_text('$1.20' if workspace else '$2.40')
        expect(official).to_contain_text('$3.00')
        expect(paid).to_contain_text('12h')
        assert paid.bounding_box()['y'] == official.bounding_box()['y']
        expect(cards.nth(3).locator('.mobile-price-request')).to_contain_text('$0.02')
        copy = cards.first.get_by_role('button')
    else:
        paid = rows.first.locator('.paid[data-field=input]')
        official = rows.first.locator('.official[data-field=input]')
        expect(paid).to_contain_text('$1.20' if workspace else '$2.40')
        expect(official).to_contain_text('$3.00')
        expect(rows.first.locator('.paid[data-field=cache]')).to_contain_text('12h')
        assert official.evaluate("e => getComputedStyle(e).borderRadius === '0px'")
        assert paid.evaluate('''e => {
          const probe = document.createElement('div');
          probe.style.backgroundColor = 'var(--p-color-surface-muted)';
          e.parentElement.append(probe);
          const expected = getComputedStyle(probe).backgroundColor;
          probe.remove();
          return getComputedStyle(e).backgroundColor === expected;
        }'''), 'Paid-price emphasis must use a neutral surface'
        expect(rows.nth(3).locator('.by-request')).to_contain_text('$0.02')
        copy = rows.first.get_by_role('button')
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
    assert root.evaluate('''e => [...e.querySelectorAll('.p-table-scroll,td,.model-name,.plaza-group')]
        .every(n => n.scrollWidth <= n.clientWidth + 1)''')
    if 640 <= width <= 768:
        assert rows.first.evaluate("e => getComputedStyle(e, '::before').content.includes('实付')")
        assert paid.bounding_box()['y'] == official.bounding_box()['y']
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'plaza-{"app" if workspace else "guest"}-{width}-{theme}.png', full_page=True)
    if width < 1024:
        assert copy.bounding_box()['height'] >= 44
        copy.tap()
    else:
        copy.press('Enter')
    page.wait_for_function('name => window.copied === name', arg=MODEL)
    if width < 768:
        root.locator('.p-controls > button').tap()
    group = root.get_by_role('combobox').nth(1)
    group.press('Enter')
    group.press('End')
    group.press('Enter')
    expect(rows).to_have_count(4)
    root.get_by_role('searchbox').fill('haiku')
    expect(rows).to_have_count(1)
    root.get_by_role('searchbox').fill('unknown')
    root.locator('.p-empty button').click()
    expect(rows).to_have_count(5)
    assert not errors and len(calls) == 2, (errors, calls)
    print(width, theme, workspace, 'passed', flush=True)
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
        for workspace, widths in [(False, [320, 768, 1440]), (True, [390, 1024, 1440])]:
            for width in widths:
                for theme in ['light', 'dark']:
                    check(browser, args, width, theme, workspace)
        browser.close()
