"""Check the available channel catalog without calling a live gateway."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_orders import SETTINGS, USER
from check_public import intercept
from workspace_assertions import assert_support_toolbar_clearance


def catalog():
    prices = dict(billing_mode='token', input_price=.000002, output_price=.000008,
                  cache_read_price=.0000005, cache_write_price=.000003, intervals=[])
    result = []
    for index, (name, platform) in enumerate([('Alpha', 'openai'), ('Beta', 'gemini')], 1):
        models = [dict(name=f'{platform}-{suffix}', platform=platform, pricing=price)
                  for suffix, price in [('chat', prices), ('preview', None), ('long' * 16, prices),
                                        ('image', dict(billing_mode='image', per_request_price=.05, intervals=[]))]]
        group = dict(id=index, name='标准线路', platform=platform, subscription_type='standard', rate_multiplier=1,
                     peak_rate_enabled=False, peak_start='', peak_end='', peak_rate_multiplier=1,
                     is_exclusive=False, supported_models=models)
        result.append(dict(name=name, description='文本与图像模型', platforms=[dict(platform=platform,
                           groups=[group], supported_models=[])]))
    return result


def assert_neutral_workspace_selection(option):
    colors = option.evaluate('''el => {
      const scope = el.closest('.passion-ui');
      const probe = document.createElement('span');
      probe.style.cssText = 'position:fixed;visibility:hidden;background:var(--p-color-active);color:var(--p-color-text);';
      scope.append(probe);
      const expected = getComputedStyle(probe);
      const actual = getComputedStyle(el);
      const result = {
        background: actual.backgroundColor,
        active: expected.backgroundColor,
        color: actual.color,
        text: expected.color,
      };
      probe.remove();
      return result;
    }''')
    assert colors['background'] == colors['active'], colors
    assert colors['color'] == colors['text'], colors


def check(browser, args, width, theme):
    palette = {768: 'teal', 1024: 'coral', 1440: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=880), has_touch=width < 1280,
                                  locale='zh-CN', reduced_motion='reduce', service_workers='block')
    attempts, rate_calls, errors = [], [], []
    settings = dict(SETTINGS, available_channels_price_cny_multiplier=5,
                    available_channels_price_cny_multiplier_max=6, available_channels_official_usd_to_cny_rate=7)

    def respond(route):
        req = route.request
        url = urlsplit(req.url)
        if url.hostname != '127.0.0.1' or url.port != args.port or req.method != 'GET':
            return route.abort()
        if url.path == '/api/v1/channels/available':
            attempts.append(1)
            if len(attempts) == 1:
                return route.fulfill(status=503, json=dict(code=503))
            return route.fulfill(json=dict(code=0, data=catalog()))
        if url.path == '/api/v1/groups/rates':
            rate_calls.append(1)
            if len(rate_calls) == 2:
                return route.fulfill(status=503, json=dict(code=503))
            return route.fulfill(json=dict(code=0, data={'1': .5}))
        if url.path == '/api/v1/auth/me':
            return route.fulfill(json=dict(code=0, data=USER))
        if url.path in ('/api/v1/subscriptions/active', '/api/v1/custom-groups'):
            return route.fulfill(json=dict(code=0, data=[]))
        return intercept(route, args.port, settings)

    context.route('**/*', respond)
    context.add_init_script(f"""
        localStorage.setItem('auth_token', 'fixture-only');
        localStorage.setItem('auth_user', JSON.stringify({json.dumps(USER)}));
        localStorage.setItem('user_guide_23_user_v4_interactive', 'true');
        localStorage.setItem('theme', '{theme}');
        localStorage.setItem('passion-ui.appearance.v1', JSON.stringify({{palette: '{palette}'}}));
    """)
    page = context.new_page()
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.set_default_timeout(8000)
    page.goto(f'http://127.0.0.1:{args.port}/available-channels')
    root = page.locator('.channel-workspace')
    expect(root).to_have_attribute('data-theme', theme, timeout=15000)
    expect(root).to_have_attribute('data-palette', palette)
    assert_support_toolbar_clearance(page, '.channel-workspace', ('channels', width, theme))
    root.locator('.p-empty button').click()
    expect(root.get_by_test_id('rate-fallback-warning')).to_be_visible()
    root.get_by_test_id('channel-refresh').click()
    expect(root.get_by_test_id('rate-fallback-warning')).to_have_count(0)
    cards = root.get_by_test_id('model-card')
    expect(cards).to_have_count(4)
    chat = cards.filter(has_text='openai-chat')
    expect(chat.get_by_test_id('primary-site-price')).to_contain_text('¥5.00')
    chat.get_by_test_id('model-offering-toggle').press('Enter')
    expect(chat.get_by_test_id('offering-price-cell')).to_have_count(4)
    assert root.evaluate('''el => [el, ...el.querySelectorAll('.model-card-surface, .metric-line, .channel-filters')]
        .every(node => node.scrollWidth <= node.clientWidth + 1) && el.getBoundingClientRect().right <= innerWidth + 1''')
    if args.screenshots:
        page.locator('.toast-panel').first.wait_for(state='hidden', timeout=9000)
        page.screenshot(path=args.screenshots / f'catalog-{width}-{theme}.png')
    if width < 1280:
        trigger = root.get_by_test_id('channel-picker-trigger')
        trigger.tap()
        picker = page.get_by_test_id('channel-picker-dialog')
        expect(picker.get_by_test_id('channel-picker-search')).to_be_focused()
        selected = picker.locator('.picker-option[aria-selected="true"]')
        expect(selected).to_have_count(1)
        assert_neutral_workspace_selection(selected)
        picker.get_by_test_id('channel-picker-search').fill('gemini')
        expect(picker.get_by_test_id('channel-picker-option')).to_have_count(1)
        picker.get_by_test_id('channel-picker-option').tap()
        expect(trigger).to_be_focused()
    else:
        selected = root.locator('.channel-option[aria-selected="true"]')
        expect(selected).to_have_count(1)
        assert_neutral_workspace_selection(selected)
        root.get_by_test_id('channel-nav-item').first.press('End')
        expect(root.get_by_test_id('channel-nav-item').last).to_be_focused()
    expect(root.get_by_test_id('channel-detail-name')).to_have_text('Beta')
    root.get_by_test_id('platform-filter').click()
    root.get_by_role('option', name='openai', exact=True).click()
    expect(root.get_by_test_id('channel-detail-name')).to_have_text('Alpha')
    search = root.get_by_test_id('channel-search')
    search.fill('not-found')
    expect(root.get_by_test_id('catalog-empty')).to_be_visible()
    expect(search).to_be_focused()
    search.fill('chat')
    expect(cards).to_have_count(1)
    expect(search).to_be_focused()
    assert len(attempts) == 3 and not errors, (attempts, errors)
    print(width, theme, 'passed', flush=True)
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
        for width in (320, 390, 768, 1024, 1440):
            for theme in ('light', 'dark'):
                check(browser, args, width, theme)
        browser.close()
