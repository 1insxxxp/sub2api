"""Verify the dashboard against synthetic responses without contacting live APIs."""

import argparse
import json
from datetime import date, timedelta
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright


USER = dict(id=19, role='user', username='Demo', email='demo@example.invalid', balance=1234.56, status='active')
TREND = [dict(date=(date.today() - timedelta(days=39-i)).isoformat(), requests=10+i, input_tokens=7200+i*100,
              output_tokens=2400+i*40, cache_creation_tokens=3200, cache_read_tokens=16000-i*100,
              total_tokens=28800+i*40, cost=0.02+i/100, actual_cost=0.01+i/200) for i in range(40)]
MODELS = [dict(model=name, requests=50-i*4, input_tokens=25000, output_tokens=3500,
               cache_creation_tokens=2000, cache_read_tokens=5000, total_tokens=(8-i)*8000,
               cost=0.1234*(i+1), actual_cost=0.0617*(i+1)) for i, name in enumerate([
                   'gemini-pro', 'claude-sonnet', 'gpt-codex', 'image-edit', 'long_'*30,
                   'deepseek', 'embedding', 'zero-model'])]
MODELS[-1]['total_tokens'] = 0
PLATFORMS = [dict(platform=name, total_requests=100, total_tokens=150000, total_actual_cost=2, today_actual_cost=.25,
                  today_requests=10, today_tokens=15000) for name in ('anthropic', 'openai', 'gemini')]
STATS = dict(total_api_keys=8, active_api_keys=6, total_requests=45678, today_requests=458, total_input_tokens=190000,
             total_output_tokens=64000, total_cache_creation_tokens=70000, total_cache_read_tokens=160000,
             total_tokens=484000, today_input_tokens=19000, today_output_tokens=6400, today_cache_creation_tokens=7000,
             today_cache_read_tokens=16000, today_tokens=48400, total_actual_cost=6.1234, total_cost=12.2468,
             today_actual_cost=0.8956, today_cost=1.7912, rpm=12, tpm=12345, average_duration_ms=3456,
             by_platform=PLATFORMS)
QUOTAS = [dict(platform=name, daily_limit_usd=limit, daily_usage_usd=usage, weekly_limit_usd=30,
               weekly_usage_usd=12, monthly_limit_usd=None, monthly_usage_usd=0,
               daily_window_resets_at='2026-12-22T00:00:00+08:00')
          for name, limit, usage in [('anthropic', 10, 11), ('openai', 0, 0), ('gemini', 5, 1)]]
ACTIVITY = [dict(date=p['date'], success_requests=p['requests'], failed_requests=i%4, input_tokens=p['input_tokens'],
                 output_tokens=p['output_tokens'], total_tokens=p['total_tokens'], billed_cost=p['actual_cost'],
                 model_count=3) for i, p in enumerate(TREND)]
RECENT = [dict(id=i+1, model=m['model'], actual_cost=.0123, total_cost=.0246, input_tokens=21000,
               output_tokens=4000, created_at='2026-12-21T10:00:00+08:00', group=dict(platform='gemini'))
          for i, m in enumerate(MODELS[:5])]


def mock_api(route, args, state):
    url = urlsplit(route.request.url)
    if url.hostname != '127.0.0.1' or url.port != args.port:
        return route.abort()
    if not url.path.startswith('/api/'):
        return route.continue_()
    assert route.request.method == 'GET', f'Unexpected mutation {route.request.method} {url.path}'
    path = url.path.removeprefix('/api/v1')
    state['calls'][path] = state['calls'].get(path, 0) + 1
    if state['mode'] == 'error' and ('/usage/dashboard/' in path or path == '/user/platform-quotas'):
        return route.fulfill(status=503, json=dict(code=503, message='fixture offline'))
    empty = state['mode'] == 'empty'
    data = {
        '/auth/me': USER,
        '/settings/public': dict(site_name='PassionAPI', custom_endpoints=[], registration_enabled=True),
        '/usage/dashboard/stats': STATS,
        '/usage/dashboard/trend': dict(trend=[] if empty else TREND),
        '/usage/dashboard/models': dict(models=[] if empty else MODELS),
        '/usage/dashboard/activity': dict(days=[] if empty else ACTIVITY),
        '/usage/dashboard/recent': dict(items=[] if empty else RECENT),
        '/user/platform-quotas': dict(platform_quotas=QUOTAS),
    }.get(path, [])
    route.fulfill(json=dict(code=0, message='ok', data=data))


