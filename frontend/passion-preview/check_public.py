"""Exercise public entry points using local fixtures. Never send live auth requests."""

import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

from check_keys import USER, mock_api
from workspace_assertions import assert_day_sky, assert_placeholder_typography


def intercept(route, port, settings):
    request = route.request
    url = urlsplit(request.url)
    if url.hostname != '127.0.0.1' or url.port != port or request.method != 'GET':
        return route.abort()
    if request.resource_type == 'document':
        response = route.fetch(max_redirects=0)
        # Vite injects public settings before the application can issue a browser request.
        serialized = json.dumps(settings).replace('<', '\\u003c')
        html = response.text().replace('</head>', f'<script>window.__APP_CONFIG__={serialized}</script></head>')
        return route.fulfill(response=response, body=html)
    if url.path.startswith('/api/'):
        data = settings if url.path == '/api/v1/settings/public' else {}
        return route.fulfill(json={'code': 0, 'data': data})
    return route.continue_()


def assert_mobile_hero_centered(page):
    header = page.locator('.public-home > header').bounding_box()
    mark = page.locator('.hero-mark').bounding_box()
    actions = page.locator('.cta').bounding_box()
    rail = page.locator('.families-viewport').bounding_box()
    top_gap = mark['y'] - (header['y'] + header['height'])
    bottom_gap = rail['y'] - (actions['y'] + actions['height'])
    assert min(top_gap, bottom_gap) >= 0 and abs(top_gap - bottom_gap) < 2, (top_gap, bottom_gap)


def check_lighting(page, args, width, mode):
    button = page.locator('.hero-mark')
    expect(button).to_have_attribute('aria-pressed', 'false')
    if width == 1440:
        # Compare rendered light on the actual background with no pointer events.
        # A nonzero change in the light's coordinates alone can be imperceptible.
        page.evaluate("""() => {
          const canvas = document.querySelector('.hero-mark canvas')
          const paper = getComputedStyle(document.querySelector('.public-home')).backgroundColor
          const ctx = document.createElement('canvas').getContext('2d', {willReadFrequently: true})
          ctx.canvas.width = ctx.canvas.height = 96
          const scale = canvas.width / 1080
          window.readGlow = () => {
            ctx.fillStyle = paper
            ctx.fillRect(0, 0, 96, 96)
            ctx.drawImage(canvas, 348*scale, 168*scale, 384*scale, 384*scale, 0, 0, 96, 96)
            return ctx.getImageData(0, 0, 96, 96).data
          }
          window.glowChanged = () => {
            const next = window.readGlow()
            let changed = 0
            for (let i = 0; i < next.length; i += 4) {
              if ([0, 1, 2].some(c => Math.abs(next[i+c] - window.initialGlow[i+c]) >= 5)) changed++
            }
            return changed > 100
          }
          const light = document.querySelector('.public-home').dataset.theme === 'light'
          window.edgeContrast = () => {
            const pixels = window.readGlow()
            // Two patches just outside the left stem and right bowl, over the real paper.
            const at = (x, y) => pixels[(y * 96 + x) * 4]
            // The near side darkens on paper and brightens on black.
            const contrast = at(27, 51) - at(71, 43)
            return light ? -contrast : contrast
          }
          window.initialGlow = window.readGlow()
        }""")
        page.wait_for_function('window.glowChanged()', polling=200)
    if width in (390, 1440):
        # Capture the actual red, blue and green contributions through the transition.
        button.evaluate("""button => button.addEventListener('click', () => {
          const canvas = button.querySelector('canvas'), ctx = canvas.getContext('2d')
          const scale = canvas.width / 1080
          const start = performance.now()
          window.colorFrames = new Promise(resolve => {
            const frames = []
            function sample(t) {
              const pixel = (x, y, channel) => {
                const c = ctx.getImageData((540+x)*scale, (360+y)*scale, 1, 1).data
                return (c[channel] - Math.min(...c.slice(0, 3))) * c[3] / 255
              }
              frames.push([pixel(-95, -22, 0), pixel(104, -24, 2), pixel(-4, 90, 1)])
              if (t - start < 850) requestAnimationFrame(sample)
              else resolve(frames)
            }
            requestAnimationFrame(sample)
          })
        }, {once:true})""")
    if width < 1024:
        button.tap()
    else:
        button.click()
    expect(button).to_have_attribute('aria-pressed', 'true')
    # Probe the light outside the P, in design coordinates independent of screen density.
    probe = """active => {
      const canvas = document.querySelector('.hero-mark canvas')
      const ctx = canvas.getContext('2d')
      const pixel = (x, y) => ctx.getImageData((540 + x) * canvas.width / 1080, (360 + y) * canvas.height / 720, 1, 1).data
      const left = pixel(-95, -22), right = pixel(104, -24), bottom = pixel(-4, 90)
      if (!active) return [left, right, bottom].every(([r,g,b]) => Math.max(r,g,b) - Math.min(r,g,b) < 4)
      return left[0] > left[2] + 35 && right[2] > right[0] + 35 && bottom[1] > bottom[0] + 25
        && [left, right, bottom].every(p => p[3] > 10) && pixel(-12,-64)[3] === 255
    }"""
    page.wait_for_function(probe, arg=True)
    # Check persistence beyond the previous one-shot pulse and capture the settled glow.
    if width in (390, 1440):
        frames = page.evaluate('window.colorFrames')
        for samples in zip(*frames):
            assert samples[-1] > 5, (mode, width, samples)
            assert sum(.1 < value / samples[-1] < .9 for value in samples) >= 2, (mode, width, samples)
        expect(button).to_have_attribute('aria-pressed', 'true')
        assert page.evaluate(probe, True)
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'spectrum-{width}-{mode}.png')
    if width == 1440:
        page.evaluate('window.initialGlow = window.readGlow()')
        page.wait_for_function('window.glowChanged()', polling=200)
        theme = page.locator('.public-preferences button').last
        theme.click()
        expect(button).to_have_attribute('aria-pressed', 'true')
        page.wait_for_function(probe, arg=True)
        theme.click()
    if width < 1024:
        button.tap()
    else:
        button.press('Space')
    expect(button).to_have_attribute('aria-pressed', 'false')
    page.wait_for_function(probe, arg=False)


