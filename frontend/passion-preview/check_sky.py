"""Verify restored home scenes with synthetic settings and screenshot pixel evidence."""

import argparse
import io
import json
from pathlib import Path

from PIL import Image, ImageChops
from playwright.sync_api import expect, sync_playwright

from check_public import intercept


def pixels(locator):
    return Image.open(io.BytesIO(locator.screenshot())).convert('RGB')


def changed(first, second):
    difference = ImageChops.difference(first, second)
    histogram = difference.convert('L').histogram()
    return sum(histogram[4:])


def mean_difference(first, second):
    histogram = ImageChops.difference(first, second).convert('L').histogram()
    return sum(value * count for value, count in enumerate(histogram)) / max(first.width * first.height, 1)


def check(browser, args, width, mode):
    height = 850 if width < 760 else 960
    context = browser.new_context(viewport={'width': width, 'height': height}, has_touch=width < 1024,
                                  locale='zh-CN', color_scheme=mode, service_workers='block')
    settings = dict(site_name='Passion API', api_base_url='https://api.example.invalid', registration_enabled=True)
    context.route('**/*', lambda route: intercept(route, args.port, settings))
    # Count actual renderer submissions to verify that paused/offscreen scenes stop drawing.
    context.add_init_script('''
      window.__sceneDraws = 0;
      for (const key of ['drawArrays', 'drawElements', 'drawArraysInstanced', 'drawElementsInstanced']) {
        const original = WebGL2RenderingContext.prototype[key];
        WebGL2RenderingContext.prototype[key] = function(...args) {
          window.__sceneDraws++;
          this.canvas.dataset.sceneDraws = String(Number(this.canvas.dataset.sceneDraws || 0) + 1);
          return original.apply(this, args);
        };
      }
    ''')
    page = context.new_page()
    errors = []
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/home')
    root = page.locator('.public-home')
    expect(root).to_have_attribute('data-theme', mode)
    canvas = page.locator('.day-sky-canvas.is-ready' if mode == 'light' else '.relay-scene-canvas')
    expect(canvas).to_be_visible(timeout=25000)
    page.wait_for_function('window.__sceneDraws > 10')
    page.wait_for_timeout(2800)
    frame_a = pixels(canvas)
    page.wait_for_timeout(900)
    frame_b = pixels(canvas)
    # A blank canvas is one uniform color, regardless of CSS fallback underneath it.
    assert len(frame_b.resize((80, 80)).getcolors(6401)) > 5, (width, mode, 'blank canvas')
    motion_pixels = changed(frame_a, frame_b)
    assert motion_pixels > 20, (width, mode, 'static canvas', motion_pixels)
    hero = page.locator('.entry-hero').bounding_box()
    assert hero['y'] == 0 and hero['width'] == width and hero['height'] >= height - 48
    assert page.locator('#preview').bounding_box()['y'] < height
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth')

    if mode == 'light':
        # Inspect actual cloud layers independently of the overlapping text and birds.
        cloud_state = page.locator('.day .cloud').evaluate_all('''nodes => nodes.map(el => ({
            alpha: Number(getComputedStyle(el).opacity), loaded: el.naturalWidth > 0,
            playing: el.getAnimations().some(animation => animation.playState === 'running'),
            time: el.getAnimations()[0]?.effect.getTiming().duration,
            transform: getComputedStyle(el).transform
        }))''')
        assert len(cloud_state) == 2 and all(c['loaded'] and c['alpha'] > 0.1 and c['playing'] for c in cloud_state), cloud_state
        assert cloud_state[0]['time'] != cloud_state[1]['time']
        bird = page.locator('.flock span').first
        bounds = bird.bounding_box()
        assert 0 <= bounds['x'] < width and 0 <= bounds['y'] < height
        wing_a = bird.evaluate("el => [...el.querySelectorAll('.wing, .tip')].map(n => getComputedStyle(n).transform)")
        glide_a = bird.evaluate('el => getComputedStyle(el).transform')
        page.wait_for_timeout(210)
        wing_b = bird.evaluate("el => [...el.querySelectorAll('.wing, .tip')].map(n => getComputedStyle(n).transform)")
        assert len(wing_a) == 4 and all(a != b for a, b in zip(wing_a, wing_b)), (width, 'stationary wings')
        assert wing_a[0] != wing_a[1], (width, 'rigid wing tips')
        assert bird.evaluate('el => getComputedStyle(el).transform') != glide_a, (width, 'stationary flight')
        assert all(page.locator('.day .cloud').evaluate_all('''(nodes, previous) =>
          nodes.map((el, i) => getComputedStyle(el).transform !== previous[i].transform)''', cloud_state))

    page.locator('.motion-toggle').click()
    expect(page.locator('.home-atmosphere')).to_have_attribute('data-running', 'false')
    page.wait_for_timeout(150)
    paused_draws = page.evaluate('window.__sceneDraws')
    if mode == 'light':
        assert bird.evaluate('el => [el, el.parentElement].every(n => n.getAnimations({subtree:true}).every(a => a.playState === "paused"))')
        assert page.locator('.day .cloud').evaluate_all('nodes => nodes.every(el => el.getAnimations().every(a => a.playState === "paused"))')
    pause_a = pixels(canvas)
    page.wait_for_timeout(400)
    pause_b = pixels(canvas)
    assert changed(pause_a, pause_b) == 0, (width, mode, 'pause changes pixels')
    assert page.evaluate('window.__sceneDraws') == paused_draws, (width, mode, 'pause still renders')
    page.locator('.motion-toggle').click()
    page.wait_for_function(f'window.__sceneDraws > {paused_draws}')

    page.evaluate("Object.defineProperty(document, 'hidden', {configurable:true, value:true}); Object.defineProperty(document, 'visibilityState', {configurable:true, value:'hidden'}); document.dispatchEvent(new Event('visibilitychange'))")
    expect(page.locator('.home-atmosphere')).to_have_attribute('data-running', 'false')
    page.wait_for_timeout(150)
    hidden_draws = page.evaluate('window.__sceneDraws')
    page.wait_for_timeout(300)
    assert page.evaluate('window.__sceneDraws') == hidden_draws, (width, mode, 'hidden tab still renders')
    page.evaluate("delete document.hidden; delete document.visibilityState; document.dispatchEvent(new Event('visibilitychange'))")
    expect(page.locator('.home-atmosphere')).to_have_attribute('data-running', 'true')
    page.wait_for_function(f'window.__sceneDraws > {hidden_draws}')

    page.locator('#examples').scroll_into_view_if_needed()
    page.wait_for_timeout(200)
    offscreen_draws = page.evaluate('window.__sceneDraws')
    page.wait_for_timeout(400)
    assert page.evaluate('window.__sceneDraws') == offscreen_draws, (width, mode, 'offscreen still renders')
    page.evaluate('scrollTo(0, 0)')
    page.wait_for_function(f'window.__sceneDraws > {offscreen_draws}')

    # Hold the daylight frame so re-creating the WebGL canvas cannot hide a restart.
    if mode == 'light':
        page.locator('.motion-toggle').click()
        expect(page.locator('.home-atmosphere')).to_have_attribute('data-running', 'false')
        # Locator screenshots also include overlapping controls. Match their hover state.
        page.mouse.move(0, 0)
        page.wait_for_timeout(300)
        before_flight = bird.bounding_box()
        before_sky = pixels(canvas)
    toggle = page.locator('.public-preferences button').last
    outgoing = canvas.element_handle()
    toggle.click()
    next_mode = 'dark' if mode == 'light' else 'light'
    expect(root).to_have_attribute('data-theme', next_mode)
    page.wait_for_timeout(200)
    # Outgoing GPU resources must survive the visual overlap, with their frame frozen.
    assert outgoing.evaluate('el => el.isConnected && !el.getContext("webgl2").isContextLost()'), (width, mode, 'canvas released during fade')
    frozen_draws = outgoing.get_attribute('data-scene-draws')
    page.wait_for_timeout(250)
    assert outgoing.get_attribute('data-scene-draws') == frozen_draws, (width, mode, 'outgoing scene still renders')
    page.wait_for_timeout(1100)
    assert not outgoing.evaluate('el => el.isConnected'), (width, mode, 'outgoing canvas retained after fade')
    expect(page.locator('.scene-layer:visible')).to_have_count(1)
    expect(page.locator(f'.scene-layer.{"night" if next_mode == "dark" else "day"}')).to_be_visible()
    toggle.click()
    expect(root).to_have_attribute('data-theme', mode)
    page.wait_for_timeout(1500)

    if mode == 'light':
        expect(canvas).to_be_visible(timeout=15000)
        page.wait_for_function("getComputedStyle(document.querySelector('.day-sky-canvas')).opacity === '1'")
        page.mouse.move(0, 0)
        page.wait_for_timeout(300)
        after_flight = bird.bounding_box()
        assert abs(after_flight['x'] - before_flight['x']) < 1, (width, 'flight restarted')
        assert abs(after_flight['y'] - before_flight['y']) < 1, (width, 'glide restarted')
        resumed_difference = mean_difference(before_sky, pixels(canvas))
        assert resumed_difference < 1.0, (width, 'clouds restarted', resumed_difference)
        page.locator('.motion-toggle').click()

    page.emulate_media(reduced_motion='reduce')
    expect(page.locator('.home-atmosphere')).to_have_attribute('data-running', 'false')
    expect(page.locator('.motion-toggle')).to_have_count(0)
    page.wait_for_timeout(250)
    reduced_draws = page.evaluate('window.__sceneDraws')
    page.wait_for_timeout(400)
    assert page.evaluate('window.__sceneDraws') == reduced_draws
    if mode == 'light':
        expect(page.locator('.day-sky-canvas')).to_have_count(0)
        expect(page.locator('.cloud.near')).to_be_visible()
        assert page.locator('.flock').evaluate('el => el.getAnimations({subtree:true}).length === 0')
    page.screenshot(path=args.screenshots / f'reduced-{width}-{mode}.png')
    page.emulate_media(reduced_motion='no-preference')
    expect(page.locator('.home-atmosphere')).to_have_attribute('data-running', 'true')
    page.wait_for_function(f'window.__sceneDraws > {reduced_draws}')
    page.wait_for_timeout(900)
    page.screenshot(path=args.screenshots / f'home-{width}-{mode}.png')
    assert not errors, errors
    context.close()
    print(json.dumps({'width': width, 'mode': mode, 'movingPixels': motion_pixels, 'pause': True,
                      'offscreen': True, 'hiddenTabEvent': True, 'reducedMotion': True, 'themeSwitch': True}), flush=True)


