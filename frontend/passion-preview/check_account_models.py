"""Check account model selection and bulk mapping with isolated synthetic data."""
import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright
from check_admin import ACCOUNTS, ADMIN, mock_api
from check_account_menu import READ_POSTS
from check_account_basics import assert_neutral_focus
from check_operations import MOCKS
from check_public import intercept


def check(browser, args, width, theme, language):
    context = browser.new_context(viewport=dict(width=width, height=760 if width < 768 else 900),
                                  has_touch=width < 1024, locale=language, service_workers='block',
                                  reduced_motion='reduce' if theme == 'light' else 'no-preference')
    errors, writes, syncs = [], [], []
    fixture = dict(ACCOUNTS[0], id=101, name='Model selection fixture', platform='openai', type='apikey',
                   group_ids=[], groups=[], extra={}, credentials_status=dict(has_api_key=True),
                   credentials=dict(base_url='https://saved.example.invalid/v1',
                                    model_mapping={'saved-private-model': 'saved-private-model',
                                                   'client/old-name': 'provider/real-model-preview'}))

    def respond(route):
        request, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        path = url.path.removeprefix('/api/v1')
        if request.method == 'POST' and path in ('/admin/accounts/101/models/sync-upstream',
                                                  '/admin/accounts/models/sync-upstream-preview'):
            syncs.append(path)
            return route.fulfill(json=dict(code=0, data=dict(models=['synced-private-model'], warnings=[])))
        if request.method != 'GET' and not (request.method == 'POST' and path in READ_POSTS):
            writes.append((request.method, path))
            return route.abort()
        if url.path.startswith('/api/'):
            if path == '/admin/accounts/antigravity/default-model-mapping':
                return route.fulfill(json=dict(code=0, data={'gemini-fixture': 'gemini-fixture'}))
            if path == '/admin/accounts':
                return route.fulfill(json=dict(code=0, data=dict(items=[fixture], total=1, page=1, page_size=20, pages=1)))
            if path == '/admin/accounts/101':
                return route.fulfill(json=dict(code=0, data=fixture))
            return mock_api(route, args.port)
        if request.resource_type == 'document':
            return intercept(route, args.port, MOCKS['/settings/public'])
        return route.continue_()

    context.route('**/*', respond)
    context.add_init_script(f"""
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', JSON.stringify({json.dumps(ADMIN)}));
      localStorage.setItem('theme', '{theme}');
      localStorage.setItem('locale', '{language}');
      localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
      Object.defineProperty(navigator, 'clipboard', {{value: {{writeText: async text => window.fixtureCopy = text}}}});
    """)
    page = context.new_page()
    page.set_default_timeout(8000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/admin/accounts')
    rows = page.locator('[data-mobile-table-row]' if width < 1024 else 'tbody tr[data-row-id]')
    expect(rows).to_have_count(1, timeout=15000)

    def geometry(region):
        assert region.evaluate('el => el.scrollWidth <= el.clientWidth + 1')
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
        assert 'admin.accounts.' not in region.inner_text()

    def wait_for_toasts():
        page.mouse.move(0, 0)
        expect(page.locator('.p-toast:visible')).to_have_count(0, timeout=20000)

    def choose_mode(panel, value):
        radio = panel.locator(f'.account-model-mode input[value="{value}"]')
        panel.locator(f'.account-model-mode label:has(input[value="{value}"])').click()
        expect(radio).to_be_checked()

    def exercise_editor(panel, mode):
        group = panel.locator('.account-model-mode')
        expect(group).to_have_attribute('role', 'radiogroup')
        choose_mode(panel, 'mapping')
        add = panel.get_by_role('button', name='添加映射' if language == 'zh' else 'Add Mapping', exact=True).and_(
            page.locator('button:not([data-testid="compact-mapping-add"]):not([data-testid="bulk-edit-openai-compact-model-mapping-add"])'))
        add.click()
        add.click()
        rows = panel.locator('.model-mapping-row')
        count = rows.count()
        last = rows.last
        inputs = last.locator('input')
        draft = ' client/' + 'long-model-' * 10 + '<raw> '
        inputs.nth(0).fill(draft)
        last_id = inputs.nth(0).get_attribute('id')
        inputs.nth(1).fill('provider/kept-target')
        assert_neutral_focus(inputs.nth(1))
        for row in rows.all():
            geometry(row)
            for field in row.locator('input').all():
                assert field.evaluate('el => el.labels.length === 1')
                if width < 1024:
                    assert field.evaluate('el => parseFloat(getComputedStyle(el).fontSize) >= 16')
            button = row.get_by_role('button')
            bounds = button.bounding_box()
            assert bounds and bounds['width'] >= 44 and bounds['height'] >= 44, bounds
            assert button.get_attribute('aria-label')
        rows.first.get_by_role('button').click()
        expect(rows).to_have_count(count - 1)
        expect(rows.last.locator('input').nth(0)).to_have_value(draft)
        assert rows.last.locator('input').nth(0).get_attribute('id') == last_id
        mapping_radio = group.locator('input[value="mapping"]')
        mapping_radio.focus()
        mapping_radio.press('ArrowLeft')
        expect(group.locator('input[value="whitelist"]')).to_be_checked()
        group.locator('input[value="whitelist"]').press('ArrowRight')
        expect(group.locator('input[value="mapping"]')).to_be_checked()
        expected_focus = group.evaluate('''el => {
          const probe = document.createElement('span');
          probe.style.color = 'var(--p-color-input-focus)';
          el.append(probe);
          const color = getComputedStyle(probe).color;
          probe.remove();
          return color;
        }''')
        expect(group.locator('input[value="mapping"] + span')).to_have_css('outline-color', expected_focus)
        expect(rows.last.locator('input').nth(0)).to_have_value(draft)
        expect(rows.last.locator('input').nth(1)).to_have_value('provider/kept-target')
        wait_for_toasts()
        rows.last.scroll_into_view_if_needed()
        page.screenshot(path=args.screenshots / f'model-editor-{mode}-{width}-{theme}-{language}.png', animations='disabled')

    def exercise_compact(panel, mode):
        region = panel.locator('#bulk-edit-openai-compact-model-mapping' if mode == 'bulk'
                               else f'[data-testid="{mode}-compact-settings"]')
        if mode == 'bulk':
            selector = panel.get_by_test_id('bulk-edit-openai-compact-mode-select')
            expect(selector).to_be_disabled()
            panel.locator('#bulk-edit-openai-compact-mode-enabled').check()
            panel.locator('#bulk-edit-openai-compact-model-mapping-enabled').check()
            add = region.get_by_test_id('bulk-edit-openai-compact-model-mapping-add')
        else:
            selector = region.get_by_role('combobox')
            add = region.get_by_test_id('compact-mapping-add')
        selector.scroll_into_view_if_needed()
        selector.press('ArrowDown')
        options = page.locator('.p-options[data-open="true"]')
        expect(options).to_be_visible()
        geometry(options)
        selector.press('End')
        selector.press('Enter')
        expect(selector).to_be_focused()
        expect(options).to_be_hidden()
        add.click()
        add.click()
        mapping_rows = region.locator('.model-mapping-row')
        last = mapping_rows.last
        last.locator('input').nth(0).fill('compact/' + 'long-model-' * 10)
        last.locator('input').nth(1).fill('provider/compact-model')
        field_id = last.locator('input').nth(0).get_attribute('id')
        count = mapping_rows.count()
        mapping_rows.first.get_by_role('button').click()
        expect(mapping_rows).to_have_count(count - 1)
        assert mapping_rows.last.locator('input').nth(0).get_attribute('id') == field_id
        for row in mapping_rows.all():
            geometry(row)
            for field in row.locator('input').all():
                assert field.evaluate('el => el.labels.length === 1')
            bounds = row.get_by_role('button').bounding_box()
            assert bounds['width'] >= 44 and bounds['height'] >= 44, bounds
        if mode == 'bulk':
            panel.locator('#bulk-edit-openai-compact-model-mapping-enabled').uncheck()
            expect(last.locator('input').first).to_be_disabled()
            expect(add).to_be_disabled()
            panel.locator('#bulk-edit-openai-compact-model-mapping-enabled').check()
            expect(last.locator('input').nth(1)).to_have_value('provider/compact-model')
        wait_for_toasts()
        last.scroll_into_view_if_needed()
        page.screenshot(path=args.screenshots / f'model-compact-{mode}-{width}-{theme}-{language}.png', animations='disabled')

    def exercise_antigravity(panel, mode):
        add = panel.get_by_role('button', name='添加映射' if language == 'zh' else 'Add Mapping', exact=True)
        add.click()
        row = panel.locator('.model-mapping-row').last
        inputs = row.locator('input')
        inputs.nth(0).fill('invalid*middle')
        inputs.nth(1).fill('invalid*target')
        expect(row.get_by_role('alert')).to_have_count(2)
        for field in inputs.all():
            expect(field).to_have_attribute('aria-invalid', 'true')
            expect(page.locator(f'#{field.get_attribute("aria-describedby")}')).to_be_visible()
            assert field.evaluate('el => el.labels.length === 1')
        geometry(row)
        if width >= 640:
            assert abs(inputs.nth(0).bounding_box()['y'] - inputs.nth(1).bounding_box()['y']) < 1
        wait_for_toasts()
        row.scroll_into_view_if_needed()
        page.screenshot(path=args.screenshots / f'model-antigravity-error-{mode}-{width}-{theme}-{language}.png', animations='disabled')
        inputs.nth(0).fill('client*')
        inputs.nth(1).fill('provider')
        expect(row.get_by_role('alert')).to_have_count(0)
        expect(inputs.nth(0)).to_have_attribute('aria-invalid', 'false')
        assert_neutral_focus(inputs.nth(1))

    def exercise(panel, mode):
        selector = panel.locator('.account-model-selection')
        expect(selector).to_be_visible()
        trigger = selector.get_by_test_id('model-picker-trigger')
        trigger.scroll_into_view_if_needed()
        trigger.press('ArrowDown')
        picker = page.locator('.model-picker-panel[data-open="true"]')
        expect(picker).to_be_visible()
        search = picker.locator('input[type="search"]')
        expect(search).to_be_focused()
        expect(picker).to_have_attribute('id', trigger.get_attribute('aria-controls'))
        bounds = picker.bounding_box()
        assert bounds and bounds['x'] >= 0 and bounds['y'] >= 0, bounds
        assert bounds['x'] + bounds['width'] <= width + 1, bounds
        assert bounds['y'] + bounds['height'] <= page.viewport_size['height'] + 1, bounds
        search.fill('gpt-5.6-sol')
        search.press('ArrowDown')
        checkbox = picker.get_by_role('checkbox', name='gpt-5.6-sol', exact=True)
        expect(checkbox).to_be_focused()
        was_checked = checkbox.is_checked()
        checkbox.press('ArrowRight')
        copy = picker.get_by_test_id('copy-model-id').first
        expect(copy).to_be_focused()
        copy.press('Enter')
        assert checkbox.is_checked() == was_checked
        assert page.evaluate('window.fixtureCopy') == 'gpt-5.6-sol'
        copy.press('ArrowLeft')
        if was_checked:
            checkbox.press('Space')
            expect(checkbox).not_to_be_checked()
        checkbox.press('Space')
        expect(checkbox).to_be_checked()
        expect(picker).to_be_visible()
        geometry(picker)
        if width < 1024:
            assert search.evaluate('el => parseFloat(getComputedStyle(el).fontSize) >= 16')
            assert checkbox.evaluate('el => el.closest("label").getBoundingClientRect().height >= 44')
        page.screenshot(path=args.screenshots / f'model-picker-{mode}-{width}-{theme}-{language}.png', animations='disabled')
        search.fill('no-such-model-fixture')
        expect(picker.get_by_role('checkbox')).to_have_count(0)
        expect(picker.get_by_role('status')).to_be_visible()
        search.press('Escape')
        expect(picker).to_be_hidden()
        expect(selector.locator('.model-picker-panel')).to_be_hidden()
        expect(trigger).to_be_focused()
        expect(panel).to_be_visible()
        custom = selector.locator('.model-custom-field input')
        assert custom.evaluate('el => el.labels.length === 1')
        custom_name = '<script>untrusted</script>' + 'long-private-model-' * 10
        custom.fill(custom_name)
        assert_neutral_focus(custom)
        selector.locator('.model-custom-field button').click()
        selected = selector.locator('.model-selected-list')
        expect(selected).to_contain_text(custom_name)
        expect(selected.locator('script')).to_have_count(0)
        geometry(selected)
        selector.get_by_test_id('sync-upstream-models').click()
        expect(selected).to_contain_text('synced-private-model')
        expect(selected).to_contain_text(custom_name)
        expect(selector.locator('.model-picker-panel')).to_be_hidden()
        wait_for_toasts()
        selected.scroll_into_view_if_needed()
        page.screenshot(path=args.screenshots / f'model-selected-{mode}-{width}-{theme}-{language}.png', animations='disabled')
        selected.locator('li').filter(has=page.get_by_text(custom_name, exact=True)).get_by_role('button').click()
        expect(selected).not_to_contain_text(custom_name)
        custom.fill('provider/real-model-preview')
        selector.locator('.model-custom-field button').click()

        choose_mode(panel, 'mapping')
        actions = panel.locator('.model-mapping-bulk-actions')
        expect(actions).to_be_visible()
        prefix = actions.get_by_test_id('model-mapping-prefix')
        prefix.fill('invalid*')
        expect(prefix).to_have_attribute('aria-invalid', 'true')
        expect(actions.get_by_role('alert')).to_be_visible()
        expect(actions.get_by_test_id('generate-mappings')).to_be_disabled()
        prefix.fill('client/')
        assert_neutral_focus(prefix)
        actions.get_by_test_id('generate-mappings').click()
        actions.get_by_test_id('remove-upstream-prefix').fill('provider/')
        actions.get_by_test_id('remove-upstream-suffix').fill('-preview')
        preview = actions.get_by_test_id('cleanup-preview')
        expect(preview.get_by_role('status')).to_be_visible()
        expect(preview.locator('del').first).to_be_visible()
        for field in actions.locator('input').all():
            assert field.evaluate('el => el.labels.length === 1')
            if width < 1024:
                assert field.evaluate('el => parseFloat(getComputedStyle(el).fontSize) >= 16')
        geometry(actions)
        wait_for_toasts()
        actions.get_by_test_id('cleanup-mapping-targets').scroll_into_view_if_needed()
        page.screenshot(path=args.screenshots / f'model-mapping-{mode}-{width}-{theme}-{language}.png', animations='disabled')
        actions.get_by_test_id('cleanup-mapping-targets').click()
        exercise_editor(panel, mode)
        choose_mode(panel, 'whitelist')
        expect(selector.locator('.model-selected-list')).to_contain_text('synced-private-model')

    opener = page.locator('.account-create-action')
    opener.click()
    panel = page.get_by_role('dialog').filter(has=page.locator('#create-account-form'))
    name = panel.locator('[data-tour="account-form-name"]')
    name.fill('Model draft')
    platform_picker = panel.locator('[data-tour="account-form-platform"]')
    platform_picker.get_by_role('combobox').fill('OpenAI')
    platform_picker.get_by_role('option', name='OpenAI', exact=True).click()
    panel.locator('[data-tour="account-form-type"] input[value="apikey"]').check()
    panel.get_by_test_id('create-api-credentials').locator('input[type="password"]').first.fill('synthetic-secret')
    exercise(panel, 'create')
    exercise_compact(panel, 'create')
    expect(name).to_have_value('Model draft')
    platform_picker.get_by_role('combobox').fill('Antigravity')
    platform_picker.get_by_role('option', name='Antigravity', exact=True).click()
    exercise_antigravity(panel, 'create')
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()
    expect(opener).to_be_focused()
    edit = rows.first.get_by_role('button', name='编辑' if language == 'zh' else 'Edit', exact=True)
    edit.click()
    panel = page.get_by_role('dialog').filter(has=page.locator('#edit-account-form'))
    expect(panel.locator('.model-selected-list')).to_contain_text('saved-private-model')
    exercise(panel, 'edit')
    exercise_compact(panel, 'edit')
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()
    expect(edit).to_be_focused()
    rows.first.get_by_role('checkbox').check()
    bulk = page.locator('.account-bulk-bar').get_by_role('button', name='批量编辑账号' if language == 'zh' else 'Bulk Edit', exact=True)
    bulk.click()
    panel = page.get_by_role('dialog').filter(has=page.locator('#bulk-edit-account-form'))
    expect(panel.locator('.account-model-mode input[value="mapping"]')).to_be_disabled()
    enabled = panel.locator('#bulk-edit-model-restriction-enabled')
    enabled.check()
    exercise_editor(panel, 'bulk')
    enabled.uncheck()
    expect(panel.locator('.model-mapping-row input').first).to_be_disabled()
    enabled.check()
    expect(panel.locator('.model-mapping-row input').first).to_be_enabled()
    exercise_compact(panel, 'bulk')
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()
    expect(bulk).to_be_focused()
    fixture.update(platform='antigravity', type='oauth', credentials={
        'model_mapping': {'client-saved': 'provider-saved'}, 'antigravity_project_id': 'synthetic-project'})
    page.reload()
    rows = page.locator('[data-mobile-table-row]' if width < 1024 else 'tbody tr[data-row-id]')
    rows.first.get_by_role('button', name='编辑' if language == 'zh' else 'Edit', exact=True).click()
    panel = page.get_by_role('dialog').filter(has=page.locator('#edit-account-form'))
    exercise_antigravity(panel, 'edit')
    page.keyboard.press('Escape')
    assert not errors, errors
    assert not writes, writes
    assert syncs == ['/admin/accounts/models/sync-upstream-preview', '/admin/accounts/101/models/sync-upstream'], syncs
    context.close()
    print(f'Account models {width} {theme} {language} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path, required=True)
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1280, 1440])
    parser.add_argument('--themes', nargs='+', default=['light', 'dark'])
    parser.add_argument('--languages', nargs='+', default=['zh', 'en'])
    args = parser.parse_args()
    args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(channel='chrome')
        for width in args.widths:
            for theme in args.themes:
                for language in args.languages:
                    check(browser, args, width, theme, language)
        browser.close()
