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
    errors = []
    requests = []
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
                if theme == "dark":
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
                expect(page.locator(".p-empty")).to_be_visible()
                expect(page.locator('.p-empty [data-scene="search"]')).to_be_visible()
                search.press("Escape")
                expect(search).to_have_value("no-such-channel")
                page.get_by_role("button", name="清空搜索", exact=True).click()
                expect(search).to_be_focused()
                expect(search).to_have_value("")
                select.click()
                page.get_by_role("option", name="全部状态", exact=True).click()
                trigger = page.get_by_role("button", name="查看 Gemini · Relay", exact=True)
                trigger.click()
                dialog = page.locator("dialog[open]")
                expect(dialog.get_by_text("partner/gemini-3.1-flash-lite-preview-extended", exact=True)).to_be_visible()
                for _ in range(6):
                    page.keyboard.press("Tab")
                    assert dialog.evaluate("dialog => dialog.contains(document.activeElement)"), "Focus escaped modal"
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

                navigate("组件目录")
                expect(page.locator(".catalog-row")).to_have_count(57)
                expect(page.get_by_text("31 / 57 已实现预览", exact=True)).to_be_visible()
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
                for i, scene in enumerate(['empty', 'search', 'offline', 'complete', 'locked', 'missing']):
                    button = thumbnails.nth(i)
                    if width < 1024:
                        button.tap()
                    else:
                        button.click()
                    expect(button).to_have_attribute('aria-pressed', 'true')
                    expect(stage).to_have_attribute('data-scene', scene)
                    expect(stage).to_be_visible()
                    assert stage.evaluate('''svg => {
                        const box = svg.getBBox()
                        const paths = [...svg.querySelectorAll('path')]
                        return box.width > 100 && box.height > 55 && paths.length > 4 &&
                            getComputedStyle(svg.querySelector('.p-art-detail')).animationDuration === '0.32s' &&
                            getComputedStyle(svg.querySelector('.p-art-mark, .p-art-well')).fill !== 'none'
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
                        paths.length === 2 && paths.every(p => p.getTotalLength() > 200) &&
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
            context.close()
        browser.close()
    assert not errors, errors
    assert not requests, requests
    print(json.dumps({"passed": results, "pageErrors": errors, "externalRequests": requests}, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