def check_mobile_motion(browser, args, mode):
    context = browser.new_context(viewport=dict(width=390, height=844), has_touch=True, is_mobile=True,
                                  locale='zh-CN', color_scheme=mode, reduced_motion='reduce', service_workers='block')
    context.add_init_script(f"localStorage.setItem('theme', '{mode}')")
    context.route('**/*', lambda route: intercept(route, args.port, dict(site_name='Passion API')))
    page = context.new_page()
    page.goto(f'http://127.0.0.1:{args.port}/home')
    viewport = page.locator('.families-viewport')
    rail = page.locator('.families-track')
    caption = page.locator('.capabilities li.current button > span:first-child')
    menu = page.locator('.nav-trigger')
    motion = page.get_by_role('switch', name='首屏动画')
    expect(page.locator('.public-home')).to_have_attribute('data-theme', mode)
    expect(rail).to_have_css('animation-name', 'none')
    expect(caption).to_have_css('animation-name', 'none')
    viewport.evaluate('el => { el.scrollLeft = 120 }')
    expect(viewport).to_have_js_property('scrollLeft', 120)
    menu.tap()
    expect(motion).not_to_be_checked()
    motion.tap()
    expect(motion).to_be_checked()
    menu.tap()
    expect(caption).not_to_have_css('animation-name', 'none')
    expect(viewport).to_have_js_property('scrollLeft', 0)
    viewport.tap()
    expect(rail).to_have_css('animation-play-state', 'running')
    start = rail.bounding_box()['x']
    page.wait_for_function("x => document.querySelector('.families-track').getBoundingClientRect().x < x - 6", arg=start, timeout=2500)
    check_lighting(page, args, 390, f'{mode}-motion')
    expect(page.locator('.capabilities li').nth(1)).to_be_visible(timeout=5500)
    menu.tap()
    motion.press('Space')
    expect(motion).not_to_be_checked()
    expect(rail).to_have_css('animation-name', 'none')
    expect(page.locator('.capabilities li').first).to_be_visible()
    context.close()
    print('mobile hero motion', mode, 'passed', flush=True)


def check_entry_header(page):
    actions = page.locator('.entry-header-actions')
    expect(actions.locator('.public-preferences')).to_be_visible()
    expect(page.locator('.entry-bottom .public-preferences')).to_have_count(0)
    header = page.locator('.auth-shell > header').bounding_box()
    brand = page.locator('.entry-brand').bounding_box()
    controls = actions.bounding_box()
    assert brand['x'] + brand['width'] <= controls['x'], (brand, controls)
    assert controls['x'] + controls['width'] <= page.viewport_size['width'], controls
    assert header['y'] <= controls['y'] and controls['y'] + controls['height'] <= header['y'] + header['height'], controls


