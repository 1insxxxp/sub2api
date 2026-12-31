"""Exercise the shared sidebar with synthetic user and admin balances."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_admin import ADMIN, mock_api as admin_api
from check_keys import USER, mock_api as user_api


def check_identity(page, sidebar, args, width, mode, user):
    footer = sidebar.locator('.sidebar-footer-shell')
    trigger = footer.locator('[data-test="sidebar-account-trigger"]')
    bell = footer.locator('[data-test="announcement-drawer-trigger"]')
    mobile = width < 1024
    expect(footer).to_be_in_viewport(ratio=0.99)
    expect(trigger).to_have_text(user['username'])
    expect(trigger).not_to_contain_text(user['email'])
    expect(trigger.locator('.default-user-avatar .gateway-mark')).to_have_count(1)
    page.evaluate('document.fonts.ready')
    if args.screenshots:
        footer.screenshot(path=args.screenshots / f"footer-{user['role']}-{width}-{mode}.png", animations='disabled')
    assert footer.bounding_box()['height'] == (60 if mobile else 56), footer.bounding_box()
    assert footer.evaluate('''el => {
      const rect = selector => el.querySelector(selector).getBoundingClientRect();
      const avatar = rect('.default-user-avatar'), more = rect('.sidebar-account-more');
      const bell = rect('.p-button-content'), icon = rect('.p-icon');
      const name = el.querySelector('.sidebar-account-trigger-copy');
      const text = name.getBoundingClientRect();
      const buttons = [...el.querySelectorAll('button')];
      const mid = el.getBoundingClientRect().top + el.offsetHeight / 2;
      return avatar.width === 20 && avatar.height === 20 && text.left - avatar.right === 8 &&
        getComputedStyle(name).fontSize === '14px' && text.height === 20 && text.right <= more.left &&
        more.width === 24 && bell.width === 24 && bell.left - more.right >= 8 &&
        Math.abs(icon.left + icon.width / 2 - bell.left - bell.width / 2) < 0.5 &&
        [avatar, more, bell, icon, text].every(r => Math.abs(r.top + r.height / 2 - mid) < 0.5) &&
        buttons.every(b => b.offsetHeight >= 44) &&
        el.scrollWidth <= el.clientWidth;
    }'''), (width, mode, user['role'])
    clipped = trigger.locator('.sidebar-account-trigger-copy').evaluate('el => el.scrollWidth > el.clientWidth')
    assert clipped == (user['role'] == 'admin'), (width, mode, user['role'], clipped)
    trigger.press('Enter')
    expect(footer.locator('#sidebar-account-dialog')).to_contain_text(user['email'])
    bell.tap() if mobile else bell.click()
    expect(footer.locator('#sidebar-account-dialog')).to_be_hidden()
    expect(page.locator('#announcement-drawer')).to_be_visible()
    page.keyboard.press('Escape')
    expect(page.locator('#announcement-drawer')).to_be_hidden()
    expect(bell).to_be_focused()


def check_page(browser, args, width, mode, admin):
    mobile = width < 1024
    user = dict(ADMIN if admin else USER, balance=9.99,
                username='Account-' * 8 if admin else 'passion8618-4472')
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
    row = page.locator('[data-test="header-balance"]')
    amount = row.locator('dd')
    expect(toggle).to_be_visible(timeout=15000)
    expect(row).to_be_visible()
    expect(page.locator('html')).to_have_attribute('data-theme', mode)
    if mobile:
        toggle.tap()
    expect(amount).to_have_text('$9.99')
    expect(row.locator('dt')).to_have_text('余额')
    expect(page.locator('[data-test="header-balance-refresh"]')).to_have_count(0)
    expect(row.locator('button, a, input')).to_have_count(0)
    expect(row.locator('.p-stat-roll')).to_have_count(0)

    def check_readout():
        assert row.evaluate('''el => {
          const style = getComputedStyle(el)
          const box = el.getBoundingClientRect()
          const amount = el.querySelector('dd').getBoundingClientRect()
          const bar = el.closest('header').getBoundingClientRect()
          const actions = el.parentElement
          const divider = actions.querySelector('.app-header-divider').getBoundingClientRect()
          const [locale, theme, bell] = [...actions.querySelectorAll('button')].map(button => button.getBoundingClientRect())
          const title = el.closest('header').querySelector('.app-header-page-title').getBoundingClientRect()
          return el.parentElement.matches('.app-header-actions') && box.height > 0 && box.height <= 24
            && style.backgroundColor === 'rgba(0, 0, 0, 0)' && style.borderWidth === '0px'
            && el.scrollWidth <= el.clientWidth && amount.right <= box.right + 1
            && box.right <= locale.left && locale.right <= theme.left && theme.right <= bell.left && bell.right <= innerWidth
            && Math.abs((theme.left - locale.left) - (bell.left - theme.left)) <= 1
            && (innerWidth < 390 ? divider.width === 0 : (
              divider.width === 1 && divider.height === 16 && box.right <= divider.left && divider.right <= locale.left
              && Math.abs(divider.top + divider.height / 2 - bar.top - bar.height / 2) <= 1
            ))
            && (innerWidth >= 768 || title.right <= el.parentElement.getBoundingClientRect().left + 1)
            && Math.abs(amount.top + amount.height / 2 - bar.top - bar.height / 2) <= 1
        }'''), (role, width, mode, row.bounding_box())

    expect(row.locator('svg[aria-hidden="true"]')).to_have_count(1)
    check_readout()
    height = row.bounding_box()['height']
    check_identity(page, sidebar, args, width, mode, user)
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
    check_readout()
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
    expect(row).to_be_visible()
    if not mobile:
        expect(sidebar.locator('.sidebar-account-trigger .default-user-avatar')).to_be_visible()
        expect(sidebar.locator('.sidebar-account-trigger-copy, .sidebar-account-announcement')).to_have_count(0)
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
    parser.add_argument('--widths', nargs='+', type=int, default=[320, 390, 640, 768, 1024, 1440])
    options = parser.parse_args()
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(channel='chrome')
        for width in options.widths:
            for mode in ['light', 'dark']:
                for admin in [False, True]:
                    check_page(browser, options, width, mode, admin)
        browser.close()