def check_fallback(browser, args):
    context = browser.new_context(viewport={'width': 390, 'height': 850}, locale='zh-CN', color_scheme='light')
    context.route('**/*', lambda route: intercept(route, args.port, {'site_name': 'Passion API'}))
    context.add_init_script('''
      const original = HTMLCanvasElement.prototype.getContext;
      HTMLCanvasElement.prototype.getContext = function(kind, ...args) {
        return kind.startsWith('webgl') ? null : original.call(this, kind, ...args);
      };
    ''')
    page = context.new_page()
    page.goto(f'http://127.0.0.1:{args.port}/home')
    expect(page.locator('.day')).to_be_visible()
    expect(page.locator('.cloud.near')).to_be_visible()
    expect(page.locator('.primary')).to_be_visible()
    cloud = page.locator('.cloud.near')
    assert cloud.evaluate('el => el.getAnimations().some(a => a.playState === "running")')
    page.locator('.motion-toggle').click()
    assert cloud.evaluate('el => el.getAnimations().every(a => a.playState === "paused")')
    page.emulate_media(reduced_motion='reduce')
    expect(page.locator('.motion-toggle')).to_have_count(0)
    assert cloud.evaluate('el => el.getAnimations().length === 0')
    page.emulate_media(reduced_motion='no-preference')
    expect(page.locator('.motion-toggle')).to_have_attribute('aria-pressed', 'true')
    assert cloud.evaluate('el => el.getAnimations()[0].playState === "paused"')
    page.locator('.public-preferences button').last.click()
    expect(page.locator('.relay-scene-unavailable')).to_be_attached(timeout=15000)
    expect(page.locator('.night')).to_be_visible()
    expect(page.locator('h1')).to_be_visible()
    expect(page.locator('.primary')).to_be_visible()
    context.close()
    print('WebGL unavailable preserves drifting fallback, pause, reduced motion and usable theme controls', flush=True)


