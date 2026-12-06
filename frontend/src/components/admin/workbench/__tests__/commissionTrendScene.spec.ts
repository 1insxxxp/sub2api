import { afterEach, describe, expect, it, vi } from 'vitest'
import * as THREE from 'three'
import { buildTrendColumns, buildTrendScale, createCommissionTrendScene } from '../commissionTrendScene'

const renderer = vi.hoisted(() => ({ render: vi.fn() }))
vi.mock('three', async importOriginal => ({
  ...await importOriginal<typeof import('three')>(),
  WebGLRenderer: class {
    setPixelRatio() {}
    setClearColor() {}
    setSize() {}
    render = renderer.render
    dispose() {}
    forceContextLoss() {}
  }
}))

afterEach(() => {
  vi.unstubAllGlobals()
  vi.clearAllMocks()
})

describe('commission trend scale', () => {
  it('preserves a zero baseline and proportionate heights', () => {
    const scale = buildTrendScale([0, 25, 50, 100])
    expect(scale.minimum).toBe(0)
    expect(scale.maximum).toBe(100)
    expect(scale.position(0)).toBe(0)
    expect(scale.position(25)).toBe(1)
    expect(scale.position(100)).toBe(4)
  })

  it('supports negative values without clipping them', () => {
    const scale = buildTrendScale([-12, 0, 30])
    expect(scale.minimum).toBeLessThanOrEqual(-12)
    expect(scale.maximum).toBeGreaterThanOrEqual(30)
    expect(scale.position(-12)).toBeLessThan(scale.position(0))
    expect(scale.position(-12)).toBeGreaterThanOrEqual(0)
  })

  it('uses zero as the top tick when every value is a loss', () => {
    const scale = buildTrendScale([-3, -9])
    expect(scale.maximum).toBe(0)
    expect(scale.position(0)).toBe(4)
  })

  it('keeps an evaluable range for zero-only and missing values', () => {
    const scale = buildTrendScale([0, Number.NaN, Infinity])
    expect(scale.minimum).toBe(0)
    expect(scale.maximum).toBeGreaterThan(0)
    expect(scale.position(0)).toBe(0)
    expect(scale.position(Number.NaN)).toBe(0)
    expect(scale.ticks.every(Number.isFinite)).toBe(true)
    expect(buildTrendScale([]).maximum).toBeGreaterThan(0)
  })
})

describe('commission trend columns', () => {
  it('builds proportional 3D columns from the zero baseline for gains and losses', () => {
    const points = [
      { date: '2026-12-01', value: -10 },
      { date: '2026-12-02', value: 0 },
      { date: '2026-12-03', value: 10 }
    ]
    const scale = buildTrendScale(points.map(point => point.value))
    const columns = buildTrendColumns(points, scale, 8)

    expect(columns.map(column => column.x)).toEqual([-4, 0, 4])
    expect(columns[0]).toMatchObject({ bottom: 0, top: 2, height: 2 })
    expect(columns[1].height).toBeGreaterThan(0)
    expect(columns[1].centerY).toBeGreaterThan(scale.position(0))
    expect(columns[2]).toMatchObject({ bottom: 2, top: 4, height: 2 })
    expect(columns.every(column => column.width > 0 && column.depth > 0)).toBe(true)
  })
})

describe('commission trend projection', () => {
  it('uses perspective projection so daily columns have visible depth', () => {
    let renderFrame: FrameRequestCallback = () => {}
    vi.stubGlobal('requestAnimationFrame', vi.fn(callback => { renderFrame = callback; return 1 }))
    vi.stubGlobal('cancelAnimationFrame', vi.fn())
    const canvas = document.createElement('canvas')
    const points = [{ date: '2026-12-01', value: 25 }, { date: '2026-12-02', value: 50 }]
    const scene = createCommissionTrendScene(canvas, () => {})
    try {
      scene.update({ points, dark: false, metric: 'commission', reducedMotion: true, selectedDate: points[0].date })
      scene.resize(640, 276)
      renderFrame(0)
      expect(renderer.render.mock.lastCall![1]).toBeInstanceOf(THREE.PerspectiveCamera)
    } finally {
      scene.dispose()
    }
  })
})

describe('commission trend picking', () => {
  it('anchors the readout to the pickable endpoint of every day and clears stale selections', () => {
    vi.stubGlobal('requestAnimationFrame', vi.fn(() => 1))
    vi.stubGlobal('cancelAnimationFrame', vi.fn())
    const canvas = document.createElement('canvas')
    const rect = { left: 28, top: 95, width: 304, height: 216 }
    canvas.getBoundingClientRect = () => rect as DOMRect
    const points = Array.from({ length: 31 }, (_, index) => ({
      date: `2026-12-${String(index + 1).padStart(2, '0')}`,
      value: (index % 3 - 1) * (index + 0.00001)
    }))
    const inspect = vi.fn()
    const scene = createCommissionTrendScene(canvas, () => {}, inspect)
    try {
      scene.update({ points, dark: true, metric: 'actual', reducedMotion: true, selectedDate: points[0].date })
      scene.resize(rect.width, rect.height)
      for (const point of points) {
        scene.setFocus(point.date)
        const anchor = inspect.mock.lastCall?.[0]
        expect(anchor).toMatchObject(point)
        expect(scene.pick(rect.left + anchor.x / 100 * rect.width, rect.top + anchor.y / 100 * rect.height)).toBe(point.date)
      }
      scene.setFocus('absent')
      expect(inspect).toHaveBeenLastCalledWith(null)
    } finally {
      scene.dispose()
    }
  })

  it.each([30, 31])('selects the displayed focus line on a narrow %i-day plot', length => {
    let renderFrame: FrameRequestCallback = () => {}
    vi.stubGlobal('requestAnimationFrame', vi.fn(callback => { renderFrame = callback; return 1 }))
    vi.stubGlobal('cancelAnimationFrame', vi.fn())
    const canvas = document.createElement('canvas')
    canvas.getBoundingClientRect = () => ({ left: 0, top: 0, width: 292, height: 310 }) as DOMRect
    const points = Array.from({ length }, (_, index) => ({ date: `2026-12-${String(index + 1).padStart(2, '0')}`, value: index }))
    const scene = createCommissionTrendScene(canvas, () => {})
    try {
      scene.update({ points, dark: false, metric: 'actual', reducedMotion: true, selectedDate: points[15].date })
      scene.resize(292, 310)
      renderFrame(0)
      const camera = renderer.render.mock.lastCall![1] as THREE.Camera
      const point = new THREE.Vector3(-3.5 + 15 / (length - 1) * 7, 2.2, 0.65).project(camera)
      expect(scene.pick((point.x + 1) * 146, (1 - point.y) * 155)).toBe(points[15].date)
    } finally {
      scene.dispose()
    }
  })
})
