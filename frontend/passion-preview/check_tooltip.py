"""Exercise the text-only tooltip against the isolated component preview."""

import argparse
from pathlib import Path

from playwright.sync_api import expect, sync_playwright


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--html', type=Path, default=Path(__file__).resolve().parent.parent / '.vite/passion-ui.html')
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--widths', type=int, nargs='+', default=[320, 390, 768, 1024, 1280, 1440])
    args = parser.parse_args()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome', headless=True)
        for width in args.widths:
            for theme in ['light', 'dark']:
                context = browser.new_context(viewport=dict(width=width, height=900), has_touch=width < 1024, reduced_motion='reduce')
                page = context.new_page()
                errors, external = [], []
                page.on('pageerror', lambda error: errors.append(str(error)))
                page.on('request', lambda request: external.append(request.url) if request.url.startswith(('http:', 'https:')) else None)
                page.goto(args.html.resolve().as_uri())
                if theme == 'dark':
                    page.get_by_role('button', name='切换深色', exact=True).click()
                if width < 1024:
                    page.get_by_role('button', name='导航', exact=True).click()
                page.get_by_role('navigation').get_by_role('button', name='表单与反馈', exact=True).click()
                trigger = page.get_by_role('button', name='刷新预览', exact=True)
                other = page.get_by_role('button', name='查看说明', exact=True)
                trigger.scroll_into_view_if_needed()
                trigger.hover()
                tip = page.get_by_role('tooltip')
                expect(tip).to_be_visible()
                expect(tip).to_have_text('刷新保留当前筛选条件')
                expect(trigger).not_to_have_attribute('title', '刷新保留当前筛选条件')
                assert trigger.get_attribute('aria-describedby') == tip.get_attribute('id')
                rect = trigger.bounding_box()
                page.mouse.move(rect['x'] + rect['width'] / 2, rect['y'] - 1)
                tip.hover()
                expect(tip).to_be_visible()
                other.hover()
                expect(tip).to_have_text('查看当前所选记录的完整信息，保留原有查询与筛选条件。')
                assert tip.count() == 1
                other.focus()
                other.press('Escape')
                expect(tip).to_have_count(0)
                expect(other).to_be_focused()
                page.wait_for_timeout(400)
                expect(tip).to_have_count(0)
                trigger.focus()
                expect(tip).to_be_visible()
                page.evaluate("document.dispatchEvent(new Event('scroll'))")
                expect(tip).to_have_count(0)
                trigger.blur()
                page.mouse.move(0, 0)
                if width < 1024:
                    trigger.tap()
                    expect(tip).to_have_count(0)
                # Pin the real trigger at each viewport edge to exercise top-layer positioning.
                trigger.blur()
                for edge in ['top-left', 'top-right', 'bottom-left', 'bottom-right']:
                    trigger.evaluate("""(el, edge) => {
                        el.style.position = 'fixed'; el.style.zIndex = '50';
                        el.style.top = edge.startsWith('top') ? '0' : 'auto';
                        el.style.bottom = edge.startsWith('bottom') ? '0' : 'auto';
                        el.style.left = edge.endsWith('left') ? '0' : 'auto';
                        el.style.right = edge.endsWith('right') ? '0' : 'auto';
                    }""", edge)
                    page.mouse.move(width / 2, 450)
                    trigger.focus()
                    # A touch-generated focus is suppressed until a new keyboard activation.
                    if tip.count() == 0:
                        page.wait_for_timeout(810)
                        trigger.blur()
                        trigger.focus()
                    expect(tip).to_be_visible()
                    bounds = tip.bounding_box()
                    assert bounds['x'] >= 7 and bounds['x'] + bounds['width'] <= width - 7, (edge, bounds, width)
                    assert bounds['y'] >= 7 and bounds['y'] + bounds['height'] <= 893, (edge, bounds)
                    assert tip.evaluate("el => el.matches(':popover-open')")
                    assert tip.get_attribute('data-placement') == ('bottom' if edge.startswith('top') else 'top')
                    assert trigger.bounding_box()['width'] == rect['width']
                    trigger.press('Escape')
                    trigger.blur()
                trigger.evaluate("el => el.removeAttribute('style')")
                for palette in ['blue', 'teal', 'coral', 'graphite']:
                    page.locator('.passion-ui').evaluate('(el, palette) => el.dataset.palette = palette', palette)
                    trigger.scroll_into_view_if_needed()
                    page.evaluate('() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))')
                    trigger.focus()
                    expect(tip).to_be_visible()
                    assert tip.evaluate("el => { const probe = document.createElement('span'); probe.style.backgroundColor = getComputedStyle(el).getPropertyValue('--p-color-surface-raised').trim(); return getComputedStyle(el).backgroundColor === probe.style.backgroundColor }")
                    assert tip.evaluate("el => getComputedStyle(el).animationName === 'none' && getComputedStyle(el).transitionDuration === '0s'")
                    if args.screenshots and palette == 'blue' and width in [390, 1440]:
                        page.screenshot(path=str(args.screenshots / f'tooltip-{width}-{theme}.png'))
                    trigger.press('Escape')
                    trigger.blur()
                assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
                assert not errors, errors
                assert not external, external
                context.close()
                print('tooltip', width, theme, 'passed', flush=True)
        browser.close()


if __name__ == '__main__':
    main()
