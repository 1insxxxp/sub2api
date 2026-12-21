"""Exercise both monitor modes using synthetic data and local GET requests only."""

import argparse
import json
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright

from check_orders import SETTINGS, USER
from check_public import intercept


def metric(index=0):
    latency = dict(sample_count=40, p50_ms=320 + index * 40, p90_ms=900, p95_ms=1100, avg_ms=460)
    return dict(success_requests=38, error_requests=2, request_count=40, token_count=12000, rpm=12,
                tpm=600, error_rate=.05, cache_rate=.65, cache_rate_numerator=650,
                cache_rate_denominator=1000, ttft=latency, duration=latency)


def health(score=90):
    return dict(overall='healthy', error_rate='healthy', ttft='healthy', cache='healthy',
                score=score, error_rate_score=score, ttft_score=score, cache_score=score, minimum_sample=20)


def payloads():
    coverage = dict(requested_start='2026-12-21T00:00:00Z', requested_end='2026-12-21T00:15:00Z',
                    coverage_start='2026-12-21T00:00:00Z', data_through='2026-12-21T00:15:00Z',
                    computed_at='2026-12-21T00:15:00Z', aggregation_lag_seconds=0,
                    coverage_complete=True, bucket_seconds=60)
    trend = [dict(bucket_start=f'2026-12-21T00:{index:02d}:00Z', metrics=metric(index), health=health(90-index))
             for index in range(15)]
    rows = [dict(platform='openai', group_id=index, group_name=name, model='model-chat',
                 metrics=metric(), health=health(), buckets=trend[:-1]) for index, name in enumerate(
                 ['Standard', 'Long group name for responsive wrapping ' * 3], 1)]
    return dict(
        dimensions=dict(platforms=[dict(value='openai', label='OpenAI', request_count=40)],
                        groups=[dict(id=1, name='Standard', platform='openai', request_count=40)],
                        models=[dict(value='model-chat', label='model-chat', platform='openai', request_count=40)]),
        snapshot=dict(config=dict(enabled=True, refresh_interval_seconds=300), coverage=coverage,
                      metrics=metric(), health=health(), trend=trend),
        matrix=dict(coverage=coverage, group_by='platform_group', items=rows),
        models=dict(coverage=coverage, items=[dict(platform='openai', model='model-chat', metrics=metric(), health=health())]),
        users=dict(coverage=coverage, items=[dict(rank=1, user_id=23, display_label='Fixture', is_self=True,
                                                can_drilldown=False, metrics=metric())]),
        errors=dict(coverage=coverage, items=[dict(category='rate_or_capacity', count=2, rate=.05, ignored=False,
                     details=[dict(platform='openai', model='model-chat', status_code=429, message='Fixture rate limit', count=2)])]))


