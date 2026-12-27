"""Exercise anonymous key usage without sending any credentials to a real gateway."""

import argparse
import json
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright

from check_public import intercept


DAY = dict(date='2026-12-20', requests=87, input_tokens=43002, output_tokens=12753, cache_write_tokens=345,
           cache_read_tokens=812, total_tokens=56912, cost=2.25, actual_cost=0)
MODEL = dict(model='vendor/' + 'fixture-model-' * 6, requests=98, input_tokens=10482, output_tokens=2548,
             cache_creation_tokens=456, cache_read_tokens=823, total_tokens=14309, cost=3.5, actual_cost=1.75)
USAGE = dict(today=dict(MODEL), total=dict(MODEL, requests=980, actual_cost=17.50), rpm=0, tpm=1234,
             average_duration_ms=0)
QUOTA = dict(mode='quota_limited', isValid=True, status='active', quota=dict(limit=50, used=34.5, remaining=15.5),
             rate_limits=[dict(window='5h', limit=10, used=7.8, reset_at='2026-12-22T00:00:00Z'),
                          dict(window='1d', limit=25, used=24.7), dict(window='7d', limit=75, used=34.5)],
             expires_at='2026-12-30T00:00:00Z', days_until_expiry=9, daily_usage=[DAY], model_stats=[MODEL], usage=USAGE)
SUBSCRIPTION = dict(mode='unrestricted', isValid=True, planName='合成订阅套餐', remaining=0,
                    subscription=dict(daily_limit_usd=10, daily_usage_usd=11, weekly_limit_usd=40,
                                      weekly_usage_usd=23, monthly_limit_usd=0, monthly_usage_usd=23,
                                      expires_at='2027-01-31T12:00:00Z'), daily_usage=[])
WALLET = dict(mode='unrestricted', isValid=True, balance=0, remaining=0, daily_usage=[], usage=USAGE)


