"""Exercise account platform selection with synthetic responses and blocked writes."""
import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright
from check_admin import ADMIN, mock_api
from check_account_basics import assert_neutral_focus
from check_account_menu import READ_POSTS
from check_operations import MOCKS
from check_public import intercept


PLATFORMS = ['Anthropic', 'OpenAI', 'Gemini', 'Antigravity', 'Grok', 'TypeSafe / Jev',
             'Kimi', 'Zhipu GLM', 'DeepSeek', 'MiniMax', 'OpenCode', 'Command Code', 'Cline', 'Ollama']


def check(browser, args, width, theme, language):
    height = 720 if width < 768 else 900
    ctx = browser.new_context(viewport=dict(width=width, height=height), has_touch=width < 1024,
                              locale=language, service_workers='block',
                              reduced_motion='reduce' if theme == 'light' else 'no-preference')
    errors = []

    def respond(route):
        req, url = route.request, urlsplit(route.request.url)
        if url.hostname != '127.0.0.1' or url.port != args.port:
            return route.abort()
        path = url.path.removeprefix('/api/v1')
        if req.method != 'GET' and not (req.method == 'POST' and path in READ_POSTS):
            errors.append((req.method, path))
            return route.abort()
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
      localStorage.setItem('locale', '{language}');
      localStorage.setItem('admin_guide_19_admin_v4_interactive', 'true');
    """)
    page = ctx.new_page()
    page.set_default_timeout(8000)
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/admin/accounts')
    opener = page.locator('.account-create-action')
    opener.click()
    panel = page.get_by_role('dialog').filter(has=page.locator('#create-account-form'))
    field = panel.locator('[data-tour="account-form-platform"]')
    control = field.get_by_role('combobox')
    name = panel.locator('[data-tour="account-form-name"]')
    name.fill('Synthetic account draft')
    expect(control).to_have_value('Anthropic')
    expect(field.locator('label')).to_have_text('Platform' if language == 'en' else '平台')
    assert field.locator('label').get_attribute('for') == control.get_attribute('id')
    control.click()
    expect(control).to_have_attribute('placeholder', 'Search platform names' if language == 'en' else '搜索平台名称')
    assert_neutral_focus(control)
    choices = field.get_by_role('option')
    expect(choices).to_have_text(PLATFORMS)
    expect(field.locator('[role="option"][aria-selected="true"]')).to_have_text('Anthropic')
    for option in choices.all():
        target = option.evaluate('el => Number.parseFloat(getComputedStyle(el).getPropertyValue("--p-target"))')
        assert option.bounding_box()['height'] >= max(target, 44 if width < 1024 else 32)
    popup = field.locator('.p-options')
    bounds = popup.bounding_box()
    assert bounds['x'] >= 7 and bounds['x'] + bounds['width'] <= width - 7, bounds
    page.screenshot(path=args.screenshots / f'platform-options-{width}-{theme}-{language}.png', animations='disabled')

    control.fill('<img src=x>')
    expect(choices).to_have_count(0)
    expect(field.get_by_role('status')).to_have_text(
        'No platforms match “<img src=x>”' if language == 'en' else '没有与“<img src=x>”匹配的平台')
    expect(field.locator('img')).to_have_count(0)
    control.press('Enter')
    expect(panel).to_be_visible()
    control.press('Escape')
    expect(control).to_have_attribute('aria-expanded', 'false')
    expect(control).to_have_value('Anthropic')
    expect(panel).to_be_visible()

    control.fill('oPeNaI')
    expect(choices).to_have_text(['OpenAI'])
    control.press('Enter')
    expect(control).to_have_value('OpenAI')
    expect(control).to_be_focused()
    expect(control).to_have_attribute('aria-expanded', 'false')
    expect(name).to_have_value('Synthetic account draft')
    expect(panel).to_be_visible()

    control.fill('cline')
    choices.get_by_text('Cline', exact=True).click()
    expect(control).to_have_value('Cline')
    assert 'https://api.cline.bot/api/v1' in panel.locator('input').evaluate_all('els => els.map(el => el.value)')
    expect(name).to_have_value('Synthetic account draft')
    control.click()
    control.press('ArrowDown')
    active = control.get_attribute('aria-activedescendant')
    expect(field.locator(f'[id="{active}"]')).to_have_text('Ollama')
    control.press('Enter')
    expect(control).to_have_value('Ollama')

    if width < 768:
        page.set_viewport_size(dict(width=width, height=480))
        control.click()
        control.fill('Gemini')
        option = field.get_by_role('option', name='Gemini', exact=True)
        option.scroll_into_view_if_needed()
        bounds = option.bounding_box()
        assert bounds['y'] >= 0 and bounds['y'] + bounds['height'] <= 480, bounds
        option.tap()
        expect(control).to_have_value('Gemini')
        page.set_viewport_size(dict(width=width, height=height))

    control.fill('pending query')
    control.press('Escape')
    control.press('Tab')
    expect(control).not_to_be_focused()
    control.click()
    expect(choices).to_have_count(len(PLATFORMS))
    control.press('Escape')
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()
    expect(opener).to_be_focused()
    opener.click()
    expect(control).to_have_value('Anthropic')
    control.click()
    expect(choices).to_have_count(len(PLATFORMS))
    control.press('Escape')
    page.keyboard.press('Escape')
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
    assert not errors, errors
    ctx.close()
    print(f'account platform {width} {theme} {language} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path, required=True)
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1280, 1440])
    parser.add_argument('--themes', nargs='+', default=['light', 'dark'])
    parser.add_argument('--languages', nargs='+', default=['zh'])
    parser.add_argument('--chrome', default='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
    args = parser.parse_args()
    args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as pw:
        browser = pw.chromium.launch(executable_path=args.chrome)
        for width in args.widths:
            for theme in args.themes:
                for language in args.languages:
                    check(browser, args, width, theme, language)
        browser.close()