def check_entry_inputs(page, args, width, mode, path):
    email = page.locator('#email')
    frame = email.locator('..')
    page.locator('h1').click()
    page.mouse.move(0, 0)
    neutral = '255, 255, 255' if mode == 'dark' else '0, 0, 0'
    border, hover, focus = ('0.14', '0.24', '0.7') if mode == 'dark' else ('0.08', '0.21', '0.48')
    expect(frame).to_have_css('border-width', '0px')
    expect(frame).to_have_css('border-radius', '8px')
    expect(frame).to_have_css('background-color', 'rgb(10, 10, 10)' if mode == 'dark' else 'rgb(255, 255, 255)')
    expect(frame).to_have_css('box-shadow', f'rgba({neutral}, {border}) 0px 0px 0px 1px')
    expect(email).to_have_css('font-size', '16px')
    expect(email).to_have_css('line-height', '24px')
    assert_placeholder_typography(email)
    assert email.evaluate("el => getComputedStyle(el, '::placeholder').color") == 'rgb(143, 143, 143)'
    before = frame.bounding_box()
    assert before['height'] == (44 if width < 1024 else 40), (width, mode, before)
    if width >= 1024:
        email.hover()
        expect(frame).to_have_css('box-shadow', f'rgba({neutral}, {hover}) 0px 0px 0px 1px')
    email.click()
    expect(frame).to_have_css('outline-style', 'none')
    expect(frame).to_have_css('box-shadow', f'rgba({neutral}, {focus}) 0px 0px 0px 1px')
    assert frame.evaluate("el => getComputedStyle(el, '::before').content") == 'none'
    assert frame.bounding_box() == before, (width, mode, before, frame.bounding_box())
    if args.screenshots:
        page.screenshot(path=args.screenshots / f'{path}-input-focused-{width}-{mode}.png', animations='disabled', full_page=True)
    email.evaluate("el => el.setAttribute('aria-invalid', 'true')")
    danger = frame.evaluate("el => getComputedStyle(el).getPropertyValue('--p-color-danger').trim()")
    danger_rgb = 'rgb(%d, %d, %d)' % tuple(bytes.fromhex(danger.removeprefix('#')))
    expect(frame).to_have_css('box-shadow', f'{danger_rgb} 0px 0px 0px 1px, rgba(0, 0, 0, 0) 0px 0px 0px 4px')
    email.evaluate("el => el.removeAttribute('aria-invalid')")
    if width >= 1024:
        email.evaluate('el => { el.disabled = true }')
        email.hover()
        expect(frame).to_have_css('box-shadow', f'rgba({neutral}, {border}) 0px 0px 0px 1px')
        email.evaluate('el => { el.disabled = false; el.focus() }')
    email.press('Tab')
    expect(page.locator('#password')).to_be_focused()
    page.locator('h1').click()