def check(browser, args, width, theme):
    palette = {320: 'teal', 768: 'coral', 1024: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=900), has_touch=width < 1024,
                                  locale='zh-CN', reduced_motion='reduce', color_scheme=theme, service_workers='block')
    requests, errors = [], []
    state = dict(fail=True)

    def respond(route):
        request, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port or request.method != 'GET':
            return route.abort()
        if url.path != '/v1/usage':
            return intercept(route, args.port, dict(site_name='PassionAPI', subscription_enabled=True,
                                                   doc_url='https://docs.example.invalid'))
        auth = request.headers.get('authorization', '')
        assert auth in ('Bearer fixture-quota', 'Bearer fixture-wallet', 'Bearer fixture-subscription')
        assert 'fixture-' not in request.url
        requests.append(parse_qs(url.query))
        if state['fail']:
            state['fail'] = False
            return route.fulfill(status=400, json=dict(error=dict(message='Invalid fixture-quota')))
        response = {'Bearer fixture-quota': QUOTA, 'Bearer fixture-wallet': WALLET,
                    'Bearer fixture-subscription': SUBSCRIPTION}[auth]
        return route.fulfill(json=response)

    context.route('**/*', respond)
    context.add_init_script(f'''localStorage.setItem('theme','{theme}');
        localStorage.setItem('passion-ui.appearance.v1','{json.dumps(dict(palette=palette))}');''')
    page = context.new_page()
    page.set_default_timeout(8000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/key-usage')
    panel = page.locator('.key-usage-page')
    expect(panel).to_have_attribute('data-theme', theme)
    expect(panel).to_have_attribute('data-palette', palette)
    expect(panel.locator('h1')).to_contain_text('API Key')
    logo = panel.locator('.site .gateway-mark, .site img')
    expect(logo).to_be_visible()
    assert logo.evaluate('node=>node.tagName.toLowerCase()==="svg" || (node.complete && node.naturalWidth>0)')
    empty_state = panel.locator('[data-test=key-usage-empty]')
    expect(empty_state).to_contain_text('API Key')
    if width <= 640:
        assert empty_state.locator('span').evaluate('node=>node.getBoundingClientRect().height > 22')
    key = panel.locator('#usage-api-key')
    expect(key).to_have_attribute('type', 'password')
    assert key.evaluate('node=>node.getBoundingClientRect().width >= 160')
    panel.locator('[data-test=usage-query]').click()
    expect(key).to_be_focused()
    expect(key).to_have_attribute('aria-invalid', 'true')
    assert not requests
    key.fill('fixture-quota')
    show_key = panel.locator('[aria-controls=usage-api-key]')
    show_key.click()
    expect(key).to_have_attribute('type', 'text')
    show_key.click()
    expect(key).to_have_attribute('type', 'password')
    key.press('Enter')
    expect(panel.locator('.p-error-state')).to_contain_text('Invalid ***')
    expect(panel.locator('.p-error-state')).not_to_contain_text('fixture-quota')
    panel.locator('.p-error-state button').click()
    results = panel.locator('.key-results')
    expect(results).to_be_visible()
    assert requests[-1]['days'] == ['30'] and requests[-1]['start_date'] == requests[-1]['end_date']
    assert requests[-1]['timezone']
    expect(panel.locator('.key-quota')).to_have_count(4)
    expect(panel.locator('.key-quota-caption').first).to_contain_text('69%')
    expect(panel.locator('.key-stats')).to_contain_text('0 ms')
    details = panel.locator('.breakdown-records' if width <= 760 else '.breakdown-table')
    expect(details.first).to_be_visible()
    expect(details.first).to_contain_text('345')
    expect(details.first).to_contain_text('$0.00')
    expect(details.last).to_contain_text('456')
    expect(details.last).to_contain_text('$1.75')
    expect(details.last).to_contain_text(MODEL['model'])
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth')
    assert panel.locator('button:visible').evaluate_all('''nodes=>nodes.every(node=>{
        const r=node.getBoundingClientRect();return r.left>=0&&r.right<=innerWidth+1&&r.height>=(innerWidth<1024?44:36);
    })''')
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'key-usage-{width}-{theme}.png', full_page=True, animations='disabled')
    panel.locator('[data-test=usage-days] label').nth(2).click()
    expect(results).to_have_attribute('aria-busy', 'false')
    assert requests[-1]['days'] == ['90']
    state['fail'] = True
    panel.locator('[data-test=usage-range] label').nth(1).click()
    expect(panel.locator('.p-alert')).to_be_visible()
    expect(details.first).to_contain_text('345')
    panel.locator('.p-alert button').click()
    expect(results).to_have_attribute('aria-busy', 'false')
    expect(panel.locator('.p-alert')).to_have_count(0)
    assert requests[-1]['days'] == ['90'] and requests[-1]['start_date'] != requests[-1]['end_date']
    panel.locator('[data-test=usage-range] label').last.click()
    panel.locator('[data-test=usage-start]').fill('2026-12-01')
    panel.locator('[data-test=usage-end]').fill('2026-12-15')
    panel.locator('[data-test=usage-apply]').click()
    expect(results).to_have_attribute('aria-busy', 'false')
    assert requests[-1]['start_date'] == ['2026-12-01'] and requests[-1]['end_date'] == ['2026-12-15']
    assert requests[-1]['days'] == ['90']
    panel.locator('.public-preferences button').first.click()
    expect(page.locator('html')).to_have_attribute('lang', 'en')
    expect(key).to_have_value('fixture-quota')
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth')
    panel.locator('.public-preferences button').last.click()
    expect(panel).to_have_attribute('data-theme', 'dark' if theme == 'light' else 'light')
    expect(key).to_have_value('fixture-quota')
    key.fill('fixture-subscription')
    expect(results).to_have_count(0)
    key.press('Enter')
    expect(panel.locator('#key-status')).to_have_text('合成订阅套餐')
    expect(panel.locator('.key-quota')).to_have_count(2)
    expect(panel.locator('.key-quota-caption').first).to_contain_text('100%')
    expect(panel.locator('.key-overview')).to_contain_text('$11.00 / $10.00')
    key.fill('fixture-wallet')
    key.press('Enter')
    expect(panel.locator('.key-overview')).to_contain_text('$0.00')
    expect(panel.locator('.key-overview progress')).to_have_count(0)
    expect(panel.locator('.p-empty')).to_have_count(2)
    assert page.evaluate('!JSON.stringify(localStorage).includes("fixture-") && !JSON.stringify(sessionStorage).includes("fixture-")')
    assert not errors, errors
    context.close()
    print('key-usage', width, theme, 'passed', flush=True)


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
