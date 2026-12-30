"""Verify the isolated preview with an existing Python Playwright installation."""

import argparse
import json
import re
from pathlib import Path

from playwright.sync_api import expect, sync_playwright


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--html", type=Path, default=Path(__file__).resolve().parent.parent / ".vite/passion-ui.html")
    parser.add_argument("--chrome", default="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome")
    parser.add_argument("--screenshots", type=Path)
    args = parser.parse_args()
    if not args.html.is_file():
        parser.error("Build the preview before checking it")
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    results = []
    palette_results = []
    errors = []
    requests = []
    root = Path(__file__).resolve().parents[2]
    catalog = json.loads((root / 'docs/design/catalog.json').read_text())
    tokens = json.loads((root / 'docs/design/tokens.json').read_text())
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path=args.chrome, headless=True)
        for width in [320, 390, 768, 1024, 1440]:
            context = browser.new_context(viewport={"width": width, "height": 900}, has_touch=width < 1024)
            page = context.new_page()
            page.set_default_timeout(5000)
            page.on("pageerror", lambda error: errors.append(str(error)))
            page.on("request", lambda request: requests.append(request.url) if request.url.startswith(("http:", "https:")) else None)

            def layout():
                assert page.evaluate("document.documentElement.scrollWidth <= innerWidth + 1"), f"Page overflow at {width}"
                expect(page.locator("h1")).to_have_count(1)

            def navigate(title):
                if width < 1024:
                    page.get_by_role("button", name="导航", exact=True).click()
                page.get_by_role("navigation").get_by_role("button", name=title, exact=True).click()
                expect(page.get_by_role("heading", level=1, name=title)).to_be_visible()
                expect(page.locator("dialog[open]")).to_have_count(0)
                layout()

            for theme in ["light", "dark"]:
                page.goto(args.html.resolve().as_uri())
                if theme == 'light':
                    expect(page.locator('.passion-ui')).to_have_attribute('data-palette', 'blue')
                if page.locator('.passion-ui').get_attribute('data-theme') != theme:
                    page.get_by_role("button", name="切换深色").click()
                expect(page.locator(".passion-ui")).to_have_attribute("data-theme", theme)
                navigate("调用概览")
                canvas = page.locator("canvas")
                expect(canvas).to_be_visible()
                assert canvas.evaluate("canvas => { const pixels = canvas.getContext('2d').getImageData(0, 0, canvas.width, canvas.height).data; return pixels.some((value, index) => index % 4 === 3 && value > 0) }")
                page.get_by_text("近 12 小时", exact=True).click()
                page.get_by_text("逐时读数", exact=True).click()
                expect(page.locator(".p-chart tbody tr")).to_have_count(12)
                page.get_by_text("逐时读数", exact=True).click()
                page.get_by_text("近 24 小时", exact=True).click()
                if args.screenshots and width in [390, 1440]:
                    page.screenshot(path=str(args.screenshots / f"overview-{width}-{theme}.png"), full_page=True)

                navigate("渠道列表")
                pager = page.locator('.p-pagination')
                expect(pager).to_contain_text('1–3 / 5')
                next_button = pager.get_by_role('button', name='下一页')
                if width < 768:
                    assert next_button.bounding_box()['height'] >= 44
                    next_button.tap()
                else:
                    next_button.press('Enter')
                expect(pager).to_contain_text('4–5 / 5')
                expect(next_button).to_be_disabled()
                pager.get_by_role('button', name='上一页').click()
                expect(pager).to_contain_text('1–3 / 5')
                page.get_by_role("button", name=re.compile(r"^筛选")).click()
                select = page.get_by_role("combobox", name="运行状态")
                select.press("Enter")
                select.press("ArrowDown")
                select.press("ArrowDown")
                select.press("Enter")
                expect(select).to_contain_text("限流")
                expect(page.get_by_text("OpenAI · Nova", exact=True)).to_be_visible()
                search = page.get_by_role("searchbox", name="搜索渠道")
                search.fill("no-such-channel")
                search_empty = page.locator('.p-empty [data-scene="search"]')
                expect(search_empty).to_be_visible()
                search.press("Escape")
                expect(search).to_have_value("no-such-channel")
                page.get_by_role("button", name="清空搜索", exact=True).click()
                expect(search).to_be_focused()
                expect(search).to_have_value("")
                select.click()
                page.get_by_role("option", name="全部状态", exact=True).click()
                next_button.click()
                expect(pager).to_contain_text('4–5 / 5')
                trigger = page.get_by_role("button", name="查看 Gemini · Relay", exact=True)
                trigger.click()
                dialog = page.locator("dialog[open]")
                expect(dialog.get_by_text("partner/gemini-3.1-flash-lite-preview-extended", exact=True)).to_be_visible()
                for _ in range(6):
                    page.keyboard.press("Tab")
                    assert dialog.evaluate("dialog => dialog.contains(document.activeElement)"), "Focus escaped modal"
                close = dialog.locator('header button')
                expect(dialog.locator('footer button')).to_be_focused()
                expect(dialog.get_by_role('tooltip')).to_have_count(0)
                page.keyboard.press('Shift+Tab')
                expect(close).to_be_focused()
                hint = dialog.get_by_role('tooltip')
                expect(hint).to_be_visible()
                page.keyboard.press('Escape')
                expect(hint).to_have_count(0)
                expect(close).to_be_focused()
                page.keyboard.press("Escape")
                expect(dialog).to_have_count(0)
                expect(trigger).to_be_focused()
                layout()
                if args.screenshots and width in [390, 1440]:
                    page.screenshot(path=str(args.screenshots / f"channels-{width}-{theme}.png"), full_page=True)

                navigate("表单与反馈")
                name = page.get_by_label("名称", exact=False)
                name.fill("")
                page.get_by_role("button", name="保存设置", exact=True).click()
                expect(page.get_by_role("alert")).to_contain_text("请输入工作区名称")
                expect(name).to_be_focused()
                name.fill("测试工作区")
                group = page.get_by_role("combobox", name="分组", exact=True)
                group.click()
                page.get_by_role("option", name="内部", exact=True).click(force=True)
                expect(group).to_contain_text("标准")
                page.keyboard.press("Escape")
                expect(page.locator(".p-options[data-open=true]")).to_have_count(0)
                group.press("Enter")
                group.press("ArrowDown")
                group.press("Enter")
                expect(group).to_contain_text("按次")
                page.get_by_role("button", name="保存设置", exact=True).click()
                expect(page.get_by_role("status")).to_contain_text("示例设置已保存")
                layout()

                combo = page.get_by_role('combobox', name='查找模型')
                combo.click()
                combo.evaluate('''input => {
                  input.dispatchEvent(new CompositionEvent('compositionstart', { bubbles:true }))
                  input.value = '中文'
                  input.dispatchEvent(new InputEvent('input', { isComposing:true, bubbles:true }))
                  input.dispatchEvent(new KeyboardEvent('keydown', { key:'Enter', isComposing:true, bubbles:true }))
                }''')
                expect(combo).to_have_attribute('aria-expanded', 'true')
                expect(page.get_by_role('option')).to_have_count(5)
                combo.evaluate("input => input.dispatchEvent(new CompositionEvent('compositionend', { bubbles:true }))")
                expect(page.get_by_text('没有匹配模型')).to_be_visible()
                combo.fill('no-such-model')
                expect(page.get_by_text('没有匹配模型')).to_be_visible()
                combo.fill('gpt-4.1-mini')
                expect(page.get_by_role('option')).to_have_count(1)
                combo.press('Enter')
                expect(combo).to_have_value('gpt-4.1-mini')
                combo.click()
                combo.fill('gemini')
                expect(page.get_by_role('option').first).to_be_visible()
                combo.press('Escape')
                expect(combo).to_have_value('gpt-4.1-mini')
                layout()

                tabs = page.locator('[data-test=tabs-preview]')
                first_tab = tabs.get_by_role('tab').nth(0)
                first_tab.click()
                tabs.get_by_role('textbox', name='general备注').fill('Retained local draft')
                first_tab.focus()
                first_tab.press('ArrowRight')
                expect(tabs.get_by_role('tab').nth(1)).to_be_focused()
                expect(first_tab).to_have_attribute('aria-selected', 'true')
                expect(tabs.get_by_role('tabpanel')).to_have_count(1)
                page.keyboard.press('Enter')
                expect(tabs.get_by_role('tab').nth(1)).to_have_attribute('aria-selected', 'true')
                page.keyboard.press('End')
                expect(tabs.get_by_role('tab').nth(3)).to_be_focused()
                page.keyboard.press(' ')
                expect(tabs.get_by_role('textbox', name='access备注')).to_be_visible()
                page.keyboard.press('Home')
                page.keyboard.press('Enter')
                expect(tabs.get_by_role('textbox', name='general备注')).to_have_value('Retained local draft')
                assert tabs.get_by_role('tab').evaluate_all('nodes=>nodes.every(n=>n.offsetHeight>=40)')
                if width < 1024:
                    assert tabs.get_by_role('tab').evaluate_all('nodes=>nodes.every(n=>n.offsetHeight>=44)')
                layout()
                if args.screenshots and width in [390, 1440]:
                    tabs.screenshot(path=str(args.screenshots / f'tabs-{width}-{theme}.png'), animations='disabled')

                numbers = page.locator('[data-test=number-settings]')
                numeric_input = numbers.get_by_role('textbox', name='数值倍率', exact=True)
                numeric_input.fill('-')
                numeric_input.press('Tab')
                expect(numeric_input).to_have_attribute('aria-invalid', 'true')
                expect(numbers.get_by_text('请输入有效数值')).to_be_visible()
                expect(numbers.locator('[data-test=number-value]')).to_contain_text('1.2')
                assert not numeric_input.evaluate('el => el.checkValidity()')
                numeric_input.fill('0')
                numeric_input.press('Tab')
                expect(numbers.get_by_role('button', name='减少倍率')).to_be_disabled()
                numeric_input.fill('0.2')
                numbers.get_by_role('button', name='增加倍率').click()
                expect(numeric_input).to_have_value('0.3')
                numeric_input.fill('10.25')
                numeric_input.press('Tab')
                expect(numbers.get_by_text('数值需在 0 到 10 之间')).to_be_visible()
                numeric_input.fill('')
                expect(numbers.locator('[data-test=number-value]')).to_contain_text('未设置')
                numeric_input.press('ArrowUp')
                expect(numeric_input).to_have_value('0')
                expect(numbers.get_by_role('textbox', name='只读数值')).to_have_attribute('readonly', '')
                expect(numbers.get_by_role('textbox', name='禁用数值')).to_be_disabled()
                if width < 1024:
                    assert all(button['height'] >= 44 for button in numbers.locator('button').evaluate_all('els => els.map(el => ({height: el.getBoundingClientRect().height}))'))
                layout()
                if args.screenshots and width in [390, 1440]:
                    numbers.screenshot(path=str(args.screenshots / f'numbers-{width}-{theme}.png'), animations='disabled')

                code = page.locator('.p-code-block')
                expect(code.locator('code')).to_contain_text('Literal <script> text')
                expect(code.locator('script')).to_have_count(0)
                assert code.evaluate('el => el.scrollWidth <= el.clientWidth + 1')
                code.locator('pre').focus()
                expect(code.locator('pre')).to_be_focused()
                page.evaluate("""Object.defineProperty(navigator, 'clipboard', { configurable: true,
                  value: { writeText: async value => { window.__copiedCode = value } } });""")
                code.get_by_role('button', name='复制响应', exact=True).click()
                page.wait_for_function("window.__copiedCode.endsWith('}\\n') && window.__copiedCode.startsWith('{\\n')")
                expect(page.get_by_text('已复制', exact=True)).to_be_visible()
                layout()
                if args.screenshots and width in [390, 1440]:
                    code.screenshot(path=str(args.screenshots / f'code-{width}-{theme}.png'), animations='disabled')

                navigate("组件目录")
                expect(page.locator(".catalog-row")).to_have_count(len(catalog['components']))
                expect(page.get_by_text(f"{len(catalog['preview'])} / {len(catalog['components'])} 已实现预览", exact=True)).to_be_visible()
                query = page.get_by_role("searchbox", name="搜索组件")
                query.fill("PButton")
                expect(page.locator(".catalog-row")).to_have_count(1)
                page.locator(".catalog-row summary").click()
                expect(page.locator(".catalog-row dd").first).not_to_be_empty()
                expect(page.locator(".catalog-row")).to_contain_text("controls/PButton.vue")
                query.fill("只读文本")
                expect(page.locator(".catalog-row")).to_have_count(1)
                expect(page.locator(".catalog-row")).to_contain_text("PCodeBlock")
                query.fill("")
                layout()
                navigate("颜色与排版")
                layout()
                navigate("插画与动效")
                stage = page.locator(".art-stage .p-illustration")
                thumbnails = page.locator(".scene-list button")
                expect(thumbnails).to_have_count(6)
                assert page.locator(".scene-list").evaluate("el => !el.getAnimations({subtree:true}).length")
                assert page.locator('.p-skeleton').first.evaluate("el => el.getAnimations({subtree:true}).length > 0")
                start_height = page.locator('.art-stage').bounding_box()['height']
                mark_color = stage.evaluate('''svg => {
                    const probe = document.createElement('span')
                    const light = svg.closest('.passion-ui').dataset.theme === 'light'
                    probe.style.color = light ? 'var(--p-color-brand)' : 'var(--p-color-text-secondary)'
                    svg.parentElement.append(probe)
                    const color = getComputedStyle(probe).color
                    probe.remove()
                    return color
                }''')
                for i, scene in enumerate(['empty', 'search', 'offline', 'complete', 'locked', 'missing']):
                    button = thumbnails.nth(i)
                    if width < 1024:
                        button.tap()
                    else:
                        button.click()
                    expect(button).to_have_attribute('aria-pressed', 'true')
                    expect(stage).to_have_attribute('data-scene', scene)
                    expect(stage).to_be_visible()
                    expect(stage.locator('.p-art-mark')).to_have_css('fill', mark_color)
                    assert stage.evaluate('''svg => {
                        const box = svg.getBBox()
                        const paths = [...svg.querySelectorAll('path')]
                        return box.width > 100 && box.height > 55 && paths.length > 4 &&
                            getComputedStyle(svg.querySelector('.p-art-detail')).animationDuration === '0.32s'
                    }'''), scene
                    assert page.locator('.art-stage').bounding_box()['height'] == start_height
                    layout()
                replay = page.get_by_role('button', name='重播动画')
                replay.click()
                assert stage.evaluate('''async svg => {
                    const animation = svg.getAnimations({subtree:true})[0]
                    if (!animation) return false
                    const part = animation.effect.target
                    const before = getComputedStyle(part).transform
                    await animation.finished
                    return before !== getComputedStyle(part).transform
                }''')
                thumbnails.nth(2).click()
                reconnect = page.get_by_role('button', name='重新连接')
                reconnect.click()
                expect(reconnect).to_be_disabled()
                expect(page.locator('.p-toast')).to_contain_text('连接已恢复')
                expect(stage).to_have_attribute('data-scene', 'complete')
                page.get_by_role('button', name='关闭通知').click()
                notify = page.get_by_role('button', name='发送成功通知')
                notify.click()
                notify.click()
                expect(page.locator('.p-toast')).to_have_count(1)
                page.get_by_role('button', name='关闭通知').click()
                expect(notify).to_be_focused()
                expect(page.locator('.p-toast')).to_have_count(0)
                if args.screenshots and width in [320, 390, 1440]:
                    thumbnails.nth(1).click()
                    page.screenshot(path=str(args.screenshots / f"motion-{width}-{theme}.png"), full_page=True, animations="disabled")
                page.get_by_text('品牌插画', exact=True).click()
                expect(stage).to_have_attribute('data-scene', 'workspace')
                expect(stage).to_have_accessible_name('PassionAPI 网关连接两个服务端点')
                replay.click()
                assert stage.evaluate('''svg => {
                    const box = svg.getBoundingClientRect()
                    const paths = [...svg.querySelectorAll('.p-art-signal')]
                    return Math.abs(box.width / box.height - 1.5) < .01 && box.width > 240 &&
                        paths.length === 2 && paths.every(p => p.getTotalLength() > 60) &&
                        paths.every(p => getComputedStyle(p).animationName === 'p-art-transfer') &&
                        getComputedStyle(paths[1]).animationDelay === '0.32s'
                }''')
                layout()
                if args.screenshots and width in [320, 390, 1440]:
                    page.screenshot(path=str(args.screenshots / f"brand-{width}-{theme}.png"), full_page=True, animations="disabled")
                results.append({"width": width, "theme": theme, "checked": ["chart", "filters", "modal", "form", "catalog", "layout", "art", "motion", "retry", "toast"]})
                print(f"Verified {width}px {theme}", flush=True)
            page.emulate_media(reduced_motion="reduce")
            expect(replay).to_be_disabled()
            assert page.locator('main').evaluate('el => !el.getAnimations({subtree:true}).length')
            page.get_by_text('状态插画', exact=True).click()
            thumbnails.nth(3).click()
            notify.click()
            assert page.locator('main').evaluate('el => !el.getAnimations({subtree:true}).length')
            navigate("表单与反馈")
            assert page.locator(".p-spinner").evaluate("element => getComputedStyle(element).animationName") == "none"
            page.emulate_media(reduced_motion='no-preference')
            navigate('调用概览')
            page.get_by_text('近 12 小时', exact=True).click()
            for palette, label in [('blue', '蓝色'), ('teal', '青绿'), ('coral', '珊瑚'), ('graphite', '石墨')]:
                if width < 1024:
                    page.get_by_role('button', name='导航', exact=True).click()
                choice = page.get_by_role('radio', name=label, exact=True)
                choice.locator('..').click()
                expect(choice).to_be_checked()
                box = choice.locator('..').bounding_box()
                assert box['width'] >= 44 and box['height'] >= 44
                if palette == 'blue':
                    choice.focus()
                    choice.press('ArrowRight')
                    expect(page.get_by_role('radio', name='青绿', exact=True)).to_be_checked()
                    page.keyboard.press('ArrowLeft')
                    expect(choice).to_be_checked()
                if width < 1024:
                    page.get_by_role('button', name='关闭导航', exact=True).click()
                for mode in ['light', 'dark']:
                    if page.locator('.passion-ui').get_attribute('data-theme') != mode:
                        page.get_by_role('button', name='切换浅色' if mode == 'light' else '切换深色').click()
                    expected = {**tokens['themes'][mode], **tokens['palettes'][palette][mode]}
                    actual = page.locator('.passion-ui').evaluate('''el => {
                        const styles = getComputedStyle(el)
                        return Object.fromEntries(['brand', 'primary', 'surface', 'danger', 'success', 'warning'].map(key =>
                            [key, styles.getPropertyValue('--p-color-' + key).trim()]))
                    }''')
                    assert all(value == expected[key] for key, value in actual.items()), (palette, mode, actual)
                    expect(page.locator('.passion-ui')).to_have_attribute('data-palette', palette)
                    expect(page.get_by_role('radio', name='近 12 小时')).to_be_checked()
                    layout()
                    if args.screenshots and width in [390, 1440]:
                        page.screenshot(path=str(args.screenshots / f'palette-{palette}-{width}-{mode}.png'), full_page=True, animations='disabled')
                    palette_results.append({'width': width, 'palette': palette, 'mode': mode})
            page.reload()
            expect(page.locator('.passion-ui')).to_have_attribute('data-palette', 'graphite')
            expect(page.locator('.passion-ui')).to_have_attribute('data-theme', 'dark')
            page.evaluate("localStorage.setItem('passion-ui.appearance.v1', 'invalid-json')")
            page.reload()
            expect(page.locator('.passion-ui')).to_have_attribute('data-palette', 'blue')
            expect(page.locator('.passion-ui')).to_have_attribute('data-theme', 'light')
            if width == 320:
                page.set_viewport_size({'width': width, 'height': 568})
                page.get_by_role('button', name='导航', exact=True).tap()
                picker = page.locator('.p-theme-picker')
                expect(picker).to_be_in_viewport(ratio=1)
                assert picker.evaluate('el => el.scrollWidth <= el.clientWidth + 1')
                if args.screenshots:
                    page.screenshot(path=str(args.screenshots / 'picker-320x568.png'), animations='disabled')
                page.get_by_role('radio', name='青绿', exact=True).locator('..').tap()
                expect(page.locator('.passion-ui')).to_have_attribute('data-palette', 'teal')
            context.close()
        browser.close()
    assert not errors, errors
    assert not requests, requests
    print(json.dumps({"passed": results, 'palettes': palette_results, "pageErrors": errors, "externalRequests": requests}, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
