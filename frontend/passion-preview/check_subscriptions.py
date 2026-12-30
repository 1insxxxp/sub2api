"""Exercise the subscriptions workspace with synthetic responses only."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_keys import mock_api
from check_public import intercept

USER = dict(id=23, role='user', username='Fixture', email='fixture@example.invalid', balance=18.5, status='active')
SETTINGS = dict(site_name='PassionAPI', api_base_url='https://api.example.invalid', registration_enabled=True,
                payment_enabled=True, subscription_enabled=True, server_utc_offset='+08:00')
GROUP = dict(id=42, name='Gemini Studio', description='Shared access for image and reasoning models.',
             platform='gemini', rate_multiplier=1.25, peak_rate_enabled=True, peak_start='14:00', peak_end='18:00',
             peak_rate_multiplier=2, daily_limit_usd=20, weekly_limit_usd=120, monthly_limit_usd=480)
SUBSCRIPTIONS = [
    dict(id=1, group_id=42, group=GROUP, status='active', starts_at='2026-12-01T00:00:00Z',
         expires_at='2026-12-30T10:00:00Z', daily_usage_usd=18.75, weekly_usage_usd=84.3,
         monthly_usage_usd=210.24, daily_window_start='2026-12-27T00:00:00Z',
         weekly_window_start='2026-12-24T00:00:00Z', monthly_window_start='2026-12-01T00:00:00Z'),
    dict(id=2, group_id=73, group=dict(id=73, name='Long name ' + 'for a custom provider ' * 5, platform='openai',
         rate_multiplier=1, daily_limit_usd=0, weekly_limit_usd=0, monthly_limit_usd=0), status='suspended',
         starts_at='2026-11-01T00:00:00Z', expires_at=None, daily_usage_usd=0, weekly_usage_usd=0, monthly_usage_usd=0),
]


def check(browser, args, width, theme):
    palette = {768: 'teal', 1024: 'coral', 1280: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=850), has_touch=width < 1024,
                                  locale='zh-CN', color_scheme=theme, reduced_motion='reduce', service_workers='block')
    errors = []
    requests = []

    def respond(route):
        request = route.request
        url = urlsplit(request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if request.resource_type == 'document':
            return intercept(route, args.port, SETTINGS)
        if request.method != 'GET':
            errors.append(f'Unexpected request {request.method} {url.path}')
            return route.abort()
        if url.path.startswith('/api/'):
            requests.append(url.path)
        if url.path == '/api/v1/subscriptions':
            return route.fulfill(json=dict(code=0, message='ok', data=SUBSCRIPTIONS))
        return mock_api(route, args.port)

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
    try:
        page.goto(f'http://127.0.0.1:{args.port}/subscriptions')
        root = page.locator('.subscriptions-page')
        expect(page.locator('.app-header-page-title h1' if width < 768 else '.subscriptions-page h1')).to_be_visible()
        expect(page.get_by_role('heading', level=1)).to_have_count(1)
        cards = root.locator('.subscription')
        expect(cards).to_have_count(2)
        expect(cards.first.locator('.subscription-meta')).to_contain_text('Shared access')
        expect(cards.first.locator('.subscription-quotas .subscription-quota')).to_have_count(3)
        expect(cards.first).to_contain_text('14:00-18:00')
        expect(cards.last.locator('.subscription-unlimited')).to_be_visible()
        expect(cards.last.locator('.p-button')).to_have_count(0)
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1'), width
        assert root.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), width
        quotas = cards.first.locator('.subscription-quotas')
        columns = quotas.evaluate('el => getComputedStyle(el).gridTemplateColumns.split(" ").length')
        expected_columns = 1 if width < 640 else 3
        assert columns == expected_columns, (width, columns, expected_columns)
        renew = cards.first.get_by_role('button', name='续费')
        assert renew.evaluate('el => el.offsetHeight >= 44'), width
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'subscriptions-{width}-{theme}.png', animations='disabled')
        assert not errors, errors
    except Exception:
        print('subscriptions preview failed', page.url, page.locator('body').inner_text()[-1200:], requests, errors)
        raise
    finally:
        context.close()
    print(f'subscriptions {width} {theme} {palette} passed', flush=True)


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
        for width in options.widths:
            for theme in ('light', 'dark'):
                check(chrome, options, width, theme)
        chrome.close()
