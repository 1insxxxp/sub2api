"""Browser checks for the isolated motion preview after running build.mjs."""

from pathlib import Path

from playwright.sync_api import sync_playwright


def main():
    preview = (Path(__file__).resolve().parent.parent / '.vite/passion-ui.html').as_uri() + '#motion'
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome', headless=True)
        for width, height in [(320, 568), (390, 844), (768, 900), (1440, 900)]:
            page = browser.new_page(viewport={'width': width, 'height': height}, has_touch=width < 768)
            page.set_default_timeout(5000)
            errors = []
            page.on('pageerror', lambda error: errors.append(str(error)))
            page.goto(preview)
            page.get_by_role('button', name='暂停动效').click()
            assert page.locator('.p-orbit').get_attribute('data-moving') == 'false'
            for name in ['对话', '编程', '图像', '分析']:
                node = page.get_by_role('button', name=name, exact=True)
                node.click()
                assert node.get_attribute('aria-pressed') == 'true'
                assert name in page.locator('.motion-note').inner_text()
            assert not page.evaluate('document.documentElement.scrollWidth > innerWidth')
            assert not errors, errors
            page.close()

        page = browser.new_page(viewport={'width': 1440, 'height': 900})
        page.set_default_timeout(5000)
        page.goto(preview)
        for palette in ['蓝色', '青绿', '珊瑚', '石墨']:
            page.get_by_text(palette, exact=True).click()
            assert page.get_by_role('radio', name=palette, exact=True).is_checked()
            for name in ['切换深色', '切换浅色']:
                assert page.locator('.motion-lab').is_visible()
                assert page.locator('.p-orbit-node').count() == 4
                page.get_by_role('button', name=name).click()
        page.close()

        page = browser.new_page(reduced_motion='reduce')
        page.goto(preview)
        assert page.get_by_role('button', name='已减少动态效果').is_disabled()
        assert page.locator('.p-orbit').get_attribute('data-moving') == 'false'
        page.close()
        browser.close()
    print('Motion preview browser checks passed')


if __name__ == '__main__':
    main()
