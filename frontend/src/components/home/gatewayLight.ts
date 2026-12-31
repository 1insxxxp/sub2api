import type { ThemePalette } from '@/components/passion'
import { gatewayPath } from './gatewayMark'

const width = 1080
const height = 720
const cx = width / 2
const cy = height / 2
type Pointer = { x: number; y: number } | null

function smooth(value: number) {
  const t = Math.min(1, Math.max(0, value))
  return t * t * (3 - 2 * t)
}

// Sample the two clockwise strokes once. The outward normals let a nearby
// pointer light the facing edge without also lighting the back of the P.
function sampleContour() {
  const path = document.createElementNS('http://www.w3.org/2000/svg', 'path')
  path.setAttribute('d', gatewayPath)
  const length = path.getTotalLength()
  const points = []
  for (let s = 5; s < length; s += 10) {
    const a = path.getPointAtLength(s - 1)
    const b = path.getPointAtLength(s + 1)
    const span = Math.hypot(b.x - a.x, b.y - a.y)
    if (!span || span > 3) continue // Jump between the two strokes.
    const x = (a.x + b.x) / 2 - 96
    const y = (a.y + b.y) / 2 - 84
    points.push({ x, y, nx: (b.y - a.y) / span, ny: (a.x - b.x) / span,
      angle: Math.atan2(y, x), glow: 0 })
  }
  return points
}

function createContourMask() {
  const points = sampleContour()
  const mask = document.createElement('canvas')
  mask.width = width / 4
  mask.height = height / 4
  const ctx = mask.getContext('2d')
  const brush = document.createElement('canvas')
  brush.width = brush.height = 64
  const ink = brush.getContext('2d')
  if (!ctx || !ink) return
  const glow = ink.createRadialGradient(32, 32, 0, 32, 32, 32)
  glow.addColorStop(0, 'white')
  glow.addColorStop(.36, '#ffffff5c')
  glow.addColorStop(.7, '#ffffff14')
  glow.addColorStop(1, 'transparent')
  ink.fillStyle = glow
  ink.fillRect(0, 0, 64, 64)
  ctx.scale(.25, .25)

  let previous = 0
  let proximity = 0
  return (time: number, pointer: Pointer, color: number, paper: boolean) => {
    const dt = time - previous
    previous = time
    const blend = time ? 1 - Math.exp(-dt / 180) : 1
    const focus = pointer ? smooth((285 - Math.hypot(pointer.x, pointer.y)) / 155) : 0
    proximity += (focus - proximity) * blend
    ctx.globalCompositeOperation = 'copy'
    ctx.globalAlpha = .075 + .45 * color
    ctx.fillRect(0, 0, width, height)
    ctx.globalCompositeOperation = 'lighter'
    const phase = time / 2100 + .25 * Math.sin(time / 1050)
    let x = 0, y = 0, total = 0
    for (const p of points) {
      let target = 0
      if (pointer) {
        const dx = pointer.x - p.x, dy = pointer.y - p.y
        const distance = Math.hypot(dx, dy)
        const facing = smooth(.65 + (p.nx * dx + p.ny * dy) / 32)
        target = facing * (.8 * smooth(1 - distance / 165) + .2 * smooth(1 - distance / 460))
        // A reflection on the ink stays visible when the pointer crosses inside a stroke.
        if (paper) target = Math.max(target, (1 - color) * smooth(1 - distance / 86))
      }
      // Ease brightness per edge, so crossing the mark leaves a short, soft fade.
      p.glow += (target - p.glow) * blend
      const sweep = smooth(Math.cos(p.angle - phase + 2.1))
      const echo = smooth(Math.cos(p.angle + time / 3150 - .7))
      const ambient = sweep * .8 + echo * (.26 + .18 * Math.sin(time / 1250))
      const level = p.glow + (1 - p.glow) * ambient * (1 - proximity * .78)
      x += p.x * level
      y += p.y * level
      total += level
      ctx.globalAlpha = level * (.165 - .065 * color)
      ctx.drawImage(brush, cx + p.x + 26 * p.nx - 102, cy + p.y + 26 * p.ny - 102, 204, 204)
    }
    return { mask, x: x / Math.max(1, total), y: y / Math.max(1, total) }
  }
}