def check_page(browser, args, width, mode):
    palette = {768: 'teal', 1024: 'coral', 1280: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=900), has_touch=width < 1280,
                                  locale='zh-CN', reduced_motion='reduce', service_workers='block')
    state = dict(mode='success', calls={})
    context.route('**/*', lambda route: mock_api(route, args, state))
    context.add_init_script(f"""
        localStorage.setItem('auth_token', 'fixture-only');
        localStorage.setItem('auth_user', JSON.stringify({json.dumps(USER)}));
        localStorage.setItem('theme', '{mode}');
        localStorage.setItem('passion-ui.appearance.v1', JSON.stringify({{palette: '{palette}'}}));
        localStorage.setItem('user_guide_19_user_v4_interactive', 'true');
    """)
    page = context.new_page()
    errors = []
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.set_default_timeout(7000)
    page.goto(f'http://127.0.0.1:{args.port}/dashboard')
    dashboard = page.locator('.dashboard-workspace')
    expect(dashboard).to_contain_text('$0.8956', timeout=15000)
    expect(dashboard.locator('.model-table tbody tr')).to_have_count(8)
    expect(dashboard.locator('.dashboard-recent-row')).to_have_count(5)
    expect(dashboard.locator('progress').first).to_have_attribute('value', '100')
    expect(dashboard.locator('progress').first).to_have_attribute('data-tone', 'danger')
    assert dashboard.locator('progress').first.evaluate("el => getComputedStyle(el).appearance") == 'none'
    assert dashboard.locator('progress').first.evaluate('''el => {
      const style = getComputedStyle(el);
      return style.getPropertyValue('--ink').trim() === style.getPropertyValue('--p-color-danger').trim();
    }'''), 'Quota lost its semantic color'
    root = page.locator('html.workspace-console-theme')
    expect(root).to_have_attribute('data-palette', palette)
    expect(root).to_have_attribute('data-theme', mode)
    assert dashboard.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), f'Overflow {width} {mode}'
    if width < 768:
        grids = dashboard.locator('.dashboard-stat-grid')
        expect(grids.locator('.p-metric-card')).to_have_count(8)
        expect(grids.locator('.p-metric-mark svg')).to_have_count(8)
        expect(grids).to_have_count(2)
        assert grids.evaluate_all('''grids => grids.every(grid => {
          const cells = [...grid.children];
          const boxes = cells.map(cell => cell.getBoundingClientRect());
          const values = cells.map(cell => cell.querySelector('.p-stat dd'));
          return cells.length === 4 && boxes[0].top === boxes[1].top && boxes[2].top === boxes[3].top &&
            boxes[0].left === boxes[2].left && boxes[1].left === boxes[3].left &&
            boxes[2].top - boxes[0].bottom >= 12 &&
            values.every(el => parseFloat(getComputedStyle(el).fontSize) <= 20 && el.scrollWidth <= el.clientWidth + 1);
        })'''), ('stat grid geometry', width, mode)
        assert dashboard.locator('.token-details').evaluate_all('''lists => {
          const rows = lists.map(list => [...list.children].map(el => el.getBoundingClientRect()));
          return rows.length === 2 && rows.every(items => items.length === 3 && items.every((box, i) =>
            Math.abs(box.top - rows[0][i].top) < 1 && (!i || box.top >= items[i - 1].bottom)));
        }'''), ('token rows', width, mode)
    expect(page.locator('.floating-support .support-toolbar')).to_be_visible()
    shell_geometry = page.evaluate('''() => {
      const header = document.querySelector('.app-header-shell').getBoundingClientRect();
      const content = document.querySelector('.app-shell-content').getBoundingClientRect();
      return {headerTop: header.top, headerBottom: header.bottom, contentTop: content.top};
    }''')
    assert abs(shell_geometry['headerTop']) <= 1, f'Workspace header is not at the viewport top: {shell_geometry}'
    assert shell_geometry['headerBottom'] <= shell_geometry['contentTop'] + 1, (
        f'Workspace header overlaps page content: {shell_geometry}'
    )
    plots = dashboard.locator('canvas')
    expect(plots).to_have_count(2)
    assert plots.evaluate_all('''nodes => nodes.every(canvas => {
      const pixels = canvas.getContext('2d').getImageData(0, 0, canvas.width, canvas.height).data;
      let colored = 0; for (let i=3; i<pixels.length; i+=4) if (pixels[i]) colored++;
      return colored > 300 && canvas.getBoundingClientRect().width > 50;
    })'''), 'Blank chart'
    before_theme = plots.first.screenshot()
    page.evaluate("document.documentElement.classList.toggle('dark')")
    expect(root).to_have_attribute('data-theme', 'dark' if mode == 'light' else 'light')
    assert plots.first.screenshot() != before_theme, 'Chart did not react to theme changes'
    page.evaluate("document.documentElement.classList.toggle('dark')")
    expect(root).to_have_attribute('data-theme', mode)
    if args.screenshots:
        page.evaluate('window.scrollTo(0, 0)')
        page.screenshot(path=args.screenshots / f'dashboard-{width}-{mode}-viewport.png', animations='disabled')
        page.screenshot(path=args.screenshots / f'dashboard-{width}-{mode}.png', full_page=True, animations='disabled')
    trend = dashboard.locator('.trend-frame')
    trend.locator('summary').click()
    expect(trend.locator('tbody tr')).to_have_count(31)
    trend.get_by_role('button', name='下一页', exact=True).click()
    expect(trend.locator('tbody tr')).to_have_count(9)
    expect(trend.locator('tbody')).to_contain_text('$0.2050')
    heatmap = dashboard.locator('.activity-heatmap')
    cell = heatmap.locator('.activity-heatmap-cell[tabindex="0"]')
    cell.focus()
    page.keyboard.press('ArrowLeft')
    expect(heatmap.locator('.activity-heatmap-cell[tabindex="0"]')).to_be_focused()
    if width < 1280:
        date_input = heatmap.locator('input[type="date"]')
        date_input.fill(TREND[-2]['date'])
        date_input.dispatch_event('change')
        expect(heatmap.locator('.activity-daily')).to_contain_text('$0.2000')
        expect(heatmap.locator('.activity-heatmap-popover')).to_be_hidden()
    else:
        expect(heatmap.locator('.activity-heatmap-popover')).to_be_visible()
        assert heatmap.locator('.activity-heatmap-popover').evaluate('el => el.getBoundingClientRect().right <= innerWidth')
    trend.locator('summary').click()
    before = state['calls']['/usage/dashboard/trend']
    dashboard.locator('.chart-controls .p-segment label').filter(has_text='按小时').click()
    page.wait_for_function('document.querySelector(".trend-frame")?.getAttribute("aria-busy") === "false"')
    assert state['calls']['/usage/dashboard/trend'] > before
    dashboard.locator('.date-picker-trigger').click()
    expect(page.locator('.date-picker-dropdown, .date-picker-mobile-sheet')).to_be_visible()
    page.keyboard.press('Escape')
    state['mode'] = 'empty'
    dashboard.get_by_role('button', name='刷新', exact=True).click()
    expect(dashboard.locator('.dashboard-recent .p-empty')).to_be_visible()
    expect(dashboard.locator('.chart-grid .p-empty')).to_have_count(2)
    state['mode'] = 'error'
    dashboard.get_by_role('button', name='刷新', exact=True).click()
    expect(dashboard.locator('.p-error-state')).to_have_count(5)
    state['mode'] = 'success'
    dashboard.locator('.dashboard-charts .p-error-state button').click()
    expect(dashboard.locator('.model-table tbody tr')).to_have_count(8)
    assert not errors, errors
    context.close()
    print(f'{width} {mode} {palette} passed', flush=True)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--widths', type=int, nargs='+', default=[390, 1440, 320, 768, 1024, 1280])
    parser.add_argument('--chrome', default='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
    args = parser.parse_args()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        for width in args.widths:
            browser = playwright.chromium.launch(executable_path=args.chrome)
            for mode in ('light', 'dark'):
                check_page(browser, args, width, mode)
            browser.close()


if __name__ == '__main__':
    main()
