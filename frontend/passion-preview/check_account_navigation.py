"""Follow the account sidebar without reloading the document or writing to a server."""

import argparse
import json
import re
from datetime import date, timedelta
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_image_studio import CONFIG, MODEL, QUALITIES
from check_keys import USER, mock_api
from check_lottery import ACTIVITY, PRIZES
from check_model_status import report
from check_orders import BASE, ROWS
from check_plaza import catalog
from check_public import intercept
from check_ranking import ROWS as RANKS, subscriptions
from check_usage import DATA


ROUTES = {
    'model-plaza': '.plaza-group', 'keys': '.keys-usage', 'images': '.image-studio-workspace',
    'usage': '.usage-records-surface', 'model-status': '.status-group',
    'subscriptions': '.subscription', 'purchase': '.purchase-grid', 'orders': '.order-results',
    'redeem': '.redeem-form', 'lottery': '.lottery-draw-panel', 'affiliate': '.affiliate-stats',
    'settings': '.profile-account-shell',
    'model-ranking': '.model-ranking-identity',
    'checkin': '.checkin-calendar-panel',
}


def exercise_panel(page, sidebar, width, theme, args):
    trigger = sidebar.locator('[data-test="sidebar-account-trigger"]')
    menu = sidebar.locator('#sidebar-account-dialog')
    opener = menu.locator('[aria-controls="sidebar-navigation-settings"]')
    panel = sidebar.locator('#sidebar-navigation-settings')
    rows = panel.locator('li[data-path]')

    def order():
        return rows.evaluate_all('items => items.map(item => item.dataset.path)')

    def open_items():
        trigger.click()
        expect(menu).to_be_visible()
        expect(menu).to_have_role('dialog')
        assert menu.get_attribute('aria-label'), 'Account popover must have an accessible name'
        expect(menu).to_be_focused()
        expect(menu).to_contain_text(USER['email'])
        page.evaluate('document.fonts.ready')
        expect(menu).not_to_have_class(re.compile('popover-enter-active'))
        expect(menu).to_be_in_viewport(ratio=0.99)
        profile = menu.locator('.sidebar-account-identity')
        expect(profile).to_have_attribute('href', '/settings')
        expect(profile.locator('svg')).to_have_count(1)
        expect(menu.locator('a[href="/settings"]')).to_have_count(1)
        expect(menu.locator('.sidebar-account-identity-email')).to_have_text(USER['email'])
        assert menu.evaluate('''(el, mobile) => {
          const left = el.querySelector('.sidebar-account-identity-name').getBoundingClientRect().left;
          const gear = el.querySelector('.sidebar-account-identity > svg').getBoundingClientRect();
          const items = [...el.querySelectorAll('.sidebar-account-item')];
          const ink = getComputedStyle(items[0]).color;
          return el.scrollWidth <= el.clientWidth && items.length > 1 && items.every(item => {
            const label = item.querySelector('span').getBoundingClientRect();
            const icon = item.querySelector('svg').getBoundingClientRect();
            return item.offsetHeight >= (mobile ? 44 : 36) && getComputedStyle(item).color === ink
              && Math.abs(label.left - left) <= 1 && Math.abs(icon.right - gear.right) <= 1
              && label.right < icon.left && icon.width === 18 && icon.height === 18;
          });
        }''', width < 1024), (width, theme)
        if args.screenshots and not sidebar.locator('.sidebar-account-menu-collapsed').count():
            args.screenshots.mkdir(parents=True, exist_ok=True)
            page.screenshot(path=args.screenshots / f'account-popover-{width}-{theme}.png', animations='disabled')
        before = menu.bounding_box()
        if width < 1024:
            assert before['x'] + before['width'] <= sidebar.bounding_box()['width'] - 7
        opener.click()
        expect(panel.locator('.sidebar-account-subpanel-back')).to_be_focused()
        expect(panel).to_have_role('dialog')
        expect(panel).to_be_in_viewport(ratio=0.99)
        assert panel.evaluate('el => el.scrollWidth <= el.clientWidth && [...el.querySelectorAll("ul")].every(list => list.scrollWidth <= list.clientWidth)')
        if width >= 640:
            after = menu.bounding_box()
            assert all(abs(after[k] - before[k]) <= 1 for k in before), (before, after)
            assert panel.bounding_box()['x'] >= before['x'] + before['width'] + 6
        else:
            # The mobile subpanel covers its parent, which stays mounted for focus return.
            assert panel.evaluate('''el => {
              const box = el.getBoundingClientRect();
              return el.contains(document.elementFromPoint(box.left + box.width / 2, box.top + box.height / 2));
            }''')
        assert panel.locator('.item-section').count() > 0
        expect(panel.locator('.item-grip')).to_have_count(0)

    open_items()
    start = order()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
        page.screenshot(path=args.screenshots / f'account-menu-{width}-{theme}.png', animations='disabled')
    fixed = panel.locator('li[data-path="/dashboard"]')
    expect(fixed.locator('.item-visibility')).to_have_count(0)
    assert order() == start
    visibility_toggle = panel.locator('li[data-path="/model-plaza"] .item-visibility')
    visibility_toggle.click()
    expect(sidebar.locator('nav a[href="/model-plaza"]')).to_have_count(0)
    page.reload()
    if width < 1024:
        page.locator('[data-test="header-sidebar-toggle"]').click()
    open_items()
    assert order() == start, (start, order())
    expect(visibility_toggle).to_have_attribute('aria-pressed', 'false')
    panel.get_by_role('button', name='恢复默认').click()
    assert order() == start
    expect(sidebar.locator('nav a[href="/model-plaza"]')).to_have_count(1)
    page.keyboard.press('Escape')
    assert panel.get_attribute('open') is None
    expect(opener).to_be_focused()
    page.keyboard.press('Escape')
    expect(menu).to_be_hidden()
    expect(trigger).to_be_focused()
    if width >= 1024:
        page.locator('[data-test="header-sidebar-toggle"]').click()
        expect(sidebar).to_have_class(re.compile(r'\bw-16\b'))
        open_items()
        page.keyboard.press('Escape')
        assert panel.get_attribute('open') is None
        expect(opener).to_be_focused()
        page.keyboard.press('Escape')
        expect(menu).to_be_hidden()
        page.locator('[data-test="header-sidebar-toggle"]').click()


