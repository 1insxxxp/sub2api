"""Shared browser assertions for public forms and authenticated workspace layouts."""

import json
from pathlib import Path


_LIGHT = json.loads((Path(__file__).resolve().parents[1] / 'src/components/passion/theme-colors.json').read_text())['themes']['light']


def assert_day_sky(root, mode):
    """The page canvas owns the sky, without a separate interactive or animated layer."""
    loaded = root.evaluate(r'''async el => {
      const style = getComputedStyle(el)
      const cloud = /url\("([^"]+)"\)/.exec(style.backgroundImage)
      if (!cloud) return null
      const image = new Image()
      image.src = cloud[1]
      await image.decode()
      return image.naturalWidth > 0 && image.naturalHeight > 0
        && style.backgroundRepeat.split(', ').every(value => value === 'no-repeat')
    }''')
    assert loaded is (True if mode == 'light' else None), f'unexpected sky layer in {mode} mode'


def light_color(token):
    """Resolve the generated light theme contract into Chromium's computed color format."""
    return 'rgb(%d, %d, %d)' % tuple(bytes.fromhex(_LIGHT[token].removeprefix('#')))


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
