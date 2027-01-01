"""Exercise account action menus without reaching real APIs or models."""
import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright
from check_admin import ACCOUNTS, ADMIN, mock_api
from check_operations import MOCKS, paged
from check_public import intercept


READ_POSTS = {'/admin/accounts/today-stats/batch', '/admin/accounts/usage/batch',
              '/admin/accounts/upstream-balances/refresh'}


def check(browser, args, width, theme):
    ctx = browser.new_context(viewport=dict(width=width, height=720 if width < 768 else 900),
                              has_touch=width < 1024, locale='zh-CN', service_workers='block',
                              reduced_motion='reduce' if theme == 'light' else 'no-preference')
    errors = []
    accounts = ACCOUNTS.copy()
    if width >= 1024:
        accounts.extend(dict(ACCOUNTS[-1], id=i) for i in range(len(accounts) + 1, 21))

    def respond(route):
        req, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        path = url.path.removeprefix('/api/v1')
        if req.method != 'GET' and not (req.method == 'POST' and path in READ_POSTS):
            errors.append((req.method, path))
            return route.abort()
        if url.path == '/api/v1/admin/accounts':
            return route.fulfill(json=dict(code=0, data=paged(*accounts)))
        if url.path.startswith('/api/'):
            return mock_api(route, args.port)
        if req.resource_type == 'document':
            return intercept(route, args.port, MOCKS['/settings/public'])
        return route.continue_()

    ctx.route('**/*', respond)
    ctx.add_init_script(f"""
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', JSON.stringify({json.dumps(ADMIN)}));
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
    """)
    page = ctx.new_page()
    page.set_default_timeout(7000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/admin/accounts')
    rows = page.locator('[data-mobile-table-row]' if width < 1024 else 'tbody tr[data-row-id]')
    expect(rows).to_have_count(len(accounts), timeout=15000)
    if width >= 1024:
        # scrollIntoView can scroll an overflow:hidden ancestor. Use the wheel to catch clipped rows.
        scroller = page.locator('.accounts-admin-page .table-wrapper')
        page.mouse.move(width * 0.6, page.viewport_size['height'] * 0.7)
        distance = scroller.evaluate('el => el.scrollHeight')
        page.mouse.wheel(0, distance)
        expect(rows.last).to_be_in_viewport()
        expect(page.locator('.admin-pagination-surface')).to_be_in_viewport()
        expect(scroller.locator('thead')).to_be_in_viewport()
        page.mouse.wheel(0, -distance)
        expect(scroller).to_have_js_property('scrollTop', 0)
        expect(rows.first).to_be_in_viewport()
    opener = rows.last.get_by_role('button', name='更多', exact=True)
    menu = page.get_by_role('menu', name='更多', exact=True)
    choices = menu.get_by_role('menuitem')
    opener.scroll_into_view_if_needed()
    opener.press('ArrowUp')
    expect(choices.last).to_be_focused()
    page.keyboard.press('Home')
    expect(choices.first).to_be_focused()
    page.keyboard.press('End')
    expect(choices.last).to_be_focused()
    page.keyboard.press('Escape')
    expect(opener).to_be_focused()
    expect(menu).to_be_hidden()

    opener.tap() if width < 1024 else opener.click()
    expect(menu).to_be_in_viewport(ratio=0.99)
    expect(opener).to_have_attribute('aria-expanded', 'true')
    assert choices.evaluate_all('''els => els.every(el => el.offsetHeight >=
      (window.innerWidth < 1024 ? 44 : 32))''')
    assert menu.evaluate('el => el.scrollWidth <= el.clientWidth + 1')
    assert choices.evaluate_all('''els => els.every(el => {
      const r = el.getBoundingClientRect();
      return el.contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2));
    })'''), ('menu item covered', width, theme)
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'account-menu-{width}-{theme}.png', animations='disabled')
    opener.tap() if width < 1024 else opener.click()
    expect(menu).to_be_hidden()
    expect(opener).to_have_attribute('aria-expanded', 'false')

    other = rows.first.get_by_role('button', name='更多', exact=True)
    other.scroll_into_view_if_needed()
    other.press('ArrowDown')
    expect(choices.first).to_be_focused()
    expect(other).to_have_attribute('aria-expanded', 'true')
    expect(opener).to_have_attribute('aria-expanded', 'false')
    if width >= 1024:
        rows.first.evaluate("el => el.closest('.table-wrapper').dispatchEvent(new Event('scroll'))")
        expect(menu).to_be_visible()
    page.keyboard.press('Escape')
    expect(other).to_be_focused()
    other.click()
    page.locator('header').first.click(position=dict(x=5, y=5))
    expect(menu).to_be_hidden()
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
    assert not errors, errors
    ctx.close()
    print(f'account menus {width} {theme} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--chrome', default='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
    args = parser.parse_args()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as pw:
        browser = pw.chromium.launch(executable_path=args.chrome)
        for width in (320, 390, 768, 1024, 1280, 1440):
            for theme in ('light', 'dark'):
                check(browser, args, width, theme)
        browser.close()
