import { gatewayPath } from './gatewayMark'

const size = 768
const center = size / 2

// Blur the actual glyph only once. The short radii trace the edge; the longer
// ones scatter the light beyond it. Offset the solid fill outside the bitmap.
function lightMap(mark: Path2D, glowColor: string) {
  const map = document.createElement('canvas')
  map.width = map.height = size
  const ctx = map.getContext('2d')
  if (!ctx) return
  ctx.translate(center - 96 - size, center - 84)
  ctx.shadowOffsetX = size
  ctx.shadowColor = glowColor
  ctx.fillStyle = glowColor
  ctx.globalCompositeOperation = 'lighter'
  for (const [blur, opacity] of [[6, .64], [20, .84], [54, .78], [116, .65], [236, .68]]) {
    ctx.shadowBlur = blur
    ctx.globalAlpha = opacity
    ctx.fill(mark)
  }
  return map
}

export function createGatewayLight(canvas: HTMLCanvasElement) {
  if (typeof Path2D === 'undefined') return
  const ctx = canvas.getContext('2d')
  const mark = new Path2D(gatewayPath)
  const glowColor = getComputedStyle(canvas).getPropertyValue('--p-color-text').trim() || 'black'
  const map = lightMap(mark, glowColor)
  if (!ctx || !map) return
  const scale = Math.min(window.devicePixelRatio || 1, 2)
  canvas.width = canvas.height = Math.round(size * scale)
  ctx.scale(scale, scale)

  return (dark: boolean, x: number, y: number) => {
    ctx.clearRect(0, 0, size, size)
    ctx.save()
    ctx.drawImage(map, 0, 0)
    // Modulate the rim with a moving light source, not the mark itself.
    const light = ctx.createRadialGradient(center + x, center + y, 0, center + x, center + y, 250)
    light.addColorStop(0, 'white')
    light.addColorStop(.32, 'rgba(255,255,255,.86)')
    light.addColorStop(.72, 'rgba(255,255,255,.28)')
    light.addColorStop(1, 'rgba(255,255,255,.085)')
    ctx.globalCompositeOperation = 'destination-in'
    ctx.fillStyle = light
    ctx.fillRect(0, 0, size, size)
    ctx.restore()

    ctx.save()
    ctx.translate(center - 96, center - 84)
    if (!dark) {
      ctx.shadowOffsetX = -x * .105 * scale
      ctx.shadowOffsetY = -y * .125 * scale
      ctx.shadowBlur = 40 * scale
      ctx.shadowColor = 'rgba(0,0,0,.42)'
      ctx.fill(mark)
      ctx.shadowBlur = 9 * scale
      ctx.shadowOffsetX *= .42
      ctx.shadowOffsetY *= .42
      ctx.shadowColor = 'rgba(0,0,0,.55)'
    }
    ctx.fillStyle = 'black'
    ctx.fill(mark)
    ctx.restore()
  }
}