def check(browser, args, width, mode):
    settings = dict(site_name='Passion API', api_base_url='https://api.example.invalid',
                    registration_enabled=True, affiliate_enabled=True, password_reset_enabled=True,
                    registration_qq_numeric_only=True, registration_email_suffix_whitelist=['@qq.com'],
                    login_agreement_enabled=True, login_agreement_mode='modal',
                    login_agreement_documents=[{'id': 'terms', 'title': '用户协议'}, {'id': 'privacy', 'title': '隐私政策'}])
    height = {320: 568, 390: 844, 440: 956, 1280: 720, 1024: 768}.get(width, 960)
    context = browser.new_context(viewport={'width': width, 'height': height},
                                  has_touch=width < 1024, locale='zh-CN', color_scheme=mode,
                                  reduced_motion='no-preference', service_workers='block')
    context.add_init_script(f"localStorage.setItem('theme', '{mode}')")
    context.route('**/*', lambda route: intercept(route, args.port, settings))
    page = context.new_page()
    errors = []
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.set_default_timeout(6000)
    for path in ('home', 'login', 'register'):
        page.goto(f'http://127.0.0.1:{args.port}/{path}')
        root = page.locator('.public-home' if path == 'home' else '.auth-shell')
        expect(root).to_have_attribute('data-theme', mode, timeout=15000)
        assert_day_sky(root, mode)
        expect(page.locator('h1')).to_contain_text('Passion API')
        expect(page.locator('.floating-support, .trial-welcome')).to_have_count(0)
        if path == 'home':
            expect(page.locator('.brand .gateway-mark')).to_be_visible()
            expect(page.locator('#preview')).to_be_visible()
            expect(page.locator('.address code')).to_have_text('https://api.example.invalid/v1')
            expect(page.locator('.hero-mark canvas')).to_have_count(1)
            page.wait_for_function("document.querySelector('.hero-mark canvas')?.width >= 1080")
            expect(page.locator('.families:not(.families-clone) li')).to_have_count(6)
            if mode == 'dark':
                dark_visual = page.locator('.public-home').evaluate("""el => {
                  const paper = getComputedStyle(el).backgroundColor.match(/[\\d.]+/g).slice(0, 3).map(Number)
                  return {
                    paper,
                    mark: el.querySelector('.hero-mark svg'),
                    canvas: getComputedStyle(el.querySelector('.hero-mark canvas')),
                  }
                }""")
                assert max(dark_visual['paper']) <= 8, dark_visual
                assert dark_visual['mark'] is None, dark_visual
                assert dark_visual['canvas']['width'] != '0px', dark_visual
            expect(page.locator('h1')).to_have_text('Passion API')
            page.evaluate('document.fonts.ready')
            mark = page.locator('.hero-mark').bounding_box()
            title = page.locator('h1').bounding_box()
            buttons = page.locator('.cta a').all()
            assert abs(mark['x'] + mark['width'] / 2 - width / 2) < 48
            expect(page.locator('h1')).to_have_css('font-weight', '400')
            title_size = '44px' if width < 360 else '48px' if width <= 960 else '64px'
            expect(page.locator('h1')).to_have_css('font-size', title_size)
            if width <= 960:
                assert mark['y'] + mark['height'] <= title['y']
                first, second = [button.bounding_box() for button in buttons]
                if width <= 400:
                    assert first['width'] == second['width'] == width - 48
                    assert second['y'] - first['y'] == first['height'] + 12
                else:
                    assert first['y'] == second['y'] and first['x'] + first['width'] < second['x']
                assert abs(first['x'] + second['x'] + second['width'] - width) < 2
                assert first['height'] >= 44 and second['height'] >= 44
                assert_mobile_hero_centered(page)
            else:
                assert title['x'] + title['width'] <= mark['x'] + 16
                assert mark['x'] + mark['width'] <= page.locator('.capabilities').bounding_box()['x'] + 16
            family_row = page.locator('.families:not(.families-clone)').bounding_box()
            if width not in (320, 1280):
                assert family_row['y'] + family_row['height'] <= height + 1, (width, family_row)
            if width in (1440, 1280, 1024, 961):
                # The single-line title shares the grid with the mark and capability list.
                expected_y = {1440: 382, 1280: 326, 1024: 286, 961: 376}[width]
                assert abs(title['y'] - expected_y) <= 1, (width, title)
                assert title['height'] == 64
                assert buttons[0].bounding_box()['y'] - title['y'] == (120 if width == 961 else 112)
            if width == 390:
                title_gap = title['y'] - (mark['y'] + mark['height'])
                assert 16 <= title_gap <= 80 and first['y'] > title['y'] + title['height'], (title, mark, first)
                row = page.locator('.capabilities .current button')
                row.tap()
                expect(row).to_have_attribute('aria-expanded', 'true')
                row.tap()
                expect(row).to_have_attribute('aria-expanded', 'false')
            check_lighting(page, args, width, mode)
            if width == 1440:
                expect(page.locator('.brand .pixel-yolk, .signature .pixel-yolk')).to_have_count(0)
                for menu in ('products', 'resources'):
                    item = page.locator(f'[data-menu="{menu}"]')
                    item.locator('button').hover()
                    panel = item.locator('.nav-dropdown-panel')
                    expect(panel).to_be_visible()
                    assert panel.bounding_box()['width'] == width
                    panel.locator('a').first.hover()
                    expect(panel).to_be_visible()
                    page.keyboard.press('Escape')
                    expect(panel).to_be_hidden()
                for capability in page.locator('.capabilities button').all():
                    capability.hover()
                    expect(capability).to_have_attribute('aria-expanded', 'true')
                    page.mouse.move(720, 40)
                    expect(capability).to_have_attribute('aria-expanded', 'false')
                # Idle motion alone changes the bitmap. Require the shadow or glow to
                # follow the cursor and stay on its side after the old idle timeout.
                cx, cy = mark['x'] + mark['width'] / 2, mark['y'] + mark['height'] / 2
                threshold = 45 if mode == 'dark' else 24
                page.mouse.move(cx - 120, cy)
                page.wait_for_function('limit => window.edgeContrast() > limit', arg=threshold, timeout=1100)
                page.mouse.move(cx + 120, cy)
                page.wait_for_function('limit => window.edgeContrast() < -limit', arg=threshold, timeout=1100)
                page.wait_for_timeout(2300)
                contrast = page.evaluate('window.edgeContrast()')
                assert contrast < -threshold, (mode, contrast)
                if mode == 'light':
                    # The shadow stays outside the black strokes, with no colored tint.
                    assert page.evaluate('''() => {
                      const pixels = window.readGlow()
                      const rgb = (x, y) => pixels.slice((y * 96 + x) * 4, (y * 96 + x) * 4 + 3)
                      const shadow = rgb(71, 43)
                      return Math.max(...shadow) < 230 && Math.max(...shadow) - Math.min(...shadow) <= 1
                        && [...rgb(30, 51), ...rgb(69, 43)].every(value => value <= 1)
                    }''')
            if width < 880:
                trigger = page.locator('.nav-trigger')
                trigger.tap()
                expect(page.locator('#home-links')).to_be_visible()
                assert page.locator('#home-links').bounding_box()['width'] == width
                for menu in ('products', 'resources'):
                    toggle = page.locator(f'[data-menu="{menu}"] button')
                    toggle.tap()
                    expect(toggle).to_have_attribute('aria-expanded', 'true')
                    toggle.tap()
                    expect(toggle).to_have_attribute('aria-expanded', 'false')
                page.keyboard.press('Escape')
                expect(trigger).to_be_focused()
                expect(page.locator('#home-links')).to_be_hidden()
                trigger.tap()
            # The public home no longer exposes a separate customer-service
            # button; support is available from the signed-in workspace toolbar.
            expect(page.locator('.support')).to_have_count(0)
            if width < 880:
                page.keyboard.press('Escape')
                expect(page.locator('#home-links')).to_be_hidden()
            page.locator('h1').click()
        elif path == 'login':
            dialog = page.get_by_role('dialog')
            expect(dialog).to_be_visible()
            expect(page.locator('#email')).to_be_disabled()
            expect(dialog.get_by_role('link')).to_have_count(2)
            if args.screenshots:
                page.screenshot(path=args.screenshots / f'terms-{width}-{mode}.png', animations='disabled')
            dialog.get_by_role('button').first.click()
            expect(page.locator('#email')).to_be_disabled()
            page.locator('.notice button').click()
            expect(dialog).to_be_visible()
            dialog.get_by_role('button').last.click()
            expect(dialog).not_to_be_visible()
        if path != 'home':
            expect(page.locator('.entry-brand .gateway-mark')).to_be_visible()
            check_entry_header(page)
            expect(page.locator('link[rel="icon"]')).to_have_attribute('href', '/favicon.svg')
            expect(page.locator('link[rel="apple-touch-icon"]')).to_have_attribute('href', '/logo-passion-api-monochrome.png')
            assert page.locator('main').bounding_box()['width'] == min(width - 32, 320 if path == 'login' else 552)
            expect(page.locator('h1')).to_have_css('font-size', '24px' if path == 'register' and width < 640 else '32px')
            expect(page.locator('#email')).to_be_visible()
            expect(page.locator('#email')).to_be_enabled()
            check_entry_inputs(page, args, width, mode, path)
            if path == 'login':
                expect(page.locator('#password')).to_be_visible()
                expect(page.locator('[data-testid="email-login-continue"]')).to_have_count(0)
                expect(page.locator('.entry-submit')).to_have_text('登录')
                header = page.locator('.auth-shell > header').bounding_box()
                main = page.locator('main').bounding_box()
                bottom = page.locator('.entry-bottom').bounding_box()
                if width < 640:
                    available_top = header['y'] + header['height']
                    available_bottom = bottom['y']
                    main_center = main['y'] + main['height'] / 2
                    available_center = (available_top + available_bottom) / 2
                    assert abs(main_center - available_center) < 2, (width, mode, main_center, available_center)
                    if main['y'] + main['height'] + bottom['height'] + 32 <= height:
                        assert abs(bottom['y'] + bottom['height'] - (height - 16)) < 2, (width, mode, bottom)
                    assert bottom['y'] >= main['y'] + main['height'] + 16, (width, mode, main, bottom)
                else:
                    available_top = header['y'] + header['height']
                    available_bottom = bottom['y']
                    main_center = main['y'] + main['height'] / 2
                    available_center = (available_top + available_bottom) / 2
                    assert abs(main_center - available_center) < 2, (width, mode, main_center, available_center)
                page.locator('#email').fill('fixture@example.invalid')
                expect(page.locator('a[href="/forgot-password"]')).to_be_visible()
            else:
                expect(page.locator('[data-testid="register-email-continue"]')).to_have_count(0)
                assert page.locator('.entry-submit').evaluate('button => button.form === document.querySelector("#register-email")')
            expect(page.locator('#password')).to_be_visible()
            expect(page.locator('#password')).to_have_attribute('type', 'password')
            page.mouse.move(0, 0)
            page.wait_for_function('''dark => {
              const button = document.querySelector('.entry-submit')
              const [r,g,b] = getComputedStyle(button).backgroundColor.match(/[0-9.]+/g).slice(-3).map(Number)
              return Math.max(r,g,b) - Math.min(r,g,b) < 12 && (dark ? r > 200 : r < 55)
            }''', arg=mode == 'dark')
            page.locator('button[aria-controls="password"]').click()
            expect(page.locator('#password')).to_have_attribute('type', 'text')
            if path == 'register':
                expect(page.locator('#confirmPassword')).to_have_attribute('type', 'password')
                expect(page.locator('#affiliate_code')).to_be_visible()
            page.locator('button[aria-controls="password"]').click()
            page.locator('h1').click()
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), (width, mode, path)
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'{path}-{width}-{mode}.png', animations='disabled', full_page=True)
        if path == 'home':
            expect(page.locator('.announcement')).to_have_count(0)
            page.locator('a[href="#examples"]:visible').last.click()
            expect(page.locator('#examples-heading')).to_be_in_viewport()
            page.locator('#preview .p-segment label').last.click()
            expect(page.locator('#preview strong')).to_contain_text('$')
            page.locator('#examples .p-segment label').last.click()
            expect(page.locator('pre')).to_contain_text('from openai import OpenAI')
            if width < 880:
                page.locator('.nav-trigger').tap()
        else:
            page.locator('#email').fill('fixture@example.invalid')
        theme_toggle = page.locator('.public-preferences button').last
        theme_toggle.click()
        expect(root).to_have_attribute('data-theme', 'dark' if mode == 'light' else 'light')
        theme_toggle.click()
        expect(root).to_have_attribute('data-theme', mode)
        def change_language():
            switch = page.locator('.public-preferences button').first
            if path == 'home' and width < 880 and not switch.is_visible():
                page.locator('.nav-trigger').tap()
            switch.click()

        change_language()
        expect(page.locator('html')).to_have_attribute('lang', 'en')
        if path != 'home':
            expect(page.locator('#email')).to_have_value('fixture@example.invalid')
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), (width, mode, path, 'en')
        change_language()
        expect(page.locator('html')).to_have_attribute('lang', 'zh')
    assert not errors, errors
    context.close()
    print(f'home login register {width} {mode} passed', flush=True)


