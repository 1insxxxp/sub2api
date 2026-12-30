"""Exercise the workspace, public and standalone status views using local fixtures."""

import argparse
import json
from datetime import datetime, timedelta, timezone
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_orders import SETTINGS, USER
from check_public import intercept

THEMES = json.loads((Path(__file__).resolve().parents[2] / 'docs/design/tokens.json').read_text())['themes']


def report():
    start = datetime.now(timezone.utc) - timedelta(hours=24)
    buckets = []
    for i in range(48):
        at = start + timedelta(minutes=i * 30)
        success, failure = [(9, 1), (4, 1), (0, 0), (0, 1), (10, 0)][i % 5 if i % 7 == 0 else 4]
        buckets.append(dict(start_at=at.isoformat(), end_at=(at + timedelta(minutes=30)).isoformat(),
                            success=success, failure=failure, empty=0, unknown=0, total=success+failure, requests=[]))
    metrics = {key: sum(b[key] for b in buckets) for key in ('success', 'failure', 'empty', 'unknown', 'total')}
    metrics['success_rate'] = metrics['success'] * 100 / metrics['total']
    groups = []
    for i, (group, model_count) in enumerate(zip(['Gemini', 'Claude', 'OpenAI'], [2, 9, 7]), 1):
        platform = {'Gemini': 'gemini', 'Claude': 'composite', 'OpenAI': 'openai'}[group]
        models = [dict(name=f'{group.lower()}-model-{n}' + ('-extended-context' * 3 if n == 4 else ''),
                       platform=platform, metrics=metrics, buckets=buckets, status='healthy') for n in range(model_count)]
        category = {'key_display_category': 'anthropic'} if group == 'Claude' else {}
        groups.append(dict(id=i, name=group, platform=platform, models=models, metrics=metrics, **category))
    return dict(groups=groups, summary=metrics, generated_at=datetime.now(timezone.utc).isoformat(),
                bucket_interval_minutes=30, bucket_count=48, refresh_interval_seconds=30)