// Keep the spectrum fixed on the glyph. The moving light changes its brightness only.
function buildSpectrum(mark: Path2D, rim: HTMLCanvasElement, dark: boolean, palette: ThemePalette, phoneWidth: number) {
  const map = document.createElement('canvas')
  map.width = width
  map.height = height
  const ctx = map.getContext('2d')
  if (!ctx) return

  ctx.save()
  ctx.translate(cx, cy)
  ctx.scale(1, height / width)
  const falloff = ctx.createRadialGradient(0, 0, 0, 0, 0, cx)
  falloff.addColorStop(0, dark ? '#ffffff45' : '#ffffffad')
  falloff.addColorStop(.24, dark ? '#ffffff30' : '#ffffff84')
  falloff.addColorStop(.45, dark ? '#ffffff1f' : '#ffffff4c')
  falloff.addColorStop(.7, dark ? '#ffffff10' : '#ffffff20')
  falloff.addColorStop(1, '#ffffff00')
  ctx.fillStyle = falloff
  ctx.fillRect(-cx, -cx, width, width)
  ctx.restore()
  ctx.globalAlpha = dark ? .85 : .28
  ctx.drawImage(rim, 0, 0)
  ctx.globalAlpha = 1

  // Place the angular origin inside the P's solid crossbar, away from the aperture.
  const spectrum = ctx.createConicGradient(-Math.PI / 2, cx + 9, cy + 10)
  const top = dark ? '#dd75ff' : '#f498ff'
  spectrum.addColorStop(0, top)
  spectrum.addColorStop(.085, dark ? '#6365ed' : '#5cafff')
  spectrum.addColorStop(.24, palette === 'teal' ? '#00c6ed' : dark ? '#488dff' : '#269aff')
  spectrum.addColorStop(.37, dark ? '#58caff' : '#45fbff')
  spectrum.addColorStop(.5, palette === 'teal' ? '#00ffbd' : dark ? '#5cb694' : '#81ff95')
  spectrum.addColorStop(.63, dark ? '#ffa999' : '#ffff86')
  spectrum.addColorStop(.76, palette === 'coral' ? '#ff533c' : '#ff4a62')
  spectrum.addColorStop(.91, dark ? '#ff499b' : '#ff7999')
  spectrum.addColorStop(1, top)
  ctx.globalCompositeOperation = 'source-in'
  ctx.fillStyle = spectrum
  ctx.fillRect(0, 0, width, height)
  ctx.globalCompositeOperation = 'source-atop'
  ctx.globalAlpha = palette === 'graphite' ? .42 : .10
  ctx.drawImage(rim, 0, 0)

  // A narrow reflection separates the black edge from the broader colored scatter.
  ctx.globalCompositeOperation = dark ? 'lighter' : 'source-over'
  ctx.save()
  ctx.translate(cx - 96 - width, cy - 84)
  ctx.shadowOffsetX = width
  ctx.shadowColor = 'white'
  ctx.shadowBlur = dark ? 18 : 10
  ctx.globalAlpha = dark ? .45 : .92
  ctx.fill(mark)
  ctx.restore()
  ctx.globalAlpha = 1
  if (phoneWidth) {
    // Fade the scatter before the edges of the phone and the text above and below it.
    // The mark is 168 CSS pixels wide on phones, drawn in 192 design units.
    const half = phoneWidth * 96 / 168
    const horizontal = ctx.createLinearGradient(cx - half, cy, cx + half, cy)
    const vertical = ctx.createLinearGradient(cx, cy - 200, cx, cy + 224)
    ctx.globalCompositeOperation = 'destination-in'
    for (const [mask, inset] of [[horizontal, .16], [vertical, .22]] as const) {
      mask.addColorStop(0, 'transparent')
      mask.addColorStop(inset, 'white')
      mask.addColorStop(1 - inset, 'white')
      mask.addColorStop(1, 'transparent')
      ctx.fillStyle = mask
      ctx.fillRect(0, 0, width, height)
    }
  }
  return map
}