def check_login_submit(browser, args, touch):
    settings = dict(site_name='Passion API', registration_enabled=True)
    context = browser.new_context(viewport=dict(width=390 if touch else 1280, height=800),
                                  has_touch=touch, service_workers='block')
    submissions = []

    def respond(route):
        request = route.request
        url = urlsplit(request.url)
        if (url.hostname == '127.0.0.1' and url.port == args.port and request.method == 'POST'
                and url.path == '/api/v1/auth/login'):
            submissions.append(request.post_data_json)
            return route.fulfill(json={'code': 0, 'data': {
                'requires_2fa': True, 'temp_token': 'fixture-temp', 'user_email_masked': 'f***@example.invalid'
            }})
        if (url.hostname == '127.0.0.1' and url.port == args.port and request.method == 'GET'
                and url.path == '/api/v1/settings/public'):
            return route.fulfill(json={'code': 0, 'data': settings})
        if request.resource_type == 'document' and request.method == 'GET':
            return intercept(route, args.port, settings)
        if url.hostname == '127.0.0.1' and url.port == args.port and not url.path.startswith('/api/'):
            return route.continue_()
        return route.abort()

    context.route('**/*', respond)
    page = context.new_page()
    page.goto(f'http://127.0.0.1:{args.port}/login')
    expect(page.locator('#email')).to_be_visible()
    expect(page.locator('#password')).to_be_visible()
    page.locator('#email').fill('fixture@example.invalid')
    page.locator('#password').fill('fixture-password')
    if touch:
        page.locator('.entry-submit').tap()
    else:
        page.locator('#password').press('Enter')
    expect(page.get_by_role('dialog')).to_be_visible()
    assert len(submissions) == 1, submissions
    assert submissions[0]['email'] == 'fixture@example.invalid'
    assert submissions[0]['password'] == 'fixture-password'
    context.close()
    print(f'mocked direct login submission and 2FA touch={touch} passed', flush=True)


