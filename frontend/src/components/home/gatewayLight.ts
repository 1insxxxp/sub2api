import type { ThemePalette } from '@/components/passion'
import { gatewayPath } from './gatewayMark'

const size = 768
const center = size / 2

// Keep the spectrum fixed on the glyph. The moving light changes its brightness only.
function buildSpectrum(mark: Path2D, rim: HTMLCanvasElement, dark: boolean, palette: ThemePalette) {
  const map = document.createElement('canvas')
  map.width = map.height = size
  const ctx = map.getContext('2d')
  if (!ctx) return

  ctx.save()
  ctx.translate(center, center - 12)
  ctx.scale(1, .79)
  const falloff = ctx.createRadialGradient(0, 0, 0, 0, 0, center)
  falloff.addColorStop(0, dark ? '#ffffff52' : '#ffffff97')
  falloff.addColorStop(.24, dark ? '#ffffff3b' : '#ffffff78')
  falloff.addColorStop(.45, dark ? '#ffffff26' : '#ffffff3e')
  falloff.addColorStop(.7, dark ? '#ffffff11' : '#ffffff14')
  falloff.addColorStop(1, '#ffffff00')
  ctx.fillStyle = falloff
  ctx.fillRect(-center, -center, size, size)
  ctx.restore()
  ctx.globalAlpha = dark ? .94 : .31
  ctx.drawImage(rim, 0, 0)
  ctx.globalAlpha = 1

  // Place the angular origin inside the P's solid crossbar, away from the aperture.
  const spectrum = ctx.createConicGradient(-Math.PI / 2, center + 9, center + 10)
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
  ctx.fillRect(0, 0, size, size)
  ctx.globalCompositeOperation = 'source-atop'
  ctx.globalAlpha = palette === 'graphite' ? .42 : .10
  ctx.drawImage(rim, 0, 0)

  // A narrow reflection separates the black edge from the broader colored scatter.
  ctx.globalCompositeOperation = dark ? 'lighter' : 'source-over'
  ctx.translate(center - 96 - size, center - 84)
  ctx.shadowOffsetX = size
  ctx.shadowColor = 'white'
  ctx.shadowBlur = dark ? 16 : 12
  ctx.globalAlpha = dark ? .5 : .76
  ctx.fill(mark)
  return map
}

// Cache the two silhouettes so pointer frames only move and mask the light.
function buildLightMap(mark: Path2D, highlight: boolean) {
  const map = document.createElement('canvas')
  map.width = map.height = size
  const ctx = map.getContext('2d')
  if (!ctx) return
  ctx.translate(center - 96 - size, center - 84)
  ctx.shadowOffsetX = size
  ctx.shadowColor = highlight ? 'rgba(255,255,255,.96)' : 'black'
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
  const rim = buildLightMap(mark, true)
  const shadow = buildLightMap(mark, false)
  if (!rim || !shadow) return
  const scale = Math.min(window.devicePixelRatio || 1, 2)
  canvas.width = canvas.height = Math.round(size * scale)
  ctx.scale(scale, scale)

  let spectrum: HTMLCanvasElement | undefined
  let spectrumKey = ''
  return (dark: boolean, x: number, y: number, progress: number, palette: ThemePalette) => {
    // On paper the shadow lifts first. On black the lit rim picks up color immediately.
    const color = dark ? progress * (2 - progress) : progress * progress * (3 - 2 * progress)
    const shade = Math.max(0, 1 - progress * 3) ** 2
    ctx.clearRect(0, 0, size, size)
    ctx.save()
    if (color < 1) {
      ctx.globalAlpha = 1 - color
      ctx.drawImage(rim, dark ? 0 : x * .11, dark ? 0 : y * .11)
    }
    if (color > 0) {
      const key = `${dark}-${palette}`
      if (spectrumKey !== key) {
        spectrum = buildSpectrum(mark, rim, dark, palette)
        spectrumKey = key
      }
      // Blend premultiplied light maps without dimming the rim midway through the transition.
      ctx.globalCompositeOperation = 'lighter'
      ctx.globalAlpha = color
      ctx.drawImage(spectrum ?? rim, 0, 0)
    }
    ctx.globalAlpha = 1
    const light = ctx.createRadialGradient(center + x, center + y, 0, center + x, center + y, 250 + progress * 70)
    light.addColorStop(0, 'white')
    light.addColorStop(.32, dark ? `rgba(255,255,255,${.86 + .1 * color})` : 'white')
    light.addColorStop(.72, `rgba(255,255,255,${dark ? .28 + .26 * color : .12 + .54 * color})`)
    light.addColorStop(1, `rgba(255,255,255,${dark ? .085 + .24 * color : .34 * color})`)
    ctx.globalCompositeOperation = 'destination-in'
    ctx.fillStyle = light
    ctx.fillRect(0, 0, size, size)
    if (!dark && shade > 0) {
      // The white rim erases the cast shadow on the side facing the pointer.
      ctx.globalCompositeOperation = 'destination-over'
      ctx.globalAlpha = shade
      ctx.drawImage(shadow, -x * .10, -y * .12)
    }
    ctx.restore()

    ctx.save()
    ctx.translate(center - 96, center - 84)
    ctx.fillStyle = 'black'
    ctx.fill(mark)
    ctx.restore()
  }
}