// Cache the silhouettes so pointer frames only move and mask the light.
function buildLightMap(mark: Path2D, layer: 'rim' | 'shadow' | 'core') {
  const map = document.createElement('canvas')
  map.width = layer === 'core' ? 192 : width
  map.height = layer === 'core' ? 168 : height
  const ctx = map.getContext('2d')
  if (!ctx) return
  ctx.translate(-map.width / 2 - 96, map.height / 2 - 84)
  ctx.shadowOffsetX = map.width
  const highlight = layer === 'rim'
  ctx.shadowColor = highlight ? 'rgba(255,255,255,.96)' : 'black'
  if (layer === 'core') {
    ctx.shadowBlur = 23
    ctx.fill(mark)
    return map
  }
  if (highlight) ctx.globalCompositeOperation = 'lighter'
  const layers = highlight
    ? [[6, .64], [20, .84], [54, .78], [116, .65], [236, .68]]
    : [[10, .09], [28, .105], [64, .07], [124, .035]]
  for (const [blur, opacity] of layers) {
    ctx.shadowBlur = blur
    ctx.globalAlpha = opacity
    ctx.fill(mark)
  }
  return map
}

export function createGatewayLight(canvas: HTMLCanvasElement) {
  if (typeof Path2D === 'undefined') return
  const ctx = canvas.getContext('2d')
  if (!ctx?.createConicGradient) return
  const mark = new Path2D(gatewayPath)
  const rim = buildLightMap(mark, 'rim')
  const shadow = buildLightMap(mark, 'shadow')
  const core = buildLightMap(mark, 'core')
  const illuminate = createContourMask()
  if (!rim || !shadow || !illuminate) return
  const scale = Math.min(window.devicePixelRatio || 1, 2)
  canvas.width = Math.round(width * scale)
  canvas.height = Math.round(height * scale)
  ctx.scale(scale, scale)

  let spectrum: HTMLCanvasElement | undefined
  let spectrumKey = ''
  return (dark: boolean, time: number, pointer: Pointer, progress: number, palette: ThemePalette) => {
    // On paper the shadow lifts first. On black the lit rim picks up color immediately.
    const color = dark ? progress * (2 - progress) : progress * progress * (3 - 2 * progress)
    const shade = Math.max(0, 1 - progress * 3) ** 2
    const { mask, x, y } = illuminate(time, pointer, color, !dark)
    ctx.clearRect(0, 0, width, height)
    ctx.save()
    if (color < 1) {
      ctx.globalAlpha = 1 - color
      ctx.drawImage(rim, dark ? 0 : x * .11, dark ? 0 : y * .11)
    }
    if (color > 0) {
      const phoneWidth = window.innerWidth < 760 ? window.innerWidth : 0
      const key = `${dark}-${palette}-${phoneWidth}`
      if (spectrumKey !== key) {
        spectrum = buildSpectrum(mark, rim, dark, palette, phoneWidth)
        spectrumKey = key
      }
      // Blend premultiplied light maps without dimming the rim midway through the transition.
      ctx.globalCompositeOperation = 'lighter'
      ctx.globalAlpha = color
      ctx.drawImage(spectrum ?? rim, 0, 0)
    }
    ctx.globalAlpha = 1
    ctx.globalCompositeOperation = 'destination-in'
    ctx.drawImage(mask, 0, 0, width, height)
    if (!dark && shade > 0) {
      // The white rim erases the cast shadow on the side facing the pointer.
      ctx.globalCompositeOperation = 'destination-over'
      ctx.globalAlpha = shade
      ctx.drawImage(shadow, -x * .15, -y * .18)
    }
    ctx.restore()

    ctx.save()
    ctx.translate(cx - 96, cy - 84)
    ctx.fillStyle = 'black'
    ctx.fill(mark)
    if (!dark && time > 0 && color < 1 && core) {
      // White on paper has little contrast. Reflect the same moving light just inside the ink.
      ctx.clip(mark)
      ctx.globalAlpha = .94 * (1 - color)
      ctx.drawImage(mask, 96 - cx, 84 - cy, width, height)
      ctx.globalAlpha = 1
      ctx.drawImage(core, 0, 0)
    }
    ctx.restore()
  }
}