def check(browser, args, width, theme):
    touch = width < 1024
    context = browser.new_context(viewport=dict(width=width, height=900), has_touch=touch,
                                  locale='zh-CN', color_scheme=theme, reduced_motion='reduce', service_workers='block')
    errors = []
    settings = dict(site_name='PassionAPI', registration_enabled=True, model_plaza_enabled=True,
                    image_studio_enabled=True, subscription_enabled=True, payment_enabled=True,
                    lottery_enabled=True, affiliate_enabled=True, custom_endpoints=[])
    user = dict(USER, balance_redeem_code_enabled=True, concurrency=4)
    group = dict(id=9, name='Studio', platform='openai', models=[MODEL], qualities=QUALITIES, prices=[])
    empty = dict(items=[], total=0, page=1, page_size=10, pages=1)
    today = date.today()
    today_key = today.isoformat()
    checkin_records = [
        dict(id=1, user_id=USER['id'], checkin_date=(today - timedelta(days=1)).isoformat(), streak_day=2,
             base_reward_amount=1.5, bonus_reward_amount=0, previous_day_usage_amount=0,
             usage_rebate_amount=0, reward_cap_adjustment=0, total_reward_amount=1.5, reward_amount=1.5,
             balance_before=10.5, balance_after=12, created_at=f'{today - timedelta(days=1)}T12:00:00Z'),
        dict(id=2, user_id=USER['id'], checkin_date=today_key, streak_day=3,
             base_reward_amount=1.75, bonus_reward_amount=0, previous_day_usage_amount=0,
             usage_rebate_amount=0, reward_cap_adjustment=0, total_reward_amount=1.75, reward_amount=1.75,
             balance_before=12, balance_after=13.75, created_at=f'{today}T12:00:00Z'),
    ]
    data = {
        **DATA, 'auth/me': user, 'settings/public': settings, 'model-plaza': catalog(True),
        'model-status': report(), 'subscriptions': subscriptions(), 'subscriptions/active': [],
        'user/checkin/status': dict(enabled=True, eligible=True, blacklisted=False, checked_in=True,
            checkin_date=today_key, streak_day=3, current_streak=3, lifetime_checkin_days=18,
            base_reward_amount=1.75, bonus_reward_amount=0, total_reward_amount=1.75, reward_amount=1.75,
            min_total_usage_usd=0, total_usage_usd=0, min_total_recharge_usd=0, total_recharge_usd=0,
            recent_records=checkin_records),
        'user/images/config': CONFIG, 'user/images/options': dict(enabled=True, groups=[group], default_group_id=9),
        'user/images': empty, 'usage/model-ranking': dict(range='day', items=RANKS),
        'lottery/state': dict(activity=ACTIVITY, prizes=PRIZES, attempts_remaining=3, attempts_used=0),
        'lottery/history': empty, 'user/aff': dict(aff_code='DEMO', aff_count=6, qualified_invitee_count=3,
            aff_history_quota=24, aff_quota=12, aff_frozen_quota=0, tiers=[], rewards=[], invitees=[]),
        'redeem/generated': empty,
        'payment/checkout-info': dict(plans=[], methods={}, payment_options=[], balance_disabled=False,
            global_min=0, global_max=0, balance_recharge_multiplier=1, recharge_fee_rate=0,
            balance_recharge_tiers=[dict(amount=n, multiplier=1) for n in (10, 20, 50, 100)]),
        BASE.removeprefix('/api/v1/').removesuffix('/') + '/my': dict(empty, items=ROWS, total=len(ROWS)),
    }

    def respond(route):
        req = route.request
        url = urlsplit(req.url)
        if url.hostname != '127.0.0.1' or url.port != args.port or req.method != 'GET':
            return route.abort()
        if req.resource_type == 'document':
            return intercept(route, args.port, settings)
        key = url.path.removeprefix('/api/v1').strip('/')
        if url.path.startswith('/api/v1/') and key in data:
            return route.fulfill(json=dict(code=0, data=data[key]))
        return mock_api(route, args.port)

    context.route('**/*', respond)
    context.add_init_script(f"""
        localStorage.setItem('auth_token', 'fixture-only');
        localStorage.setItem('auth_user', JSON.stringify({json.dumps(user)}));
        localStorage.setItem('theme', '{theme}');
        localStorage.setItem('user_guide_19_user_v4_interactive', 'true');
    """)
    page = context.new_page()
    page.on('pageerror', lambda e: errors.append(e.stack or str(e)))
    page.set_default_timeout(7000)
    page.goto(f'http://127.0.0.1:{args.port}/keys')
    sidebar = page.locator('#app-sidebar')
    main = page.locator('main.user-page-shell')

    if touch:
        page.locator('[data-test="header-sidebar-toggle"]').click()
        page.wait_for_function('''() => {
          const sidebar = document.querySelector('.mobile-sidebar-layer');
          return sidebar && sidebar.getBoundingClientRect().left >= 0;
        }''')

    exercise_panel(page, sidebar, width, theme, args)
    if touch:
        page.keyboard.press('Escape')
        page.wait_for_function('''() => {
          const sidebar = document.querySelector('.mobile-sidebar-layer');
          return sidebar && sidebar.getBoundingClientRect().left < 0;
        }''')

    if args.panel_only:
        context.close()
        print('sidebar items', width, theme, errors or 'passed', flush=True)
        return errors

    for path, ready in ROUTES.items():
        if path != 'model-plaza':
            page.evaluate('window.scrollTo(0, document.scrollingElement?.scrollHeight ?? 0)')
            page.wait_for_timeout(80)
        if touch and path == 'model-plaza':
            page.locator('[data-test="header-sidebar-toggle"]').click()
            page.locator('.mobile-sidebar-layer').wait_for(state='visible')
            page.wait_for_function('''() => {
              const sidebar = document.querySelector('.mobile-sidebar-layer');
              return sidebar && sidebar.getBoundingClientRect().left >= 0;
            }''')
        link = sidebar.locator(f'a[href="/{path}"]')
        if touch and path == 'model-plaza':
            page.locator('.sidebar-nav').evaluate('''(nav, href) => {
              const link = nav.querySelector(`a[href="${href}"]`);
              if (!link) return;
              const navRect = nav.getBoundingClientRect();
              const linkRect = link.getBoundingClientRect();
              nav.scrollTop += linkRect.top - navRect.top - (nav.clientHeight - linkRect.height) / 2;
            }''', f'/{path}')
            page.wait_for_timeout(180)
            link.evaluate('(element) => element.click()')
        elif touch or path == 'redeem':
            page.goto(f'http://127.0.0.1:{args.port}/{path}')
        else:
            section_menu = sidebar.locator('[data-test="section-menu-toggle"][aria-expanded="true"]')
            if section_menu.is_visible():
                section_menu.click()
            link.click()
        expect(main.locator(ready).first).to_be_attached(timeout=10000)
        expect(main).not_to_have_attribute('inert', '')
        expect(page.locator('html.workspace-console-theme:not(.admin-console-theme)')).to_have_attribute('data-theme', theme)
        # The legacy redeem route now selects the redeem section of purchase.
        active_path = 'purchase' if path == 'redeem' else path
        expect(sidebar.locator('.sidebar-link-active')).to_have_attribute('href', '/' + active_path)
        page.wait_for_function('window.scrollY <= 1', timeout=5000)
        page.evaluate('document.fonts.ready')
        if width < 768 and path in ('keys', 'model-status', 'dashboard', 'orders', 'settings', 'redeem'):
            expect(page.locator('.app-header-page-title h1')).to_be_visible()
            expect(main.locator('h1:visible')).to_have_count(0)
        if path == 'keys':
            expect(main).not_to_contain_text("t('keys.")
            expect(main).not_to_contain_text('keys.status.undefined')
            first_row = main.locator('.keys-toolbar' if width < 768 else '[data-page-heading]')
            expect(first_row).to_be_visible()
            assert first_row.evaluate('''element => {
              const content = element.closest('.app-shell-content');
              return element.getBoundingClientRect().top <= content.getBoundingClientRect().top
                + parseFloat(getComputedStyle(content).paddingTop) + 2;
            }'''), 'Key page header was vertically displaced in the workspace'
        if path == 'checkin':
            days = main.locator('.checkin-calendar-day')
            assert main.locator('.checkin-calendar-grid').evaluate('''grid => {
              const day = getComputedStyle(grid.querySelector('.checkin-calendar-day:not(.is-selected):not(.is-checked)'))
              const weekday = getComputedStyle(grid.querySelector('.checkin-weekday'))
              return day.borderWidth === '0px' && weekday.borderWidth === '0px' && weekday.backgroundColor === day.backgroundColor
            }'''), 'Calendar dates should share a surface without grid lines'
            assert 28 <= days.count() <= 31, f'Unexpected number of days in the check-in month at {width}'
            today_button = main.locator('.checkin-calendar-day.is-today')
            expect(today_button).to_be_enabled()
            expect(today_button).to_have_class(re.compile(r'.*is-checked.*'))
            expect(today_button).to_have_attribute('aria-label', re.compile(r'.+'))
            expect(today_button.locator('[data-test="checkin-day-reward"]')).to_contain_text('$1.75')
            expect(main.locator('.checkin-stats')).to_contain_text('18')
            support = page.locator('.floating-support .support-toolbar')
            expect(support).to_be_visible()
            assert support.evaluate('el => innerWidth - el.getBoundingClientRect().right <= 16')
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'{path}-{width}-{theme}.png', animations='disabled')
        metrics = main.evaluate('''m => {
          const r = m.getBoundingClientRect(), s = getComputedStyle(m);
          const child = m.firstElementChild, heading = m.querySelector('[data-page-heading], .status-heading:not(.sr-only)');
          const box = (heading || child).getBoundingClientRect();
          return {left: Math.round(box.left - (r.left + parseFloat(s.paddingLeft))),
                  right: Math.round((r.right - parseFloat(s.paddingRight)) - box.right),
                  overflow: Math.max(m.scrollWidth - m.clientWidth, child.scrollWidth - child.clientWidth),
                  mismatch: getComputedStyle(child).getPropertyValue('--p-color-canvas') !== s.getPropertyValue('--p-color-canvas'),
                  titles: m.querySelectorAll('h1').length};
        }''')
        # Settings intentionally keeps its title in the shell/header and does
        # not duplicate an h1 inside the long-form settings workspace.
        if (metrics['overflow'] > 1 or metrics['mismatch'] or (metrics['titles'] != 1 and path != 'settings')):
            errors.append((path, metrics))
    context.close()
    print(width, theme, len(ROUTES), errors or 'passed', flush=True)
    return errors


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--panel-only', action='store_true')
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1440])
    parser.add_argument('--themes', nargs='+', default=['light', 'dark'])
    args = parser.parse_args()
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
        results = [check(browser, args, width, theme) for width in args.widths for theme in args.themes]
        browser.close()
        assert not any(results), results
