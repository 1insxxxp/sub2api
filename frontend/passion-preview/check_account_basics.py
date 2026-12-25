"""Check shared account fields and cache choices with synthetic read-only fixtures."""
import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright
from check_admin import ACCOUNTS, ADMIN, mock_api
from check_account_menu import READ_POSTS
from check_operations import MOCKS
from check_public import intercept


def assert_neutral_focus(control):
    box = control.locator('xpath=..') if control.evaluate(
        "el => el.parentElement.classList.contains('p-input')") else control
    expected = box.evaluate('''el => {
      const probe = document.createElement('span');
      probe.style.color = 'var(--p-color-input-focus)';
      el.parentElement.append(probe);
      const expected = getComputedStyle(probe).color;
      probe.remove();
      return expected;
    }''')
    expect(control).to_be_focused()
    expect(box).to_have_css('border-color', expected)
    for target in (box, control):
        expect(target).to_have_css('outline-style', 'none')
        expect(target).to_have_css('box-shadow', 'none')


def check(browser, args, width, theme, kind):
    ctx = browser.new_context(viewport=dict(width=width, height=720 if width < 768 else 900),
                              has_touch=width < 1024, locale='zh-CN', service_workers='block',
                              reduced_motion='reduce' if theme == 'light' else 'no-preference')
    errors = []
    account = {**ACCOUNTS[1], 'credentials': dict(api_key='fixture-only', base_url='https://example.invalid'),
               'notes': 'Saved synthetic note', 'extra': dict(anthropic_default_cache_ttl='1h', keep=True)}

    def respond(route):
        req, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        path = url.path.removeprefix('/api/v1')
        if req.method != 'GET' and not (req.method == 'POST' and path in READ_POSTS):
            errors.append((req.method, path))
            return route.abort()
        if url.path.startswith('/api/') and path == '/admin/accounts/2':
            return route.fulfill(json=dict(code=0, data=account))
        if url.path.startswith('/api/') and path == '/admin/accounts':
            rows = [ACCOUNTS[0], account, ACCOUNTS[2]]
            return route.fulfill(json=dict(code=0, data=dict(items=rows, total=3, page=1, page_size=20, pages=1)))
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
    page.set_default_timeout(8000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/admin/accounts')
    rows = page.locator('[data-mobile-table-row]' if width < 1024 else 'tbody tr[data-row-id]')
    expect(rows).to_have_count(3, timeout=15000)
    if kind == 'create':
        opener = page.locator('.account-create-action')
        opener.click()
        panel = page.get_by_role('dialog').filter(has=page.locator('#create-account-form'))
        panel.get_by_role('button', name='Claude Console', exact=False).click()
    else:
        opener = rows.nth(1).get_by_role('button', name='编辑', exact=True)
        opener.click()
        panel = page.get_by_role('dialog', name='编辑账号', exact=True)
    basics = panel.locator('.account-basic-fields')
    name, notes = basics.locator('input'), basics.locator('textarea')
    expect(name).to_be_visible()
    expect(name).to_have_attribute('required', '')
    if kind == 'edit':
        expect(name).to_have_value(account['name'])
        expect(notes).to_have_value(account['notes'])
    name_label = basics.locator(f'label[for="{name.get_attribute("id")}"]')
    name_label.click()
    expect(name).to_be_focused()
    name.fill('Synthetic-' + 'long-account-' * 12)
    assert_neutral_focus(name)
    note_value = '<img src=x onerror=alert(1)>\nSynthetic note ' + 'long-note-' * 50
    notes.fill(note_value)
    assert_neutral_focus(notes)
    expect(basics.locator('img')).to_have_count(0)
    assert notes.get_attribute('aria-describedby')
    assert basics.evaluate('el => el.scrollWidth <= el.clientWidth + 1')
    page.screenshot(path=args.screenshots / f'account-{kind}-basics-{width}-{theme}.png', animations='disabled')

    group = panel.get_by_role('radiogroup', name='默认缓存时长', exact=True)
    choices = group.get_by_role('radio')
    expect(choices).to_have_count(3)
    expect(choices.nth(2 if kind == 'edit' else 0)).to_be_checked()
    five = group.get_by_role('radio', name='5 分钟', exact=True)
    five.check()
    five.press('ArrowRight')
    expect(choices.nth(2)).to_be_checked()
    expect(choices.nth(2)).to_be_focused()
    choices.nth(2).press('ArrowRight')
    expect(choices.nth(0)).to_be_checked()
    choices.nth(0).press('ArrowLeft')
    expect(choices.nth(2)).to_be_checked()
    choices.nth(2).press('Tab')
    assert group.evaluate('el => !el.contains(document.activeElement)')
    expect(group.locator('input[tabindex="0"]')).to_have_count(1)
    for row in group.locator('.p-radio-option').all():
        box = row.bounding_box()
        assert box and box['height'] >= 44, box
    assert group.locator('.p-radio-options').evaluate('el => getComputedStyle(el).flexDirection') == ('column' if width < 640 else 'row')
    assert group.evaluate('el => el.scrollWidth <= el.clientWidth + 1')
    group.scroll_into_view_if_needed()
    page.screenshot(path=args.screenshots / f'account-{kind}-cache-{width}-{theme}.png', animations='disabled')
    expect(name).to_have_value('Synthetic-' + 'long-account-' * 12)
    expect(notes).to_have_value(note_value)
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()
    expect(opener).to_be_focused()
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
    assert not errors, errors
    ctx.close()
    print(f'account basics {kind} {width} {theme} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path, required=True)
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1280, 1440])
    parser.add_argument('--themes', nargs='+', default=['light', 'dark'])
    parser.add_argument('--chrome', default='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
    args = parser.parse_args()
    args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as pw:
        browser = pw.chromium.launch(executable_path=args.chrome)
        for width in args.widths:
            for theme in args.themes:
                for kind in ('create', 'edit'):
                    check(browser, args, width, theme, kind)
        browser.close()