def check_rapid_switch(browser, args, width):
    context = browser.new_context(viewport={'width': width, 'height': 850}, has_touch=width < 1024,
                                  locale='zh-CN', color_scheme='light', service_workers='block')
    context.route('**/*', lambda route: intercept(route, args.port, {'site_name': 'Passion API'}))
    page = context.new_page()
    errors = []
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.goto(f'http://127.0.0.1:{args.port}/home')
    canvas = page.locator('.day-sky-canvas.is-ready')
    expect(canvas).to_be_visible(timeout=25000)
    page.locator('.motion-toggle').click()
    page.mouse.move(0, 0)
    page.wait_for_timeout(800)
    original = canvas.element_handle()
    before = pixels(canvas)
    toggle = page.locator('.public-preferences button').last
    for _ in range(3):
        toggle.click()
        page.wait_for_timeout(140)
        assert original.evaluate('el => el.isConnected && !el.getContext("webgl2").isContextLost()')
        toggle.click()
        page.wait_for_timeout(140)
    page.mouse.move(0, 0)
    page.wait_for_timeout(1500)
    assert original.evaluate('el => el === document.querySelector(".day-sky-canvas")'), (width, 'rapid switch recreated day canvas')
    expect(page.locator('.relay-scene-canvas')).to_have_count(0)
    expect(page.locator('.home-atmosphere')).to_have_attribute('data-running', 'false')
    after = pixels(canvas)
    # The locator screenshot includes the header. Compare the scene below its text rasterization.
    scene_bounds = (0, 72, before.width, before.height)
    difference = changed(before.crop(scene_bounds), after.crop(scene_bounds))
    before.save(args.screenshots / f'rapid-before-{width}.png')
    after.save(args.screenshots / f'rapid-after-{width}.png')
    assert difference == 0, (width, 'rapid switch changed paused frame', difference)
    page.screenshot(path=args.screenshots / f'rapid-switch-{width}.png')
    assert not errors, errors
    context.close()
    print(f'Rapid repeated theme switches preserve the same paused canvas at {width}px', flush=True)


