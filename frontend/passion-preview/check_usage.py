"""Check the usage workspace against local fixtures without sending any mutations."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from workspace_assertions import light_color

from check_public import intercept

USER = dict(id=23, role='user', username='Fixture', email='fixture@example.invalid', status='active')
SETTINGS = dict(site_name='Passion API', registration_enabled=True, allow_user_view_error_requests=True)
MODEL = 'gemini-3.1-pro-preview'
METRICS = dict(requests=12, input_tokens=1200, output_tokens=800, cache_creation_tokens=150,
               cache_read_tokens=450, total_tokens=2600, cost=0.052, total_cost=0.052, actual_cost=0.026)
LOG = dict(id=42, user_id=23, group_id=1, api_key_id=1, api_key=dict(id=1, name='Demo'),
           group=dict(id=1, name='Gemini'), request_id='usage-demo', model=MODEL, request_type='stream', ip_address='192.0.2.42',
           duration_ms=1680, first_token_ms=213, billing_type=0, rate_multiplier=0.5, stream=True,
           input_cost=0.01, output_cost=0.02, cache_creation_cost=0.012, cache_read_cost=0.01,
           created_at='2026-12-14T11:03:00Z', inbound_endpoint='/v1/chat/completions', **METRICS)
ERROR = dict(id=27, model='demo-error-model', key_name='Demo', request_id='demo-request-uuid', client_ip='192.0.2.27', request_type=1,
             endpoint='/v1/chat/completions', status_code=429, category='rate_limit',
             created_at=LOG['created_at'], message='Request rate limit exceeded')
CLAIM = dict(usage_log_id=42, status='claimable', estimated_refund=0.01675, model=MODEL,
             actual_cost=0.026, created_at=LOG['created_at'], output_tokens=0, input_tokens=1200)


def paged(item):
    return dict(items=[item], total=1, page_size=20, page=1, pages=1)


DATA = {
    'auth/me': USER, 'subscriptions/active': [], 'keys': paged(LOG['api_key']), 'groups/available': [LOG['group']],
    'usage': paged(LOG), 'usage/errors': paged(ERROR), 'usage/errors/27': ERROR,
    'usage/empty-responses': paged(CLAIM),
    'usage/stats': dict(total_requests=12, total_actual_cost=0.026, total_cost=0.052, total_tokens=2600,
                        total_input_tokens=1200, total_output_tokens=800, average_duration_ms=1680,
                        total_cache_creation_tokens=150, total_cache_read_tokens=450, total_cache_tokens=600,
                        endpoints=[dict(endpoint='/v1/chat/completions', **METRICS)]),
    'usage/dashboard/models': dict(models=[dict(model=MODEL, **METRICS)]),
    'usage/dashboard/snapshot-v2': dict(groups=[dict(group_id=1, group_name='Gemini', **METRICS)],
                                        trend=[dict(date='2026-12-14', **METRICS)]),
}


def check(browser, args, width, theme):
    palette = {768: 'teal', 1024: 'coral', 1280: 'graphite'}.get(width, 'blue')
    context = browser.new_context(viewport=dict(width=width, height=850), has_touch=width < 1024,
                                  locale='zh-CN', color_scheme=theme, reduced_motion='reduce', service_workers='block')
    errors, requests = [], []
    empty_records = False
    long_records = False
    check_pages = False
    long_model = 'gemini-3.1-pro-preview-' + 'long-model-name-' * 6

    def respond(route):
        request = route.request
        url = urlsplit(request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        if request.method != 'GET':
            errors.append(f'Unexpected request {request.method} {url.path}')
            return route.abort()
        name = url.path.removeprefix('/api/v1/')
        if name in DATA:
            requests.append(name)
            if name in ('usage', 'usage/errors/27') and requests.count(name) == 1:
                return route.fulfill(status=503, json=dict(code=503, message='Unavailable'))
            if empty_records and name in ('usage', 'usage/errors', 'usage/empty-responses'):
                return route.fulfill(json=dict(code=0, data=dict(items=[], total=0, page=1, page_size=20, pages=0)))
            if check_pages and name == 'usage':
                return route.fulfill(json=dict(code=0, data={**paged(LOG), 'total': 123}))
            if long_records and name == 'usage':
                items = [dict(LOG, id=index, model=long_model,
                              api_key=dict(id=1, name='long-api-key-name-for-responsive-record-layout')) for index in (42, 43, 44)]
                items[1].update(request_type='sync', stream=False, first_token_ms=None,
                                ip_address='2001:0db8:1234:5678:9abc:def0:1234:5678')
                return route.fulfill(json=dict(code=0, data=dict(items=items, total=3, page=1, page_size=20, pages=1)))
            if name == 'usage/stats' and width == 320:
                endpoint = dict(DATA[name]['endpoints'][0])
                del endpoint['cost']
                return route.fulfill(json=dict(code=0, data=dict(DATA[name], endpoints=[endpoint])))
            return route.fulfill(json=dict(code=0, data=DATA[name]))
        return intercept(route, args.port, {**SETTINGS, 'subscription_enabled': not args.no_subscription})

    context.route('**/*', respond)
    context.add_init_script(f"""
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('passion-ui.appearance.v1', '{json.dumps(dict(palette=palette))}');
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', '{json.dumps(USER)}');
      localStorage.setItem('user_guide_23_user_v4_interactive', 'true');
    """)
    page = context.new_page()
    page.set_default_timeout(7000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/usage')
    root = page.locator('.user-usage-workspace')

    def check_pager():
        pager = root.locator('.p-pagination')
        expect(pager).to_be_visible()
        if width < 768:
            expect(pager.locator('.p-pager-summary')).to_be_visible()
            expect(pager.locator('.p-pager-readout')).to_be_visible()
            expect(pager.locator('[aria-current=page]:visible')).to_have_count(1)
            assert pager.locator('.p-pager-row').bounding_box()['height'] <= 45, (width, theme, pager.inner_text())
            assert pager.locator('button:visible').evaluate_all('''buttons => buttons.every(button =>
              button.offsetHeight >= 44 && button.offsetWidth >= 44 && getComputedStyle(button).borderTopWidth === '0px')''')
        else:
            expect(pager.locator('.p-pager-summary')).to_be_hidden()
            expect(pager.locator('.p-pager-full-range')).to_be_visible()
        return pager

    def snapshot(name, check_toolbar_clearance=True):
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'usage-{width}-{theme}-{name}.png')
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), name
        assert root.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), (name, width, root.evaluate(
            'el => [...el.querySelectorAll("*")].filter(e=>e.scrollWidth>e.clientWidth+1 && e.clientWidth).map(e=>[e.className, e.clientWidth, e.scrollWidth]).slice(0,8)'))
        if check_toolbar_clearance and name == 'overview' and page.evaluate('window.scrollY < 1'):
            workspace = page.locator('.user-usage-workspace')
            toggle = page.locator('[data-test="support-toolbar-toggle"]')
            expect(toggle).to_have_attribute('aria-expanded', 'false')
            before = workspace.bounding_box()
            toggle.click()
            expect(toggle).to_have_attribute('aria-expanded', 'true')
            after = workspace.bounding_box()
            assert (before['x'], before['width']) == (after['x'], after['width']), (width, before, after)
            toggle.click()
            expect(toggle).to_have_attribute('aria-expanded', 'false')

    try:
        records = root.locator('.usage-records-section')
        tabs = records.get_by_test_id('usage-record-tabs')
        tab_buttons = tabs.get_by_role('button')
        mobile_light = width < 768 and theme == 'light'
        tab_styles = tabs.evaluate('''(el, mobile) => {
          const rootStyle = getComputedStyle(el.closest('.user-usage-workspace'));
          const groupStyle = getComputedStyle(el);
          const target = mobile ? ' > span' : '';
          const active = getComputedStyle(el.querySelector('.tab-active' + target));
          const inactive = getComputedStyle(el.querySelector('.tab:not(.tab-active)' + target));
          return {
            groupSurface: groupStyle.backgroundColor,
            groupBorder: groupStyle.borderTopColor,
            activeBackground: active.backgroundColor,
            activeColor: active.color,
            activeBorder: mobile ? active.borderTopWidth : active.borderTopColor,
            inactiveBackground: inactive.backgroundColor,
            inactiveColor: inactive.color,
            activeWeight: active.fontWeight,
            activeFamily: active.fontFamily,
            pageFamily: rootStyle.fontFamily,
          };
        }''', width < 768)
        expected_group = light_color('surfaceMuted') if theme == 'light' else 'rgb(21, 21, 21)'
        expected_border = light_color('borderSubtle') if theme == 'light' else 'rgb(38, 38, 38)'
        expected_active = light_color('active') if theme == 'light' else 'rgb(38, 38, 38)'
        expected_text = light_color('text') if theme == 'light' else 'rgb(237, 237, 237)'
        expected_secondary = light_color('textSecondary') if theme == 'light' else 'rgb(164, 164, 164)'
        if width < 768:
            expect(tabs).to_have_css('height', '32px')
            expect(root.locator('.usage-range-bar .p-range')).to_have_css('background-color', 'rgba(0, 0, 0, 0)')
            for element in (root.locator('.date-picker-trigger'), root.locator('.usage-chart-toggle'),
                            records.locator('.p-filter-panel-toggle').first):
                expect(element).to_have_css('background-clip', 'content-box')
                expect(element).to_have_css('border-top-width', '0px')
            expect(tabs.locator('.tab-active')).to_have_css('background-color', 'rgba(0, 0, 0, 0)')
            expect(tabs.locator('.tab-active > span')).to_have_css('height', '22px')
            expect(tabs.locator('.tab-active > span')).to_have_css('font-size', '13px')
            if width < 360:
                assert root.locator('.usage-chart-toggle').evaluate('''el => {
                    const style = getComputedStyle(el);
                    const face = getComputedStyle(el, '::before');
                    return el.offsetWidth === 44 && face.width === face.height &&
                      parseFloat(style.paddingLeft) >= parseFloat(face.left);
                }'''), ('compact icon surface', width, theme)
        if mobile_light:
            expected_header = light_color('canvas')
            expect(page.locator('.app-header-shell')).to_have_css('background-color', expected_header)
            expect(page.locator('.app-header-shell')).to_have_css('height', '56px')
            expect(records).to_have_css('background-color', light_color('surface'))
            expect(root.locator('.date-picker-trigger')).to_have_css('border-color', light_color('inputBorder'))
            expect(root.locator('.usage-chart-toggle')).to_have_css('background-color', light_color('primary'))
            assert root.locator('.usage-range-bar button').evaluate_all('''buttons => buttons.every(button => {
              const r = button.getBoundingClientRect();
              return r.height >= 44 && [r.top + 1, r.bottom - 1].every(y =>
                document.elementFromPoint(r.left + r.width / 2, y)?.closest('button') === button);
            })'''), ('Toolbar touch area', width)
        assert tab_styles == {
            'groupSurface': light_color('surface') if mobile_light else expected_group,
            'groupBorder': expected_border,
            'activeBackground': expected_active,
            'activeColor': expected_text,
            'activeBorder': '0px' if width < 768 else expected_border,
            'inactiveBackground': 'rgba(0, 0, 0, 0)',
            'inactiveColor': expected_secondary,
            'activeWeight': '500',
            'activeFamily': tab_styles['pageFamily'],
            'pageFamily': tab_styles['pageFamily'],
        }, (width, theme, tab_styles)
        filters = records.locator('.p-filter-panel-toggle').first
        filter_content = records.locator('.p-filter-panel-content').first
        def check_toolbar():
            buttons = [filters, records.get_by_role('button', name='刷新', exact=True)]
            if width >= 768:
                buttons.append(tabs)
            centers = [box['y'] + box['height'] / 2 for box in (item.bounding_box() for item in buttons)]
            assert max(centers) - min(centers) <= 1, ('Misaligned record toolbar', width, theme, centers)
            if width < 768:
                inset = (9 if width < 360 else 17) if mobile_light else 0
                assert abs(tabs.bounding_box()['width'] + 2 * inset - records.bounding_box()['width']) <= 1, (width, theme)
                assert tabs.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), ('Clipped tab', width, theme)
                assert tab_buttons.evaluate_all('''buttons => buttons.every(button =>
                  button.offsetHeight >= 44 && button.scrollWidth <= button.clientWidth + 1)'''), (width, theme)
        check_toolbar()
        toggle = root.locator('.usage-chart-toggle')
        expect(toggle).to_be_visible(timeout=2000)
        expect(toggle).to_have_attribute('aria-expanded', 'false')
        expect(root.locator('.usage-analytics-content')).to_be_hidden()
        default_expanded = width >= 1024
        minimum_filter_target = 44 if width < 1024 else 36
        assert filters.bounding_box()['height'] >= minimum_filter_target, (width, filters.bounding_box())
        expect(filters).to_have_attribute('aria-expanded', str(default_expanded).lower())
        if default_expanded:
            expect(filter_content).to_be_visible()
            filter_box = records.locator('.usage-record-filter-panel').bounding_box()
            records_box = records.bounding_box()
            assert filter_box and records_box and filter_box['width'] >= records_box['width'] - 2, (
                'Filters should span the record workspace', width, filter_box, records_box)
            filter_columns = records.locator('.usage-filter-grid').first.evaluate(
                'el => getComputedStyle(el).gridTemplateColumns.split(" ").length')
            field_count = records.locator('.usage-filter-grid > div').count()
            assert field_count == (6 if args.no_subscription else 7), (width, theme, field_count)
            expected_filter_columns = 4 if filter_box['width'] >= 920 and not args.no_subscription else (3 if filter_box['width'] >= 700 else 2)
            assert filter_columns == expected_filter_columns, (
                'Desktop filters should use balanced column groups', width, filter_box, filter_columns)
            filter_rows = records.locator('.usage-filter-grid > div').evaluate_all('''fields => {
              const rows = new Map();
              for (const field of fields) {
                const y = Math.round(field.getBoundingClientRect().bottom);
                rows.set(y, (rows.get(y) || 0) + 1);
              }
              return [...rows.values()];
            }''')
            if expected_filter_columns == 4:
                expected_rows = [3, field_count - 3]
                model = records.locator('.usage-filter-model').bounding_box()
                assert model['width'] >= filter_box['width'] * 0.48, model
            elif expected_filter_columns == 3:
                expected_rows = [3, 3, 1] if field_count == 7 else [3, 3]
            else:
                expected_rows = [2, 1, 2, 2] if field_count == 7 else [2, 1, 2, 1]
            assert filter_rows == expected_rows, (width, filter_rows, expected_rows)
        else:
            expect(filter_content).to_be_hidden()
            snapshot('filters-collapsed')
            filters.click()
        expect(filter_content).to_be_visible()
        if width < 768:
            expect(filters).to_have_css('background-clip', 'content-box')
        selects = records.locator('.usage-filter-grid [role="combobox"]')
        if width < 1024:
            rows = records.locator('.usage-log-filters > div').evaluate_all('''fields => {
              const counts = new Map();
              for (const field of fields) {
                const y = Math.round(field.getBoundingClientRect().bottom);
                counts.set(y, (counts.get(y) || 0) + 1);
              }
              return [...counts.values()];
            }''')
            field_count = records.locator('.usage-log-filters > div').count()
            expected_rows = ([2, 1, 2, 2] if field_count == 7 else [2, 1, 2, 1]) if width >= 768 else (
                [1, 1, 1, 2, 2] if field_count == 7 else [1, 1, 1, 2, 1])
            assert rows == expected_rows, (width, theme, rows, expected_rows)
            for control in selects.all()[3:]:
                assert control.bounding_box()['height'] >= 44, (width, theme, control.bounding_box(), control.evaluate('el => el.outerHTML.slice(0, 450)'))
        focus_control = selects.nth(1)
        focus_control.focus()
        expected_focus = 'rgb(149, 149, 149)' if theme == 'light' else 'rgb(163, 163, 163)'
        focus_wrapper = focus_control.locator('xpath=..')
        expect(focus_wrapper).to_have_css('border-color', expected_focus)
        focus_style = focus_wrapper.evaluate('''el => ({
          borderColor: getComputedStyle(el).borderColor,
          boxShadow: getComputedStyle(el, innerWidth < 768 ? '::before' : null).boxShadow,
        })''')
        expected_shadow_color = 'rgba(0, 0, 0, 0.14)' if theme == 'light' else 'rgba(255, 255, 255, 0.18)'
        assert focus_style['borderColor'] == expected_focus, (theme, focus_style)
        assert focus_style['boxShadow'] == expected_shadow_color + ' 0px 0px 0px 3px', (theme, focus_style)
        expect(focus_control).to_have_css('box-shadow', 'none')
        expect(focus_control).to_have_css('outline-style', 'none')
        focus_control.evaluate('el => el.blur()')
        records.locator('.p-error-state button').click()
        expect(records.get_by_text(MODEL, exact=True).first).to_be_visible()
        expect(records.locator('.ip-geo-toolbar')).to_have_count(0)
        expect(records.locator('.ip-geo-cell button').first).to_be_visible()
        stats = root.get_by_test_id('usage-stats-grid')
        assert not any(name.startswith(('usage/stats', 'usage/dashboard/')) for name in requests), requests
        expect(stats).to_be_hidden()
        assert requests.count('usage') == 2
        expect(root).to_have_attribute('data-palette', palette)
        expect(page.locator('.app-header-page-title h1')).to_have_text('使用记录')
        expect(page.locator('.app-header-page-title h1')).to_be_visible()
        page.evaluate('window.scrollTo({ top: 0, behavior: "instant" })')
        page.wait_for_function('window.scrollY === 0')
        if not default_expanded:
            filters.click()
            expect(filter_content).to_be_hidden()
        surface_box = records.locator('.usage-records-surface').bounding_box()
        assert abs(surface_box['width'] + (2 if mobile_light else 0) - records.bounding_box()['width']) <= 1, (width, theme, surface_box)
        first_record_limit = 640 if width == 1024 else 580
        assert surface_box['y'] < first_record_limit, ('First record too low', width, theme, surface_box)
        if width in (320, 390):
            surface = records.locator('.usage-records-surface')
            expect(surface).to_be_visible()
            top = surface.bounding_box()['y']
            assert top <= (565 if width == 320 else 505), ('Mobile first record too low', width, theme, top)
        if width < 768:
            buttons = records.locator('.p-icon-button:visible, .usage-export:visible')
            sizes = buttons.evaluate_all('''buttons => buttons.map(button => {
              const icon = button.querySelector('svg').getBoundingClientRect();
              const { width, height } = button.getBoundingClientRect();
              return [button.getAttribute('aria-label'), width, height, icon.width, icon.height,
                      getComputedStyle(button).borderTopWidth];
            })''')
            assert len(sizes) >= 6, (width, theme, sizes)
            for label, w, h, iw, ih, border in sizes:
                assert w >= 44 and h >= 44 and iw == ih == 16 and border == '0px', (width, theme, label, sizes)
        check_pager()
        snapshot('overview')
        if not default_expanded:
            filters.click()
        date = root.locator('.date-picker-trigger')
        date.click()
        popup = page.locator('.passion-date-picker:is(.date-picker-dropdown, .date-picker-mobile-sheet)')
        expect(popup).to_have_attribute('data-palette', palette)
        expect(popup).to_have_attribute('data-theme', theme)
        popup.locator('.date-picker-preset').first.wait_for()
        snapshot('date', check_toolbar_clearance=False)
        popup.locator('.date-picker-preset').first.click()
        page.keyboard.press('Escape')
        expect(popup).to_have_count(0)
        expect(date).to_be_focused()
        assert requests.count('usage') == 2
        calendar = root.locator('.p-range-calendar-trigger')
        calendar.click()
        grid = popup.get_by_role('grid')
        expect(grid).to_be_visible()
        day = grid.locator('[data-date][tabindex="0"]')
        expect(day).to_be_focused()
        initial = day.get_attribute('data-date')
        page.keyboard.press('Shift+PageUp')
        assert int(day.get_attribute('data-date')[:4]) == int(initial[:4]) - 1
        page.keyboard.press('PageUp')
        page.keyboard.press('Enter')
        page.keyboard.press('ArrowLeft')
        page.keyboard.press('Enter')
        dates = popup.locator('input[type=date]').evaluate_all('els => els.map(el => el.value)')
        assert dates[0] < dates[1], dates
        snapshot('calendar', check_toolbar_clearance=False)
        bounds = popup.bounding_box()
        assert -1 <= bounds['x'] and bounds['x'] + bounds['width'] <= width + 1, bounds
        assert bounds['y'] >= -1 and bounds['y'] + bounds['height'] <= 851, bounds
        if width < 640:
            assert abs(bounds['y'] + bounds['height'] - 850) < 1 and bounds['width'] == width, bounds
        assert requests.count('usage') == 2
        with page.expect_request('**/api/v1/usage?*') as filtered:
            popup.locator('.date-picker-apply').click()
        assert f'start_date={dates[0]}' in filtered.value.url and f'end_date={dates[1]}' in filtered.value.url
        expect(popup).to_have_count(0)
        expect(calendar).to_be_focused()
        expect(records.get_by_text(MODEL, exact=True).first).to_be_visible()
        assert requests.count('usage') == 3
        assert selects.count() >= 6
        assert all(label and label != 'Select option' for label in selects.evaluate_all('els => els.map(e=>e.getAttribute("aria-label"))'))
        selects.nth(1).click()
        menu = page.locator('.p-options[data-open="true"]')
        expect(menu).to_have_count(1)
        expect(root).to_have_attribute('data-palette', palette)
        expect(root).to_have_attribute('data-theme', theme)
        snapshot('filter')
        page.keyboard.press('Escape')
        expect(menu).to_have_count(0)
        filters.click()
        expect(stats).to_be_hidden()
        toggle.click()
        expect(root.locator('.usage-analytics-content')).to_be_visible()
        expect(stats).to_be_visible()
        expect(stats).to_contain_text('0.0260')
        cache = stats.locator('.usage-cache-detail summary')
        if width in (320, 390):
            assert cache.bounding_box()['height'] >= 44, (width, theme, 'cache touch target')
        cache.click()
        expect(cache.locator('..').locator('dl')).to_be_visible()
        expect(cache.locator('..')).to_contain_text('450')
        expect(cache.locator('..')).to_contain_text('150')
        cache.click()
        snapshot('charts')
        rings = root.locator('.usage-analytics-content .usage-chart-ring')
        empty_analytics = root.get_by_test_id('usage-analytics-empty')
        if empty_analytics.is_visible():
            expect(rings).to_have_count(0)
            expect(empty_analytics).to_contain_text('暂无数据')
        else:
            expect(rings).to_have_count(3)
            assert rings.evaluate_all('''els => els.every(el => {
              const box = el.getBoundingClientRect();
              return Math.abs(box.width - 132) < 1 && Math.abs(box.height - 132) < 1;
            })'''), f'Inconsistent distribution chart at {width}/{theme}'
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), f'Page overflow at {width}/{theme}'
        toggle.click()
        expect(root.locator('.usage-analytics-content')).to_be_hidden()
        expect(stats).to_be_hidden()
        expect(root.locator('.usage-range-bar')).to_be_visible()
        expect(records).to_be_visible()
        trigger = records.get_by_test_id('usage-column-settings')
        trigger.click()
        menu_box = records.locator('#usage-column-menu').bounding_box()
        assert menu_box['x'] >= 0 and menu_box['x'] + menu_box['width'] <= width, menu_box
        page.keyboard.press('Tab')
        assert page.evaluate('document.activeElement.closest("#usage-column-menu") !== null')
        page.keyboard.press('Escape')
        expect(trigger).to_be_focused()
        records.evaluate('el => el.scrollIntoView({block: "start", behavior: "instant"})')
        rail = page.locator('.usage-dock .support-toolbar')
        expect(rail).to_be_visible()
        arrow = rail.locator('[data-test="support-toolbar-toggle"] svg').bounding_box()
        assert arrow and arrow['x'] + arrow['width'] <= width, (width, theme, arrow)
        assert abs(arrow['x'] + arrow['width'] / 2 - (rail.bounding_box()['x'] + width) / 2) <= 1, (width, theme, arrow)
        rail_box = rail.bounding_box()
        assert rail_box and rail_box['x'] < width and rail_box['y'] < 850, (width, theme, rail_box)
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), f'Dock caused page overflow at {width}/{theme}'
        if width >= 1024:
            table = records.locator('.passion-usage-table .table-wrapper')
            wrapped = table.locator('th > div > span:first-child, td.usage-model-cell > div > span, td.usage-key-cell > span, td.usage-group-cell > span').evaluate_all('''nodes => nodes.filter(node => {
              const range = document.createRange();
              range.selectNodeContents(node);
              return range.getBoundingClientRect().height > parseFloat(getComputedStyle(node).lineHeight) + 1;
            }).map(node => node.textContent)''')
            assert not wrapped, ('Short labels must not break across lines', width, theme, wrapped)
            if table.evaluate('el => el.scrollWidth > el.clientWidth + 1'):
                identity = table.locator('td.usage-model-cell').first
                left = identity.bounding_box()['x']
                table.evaluate('el => { el.scrollLeft = el.scrollWidth }')
                assert abs(identity.bounding_box()['x'] - left) < 1, ('Model is not pinned', width, theme)
                table.evaluate('el => { el.scrollLeft = 0 }')
        snapshot('records')
        for label, amount in [('Token 明细', '450'), ('费用明细', '$0.02600000')]:
            action = records.get_by_role('button', name=label, exact=True).first
            expect(action).to_have_css('border-width', '0px')
            if width < 1024:
                assert action.bounding_box()['height'] >= 44, (width, label, action.bounding_box())
                action.tap()
            else:
                action.hover()
                expect(action).to_have_css('box-shadow', 'none')
                expect(page.get_by_role('tooltip').filter(has_text=amount)).to_be_visible()
                action.press('Enter')
            breakdown = page.locator('.usage-breakdown-preview.is-pinned')
            expect(breakdown).to_contain_text(label)
            expect(breakdown).to_contain_text(amount)
            if width >= 1024:
                expected_focus = 'rgb(136, 136, 136)' if theme == 'light' else 'rgb(163, 163, 163)'
                expect(action).to_have_css('outline-style', 'solid')
                expect(action).to_have_css('outline-width', '2px')
                expect(action).to_have_css('outline-color', expected_focus)
            else:
                expect(action).to_have_css('outline-style', 'none')
            expect(action).to_have_css('box-shadow', 'none')
            expect(action).to_have_css('border-width', '0px')
            assert breakdown.evaluate('el => el.scrollWidth <= el.clientWidth + 1'), (width, label)
            snapshot('token-detail' if amount == '450' else 'cost-detail')
            page.keyboard.press('Escape')
            expect(breakdown).to_have_count(0)
            expect(action).to_be_focused()
        if width < 1024:
            cards = records.locator('.passion-usage-table .admin-record-content')
            expect(cards.locator('details')).to_have_count(0)
            for field in ('latency', 'billing_mode', 'reasoning_effort', 'endpoint', 'ip_address'):
                expect(cards.first.locator(f'[data-field="{field}"] .admin-record-value')).to_be_visible()
            expect(cards.first.locator('[data-field="endpoint"]')).to_contain_text('/v1/chat/completions')
            assert cards.first.evaluate('''card => {
              const box = selector => card.querySelector(selector).getBoundingClientRect();
              const ip = box('.usage-record-ip > span');
              const action = box('.ip-geo-cell button');
              const aligned = ['output-token-count', 'usage-primary-charge'].every(id => {
                const value = card.querySelector(`[data-testid="${id}"]`);
                return Math.abs(value.getBoundingClientRect().right - value.closest('.admin-record-value').getBoundingClientRect().right) <= 1;
              });
              const timings = Array.from(card.querySelectorAll('.usage-latency-values > span:nth-child(even)'),
                node => node.getBoundingClientRect().top);
              return aligned && timings.length === 3 && Math.max(...timings) - Math.min(...timings) <= 1 &&
                ip.right <= action.left && Math.abs(ip.top + ip.height / 2 - action.top - action.height / 2) <= 1;
            }'''), ('Misaligned mobile record', width, theme)
            if width >= 768:
                left = cards.first.locator('[data-field="group"]').bounding_box()
                right = cards.first.locator('[data-field="tokens"]').bounding_box()
                assert right['x'] - left['x'] - left['width'] >= 24, (width, theme, left, right)
                assert abs(left['y'] + left['height'] / 2 - right['y'] - right['height'] / 2) <= 1, (width, theme, left, right)
            cards.first.evaluate('el => el.scrollIntoView({block: "center", behavior: "instant"})')
            snapshot('record-detail')
        tab_buttons.nth(1).click()
        error_table = records.locator('.passion-error-table')
        expect(error_table).to_be_visible()
        expect(error_table.locator('.ip-geo-toolbar')).to_have_count(0)
        check_pager()
        if width < 1440:
            assert error_table.bounding_box()['width'] >= records.bounding_box()['width'] - 2, (width, theme)
        else:
            assert error_table.bounding_box()['width'] >= 600, (width, theme, error_table.bounding_box())
        error_filter_toggle = records.locator('.p-filter-panel-toggle').first
        if error_filter_toggle.get_attribute('aria-expanded') == 'false':
            error_filter_toggle.click()
        error_model = records.locator('.usage-filter-grid [role="combobox"]').nth(1)
        error_model.click()
        error_model.fill('custom-error-model')
        custom_option = records.get_by_role('option').filter(has_text='custom-error-model')
        expect(custom_option).to_contain_text('使用此模型')
        error_model.evaluate('el => el.scrollIntoView({block: "center", behavior: "instant"})')
        snapshot('error-filter-custom')
        page.keyboard.press('Enter')
        expect(error_model).to_have_value('custom-error-model')
        check_toolbar()
        records.get_by_role('button', name='清除模型筛选').click()
        expect(error_model).to_have_value('')
        records.get_by_text('demo-error-model', exact=True).first.click()
        dialog = page.locator('dialog[open].usage-error-detail')
        dialog.locator('.p-error-state button').click()
        expect(dialog).to_contain_text(ERROR['request_id'])
        snapshot('error')
        page.keyboard.press('Escape')
        expect(dialog).to_have_count(0)
        tab_buttons.nth(2).click()
        claims = records.get_by_test_id('empty-response-mobile-list' if width < 1024 else 'empty-response-table-scroll')
        other_layout = records.get_by_test_id('empty-response-table-scroll' if width < 1024 else 'empty-response-mobile-list')
        expect(claims).to_be_visible()
        expect(other_layout).to_be_hidden()
        expect(claims).not_to_contain_text('reasonCode.undefined')
        expect(claims).to_contain_text('0.016750')
        expect(records.locator('.p-filter-panel-actions')).to_have_count(0)
        heading = records.locator('.usage-claim-heading')
        refresh = heading.get_by_role('button', name='刷新', exact=True)
        title_box = heading.locator('h3').bounding_box()
        button_box = refresh.bounding_box()
        assert button_box['x'] >= title_box['x'] + title_box['width'], (width, theme, button_box, title_box)
        assert button_box['y'] <= title_box['y'] + title_box['height'], (width, theme, button_box, title_box)
        if width < 768:
            assert min(button_box['width'], button_box['height']) >= 44, button_box
        expect(records.locator('.usage-claim-rules dt')).to_have_count(4)
        before_refresh = len(requests)
        with page.expect_response('**/usage/empty-responses?*'):
            refresh.click()
        assert [r for r in requests[before_refresh:] if r.startswith('usage')] == ['usage/empty-responses'], requests
        expect(claims).to_be_visible()
        heading.scroll_into_view_if_needed()
        snapshot('claim-rules')
        check_pager()
        claims.evaluate('el => el.scrollIntoView({block: "center"})')
        snapshot('claims')
        expect(filters).to_have_count(0)
        long_records = True
        tab_buttons.nth(0).click()
        records.get_by_role('button', name='刷新', exact=True).click()
        expect(records.get_by_text(long_model, exact=True)).to_have_count(3)
        expect(records.get_by_text(long_model, exact=True).first).to_be_visible()
        badge_styles = records.get_by_test_id('request-type-badge').evaluate_all('''badges => badges.map(badge => [
          badge.dataset.kind, getComputedStyle(badge).backgroundColor, getComputedStyle(badge).color,
          badge.querySelector('svg path')?.getAttribute('d')
        ])''')
        stream, sync = badge_styles[:2]
        assert stream[0] == 'stream' and sync[0] == 'sync', badge_styles
        assert all(stream[i] and sync[i] and stream[i] != sync[i] for i in (1, 2, 3)), badge_styles
        assert 'rgba(0, 0, 0, 0)' not in (stream[1], sync[1]), badge_styles
        records.get_by_text(long_model, exact=True).first.evaluate('el => el.scrollIntoView({block: "center", behavior: "instant"})')
        if width < 1024:
            badge = records.get_by_test_id('request-type-badge').first
            assert badge.bounding_box()['height'] <= 24, ('Request type must stay on one line', width, theme)
            assert records.locator('.admin-record-content').evaluate_all('els => els.every(el => el.scrollWidth <= el.clientWidth + 1)'), ('Overflowing record', width, theme)
        else:
            table = records.locator('.table-wrapper')
            model_cell = table.locator('tbody tr').first.locator('td').first
            assert 144 <= model_cell.bounding_box()['width'] <= 224, (width, 'sticky model', model_cell.bounding_box())
            assert model_cell.bounding_box()['height'] < 180, (width, 'long model row height', model_cell.bounding_box())
            charge = table.get_by_test_id('usage-primary-charge').first
            assert charge.bounding_box()['x'] + charge.bounding_box()['width'] <= table.bounding_box()['x'] + table.bounding_box()['width'], (
                width, 'charge off screen', charge.bounding_box(), table.bounding_box())
            # The sticky cell's shadow deliberately extends past the column edge.
            assert model_cell.locator(':scope > div').evaluate('e => e.scrollWidth <= e.clientWidth + 1'), (width, 'clipped model')
        snapshot('long-records')
        if width < 768:
            check_pages = True
            page.reload()
            pager = check_pager()
            expect(pager.locator('.p-pager-summary')).to_have_text('共 123 条')
            forward = pager.get_by_role('button', name='下一页')
            back = pager.get_by_role('button', name='上一页')
            expect(back).to_be_disabled()
            before = requests.count('usage')
            forward.tap()
            expect(pager.locator('.p-pager-readout')).to_have_text('2 / 7')
            expect(back).to_be_enabled()
            snapshot('pagination')
            pager.get_by_role('combobox').tap()
            pager.get_by_role('option', name='50', exact=True).tap()
            expect(pager.locator('.p-pager-readout')).to_have_text('1 / 3')
            expect(back).to_be_disabled()
            expect(records.get_by_text(MODEL, exact=True).first).to_be_visible()
            assert requests.count('usage') == before + 2, (width, theme, requests)
            check_pages = False
        empty_records = True
        page.reload()
        empty = records.locator('.p-empty')
        expect(empty).to_be_visible()
        expect(records.locator('.usage-record-pagination')).to_have_count(0)
        snapshot('empty')
        empty_height = records.locator('.admin-table-empty').bounding_box()['height']
        if mobile_light:
            expect(empty.locator('.p-icon')).to_have_css('width', '32px')
            expect(empty.locator('strong')).to_have_css('color', expected_secondary)
            assert empty_height >= 144, (width, theme, empty_height)
        assert empty_height < 150, (width, theme, empty_height, empty.evaluate('''el => {
          const nodes = [];
          for (let node = el; node && !node.matches('.usage-records-surface'); node = node.parentElement) {
            const style = getComputedStyle(node);
            nodes.push({ className: node.className, height: node.getBoundingClientRect().height,
              minHeight: style.minHeight, padding: style.padding });
          }
          return nodes;
        }'''))
        tab_buttons.nth(1).click()
        expect(error_table.locator('.p-empty')).to_be_visible()
        tab_buttons.nth(2).click()
        expect(records.locator('.usage-empty-response-panel .p-empty')).to_be_visible()
        assert not errors, errors
    except Exception:
        print(requests, errors, page.locator('body').inner_text()[-1200:], page.locator('.user-usage-workspace h1').evaluate('''el => {
          const bounds = el.getBoundingClientRect()
          const parents = []
          for (let node = el.parentElement; node; node = node.parentElement) {
            const style = getComputedStyle(node)
            if (node.scrollHeight > node.clientHeight + 1 || /auto|scroll/.test(style.overflowY)) {
              parents.push({ className: node.className, top: node.getBoundingClientRect().top, scrollTop: node.scrollTop, clientHeight: node.clientHeight, scrollHeight: node.scrollHeight, overflowY: style.overflowY })
            }
          }
          return { text: el.innerText, bounds: { top: bounds.top, bottom: bounds.bottom, left: bounds.left }, scrollY, parents }
        }'''))
        raise
    finally:
        context.close()
    print(f'usage {width} {theme} {palette} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1280, 1440, 1920])
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--no-subscription', action='store_true')
    options = parser.parse_args()
    if options.screenshots:
        options.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        chrome = playwright.chromium.launch(executable_path='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
        for size in options.widths:
            for mode in ('light', 'dark'):
                check(chrome, options, size, mode)
        chrome.close()
