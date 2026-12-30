"""Exercise ranking, key creation and subscription records with local fixtures only."""

import argparse
import json
from datetime import datetime, timedelta, timezone
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright

from check_public import intercept
from workspace_assertions import assert_support_toolbar_clearance


USER = dict(id=23, role='user', username='Fixture', email='fixture@example.invalid', status='active')
ENDPOINT = 'https://api.example.invalid'
SETTINGS = dict(site_name='Passion API', api_base_url=ENDPOINT + '///', registration_enabled=True,
                subscription_enabled=True, payment_enabled=True, server_utc_offset='+08:00')
SECRET = 'fixture-only-secret-should-not-render'
ROWS = [dict(model=model, group_id=i + 42, group_name=group, rank=i + 1, heat_ratio=100 - i * 22.5,
             heat_level=5 - i) for i, (model, group) in enumerate([
    ('gemini-3.1-pro-preview', 'Gemini'), ('claude-sonnet', 'Studio'),
    ('long-model-name-' * 6, 'LongGroupName' * 5), ('gpt-example', ''), ('image-example', 'Images')])]


def subscriptions():
    now = datetime.now(timezone.utc)
    common = dict(starts_at=now.isoformat(), expires_at=(now + timedelta(days=5)).isoformat(),
                  daily_window_start=now.isoformat(), weekly_window_start=now.isoformat(),
                  monthly_window_start=now.isoformat(), daily_usage_usd=12.01, weekly_usage_usd=72,
                  monthly_usage_usd=110.11)
    return [dict(common, id=1, group_id=42, status='active',
                 group=dict(name='Gemini Pro', description='标准订阅', platform='gemini', rate_multiplier=1.2,
                            peak_rate_enabled=True, peak_start='14:00', peak_end='18:00', peak_rate_multiplier=2,
                            daily_limit_usd=10, weekly_limit_usd=100, monthly_limit_usd=500)),
            dict(common, id=2, group_id=43, status='active', expires_at=(now + timedelta(hours=8)).isoformat(),
                 group=dict(name='LongUnbrokenGroupName' * 4, platform='openai', daily_limit_usd=1000000)),
            dict(common, id=3, group_id=44, status='suspended', expires_at=None,
                 group=dict(name='Claude', platform='anthropic')),
            dict(common, id=4, group_id=45, status='expired', expires_at=(now - timedelta(days=2)).isoformat())]