def check_registration_submit(browser, args, touch):
    settings = dict(site_name='Passion API', registration_enabled=True, email_verify_enabled=True,
                    google_oauth_enabled=touch, login_agreement_enabled=True, login_agreement_mode='checkbox',
                    login_agreement_documents=[{'id': 'terms', 'title': '用户协议'}])
    context = browser.new_context(viewport=dict(width=390 if touch else 1280, height=800),
                                  has_touch=touch, service_workers='block')
    submissions = []

    def respond(route):
        request = route.request
        url = urlsplit(request.url)
        if (url.hostname == '127.0.0.1' and url.port == args.port and request.method == 'POST'
                and url.path == '/api/v1/auth/send-verify-code'):
            submissions.append(request.post_data_json['email'])
            return route.fulfill(json={'code': 0, 'data': {'countdown': 60}})
        return intercept(route, args.port, settings)

    context.route('**/*', respond)
    page = context.new_page()
    page.goto(f'http://127.0.0.1:{args.port}/register')
    if touch:
        page.locator('[data-testid="register-email-continue"]').tap()
    submit = page.locator('.entry-submit')
    expect(submit).to_be_disabled()
    page.locator('#login-agreement-consent').check()
    expect(submit).to_be_enabled()
    page.locator('#email').fill('fixture@example.invalid')
    page.locator('#password').fill('fixture-password')
    page.locator('#confirmPassword').fill('fixture-password')
    if touch:
        submit.tap()
    else:
        page.locator('#confirmPassword').press('Enter')
    expect(page).to_have_url(f'http://127.0.0.1:{args.port}/email-verify')
    assert submissions == ['fixture@example.invalid'], submissions
    context.close()
    print(f'mocked registration submission touch={touch} passed', flush=True)


