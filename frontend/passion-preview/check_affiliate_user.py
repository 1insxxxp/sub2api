"""Exercise personal referral rewards without sending writes to a server."""

import argparse
import json
from pathlib import Path
from urllib.parse import quote, urlsplit

from playwright.sync_api import expect, sync_playwright

from workspace_assertions import light_color

from check_keys import USER, mock_api
from check_public import intercept


def screenshot(page, path):
    page.locator('.p-toast > .p-icon-button').evaluate_all('nodes => nodes.forEach(node => node.click())')
    page.evaluate('window.scrollTo(0, 0)')
    page.screenshot(path=path, full_page=True, animations='disabled')


def check(browser, args, width, theme):
    palette = {320: 'teal', 768: 'coral', 1024: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=880), has_touch=width < 1024,
                                  locale='zh-CN', reduced_motion='reduce', service_workers='block')
    settings = dict(site_name='PassionAPI', affiliate_enabled=True, registration_enabled=True, custom_endpoints=[])
    code = ('AFF+CODE/' * 9) if width in (320, 1024) else 'PASSION26'
    link = f'http://127.0.0.1:{args.port}/register?aff={quote(code, safe="")}'
    tiers = [dict(level=level, min_qualified_invitees=n, rate_percent=rate) for level, n, rate in
             [('standard', 0, 5), ('bronze', 3, 8), ('silver', 10, 12), ('gold', 30, 15)]]
    rewards = [dict(id=1, name='首次达标', description='', required_qualified_invitees=1, reward_type='balance',
                    balance_value=10, claimed=True, code='REWARD-' * (12 if width == 320 else 1) + '2026'),
               dict(id=2, name='进阶邀请', description='订阅体验', required_qualified_invitees=10, reward_type='subscription',
                    group_name='Gemini Pro', validity_days=30, claimable=True, claimed=False),
               dict(id=3, name='长期伙伴', required_qualified_invitees=30, reward_type='balance', balance_value=50,
                    claimed=False, claimable=False, remaining_invitees=18)]
    invitees = [dict(user_id=i, email=mail, username='private-fixture', qualified=i == 2, qualifying_payment_amount=1234.56,
                     total_rebate=654.32, created_at='2026-12-21T01:00:00Z') for i, mail in
                [(2, 'inv***@example.invalid'), (3, 'abc***@' + 'long-domain-' * 4 + 'example.invalid')]]
    detail = dict(aff_code=code, aff_count=20, qualified_invitee_count=12, aff_history_quota=116.5, aff_quota=34.56,
                  aff_frozen_quota=5, qualification_amount=50, automatic_level='silver', effective_rebate_rate_percent=13.5,
                  has_custom_rebate_rate=True, next_level_invitee_threshold=30, remaining_qualified_invitees=18,
                  rebate_freeze_hours=24, rebate_duration_days=90, rebate_per_invitee_cap=200, tiers=tiers,
                  rewards=rewards, invitees=invitees, server_time='2026-12-21T00:00:00Z', rewards_expires_at='2026-12-24T12:00:00Z')
    errors, writes = [], []
    fail_read = True

    def respond(route):
        nonlocal fail_read
        request, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if request.resource_type == 'document':
            return intercept(route, args.port, settings)
        path = url.path.removeprefix('/api/v1')
        if request.method == 'GET':
            if path == '/settings/public':
                return route.fulfill(json=dict(code=0, data=settings))
            if path != '/user/aff':
                return mock_api(route, args.port)
            if fail_read:
                fail_read = False
                return route.fulfill(status=400, json=dict(code=400, message='Fixture retry'))
            return route.fulfill(json=dict(code=0, data=detail))
        if request.method == 'POST':
            writes.append(path)
            if path == '/user/aff/rewards/2/claim':
                rewards[1].update(claimed=True, code='FIXTURE-CLAIM', claimable=False)
                return route.fulfill(json=dict(code=0, data=dict(code='FIXTURE-CLAIM')))
            if path == '/user/aff/transfer':
                detail.update(aff_quota=0, invitees=[])
                fail_read = True
                return route.fulfill(json=dict(code=0, data=dict(transferred_quota=34.56)))
        errors.append(f'Unexpected mutation: {path}')
        return route.abort()

    context.route('**/*', respond)
    context.add_init_script(f"""
        localStorage.setItem('auth_token', 'fixture-only');
        localStorage.setItem('auth_user', JSON.stringify({json.dumps(USER)}));
        localStorage.setItem('theme', '{theme}');
        localStorage.setItem('sub2api_locale', 'zh');
        localStorage.setItem('passion-ui.appearance.v1', JSON.stringify({{palette:'{palette}'}}));
        localStorage.setItem('user_guide_19_user_v4_interactive', 'true');
        Object.defineProperty(navigator, 'clipboard', {{value: {{writeText: text => {{window.copied = text}}}}}});
    """)
    page = context.new_page()
    page.set_default_timeout(9000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/affiliate')
    panel = page.locator('.affiliate-page')
    panel.locator('.p-error-state button').click()
    expect(panel).to_have_attribute('data-theme', theme)
    expect(panel).to_have_attribute('data-palette', palette)
    expect(panel.locator('[data-stat=available]')).to_contain_text('$34.56')
    expect(panel.locator('[data-stat=history]')).to_contain_text('$5.00')
    expect(panel.locator('[data-testid=tier-summary] h2')).to_contain_text('星环级')
    expect(panel.get_by_role('progressbar')).to_have_attribute('value', '10')
    expect(panel.get_by_role('heading', level=1)).to_have_count(1)
    expect(panel.locator('[data-testid=affiliate-mobile-cta]')).to_have_count(0)
    rail = page.locator('.affiliate-dock .support-toolbar')
    expect(rail).to_be_visible()
    expect(page.locator('[data-test="support-toolbar-toggle"]')).to_have_attribute('aria-expanded', 'false')
    if width >= 1024:
        rail_box = rail.bounding_box()
        table_box = panel.locator('[data-testid=invitees-desktop]').bounding_box()
        assert rail_box['x'] >= table_box['x'] + table_box['width'] - 1, (width, rail_box, table_box)
    tabs = panel.get_by_role('tablist')
    records_tab = tabs.locator('[data-value=invitees]')
    rewards_tab = tabs.locator('[data-value=rewards]')
    policy_tab = tabs.locator('[data-value=policy]')
    expect(records_tab).to_have_attribute('aria-selected', 'true')
    expect(panel.locator('[data-testid=invitees-mobile]' if width < 768 else '[data-testid=invitees-desktop]')).to_be_visible()
    canvas = light_color('canvas') if theme == 'light' else 'rgb(0, 0, 0)'
    for selector in ('.sidebar', '.passion-workspace-shell'):
        expect(page.locator(selector)).to_have_css('background-color', canvas)
    header_color = 'rgb(255, 255, 255)' if width < 768 and theme == 'light' else canvas
    expect(page.locator('.app-header-shell')).to_have_css('background-color', header_color)
    if width >= 768 and theme == 'light':
        table = panel.locator('[data-testid=invitees-desktop]')
        expect(table).to_have_css('background-color', 'rgb(255, 255, 255)')
        expect(table.locator('tbody tr').first).to_have_css('background-color', canvas)
        expect(table.locator('tbody tr').nth(1)).to_have_css('background-color', 'rgb(255, 255, 255)')
    assert not any(item in panel.text_content() for item in ('private-fixture', '1,234.56', '654.32'))
    page.wait_for_function('Array.from(document.querySelectorAll(".tier-identity img")).every(img => img.naturalWidth > 0)')
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth')
    assert panel.locator('code, .affiliate-copy-row, .affiliate-panel, .affiliate-invite-tools, .tier-rules li, article').evaluate_all(
        'nodes=>nodes.every(n=>n.scrollWidth<=n.clientWidth+1)')
    if width < 1024:
        assert panel.locator('button:visible, summary:visible').evaluate_all('nodes=>nodes.every(n=>n.offsetHeight>=44 && n.offsetWidth>=44)')
    if args.screenshots:
        screenshot(page, args.screenshots / f'affiliate-user-{width}-{theme}.png')
    link_button = panel.get_by_role('button', name='复制链接', exact=True)
    expect(link_button).to_have_count(1)
    if width < 768:
        link_button.tap()
    else:
        link_button.press('Enter')
    assert page.evaluate('window.copied') == link
    panel.locator('button[aria-label="复制邀请码"]').click()
    assert page.evaluate('window.copied') == code
    panel.locator('button[aria-label="复制推广文案"]').click()
    assert page.evaluate('window.copied').endswith(link)
    tier_rules = panel.locator('.tier-rules-disclosure')
    expect(tier_rules).not_to_have_attribute('open', '')
    tier_rules.locator('summary').press('Enter')
    expect(tier_rules.locator('li:visible')).to_have_count(4)
    expect(tier_rules.locator('[aria-current=step]')).to_contain_text('星环级')
    assert tier_rules.locator('li').evaluate_all('nodes=>nodes.every(n=>n.scrollWidth<=n.clientWidth+1)')
    tier_rules.locator('summary').press('Enter')
    records_tab.focus()
    records_tab.press('End')
    expect(policy_tab).to_be_focused()
    expect(records_tab).to_have_attribute('aria-selected', 'true')
    policy_tab.press('Enter')
    policy = panel.locator('[data-testid=affiliate-rebate-policy]')
    expect(policy).to_be_visible()
    expect(panel.locator('[data-testid=affiliate-invitees]')).to_be_hidden()
    policy.locator('summary').press('Enter')
    expect(policy.locator('details li:visible')).to_have_count(3)
    if args.screenshots:
        screenshot(page, args.screenshots / f'affiliate-policy-{width}-{theme}.png')
    rewards_tab.click()
    expect(panel.get_by_role('timer')).to_contain_text('天')
    expect(panel.locator('[data-testid=affiliate-reward-task]')).to_have_count(3)
    if args.screenshots:
        screenshot(page, args.screenshots / f'affiliate-rewards-{width}-{theme}.png')
    panel.locator('[data-state=claimed] button').click()
    assert page.evaluate('window.copied') == rewards[0]['code']
    panel.locator('[data-state=claimable] button').click()
    expect(panel.locator('[data-state=claimed]').last).to_contain_text('FIXTURE-CLAIM')
    expect(rewards_tab.locator('.p-tab-count')).to_have_text('0')
    records_tab.click()
    transfer = panel.locator('[data-test=affiliate-transfer]')
    transfer.click()
    expect(panel.locator('.p-alert')).to_be_visible()
    expect(transfer).to_be_disabled()
    expect(panel.locator('[data-stat=available]')).to_contain_text('$34.56')
    panel.locator('.p-alert button').click()
    expect(panel.locator('[data-stat=available]')).to_contain_text('$0.00')
    expect(transfer).to_be_disabled()
    expect(panel.locator('.p-empty')).to_be_visible()
    assert writes == ['/user/aff/rewards/2/claim', '/user/aff/transfer'], writes
    assert not errors, errors
    context.close()
    print('affiliate-user', width, theme, 'passed', flush=True)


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
