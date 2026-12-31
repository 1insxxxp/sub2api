"""Shared browser assertions for public forms and authenticated workspace layouts."""

import json
from pathlib import Path


_LIGHT = json.loads((Path(__file__).resolve().parents[1] / 'src/components/passion/theme-colors.json').read_text())['themes']['light']


def assert_day_sky(root, mode):
    """Home uses a solid canvas; other light public pages use a single gradient."""
    image = root.evaluate('el => getComputedStyle(el).backgroundImage')
    if root.evaluate("el => el.matches('.public-home')"):
        canvas = light_color('canvas') if mode == 'light' else 'rgb(0, 0, 0)'
        for surface in (root, root.locator(':scope > header')):
            actual = surface.evaluate('el => [getComputedStyle(el).backgroundColor, getComputedStyle(el).backgroundImage]')
            assert actual == [canvas, 'none'], actual
    elif mode == 'light':
        assert image.startswith('linear-gradient(') and image.count('gradient(') == 1 and 'url(' not in image, image
        if root.evaluate("el => el.matches('.auth-shell')"):
            assert 'rgb(235, 243, 255)' in image, image
        else:
            assert image.startswith('linear-gradient(178deg, rgb(243, 247, 254)'), image
    else:
        assert image == 'none', image
    return image


def assert_workspace_surfaces(page, mode):
    """The rail, drawer, sticky header and page share one opaque canvas."""
    sidebar = page.locator('#app-sidebar')
    canvas = light_color('canvas') if mode == 'light' else 'rgb(0, 0, 0)'
    for selector in ('.passion-workspace-shell', '.app-header-shell', '#app-sidebar', '.sidebar-footer-shell'):
        region = page.locator(selector)
        color, image = region.evaluate('''el => {
            const style = getComputedStyle(el)
            return [style.backgroundColor, style.backgroundImage]
        }''')
        assert color == canvas and image == 'none', (selector, color, image)
    main = page.locator('.app-shell-main')
    assert main.evaluate('el => getComputedStyle(el).backgroundImage') == 'none'
    if mode == 'light' and sidebar.evaluate('el => el.inert'):
        assert sidebar.evaluate('el => getComputedStyle(el).boxShadow') == 'none'


def light_color(token):
    """Resolve the generated light theme contract into Chromium's computed color format."""
    return 'rgb(%d, %d, %d)' % tuple(bytes.fromhex(_LIGHT[token].removeprefix('#')))


def assert_mobile_button_surfaces(buttons):
    """The hit box extends past the rounded face, but its fill must not."""
    assert buttons.count() > 0
    failures = buttons.evaluate_all('''items => items.flatMap(button => {
        const style = getComputedStyle(button), face = getComputedStyle(button, '::before');
        const inset = {compact: 6, default: 4, comfortable: 2}[button.dataset.size];
        if (button.offsetHeight >= 44 && button.offsetWidth >= 44 && style.backgroundClip === 'content-box' &&
            parseFloat(face.top) === inset && parseFloat(face.bottom) === inset &&
            parseFloat(style.paddingTop) >= inset && parseFloat(style.paddingBottom) >= inset) return [];
        return [{label: button.innerText, padding: style.padding, inset: face.inset, clip: style.backgroundClip}];
    })''')
    assert not failures, failures


def assert_placeholder_typography(field):
    actual = field.evaluate('''el => {
        const style = getComputedStyle(el, '::placeholder')
        return [style.fontSize, style.fontWeight, style.fontFamily.split(',')[0].trim().replaceAll('"', '')]
    }''')
    assert actual == ['13px', '400', 'Passion Geist'], f'Unexpected placeholder typography: {actual}'


def assert_support_toolbar_clearance(page, content_selector, label):
    toolbar = page.locator('.passion-support-tools .support-toolbar')
    if not toolbar.count():
        return
    content = page.locator(content_selector)
    content_box = content.bounding_box()
    toolbar_box = toolbar.bounding_box()
    assert content_box and toolbar_box, (label, content_box, toolbar_box)

    viewport = page.evaluate('({ width: innerWidth, height: innerHeight })')
    content_right = content_box['x'] + content_box['width']
    content_bottom = content_box['y'] + content_box['height']
    toolbar_right = toolbar_box['x'] + toolbar_box['width']
    toolbar_bottom = toolbar_box['y'] + toolbar_box['height']
    collapsed = toolbar.get_attribute('data-collapsed') == 'true'

    # The toolbar is fixed and intentionally floats over the page edge. Verify
    # that it remains reachable and that page content keeps a stable layout
    # boundary instead of requiring artificial clearance from the overlay.
    assert content_box['x'] >= -1 and content_right <= viewport['width'] + 1, (
        label, content_box, viewport)
    assert content_box['y'] >= -1 and content_bottom >= 0, (
        label, content_box, viewport)
    assert toolbar_box['x'] <= viewport['width'] + 1 and toolbar_right >= -1, (
        label, toolbar_box, viewport)
    if not collapsed:
        assert toolbar_right <= viewport['width'] + 1, (label, toolbar_box, viewport)
    assert toolbar_box['y'] >= -1 and toolbar_bottom <= viewport['height'] + 1, (
        label, toolbar_box, viewport)

    before = page.evaluate('''selector => {
      const el = document.querySelector(selector)
      if (!el) return null
      const box = el.getBoundingClientRect()
      return { left: box.left, width: box.width }
    }''', content_selector)
    toggle = page.locator('.passion-support-tools [data-test="support-toolbar-toggle"]')
    if toggle.count():
        toggle.click()
        page.wait_for_timeout(50)
        after = page.evaluate('''selector => {
          const el = document.querySelector(selector)
          if (!el) return null
          const box = el.getBoundingClientRect()
          return { left: box.left, width: box.width }
        }''', content_selector)
        assert before == after, (label, before, after)
        toggle.click()