def check_signed_in(browser, args):
    context = browser.new_context(viewport=dict(width=440, height=956), has_touch=True, service_workers='block')
    context.add_init_script(f"""
      localStorage.setItem('auth_token', 'fixture-only');
      localStorage.setItem('auth_user', JSON.stringify({json.dumps(USER)}));
      localStorage.setItem('user_guide_19_user_v4_interactive', 'true');
    """)

    def respond(route):
        if route.request.resource_type == 'document':
            return intercept(route, args.port, dict(site_name='Passion API', registration_enabled=True))
        if route.request.method == 'GET' and urlsplit(route.request.url).path == '/api/v1/auth/me':
            return route.fulfill(json={'code': 0, 'data': USER})
        return mock_api(route, args.port)

    context.route('**/*', respond)
    page = context.new_page()
    page.goto(f'http://127.0.0.1:{args.port}/home')
    expect(page.locator('.cta .primary')).to_have_attribute('href', '/dashboard')
    page.evaluate('document.fonts.ready')
    assert_mobile_hero_centered(page)
    expect(page.locator('.floating-support')).to_have_count(0)
    page.locator('.cta .primary').tap()
    toolbar = page.get_by_role('toolbar', name='快捷工具栏')
    expect(toolbar).to_be_visible()
    collapsed_toggle = page.locator('[data-test="support-toolbar-toggle"]')
    if collapsed_toggle.get_attribute('aria-expanded') == 'false':
        collapsed_toggle.tap()
    expect(page.locator('[data-test="support-launcher"]')).to_have_count(0)
    expect(page.locator('[data-test="support-trial-tool"]')).to_be_visible()
    page.go_back()
    expect(page.locator('.hero-mark')).to_be_visible()
    expect(page.locator('.floating-support')).to_have_count(0)
    context.close()
    print('signed-in home and workspace support passed', flush=True)