def check(browser, args, width, theme):
    palette = {768: 'teal', 1024: 'coral', 1280: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=850), has_touch=width < 1024,
                                  locale='zh-CN', color_scheme=theme, reduced_motion='reduce', service_workers='block')
    errors, queries, mutations, pending = [], [], [], []
    state = dict(ranking='error', subscriptions='error')

    def respond(route):
        request = route.request
        url = urlsplit(request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if request.method == 'GET' and url.path == '/api/v1/auth/me':
            return route.fulfill(json=dict(code=0, data=USER))
        if request.method == 'GET' and url.path == '/api/v1/subscriptions':
            if state['subscriptions'] == 'error':
                return route.fulfill(status=503, json=dict(code=503, message='Unavailable'))
            items = subscriptions() if state['subscriptions'] == 'success' else []
            return route.fulfill(json=dict(code=0, data=items))
        if request.method == 'GET' and url.path == '/api/v1/subscriptions/active':
            return route.fulfill(json=dict(code=0, data=[]))
        if request.method == 'GET' and url.path == '/api/v1/payment/checkout-info':
            return route.fulfill(json=dict(code=0, data=dict(plans=[], methods={}, balance_disabled=False)))
        if request.method == 'GET' and url.path == '/api/v1/usage/model-ranking':
            period = parse_qs(url.query)['range'][0]
            queries.append(period)
            if state['ranking'] == 'error':
                return route.fulfill(status=503, json=dict(code=503, message='Unavailable'))
            if state['ranking'] == 'pending':
                pending.append(route)
                return
            items = ROWS if state['ranking'] == 'success' else []
            return route.fulfill(json=dict(code=0, data=dict(range=period, items=items)))
        # The success dialog navigates to the keys workspace before subscriptions.
        if request.method == 'GET' and url.path == '/api/v1/keys':
            return route.fulfill(json=dict(code=0, data=dict(items=[], total=0, page=1, page_size=20, pages=1)))
        if request.method == 'GET' and url.path == '/api/v1/groups/available':
            groups = [dict(id=42, name='Gemini', platform='gemini'),
                      dict(id=43, name='Studio', platform='openai', key_display_category='anthropic'),
                      dict(id=44, name='Mixed', platform='openai'),
                      dict(id=46, name='Images', platform='openai', key_display_category='image')]
            return route.fulfill(json=dict(code=0, data=groups))
        if request.method == 'GET' and url.path == '/api/v1/custom-groups':
            return route.fulfill(json=dict(code=0, data=[]))
        if request.method == 'POST' and url.path == '/api/v1/keys':
            mutations.append(request.post_data_json)
            pending.append(route)
            return
        if request.method != 'GET':
            errors.append(f'Unexpected request {request.method} {url.path}')
            return route.abort()
        return intercept(route, args.port, SETTINGS)

    context.route('**/*', respond)
    context.add_init_script(f"""
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('passion-ui.appearance.v1', '{json.dumps(dict(palette=palette))}');
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', '{json.dumps(USER)}');
      localStorage.setItem('user_guide_23_user_v4_interactive', 'true');
      Object.defineProperty(navigator, 'clipboard', {{value: {{writeText: async v => {{window.copied = v}}}}}});
    """)
    page = context.new_page()
    page.set_default_timeout(8000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/model-ranking')
    root = page.locator('.model-ranking-page')
    expect(page.locator('.floating-support .support-toolbar')).to_be_visible()
    assert_support_toolbar_clearance(page, '.model-ranking-page', ('ranking', width, theme))
    header_actions = root.locator('.model-ranking-header [data-page-actions]')
    assert header_actions.count() == 1
    if width < 640:
        action_box = header_actions.bounding_box()
        root_box = root.bounding_box()
        assert abs(action_box['x'] + action_box['width'] - (root_box['x'] + root_box['width'])) <= 2, (width, action_box, root_box)
    rows = root.locator('article:visible, tbody tr:visible')

    def capture(name):
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), (name, width, theme)
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'{name}-{width}-{theme}.png', full_page=True, animations='disabled')

    expect(root.locator('.p-error-state')).to_be_visible()
    state['ranking'] = 'empty'
    root.locator('.p-error-state button').click()
    empty = root.locator('.model-ranking-empty')
    expect(empty).to_contain_text('最近没有')
    empty_style = empty.evaluate('''el => {
      const style = getComputedStyle(el);
      const icon = getComputedStyle(el.querySelector('.p-icon'));
      return {
        surface: style.backgroundColor,
        border: style.borderTopColor,
        color: style.color,
        icon: icon.color,
        iconSize: [icon.width, icon.height],
        hasIllustration: Boolean(el.querySelector('.p-illustration')),
        radius: style.borderTopLeftRadius,
      };
    }''')
    expected_surface = 'rgb(255, 255, 255)' if theme == 'light' else 'rgb(10, 10, 10)'
    expected_border = 'rgb(235, 235, 235)' if theme == 'light' else 'rgb(38, 38, 38)'
    expected_text = 'rgb(34, 37, 43)' if theme == 'light' else 'rgb(237, 237, 237)'
    expected_secondary = 'rgb(91, 96, 107)' if theme == 'light' else 'rgb(164, 164, 164)'
    if width < 768 and theme == 'light':
        expected_text = 'rgb(23, 23, 23)'
        expected_secondary = 'rgb(76, 76, 76)'
    assert empty_style == {
        'surface': expected_surface,
        'border': expected_border,
        'color': expected_text,
        'icon': expected_secondary,
        'iconSize': ['24px', '24px'],
        'hasIllustration': False,
        'radius': '8px',
    }, (width, theme, empty_style)
    capture('ranking-empty')
    state['ranking'] = 'pending'
    with page.expect_request('**/usage/model-ranking?*'):
        root.get_by_role('button', name='刷新', exact=True).click()
    expect(root.locator('.model-ranking-loading')).to_be_visible()
    pending.pop().fulfill(json=dict(code=0, data=dict(range='7d', items=ROWS)))
    expect(rows).to_have_count(len(ROWS))
    state['ranking'] = 'success'
    for index, value in [(0, '24h'), (2, '30d')]:
        root.locator('.p-segment label').nth(index).click()
        expect(rows).to_have_count(len(ROWS))
        assert queries[-1] == value
    search = root.locator('input[type=search]')
    search.fill('STUDIO')
    expect(rows).to_have_count(1)
    expect(rows).to_contain_text('claude-sonnet')
    search.fill('unmatched')
    expect(root.locator('.p-empty')).to_contain_text('没有匹配')
    root.locator('.p-search button').click()
    expect(rows).to_have_count(len(ROWS))
    assert queries == ['7d', '7d', '7d', '24h', '30d']
    expect(rows.first.locator('.channel-mark')).to_have_attribute('data-provider', 'gemini')
    expect(rows.nth(1).locator('.channel-mark')).to_have_attribute('data-provider', 'anthropic')
    expect(rows.nth(1).locator('.channel-mark svg')).to_be_visible()
    expect(root.locator('progress, [role="progressbar"]')).to_have_count(0)
    expect(root).not_to_contain_text('使用热度')
    if theme == 'light':
        ranks = rows.locator('.model-ranking-identity .p-badge')
        expect(ranks).to_have_count(len(ROWS))
        assert ranks.evaluate_all('''badges => {
            const first = getComputedStyle(badges[0])
            const action = getComputedStyle(badges[0].closest('tr, article').querySelector('button'))
            return first.backgroundColor !== action.backgroundColor && first.color === action.color
                && badges.every(badge => {
                    const style = getComputedStyle(badge)
                    return style.backgroundColor === first.backgroundColor && style.color === first.color
                        && style.fontWeight === '600'
                })
        }'''), 'Light-theme ranks should share their ink, but not their background, with Quick Use'
    capture('ranking')
    assert root.locator('.p-table-scroll').evaluate('e => e.scrollWidth <= e.clientWidth')
    ranges = root.locator('.p-segment')
    assert ranges.bounding_box()['width'] <= width - 32
    if width < 768:
        assert root.locator('.p-toolbar').bounding_box()['height'] < 125
        assert rows.first.bounding_box()['height'] <= 80
        assert rows.first.locator('button').bounding_box()['height'] >= 44
        assert rows.evaluate_all('''items => items.every(item => {
            const box = selector => item.querySelector(selector).getBoundingClientRect()
            const action = box('button'), group = box('.model-ranking-group')
            return item.scrollWidth <= item.clientWidth && box('header').right <= action.left
                && group.right <= action.left && group.top >= box('header').bottom
        })'''), 'Ranking details or action overlap'
    trigger = rows.first.locator('button')
    expect(trigger).to_have_attribute('data-variant', 'secondary' if theme == 'light' else 'primary')
    expect(trigger).to_have_css('background-color', 'rgb(255, 255, 255)' if theme == 'light' else 'rgb(237, 237, 237)')
    for action in ('escape', 'manage'):
        with page.expect_request('**/api/v1/keys'):
            trigger.focus()
            page.keyboard.press('Enter')
        expect(trigger).to_be_disabled()
        expect(rows.last.locator('button')).to_be_disabled()
        assert len(pending) == 1
        pending.pop().fulfill(json=dict(code=0, data=dict(key=SECRET)))
        dialog = page.get_by_role('dialog')
        expect(dialog.locator('h2')).to_be_focused()
        assert SECRET not in page.content()
        capture('ranking-key')
        for i, text in enumerate((ENDPOINT, SECRET)):
            dialog.locator('.model-ranking-copy button').nth(i).click()
            page.wait_for_function('window.copied === ' + json.dumps(text))
        if action == 'escape':
            page.keyboard.press('Escape')
            expect(dialog).to_be_hidden()
            expect(trigger).to_be_focused()
        else:
            dialog.get_by_role('link').click()
            page.wait_for_url('**/keys')
    assert mutations == [dict(name=ROWS[0]['model'], group_id=42)] * 2
    page.goto(f'http://127.0.0.1:{args.port}/subscriptions')
    assert_support_toolbar_clearance(page, '.subscriptions-page', ('subscriptions', width, theme))
    expect(page.locator('.floating-support .support-toolbar')).to_be_visible()
    expect(page.locator('.p-error-state')).to_contain_text('加载订阅失败')
    state['subscriptions'] = 'empty'
    page.locator('.p-error-state button').click()
    expect(page.locator('.p-empty')).to_contain_text('暂无有效订阅')
    state['subscriptions'] = 'success'
    page.reload()
    cards = page.locator('.subscriptions .subscription')
    expect(cards).to_have_count(4)
    expect(cards.first).to_contain_text('14:00-18:00 ×2 (UTC+08:00)')
    expect(cards.first).to_contain_text('$12.01 / $10.00')
    expect(cards.first.locator('progress').first).to_have_attribute('value', '100')
    expect(cards.nth(1)).to_contain_text('额度将在')
    expect(cards.nth(2)).to_contain_text('已暂停')
    expect(cards.nth(2)).to_contain_text('无到期时间')
    expect(cards.nth(3)).to_contain_text('已过期')
    expect(page.locator('.subscription button')).to_have_count(2)
    assert cards.evaluate_all('cards => cards.every(c => c.scrollWidth <= c.clientWidth)')
    assert cards.first.locator('button').bounding_box()['height'] >= 44
    if width < 640:
        assert cards.nth(1).evaluate('''c => {
          const bottom = selector => c.querySelector(selector).getBoundingClientRect().bottom;
          const top = selector => c.querySelector(selector).getBoundingClientRect().top;
          return bottom('.subscription-title') <= top('.p-status') && bottom('.p-status') <= top('.p-record-summary');
        }''')
    capture('subscriptions')
    renew = cards.first.locator('button')
    if width < 1024:
        renew.tap()
    else:
        renew.focus()
        page.keyboard.press('Enter')
    page.wait_for_url('**/purchase?tab=subscription&group=42')
    assert not errors and not pending, errors
    context.close()
    print(f'ranking and subscriptions {width} {theme} {palette} passed', flush=True)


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