def check(browser, args, width, theme, mode, hidden=False):
    palette = {768: 'teal', 1024: 'coral', 1440: 'graphite'}.get(width, 'blue')
    user = dict(USER, role='admin' if width == 1440 and not hidden else 'user')
    settings = dict(SETTINGS, channel_monitor_enabled=True, channel_monitor_mode=mode,
                    channel_monitor_hide_throughput=hidden, channel_monitor_hide_user_ranking=hidden,
                    channel_monitor_show_quota=True)
    context = browser.new_context(viewport=dict(width=width, height=1000), has_touch=width < 1024,
                                  locale='zh-CN', reduced_motion='reduce', service_workers='block')
    fixtures, requests, errors = payloads(), [], []
    state = dict(fail=False, empty=False)
    detail = dict(id=1, name='Monitor', provider='openai', group_name='Standard', models=[dict(
        model='model-chat', latest_status='operational', latest_latency_ms=300, availability_7d=99.5,
        availability_15d=98.5, availability_30d=97.5, avg_latency_7d_ms=350)])
    items = [dict(id=index, name=name, provider='openai', group_name='Standard', primary_model='model-chat',
                  primary_status='operational', primary_latency_ms=300, primary_ping_latency_ms=70,
                  availability_7d=99.5, extra_models=[], timeline=[dict(status='operational', latency_ms=300,
                  ping_latency_ms=70, checked_at='2026-12-21T00:00:00Z')], latest_quota=dict(success=True,
                  source='cn_quota', plan_level='Standard', balance=12.5, currency='USD'))
             for index, name in enumerate(['Monitor', 'Long monitor name ' * 5], 1)]

    def respond(route):
        request, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port or request.method != 'GET':
            return route.abort()
        if url.path == '/api/v1/auth/me':
            return route.fulfill(json=dict(code=0, data=user))
        if url.path == '/api/v1/subscriptions/active':
            return route.fulfill(json=dict(code=0, data=[]))
        if url.path.startswith(('/api/v1/channel-monitor', '/api/v1/admin/channel-monitor-v2/')):
            requests.append((url.path, parse_qs(url.query)))
            if state['fail']:
                return route.fulfill(status=503, json=dict(code=503, message='Fixture unavailable'))
            if url.path == '/api/v1/channel-monitors':
                data = dict(items=[] if state['empty'] else items)
            elif url.path.endswith('/status'):
                data = detail
            else:
                data = fixtures[url.path.rsplit('/', 1)[-1]]
                if state['empty'] and 'items' in data:
                    data = dict(data, items=[])
            return route.fulfill(json=dict(code=0, data=data))
        return intercept(route, args.port, settings)

    context.route('**/*', respond)
    context.add_init_script(f"""
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', JSON.stringify({json.dumps(user)}));
      localStorage.setItem('user_guide_23_user_v4_interactive', 'true');
      localStorage.setItem('admin_guide_23_admin_v4_interactive', 'true');
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('sub2api_locale', 'zh');
      localStorage.setItem('passion-ui.appearance.v1', JSON.stringify({{palette: '{palette}'}}));
    """)
    page = context.new_page()
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.set_default_timeout(10000)
    page.goto(f'http://127.0.0.1:{args.port}/monitor')
    expect(page.locator('html')).to_have_attribute('data-theme', theme)
    expect(page.locator('html')).to_have_attribute('data-palette', palette)
    if mode == 'v1':
        root = page.locator('.app-shell-content')
        expect(page.locator('.monitor-card')).to_have_count(2)
        expect(page.locator('[data-testid="monitor-quota-view"]')).to_have_count(2)
        page.locator('.monitor-summary .p-segment label').nth(1).click()
        expect(page.locator('.monitor-card').first).to_contain_text('98.50')
        page.locator('.monitor-card').first.click()
        expect(page.get_by_role('dialog')).to_be_visible()
        page.keyboard.press('Escape')
        expect(page.get_by_role('dialog')).not_to_be_visible()
    else:
        root = page.locator('.monitor-workspace')
        expect(root.locator('.matrix-row:not(.matrix-header)')).to_have_count(2)
        trigger = root.locator('.filter-trigger').first
        trigger.click()
        picker = page.locator('.filter-dropdown[data-open="true"]')
        expect(picker).to_be_visible()
        bounds = picker.bounding_box()
        assert bounds['x'] >= 0 and bounds['x'] + bounds['width'] <= width + 1, bounds
        if width < 768:
            assert bounds['y'] > 500, bounds
        picker.locator('input').first.check()
        expect(trigger).to_have_attribute('aria-expanded', 'true')
        page.keyboard.press('Escape')
        expect(trigger).to_be_focused()
        page.wait_for_url('**/*platform=openai*')
        cell = root.locator('.pulse-cell').first
        cell.scroll_into_view_if_needed()
        page.wait_for_timeout(100)
        if width < 1024:
            cell.tap()
        else:
            cell.hover()
        tip = page.locator('.matrix-floating-tooltip')
        expect(tip).to_be_visible()
        expect(tip).to_contain_text('95.0%')
        expect(tip).to_have_attribute('data-theme', theme)
        bounds = tip.bounding_box()
        assert bounds['x'] >= 0 and bounds['x'] + bounds['width'] <= width + 1, bounds
        if hidden:
            expect(root.locator('.monitor-summary')).not_to_contain_text('RPM')
            expect(tip).not_to_contain_text('RPM')
            expect(root.locator('.monitor-results .p-segment label')).to_have_count(2)
        page.keyboard.press('Escape')
        expect(tip).to_have_count(0)
        root.locator('.monitor-display .p-segment').first.locator('label').last.click()
        canvas = root.locator('.monitor-chart canvas')
        expect(canvas).to_be_visible()
        assert canvas.evaluate('el => { const d=el.getContext("2d").getImageData(0,0,el.width,el.height).data; let n=0; for(let i=3;i<d.length;i+=4) if(d[i]) n++; return n>1000 }')
        page.wait_for_url('**/*trend_view=line*')
        if args.screenshots:
            page.evaluate('window.scrollTo({top: 0, behavior: "instant"})')
            page.screenshot(path=args.screenshots / f'monitor-line-{width}-{theme}-{hidden}.png', full_page=True)
        root.locator('.monitor-display .p-segment').first.locator('label').first.click()
        root.locator('.monitor-results .p-segment label').nth(1).click()
        expect(root.locator('.error-row')).to_have_count(1)
        root.locator('.error-heading').click()
        if user['role'] == 'admin':
            expect(root.locator('.error-message')).to_contain_text('Fixture rate limit')
        else:
            expect(root.locator('.error-message')).to_have_count(0)
        if not hidden:
            root.locator('.monitor-results .p-segment label').last.click()
            expect(root.locator('.is-self')).to_contain_text('Fixture')
        root.locator('.monitor-results .p-segment label').first.click()
        expect(root.locator('tbody tr')).to_have_count(1)
        root.locator('tbody tr').press('Enter')
        page.wait_for_url('**/*model=model-chat*')
        expect(root.locator('.matrix-floating-tooltip')).to_have_count(0)

    assert root.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), (width, theme, mode)
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1'), (width, theme, mode)
    if args.screenshots:
        page.evaluate('window.scrollTo({top: 0, behavior: "instant"})')
        page.locator('body').click(position=dict(x=width - 2, y=1))
        page.screenshot(path=args.screenshots / f'monitor-{mode}-{width}-{theme}-{hidden}.png', full_page=True)
    refresh = root.locator('.monitor-refresh > button' if mode == 'v2' else '.refresh-tools > button').first
    state['fail'] = True
    refresh.click()
    expect(root.locator('.p-error-state')).to_be_visible()
    expect(root.locator('.monitor-card' if mode == 'v1' else '.matrix-row:not(.matrix-header)')).to_have_count(2)
    state['fail'], state['empty'] = False, True
    root.locator('.p-error-state button').click()
    expect(root.locator('.p-error-state')).to_have_count(0)
    expect(root.locator('.p-empty').first).to_be_visible()
    assert requests and not errors, errors
    print(mode, width, theme, 'hidden' if hidden else '', 'passed', flush=True)
    context.close()


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    args = parser.parse_args()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
        for mode in ('v1', 'v2'):
            for width in (320, 390, 768, 1024, 1440):
                for theme in ('light', 'dark'):
                    check(browser, args, width, theme, mode)
        for theme in ('light', 'dark'):
            check(browser, args, 390, theme, 'v2', hidden=True)
        browser.close()
