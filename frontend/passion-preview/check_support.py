"""Exercise the support toolbar with synthetic sessions and intercepted writes."""

import argparse
import json
from datetime import datetime, timezone
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_keys import USER, mock_api
from check_public import intercept


def check(browser, args, width, theme, height=820, welcome=False):
    context = browser.new_context(viewport=dict(width=width, height=height), has_touch=width < 1024,
                                  locale='zh-CN', color_scheme=theme, reduced_motion='no-preference' if welcome else 'reduce', service_workers='block')
    errors, writes, reads = [], [], []
    state = dict(application=None)
    user = dict(USER, created_at=datetime.now(timezone.utc).isoformat() if welcome else '2026-01-01T00:00:00Z')
    settings = dict(site_name='PassionAPI', registration_enabled=True)

    def respond(route):
        request, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()

        def success(data):
            return route.fulfill(json=dict(code=0, data=data))

        if url.path == '/api/v1/auth/me':
            return success(user)
        if url.path == '/api/v1/usage/dashboard/api-keys-usage':
            return mock_api(route, args.port)
        if url.path == '/api/v1/support' and request.method == 'GET':
            reads.append(url.path)
            return success(dict(enabled=True, amount=15, ai_enabled=True, application=state['application']))
        if request.method != 'GET':
            writes.append((url.path, request.post_data_json))
            if url.path == '/api/v1/support/claim':
                state['application'] = dict(status='pending', amount=15, review_reason='')
                return success(dict(enabled=True, amount=15, ai_enabled=True, application=state['application']))
            errors.append(f'Unexpected write {request.method} {url.path}')
            return route.abort()
        if url.path.startswith('/api/'):
            return mock_api(route, args.port)
        return intercept(route, args.port, settings)

    context.route('**/*', respond)
    context.add_init_script(f"""
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', JSON.stringify({json.dumps(user)}));
      localStorage.setItem('user_guide_19_user_v4_interactive', 'true');
      localStorage.setItem('theme', '{theme}');
      {'localStorage.setItem("onsite-support:trial-welcome:v1:19", "1");' if not welcome else ''}
    """)
    page = context.new_page()
    page.set_default_timeout(7000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/keys')
    toolbar = page.get_by_role('toolbar', name='快捷工具栏')
    expect(page.locator('.support-toolbar')).to_be_visible()
    expect(page.locator('[data-test="support-launcher"]')).to_have_count(0)
    if welcome:
        dialog = page.locator('[data-test="trial-welcome"]')
        expect(dialog).to_be_visible()
        expect(dialog.locator('.mascot')).to_have_count(0)
        expect(dialog).not_to_contain_text('蛋黄')
        expect(page.locator('.floating-support')).to_have_attribute('inert', '')
        assert dialog.evaluate('el => !el.closest("[inert]")')
        dialog.locator('[data-test="trial-claim"]').click()
        expect(dialog).to_contain_text('等待人工审核')
        later = dialog.locator('[data-test="trial-later"]')
        later.focus()
        later.press('Tab')
        assert dialog.evaluate('el => el.contains(document.activeElement)')
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'support-welcome-{width}-{theme}.png', animations='disabled')
        page.keyboard.press('Escape')
        expect(dialog).to_have_count(0)
        assert page.evaluate('localStorage.getItem("onsite-support:trial-welcome:v1:19")') == '1'
        page.reload()
        expect(toolbar).to_be_visible()
        expect(dialog).to_have_count(0)
        if width < 1200:
            page.locator('[data-test="support-toolbar-toggle"]').click()
        page.locator('[data-test="support-trial-tool"]').click()
        expect(page.locator('.support-window')).to_have_css('opacity', '1')
        assert not errors, errors
        assert [path for path, _ in writes] == ['/api/v1/support/claim'], writes
        context.close()
        print(f'support welcome {width} {theme} passed', flush=True)
        return
    expect(toolbar.locator('button')).to_have_count(1 if width < 1200 else 4)
    assert not reads and not writes, (reads, writes)

    page_layout = page.locator('.app-shell-content').evaluate('''el => ({
        width: el.getBoundingClientRect().width,
        paddingInlineEnd: getComputedStyle(el).paddingInlineEnd,
    })''')

    def check_collapsed_handle():
        box = page.locator('[data-test="support-toolbar-toggle"]').bounding_box()
        visible_width = max(0, min(width, box['x'] + box['width']) - max(0, box['x']))
        assert 23 <= visible_width <= 24 and box['height'] >= 44, (width, box, visible_width)

    if width < 1200:
        check_collapsed_handle()
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'support-toolbar-collapsed-{width}-{height}-{theme}.png', animations='disabled')

    def check_page_layout():
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
        current = page.locator('.app-shell-content').evaluate('''el => ({
            width: el.getBoundingClientRect().width,
            paddingInlineEnd: getComputedStyle(el).paddingInlineEnd,
        })''')
        assert abs(current['width'] - page_layout['width']) <= 1, (width, page_layout, current)
        assert current['paddingInlineEnd'] == page_layout['paddingInlineEnd'], (width, page_layout, current)

    check_page_layout()
    toggle = page.locator('[data-test="support-toolbar-toggle"]')
    launcher = page.locator('[data-test="support-trial-tool"]')
    if width < 1024:
        toggle.tap(position={'x': 8, 'y': 22})
    elif width < 1200:
        toggle.click(position={'x': 8, 'y': 22})
    expect(toolbar.locator('button')).to_have_count(4)

    def geometry():
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
        for selector in ('.support-toolbar', '.support-window:visible'):
            for element in page.locator(selector).all():
                box = element.bounding_box()
                assert box['x'] >= 0 and box['y'] >= 63, (width, height, selector, box)
                assert box['x'] + box['width'] <= width + 1, (width, selector, box)
                assert box['y'] + box['height'] <= page.viewport_size['height'] + 1, (width, selector, box)
                assert element.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), (width, selector)
        sizes = toolbar.locator('button').evaluate_all('els => els.map(el => [el.offsetWidth, el.offsetHeight])')
        assert all(min(size) >= 44 for size in sizes), sizes
        for button in page.locator('.support-window:visible .support-window-heading button').all():
            assert button.evaluate('''el => {
                const box = el.getBoundingClientRect();
                return el.contains(document.elementFromPoint(box.x + box.width / 2, box.y + box.height / 2));
            }'''), (width, theme, 'support heading is occluded')

    geometry()
    check_page_layout()
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'support-toolbar-{width}-{height}-{theme}.png', animations='disabled')
    if width >= 1024:
        launcher.hover()
        expect(page.get_by_role('tooltip')).to_have_text('新人试吃')
        page.keyboard.press('Escape')
        expect(page.get_by_role('tooltip')).to_have_count(0)
    launcher.click()
    panel = page.locator('.support-window')
    expect(panel).to_be_focused()
    expect(panel.locator('[data-test="trial-amount"]')).to_have_text('$15.00')
    expect(panel.locator('.mascot, .chat-composer')).to_have_count(0)
    expect(panel).not_to_contain_text('在线客服')
    assert panel.inner_text().count('新人试吃') == 1
    assert panel.bounding_box()['x'] + panel.bounding_box()['width'] <= toolbar.bounding_box()['x'] - 4
    assert not writes
    geometry()
    if args.screenshots:
        panel.screenshot(path=args.screenshots / f'trial-claim-{width}-{height}-{theme}.png', animations='disabled')
    panel.locator('[data-test="trial-claim"]').click()
    expect(panel).to_contain_text('等待人工审核')
    state['application']['status'] = 'granted'
    panel.locator('.trial-refresh').click()
    expect(panel).to_contain_text('已到账')
    geometry()
    assert panel.bounding_box()['height'] < 240
    assert panel.evaluate('el => el.contains(document.activeElement)')
    page.mouse.move(0, 0)
    if args.screenshots:
        panel.screenshot(path=args.screenshots / f'trial-granted-{width}-{height}-{theme}.png', animations='disabled')
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()
    expect(launcher).to_be_focused()
    toggle.click()
    expect(toolbar.locator('button')).to_have_count(1)
    expect(toggle).to_be_focused()
    check_collapsed_handle()
    check_page_layout()
    page.reload()
    expect(toolbar.locator('button')).to_have_count(1)
    toggle.click(position={'x': 8, 'y': 22})
    page.reload()
    expect(toolbar.locator('button')).to_have_count(4)
    launcher.click()
    expect(panel).to_be_visible()
    if width <= 390 and height > 420:
        page.set_viewport_size(dict(width=width, height=280))
        expect(page.locator('.support-tools-short')).to_be_visible()
        geometry()
        expect(panel).to_be_visible()
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'support-keyboard-{width}-{theme}.png', animations='disabled')
    page.locator('[data-test="support-close"]').click()
    expect(launcher).to_be_focused()
    toggle.focus()
    toggle.press('Home')
    expect(launcher).to_be_focused()
    launcher.press('ArrowDown')
    trial_tool = page.locator('[data-test="support-checkin-tool"]')
    expect(trial_tool).to_be_focused()
    assert trial_tool.evaluate('''el => {
        const box = el.getBoundingClientRect();
        return el.contains(document.elementFromPoint(box.x + box.width / 2, box.y + box.height / 2));
    }'''), (width, theme, 'keyboard-focused tool is occluded')
    page.evaluate("localStorage.setItem('onsite-support:toolbar-collapsed:v1:19', 'true'); window.dispatchEvent(new StorageEvent('storage', {key:'onsite-support:toolbar-collapsed:v1:19', newValue:'true'}))")
    expect(toolbar.locator('button')).to_have_count(1)
    expect(toggle).to_be_focused()
    assert not errors, errors
    assert [path for path, _ in writes] == ['/api/v1/support/claim'], writes
    if height >= 420:
        if width < 1024:
            page.locator('[data-test="header-sidebar-toggle"]').click()
        logo = page.locator('.sidebar-logo')
        mark = logo.locator('.gateway-mark')
        if theme == 'light':
            expect(mark).to_have_css('fill', 'rgb(36, 89, 196)')
        else:
            expect(mark).to_have_css('fill', logo.evaluate('el => getComputedStyle(el).color'))
        logo.click()
        page.wait_for_url('**/home')
        expect(page.locator('.floating-support')).to_have_count(0)
    context.close()
    print(f'support {width}x{height} {theme} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1280, 1440])
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--channel', default='chrome')
    options = parser.parse_args()
    if options.screenshots:
        options.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(channel=options.channel)
        for width in options.widths:
            for theme in ('light', 'dark'):
                check(browser, options, width, theme)
        for theme in ('light', 'dark'):
            check(browser, options, 390, theme, 240)
        for width in (320, 1440):
            for theme in ('light', 'dark'):
                check(browser, options, width, theme, welcome=True)
        browser.close()