def check(browser, args, width, theme, mode):
    palette = {768: 'teal', 1024: 'coral', 1440: 'graphite'}.get(width, 'blue')
    mobile = width < 768
    context = browser.new_context(viewport=dict(width=width, height=820), has_touch=mobile,
                                  color_scheme=theme, locale='zh-CN', reduced_motion='reduce', service_workers='block')
    errors = []
    calls = []
    fail = False

    def respond(route):
        req = route.request
        url = urlsplit(req.url)
        if url.hostname != '127.0.0.1' or url.port != args.port or req.method != 'GET':
            return route.abort()
        if url.path == '/src/router/index.ts' and mode == 'standalone':
            # Simulate only the host check in Vite, without any request to the production site.
            response = route.fetch()
            return route.fulfill(response=response, body=response.text().replace('status.passionapi.com', '127.0.0.1'))
        if url.path == '/api/v1/model-status':
            calls.append(url.path)
            if fail:
                return route.fulfill(status=503, json={'code': 503})
            return route.fulfill(json=dict(code=0, data=report()))
        if url.path == '/api/v1/auth/me':
            return route.fulfill(json=dict(code=0, data=USER))
        if url.path in ('/api/v1/subscriptions/active', '/api/v1/custom-groups'):
            return route.fulfill(json=dict(code=0, data=[]))
        return intercept(route, args.port, SETTINGS)

    context.route('**/*', respond)
    context.add_init_script(f"""
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('passion-ui.appearance.v1', '{json.dumps(dict(palette=palette))}');
    """)
    if mode == 'workspace':
        context.add_init_script(f"""
          localStorage.setItem('auth_token', 'fixture-only');
          localStorage.setItem('auth_user', '{json.dumps(USER)}');
          localStorage.setItem('user_guide_23_user_v4_interactive', 'true');
        """)
    page = context.new_page()
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.set_default_timeout(7500)
    base = f'http://127.0.0.1:{args.port}'
    page.goto(base + ('/' if mode == 'standalone' else '/model-status'))
    root = page.locator('.status-content')
    expect(root).to_have_attribute('data-theme', theme, timeout=15000)
    expect(root).to_have_attribute('data-palette', palette)
    expect(page.locator('.plaza-nav-bar')).to_have_count(int(mode == 'guest'))
    expect(page.locator('.status-home-link')).to_have_count(int(mode == 'standalone'))
    expect(page.locator('.status-content-embedded')).to_have_count(int(mode == 'workspace'))
    if mode == 'workspace':
        rail = page.locator('.floating-support .support-toolbar')
        expect(rail).to_be_visible()
        toggle = rail.locator('[data-test="support-toolbar-toggle"]')
        state = toggle.get_attribute('aria-expanded')
        assert state in ('true', 'false')
        before = root.bounding_box()
        for expected in ('true' if state == 'false' else 'false', state):
            toggle.click()
            expect(toggle).to_have_attribute('aria-expanded', expected)
            after = root.bounding_box()
            assert (after['x'], after['width']) == (before['x'], before['width']), (width, before, after)
    if mode == 'guest':
        expect(page.locator('.plaza-nav-bar .gateway-mark')).to_be_visible()
        expect(page.locator('.plaza-nav-bar .nav-link')).to_have_attribute('href', '/login?redirect=/model-status')
    if mode == 'standalone':
        expect(page.locator('.status-home-link .gateway-mark')).to_be_visible()
    expect(root.locator('.model-row')).to_have_count(18)
    expect(root.locator('.recent-heading, .interval-legend')).to_have_count(0)
    expect(root.locator('.status-groups > .status-group:first-child .group-heading')).to_be_visible()
    if mode == 'workspace':
        toolbar = root.locator('.status-toolbar-shell').bounding_box()
        heading = root.locator('.group-heading').first.bounding_box()
        gap = heading['y'] - toolbar['y'] - toolbar['height']
        assert 0 <= gap <= 24, (width, theme, gap)
    assert root.locator('.group-size').all_text_contents() == ['2', '9', '7']
    expect(root.locator('.model-identity .model-status-rate').first).to_be_visible()
    signals = {'success': 'statusSuccessSignal', 'degraded': 'statusWarningSignal', 'failure': 'statusDangerSignal'}
    if theme == 'light':
        signals['no-data'] = 'statusUnratedSignal'
    for state, key in signals.items():
        color = 'rgb(%d, %d, %d)' % tuple(bytes.fromhex(THEMES[theme][key].removeprefix('#')))
        expect(root.locator(f'.bucket-light.bucket-{state}').first).to_have_css('background-color', color)
    if mode == 'guest' and width == 1440:
        claude_heading = root.locator('.group-heading').nth(1)
        expect(claude_heading.locator('.group-provider-icon svg')).to_have_count(1)
        expect(claude_heading.locator('.group-provider-icon-fallback')).to_have_count(0)
    if mode == 'workspace':
        if width < 640:
            expect(page.locator('.app-header-page-title h1')).to_be_visible()
            expect(root.locator('.status-heading')).to_be_hidden()
        else:
            expect(root.locator('.status-heading')).to_be_visible()
        expect(page.locator('.floating-support .support-toolbar')).to_be_visible()
        active_nav = page.locator('.sidebar-link-active')
        expect(active_nav).to_have_count(1)
        expect(active_nav).to_have_attribute('href', '/model-status')
        inactive_label = page.locator('.sidebar-link:not(.sidebar-link-active) .sidebar-label').first
        for label in (inactive_label, active_nav.locator('.sidebar-label')):
            expect(label).to_have_css('font-size', '14px')
            expect(label).to_have_css('line-height', '20px')
            expect(label).to_have_css('font-weight', '500')
        expect(inactive_label).to_have_css('color', 'rgb(164, 164, 164)' if theme == 'dark' else 'rgb(77, 77, 77)')
        selected_background = active_nav.evaluate('element => getComputedStyle(element).backgroundColor')
        mobile_light = width < 768 and theme == 'light'
        expected_selected_background = 'rgb(31, 31, 31)' if theme == 'dark' else 'rgb(235, 235, 235)'
        if mobile_light:
            expected_selected_background = 'rgb(242, 242, 242)'
        expect(active_nav).to_have_css('color', 'rgb(237, 237, 237)' if theme == 'dark' else 'rgb(23, 23, 23)')
        assert selected_background == expected_selected_background, (theme, selected_background)
        sidebar_background = page.locator('.sidebar').evaluate('element => getComputedStyle(element).backgroundColor')
        expected_sidebar_background = 'rgb(0, 0, 0)' if theme == 'dark' else 'rgb(250, 250, 250)'
        assert sidebar_background == expected_sidebar_background, (theme, sidebar_background)
        search_border = root.locator('.status-filters .p-input').first.evaluate('element => getComputedStyle(element).borderTopColor')
        expected_search_border = 'rgb(112, 112, 117)' if theme == 'dark' else 'rgb(136, 136, 142)'
        if mobile_light:
            expected_search_border = 'rgb(232, 232, 232)'
        assert search_border == expected_search_border, (theme, search_border)
    else:
        expect(root.locator('.status-heading')).to_be_visible()
    search_input = root.locator('.status-filters .p-input input').first
    search_input.press('Tab')
    page.keyboard.press('Shift+Tab')
    expect(search_input).to_be_focused()
    search_focus = search_input.evaluate('''element => {
      const wrapper = element.closest('.p-input');
      const input = getComputedStyle(element);
      const shell = getComputedStyle(wrapper);
      return { outline: input.outlineStyle, shadow: input.boxShadow, shellOutline: shell.outlineStyle,
               shellShadow: shell.boxShadow };
    }''')
    assert search_focus == {
        'outline': 'none', 'shadow': 'none', 'shellOutline': 'none', 'shellShadow': 'none',
    }, (mode, width, theme, search_focus)
    group_trigger = root.locator('.status-filters .p-select-trigger, .status-filters .select-trigger').first
    group_trigger.press('Tab')
    page.keyboard.press('Shift+Tab')
    expect(group_trigger).to_be_focused()
    group_focus = group_trigger.evaluate('''element => {
      const style = getComputedStyle(element);
      return { outline: style.outlineStyle, shadow: style.boxShadow };
    }''')
    assert group_focus == {'outline': 'none', 'shadow': 'none'}, (mode, width, theme, group_focus)
    assert root.evaluate('e => e.scrollWidth <= e.clientWidth + 1')
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
    assert root.evaluate('''e => [...e.querySelectorAll('.model-row')].every(n => n.scrollWidth <= n.clientWidth + 1)''')
    grid_layout = root.locator('.model-grid').evaluate_all('''grids => {
      const columns = grids.map(grid => getComputedStyle(grid).gridTemplateColumns.trim().split(/\\s+/).length);
      const widths = grids.flatMap(grid => [...grid.querySelectorAll('.model-row')].map(row => row.getBoundingClientRect().width));
      return { columns, widths };
    }''')
    assert len(set(grid_layout['columns'])) == 1, grid_layout
    assert max(grid_layout['widths']) - min(grid_layout['widths']) <= 1, grid_layout
    if width <= 390:
        assert grid_layout['columns'] == [1, 1, 1], grid_layout
    elif width == 768:
        assert grid_layout['columns'] == [2, 2, 2], grid_layout
    elif width >= 1280:
        assert grid_layout['columns'] == [4, 4, 4], grid_layout
    bars = root.locator('.status-bucket-grid').first.locator('button')
    expect(bars).to_have_count(48)
    bubble = page.get_by_test_id('bucket-popover')
    if mobile:
        bars.first.tap()
    else:
        page.get_by_test_id('refresh').press('Tab')
        expect(bars.first).to_be_focused()
        expect(bubble).to_be_visible()
        page.keyboard.press('End')
        expect(bars.last).to_be_focused()
        expect(bubble).to_contain_text('100%')
        page.keyboard.press('Tab')
        expect(bubble).to_have_count(1)
        expect(root.locator('.status-bucket-grid').nth(1).locator('button').first).to_be_focused()
        page.keyboard.press('Escape')
        bars.first.hover()
    expect(bubble).to_be_visible()
    expect(bubble).to_have_attribute('data-theme', theme)
    expect(bubble).to_contain_text('90%')
    expect(bubble.locator('.bucket-popover-dot')).to_have_css('background-color', bars.first.evaluate('el => getComputedStyle(el).color'))
    assert 0 <= bubble.bounding_box()['x'] <= width - bubble.bounding_box()['width']
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'status-{mode}-{width}-{theme}.png')
    page.keyboard.press('Escape')
    expect(bubble).to_have_count(0)
    if mobile:
        toolbar = root.locator('.status-toolbar-shell')
        h = toolbar.bounding_box()['height']
        assert page.get_by_test_id('refresh').bounding_box()['height'] >= 44
        page.evaluate('scrollTo(0, 550)')
        expect(page.get_by_test_id('back-to-top')).to_be_visible()
        assert toolbar.bounding_box()['height'] == h
        assert toolbar.evaluate('e => {const b = e.getBoundingClientRect(); return e.contains(document.elementFromPoint(b.left+12,b.top+16))}')
        page.get_by_test_id('back-to-top').tap()
        page.wait_for_function('scrollY === 0')
        root.locator('.select-trigger').tap()
    else:
        root.get_by_role('combobox').press('Enter')
    page.get_by_role('option').filter(has_text='Claude').click()
    expect(root.locator('.model-row')).to_have_count(9)
    page.get_by_test_id('model-search').fill('not-a-model')
    expect(root.locator('.p-empty')).to_be_visible()
    root.locator('.p-query-clear').click()
    expect(root.locator('.model-row')).to_have_count(9)
    fail = True
    page.get_by_test_id('refresh').click()
    expect(page.get_by_test_id('retry')).to_be_visible()
    expect(root.locator('.model-row')).to_have_count(9)
    fail = False
    page.get_by_test_id('retry').click()
    expect(page.get_by_test_id('retry')).to_have_count(0)
    assert len(calls) == 3 and not errors, (calls, errors)
    context.close()
    print(mode, width, theme, 'passed', flush=True)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    args = parser.parse_args()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
        for mode, widths in [('guest', [320, 390, 768, 1440]), ('workspace', [390, 1024, 1440]), ('standalone', [320, 1280])]:
            for width in widths:
                for theme in ('light', 'dark'):
                    check(browser, args, width, theme, mode)
        browser.close()


if __name__ == '__main__':
    main()
