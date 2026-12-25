"""Check account categories, provider modes and protocols with intercepted writes."""
import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright
from check_admin import ADMIN, mock_api
from check_account_menu import READ_POSTS
from check_operations import MOCKS
from check_public import intercept


def check(browser, args, width, theme, language):
    ctx = browser.new_context(viewport=dict(width=width, height=720 if width < 768 else 900),
                              has_touch=width < 1024, locale=language, service_workers='block',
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
    platform = panel.locator('[data-tour="account-form-platform"]')
    search = platform.get_by_role('combobox')
    name = panel.locator('[data-tour="account-form-name"]')
    name.fill('Synthetic category draft')

    def select_platform(label):
        search.fill(label)
        platform.get_by_role('option', name=label, exact=True).click()
        expect(name).to_have_value('Synthetic category draft')

    def group_check(anchor, values):
        group = panel.locator(f'[data-tour="{anchor}"]')
        expect(group).to_have_attribute('role', 'radiogroup')
        legend = group.locator('legend')
        assert legend.inner_text().strip() and 'admin.accounts.' not in legend.inner_text()
        assert group.get_attribute('aria-labelledby') == legend.get_attribute('id')
        choices = group.get_by_role('radio')
        actual_values = choices.evaluate_all('els => els.map(el => el.value)')
        assert actual_values == values, (search.input_value(), anchor, actual_values, values)
        assert len(set(choices.evaluate_all('els => els.map(el => el.name)'))) == 1
        expect(group.locator('input[tabindex="0"]')).to_have_count(1)
        expect(group.locator('input:checked')).to_have_count(1)
        for row in group.locator('label').all():
            row.scroll_into_view_if_needed()
            bounds = row.bounding_box()
            assert bounds['height'] >= 44 and bounds['width'] >= 44, bounds
            assert bounds['x'] >= 0 and bounds['x'] + bounds['width'] <= width + 1, bounds
            assert row.evaluate('el => el.scrollWidth <= el.clientWidth + 1')
            radio = row.get_by_role('radio')
            description = radio.get_attribute('aria-describedby')
            if description:
                assert group.locator(f'[id="{description}"]').inner_text().strip()
        if width < 640:
            expect(group.locator('.p-radio-options')).to_have_css('flex-direction', 'column')
        assert group.evaluate('el => el.scrollWidth <= el.clientWidth + 1')
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
        return group

    for label, values in [
        ('Anthropic', ['oauth-based', 'apikey', 'bedrock', 'service_account']),
        ('OpenAI', ['oauth-based', 'apikey']),
        ('Grok', ['oauth-based', 'apikey']),
        ('Gemini', ['oauth-based', 'apikey', 'service_account']),
    ]:
        select_platform(label)
        group = group_check('account-form-type', values)
        first = group.get_by_role('radio').first
        first.check()
        first.press('ArrowRight')
        expect(group.locator('input').nth(1)).to_be_checked()
        expect(group.locator('input').nth(1)).to_be_focused()
        group.locator('input').nth(1).press('Tab')
        assert group.evaluate('el => !el.contains(document.activeElement)')
        for value in values:
            group.locator(f'input[value="{value}"]').check()
            expect(group.locator('input:checked')).to_have_attribute('value', value)
        group.scroll_into_view_if_needed()
        page.screenshot(path=args.screenshots / f'category-{label.lower()}-{width}-{theme}-{language}.png', animations='disabled')

    for label, modes, protocols in [
        ('Kimi', ['payg', 'coding'], ['adaptive', 'chat_completions', 'anthropic', 'responses']),
        ('Zhipu GLM', ['payg', 'coding'], ['adaptive', 'chat_completions', 'anthropic']),
        ('DeepSeek', ['payg'], ['adaptive', 'chat_completions', 'anthropic', 'responses']),
        ('OpenCode', ['zen', 'go'], ['adaptive', 'chat_completions', 'anthropic', 'responses']),
        ('Ollama', ['ollama_legacy', 'ollama_credits'], ['adaptive', 'chat_completions', 'anthropic', 'responses']),
    ]:
        select_platform(label)
        mode = group_check('account-form-mode', modes)
        mode.locator('input').last.check()
        if label == 'Ollama':
            credit = panel.locator('[data-testid="ollama-monthly-credit-usd"]')
            expect(credit).to_have_value('60')
            credit.fill('125')
        protocol = group_check('account-form-protocol', protocols)
        protocol.locator('input').first.check()
        protocol.locator('input').first.press('ArrowLeft')
        expect(protocol.locator('input').last).to_be_checked()
        expect(protocol.locator('input').last).to_be_focused()
        protocol.locator('input').last.press('ArrowRight')
        expect(protocol.locator('input').first).to_be_checked()
        mode.scroll_into_view_if_needed()
        page.screenshot(path=args.screenshots / f'mode-{label.lower().replace(" ", "-")}-{width}-{theme}-{language}.png', animations='disabled')
        if label == 'Ollama':
            expect(credit).to_have_value('125')
        expect(name).to_have_value('Synthetic category draft')

    select_platform('Cline')
    expect(panel.locator('[data-tour="account-form-type"]')).to_have_count(0)
    expect(panel.locator('[data-tour="account-form-mode"]')).to_have_count(0)
    group_check('account-form-protocol', ['adaptive', 'chat_completions'])
    page.keyboard.press('Escape')
    expect(panel).to_be_hidden()
    expect(opener).to_be_focused()
    assert not errors, errors
    ctx.close()
    print(f'account choices {width} {theme} {language} passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path, required=True)
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1280, 1440])
    parser.add_argument('--themes', nargs='+', default=['light', 'dark'])
    parser.add_argument('--languages', nargs='+', default=['zh', 'en'])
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