def check_context_loss(browser, args, width):
    context = browser.new_context(viewport={'width': width, 'height': 850}, locale='zh-CN', color_scheme='light')
    context.route('**/*', lambda route: intercept(route, args.port, {'site_name': 'Passion API'}))
    page = context.new_page()
    page.goto(f'http://127.0.0.1:{args.port}/home')
    canvas = page.locator('.day-sky-canvas.is-ready')
    expect(canvas).to_be_visible(timeout=25000)
    if width == 390:
        page.locator('.motion-toggle').click()
    canvas.evaluate('''canvas => {
      window.contextControl = canvas.getContext('webgl2').getExtension('WEBGL_lose_context');
      window.contextControl.loseContext();
    }''')
    expect(page.locator('.day-sky-canvas.is-ready')).to_have_count(0)
    expect(page.locator('.cloud.near')).to_be_visible()
    expect(page.locator('.primary')).to_be_visible()
    assert page.evaluate('document.documentElement.scrollWidth <= innerWidth')
    page.evaluate('window.contextControl.restoreContext()')
    expect(canvas).to_be_visible(timeout=15000)
    expect(page.locator('.home-atmosphere')).to_have_attribute('data-running', 'false' if width == 390 else 'true')
    page.wait_for_timeout(900)
    frame_a = pixels(canvas)
    assert len(frame_a.resize((80, 80)).getcolors(6401)) > 5, (width, 'blank restored canvas')
    page.wait_for_timeout(600)
    motion_pixels = changed(frame_a, pixels(canvas))
    assert (motion_pixels == 0 if width == 390 else motion_pixels > 20), (width, 'restored motion', motion_pixels)
    context.close()
    print(f'Context loss and recovery preserve fallback, controls and motion state at {width}px', flush=True)


def check_flight_resize(browser, args):
    context = browser.new_context(viewport={'width': 1440, 'height': 960}, locale='zh-CN', color_scheme='light')
    context.route('**/*', lambda route: intercept(route, args.port, {'site_name': 'Passion API'}))
    page = context.new_page()
    page.goto(f'http://127.0.0.1:{args.port}/home')
    expect(page.locator('.day-sky-canvas.is-ready')).to_be_visible(timeout=25000)
    page.locator('.motion-toggle').click()
    page.evaluate('''async () => {
      window.paths = [...document.querySelectorAll('.flock span')].map(el => el.getAnimations()[0]);
      await Promise.all(paths.map(animation => animation.ready));
      window.clocks = paths.map(animation => animation.currentTime);
    }''')
    for width, height in [(320, 568), (844, 390), (390, 844), (768, 1024), (1440, 960)]:
        page.set_viewport_size({'width': width, 'height': height})
        page.evaluate('() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))')
        assert page.locator('.flock span').evaluate_all('''nodes => nodes.length === 5 && nodes.every((bird, i) => {
            const track = bird.getAnimations()[0];
            return track === paths[i] && track.currentTime === clocks[i] && track.playState === 'paused';
        })'''), (width, 'resize lost flight phase')
        page.screenshot(path=args.screenshots / f'resize-{width}.png')
        # Sample a full pass. Do not rely on one frame to prove clearance from text.
        assert page.evaluate('''() => {
            const top = document.querySelector('header').getBoundingClientRect().bottom;
            const bottom = document.querySelector('h1').getBoundingClientRect().top;
            for (const [i, track] of paths.entries()) {
                const bird = track.effect.target;
                for (let ms = 0; ms < 48000; ms += 400) {
                    track.currentTime = ms;
                    const rect = bird.getBoundingClientRect();
                    if (rect.left < innerWidth && rect.right > 0 && (rect.top < top || rect.bottom > bottom)) return false;
                }
                track.currentTime = clocks[i];
            }
            return document.documentElement.scrollWidth <= innerWidth;
        }'''), (width, 'flight crosses navigation or title')
    context.close()
    print('Flight paths stay clear of navigation and title and retain their clocks through resize', flush=True)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path, default=Path('/tmp/passion-home-sky'))
    args = parser.parse_args()
    args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
        check_flight_resize(browser, args)
        check_fallback(browser, args)
        for width in (1440, 390, 320, 768):
            for mode in ('light', 'dark'):
                check(browser, args, width, mode)
        for width in (1440, 390):
            check_context_loss(browser, args, width)
            check_rapid_switch(browser, args, width)
        browser.close()


if __name__ == '__main__':
    main()