def check_options(browser, args, palette, mode):
    settings = dict(site_name='PassionAPI' * 7, api_base_url='https://api.example.invalid',
                    registration_enabled=True, invitation_code_enabled=True, promo_code_enabled=True,
                    github_oauth_enabled=True, google_oauth_enabled=True, linuxdo_oauth_enabled=True,
                    dingtalk_oauth_enabled=True, oidc_oauth_enabled=True, oidc_oauth_provider_name='Enterprise identity',
                    passkey_enabled=True, password_reset_enabled=True,
                    login_agreement_enabled=True, login_agreement_mode='checkbox',
                    login_agreement_documents=[{'id': 'terms', 'title': '服务协议与个人信息保护政策'}])
    context = browser.new_context(viewport={'width': 320, 'height': 568}, has_touch=True,
                                  locale='zh-CN', color_scheme=mode, reduced_motion='reduce', service_workers='block')
    context.add_init_script(f"localStorage.setItem('theme', '{mode}')")
    context.add_init_script(f"localStorage.setItem('passion-ui.appearance.v1', '{json.dumps({'palette': palette, 'mode': mode})}')")
    context.add_init_script("localStorage.removeItem('sub2api_login_agreement_consent')")
    context.route('**/*', lambda route: intercept(route, args.port, settings))
    page = context.new_page()
    errors = []
    page.on('pageerror', lambda error: errors.append(str(error)))
    for path in ('home', 'login', 'register', 'forgot-password'):
        page.goto(f'http://127.0.0.1:{args.port}/{path}')
        root = page.locator('.public-home' if path == 'home' else '.auth-shell')
        expect(root).to_have_attribute('data-palette', palette, timeout=15000)
        expect(root).to_have_attribute('data-theme', mode)
        if path == 'home':
            check_lighting(page, args, 320, f'{palette}-{mode}-reduced')
        if path in ('login', 'register'):
            check_entry_header(page)
            if path == 'login':
                expect(page.locator('#email').locator('..')).to_have_css('transition-duration', '0s')
            expect(page.locator('.entry-providers')).to_be_visible()
            toggle = page.locator('.entry-providers .entry-text-button')
            expect(toggle).to_have_attribute('aria-expanded', 'false')
            toggle.tap()
            expect(page.locator('.entry-provider-stack')).to_be_visible()
            assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), (palette, mode, path, 'providers')
            expect(page.locator('input[type="checkbox"]')).to_be_visible()
            expect(page.locator('#email')).to_be_disabled()
            page.locator('input[type="checkbox"]').check()
            expect(page.locator('#email')).to_be_enabled()
            if path == 'register':
                expect(page.locator('#email')).to_be_hidden()
                enter = page.locator('[data-testid="register-email-continue"]')
                enter.tap()
                expect(page.locator('#email')).to_be_focused()
                page.locator('#email').fill('draft@example.invalid')
                page.locator('[data-testid="register-email-back"]').tap()
                expect(enter).to_be_focused()
                enter.tap()
                expect(page.locator('#email')).to_have_value('draft@example.invalid')
                expect(page.locator('#invitation_code')).to_be_visible()
                expect(page.locator('#promo_code')).to_be_visible()
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), (palette, mode, path)
        if args.screenshots:
            page.screenshot(path=args.screenshots / f'options-{path}-{palette}-{mode}.png', animations='disabled', full_page=True)
    assert not errors, errors
    context.close()
    print(f'optional fields and long brand {palette} {mode} passed', flush=True)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--port', type=int, default=3000)
    parser.add_argument('--screenshots', type=Path)
    parser.add_argument('--chrome', default='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome')
    args = parser.parse_args()
    if args.screenshots:
        args.screenshots.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path=args.chrome)
        for touch in (False, True):
            check_login_submit(browser, args, touch)
            check_registration_submit(browser, args, touch)
        check_signed_in(browser, args)
        for mode in ('light', 'dark'):
            check_mobile_motion(browser, args, mode)
        for width in (1440, 390, 440, 320, 768, 961, 1024, 1280):
            for mode in ('light', 'dark'):
                check(browser, args, width, mode)
        for palette in ('blue', 'teal', 'coral', 'graphite'):
            for mode in ('light', 'dark'):
                check_options(browser, args, palette, mode)
        browser.close()


if __name__ == '__main__':
    main()
