"""Exercise the shared sidebar with synthetic user and admin balances."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_admin import ADMIN, mock_api as admin_api
from check_keys import USER, mock_api as user_api


def check_page(browser, args, width, mode, admin):
    mobile = width < 1024
    user = dict(ADMIN if admin else USER, balance=9.99)
    role = user['role']
    context = browser.new_context(viewport={'width': width, 'height': 800}, has_touch=mobile,
                                  locale='zh-CN', reduced_motion='no-preference', service_workers='block')

    def respond(route):
        url = urlsplit(route.request.url)
        if url.hostname == '127.0.0.1' and url.port == args.port and url.path == '/api/v1/auth/me':
            return route.fulfill(json=dict(code=0, data=user))
        return (admin_api if admin else user_api)(route, args.port)

    context.route('**/*', respond)
    context.add_init_script(f"""
        localStorage.setItem('auth_token', 'fixture-only');
        localStorage.setItem('auth_user', JSON.stringify({json.dumps(user)}));
        localStorage.setItem('theme', '{mode}');
        localStorage.setItem('{role}_guide_19_{role}_v4_interactive', 'true');
    """)
    page = context.new_page()
    errors = []
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.set_default_timeout(8000)
    page.goto(f"http://127.0.0.1:{args.port}/{'admin/accounts' if admin else 'keys'}")
    toggle = page.locator('[data-test="header-sidebar-toggle"]')
    sidebar = page.locator('#app-sidebar')
    row = sidebar.locator('[data-test="sidebar-balance"]')
    amount = row.locator('dd')
    expect(toggle).to_be_visible(timeout=15000)
    expect(page.locator('html')).to_have_attribute('data-theme', mode)
    if mobile:
        expect(row).to_have_count(0)
        toggle.tap()
    expect(amount).to_have_text('$9.99')
    expect(row.locator('dt')).to_have_text('余额')
    expect(page.locator('[data-test="header-balance-refresh"]')).to_have_count(0)
    expect(row.locator('button, a, input')).to_have_count(0)
    expect(row.locator('.p-stat-roll')).to_have_count(0)
    assert row.evaluate('''el => {
      const search = el.previousElementSibling, nav = el.nextElementSibling;
      const box = el.getBoundingClientRect();
      return search.matches('.sidebar-search-shell') && nav.matches('nav') &&
        search.getBoundingClientRect().bottom <= box.top && nav.getBoundingClientRect().top >= box.bottom &&
        el.scrollWidth <= el.clientWidth && el.querySelector('dt').getBoundingClientRect().right <
          el.querySelector('dd').getBoundingClientRect().left;
    }'''), (role, width, mode, row.bounding_box())
    height = row.bounding_box()['height']
    if args.screenshots:
        sidebar.screenshot(path=args.screenshots / f'{role}-{width}-{mode}.png')

    def update(value):
        user['balance'] = value
        page.evaluate("document.dispatchEvent(new Event('visibilitychange'))")
        expect(amount).to_have_text(f'${value:.2f}')

    for value, direction in [(10, -1), (9.98, 1)]:
        update(value)
        # Sample actual CSS transforms, not just the accessible target text.
        delta = row.locator('.p-stat-strip').last.evaluate('''async el => {
          const digit = el.parentElement.getBoundingClientRect();
          const box = el.getBoundingClientRect();
          if (box.height <= digit.height) throw Error('The digit strip did not wrap');
          await new Promise(resolve => setTimeout(resolve, 80));
          return el.getBoundingClientRect().y - box.y;
        }''')
        assert delta * direction > 0, (role, width, mode, delta)
        assert row.bounding_box()['height'] == height
        expect(row.locator('.p-stat-roll')).to_have_count(0)
        expect(amount).to_have_text(f'${value:.2f}')
    page.emulate_media(reduced_motion='reduce')
    update(1234567.89)
    expect(row.locator('.p-stat-roll')).to_have_count(0)
    assert row.bounding_box()['height'] == height
    sidebar.locator('.sidebar-account-trigger').click()
    menu = sidebar.locator('#sidebar-account-dialog')
    expect(menu).to_be_visible()
    expect(menu).not_to_contain_text('$1234567.89')
    expect(menu.locator('.sidebar-account-balance')).to_have_count(0)
    sidebar.locator('.sidebar-account-trigger').click()
    if mobile:
        page.keyboard.press('Escape')
    else:
        toggle.press('Enter')
    expect(row).to_have_count(0)
    page.emulate_media(reduced_motion='no-preference')
    toggle.click()
    expect(amount).to_have_text('$1234567.89')
    assert not row.locator('.p-stat-roll').count(), 'Reopening must not replay unchanged values'
    assert not errors, errors
    context.close()
    print(role, width, mode, 'OK', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--widths', nargs='+', type=int, default=[320, 390, 768, 1024, 1440])
    options = parser.parse_args()
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(channel='chrome')
        for width in options.widths:
            for mode in ['light', 'dark']:
                for admin in [False, True]:
                    check_page(browser, options, width, mode, admin)
        browser.close()
