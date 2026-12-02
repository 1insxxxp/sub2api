import * as THREE from 'three'
import { trendPalette } from './commissionTrendPalette'

export interface TrendPoint {
  date: string
  value: number
}

export interface TrendAxisLabel {
  kind: 'date' | 'amount'
  value: string | number
  x: number
  y: number
}

export interface TrendSceneOptions {
  points: TrendPoint[]
  dark: boolean
  metric: 'commission' | 'actual'
  reducedMotion: boolean
  selectedDate: string
}

export function buildTrendScale(values: number[]) {
  const finite = values.filter(Number.isFinite)
  const low = Math.min(0, ...finite)
  const high = Math.max(0, ...finite)
  const range = high - low || 1
  const magnitude = 10 ** Math.floor(Math.log10(range / 4))
  const step = [1, 2, 5, 10].map(value => value * magnitude).find(value => value >= range / 4) ?? magnitude * 10
  const minimum = Math.floor(low / step) * step
  const maximum = high === low ? step * 4 : Math.ceil(high / step) * step
  const ticks = Array.from({ length: Math.round((maximum - minimum) / step) + 1 }, (_, index) => minimum + index * step)
  return {
    minimum,
    maximum,
    ticks,
    position: (value: number) => ((Number.isFinite(value) ? value : 0) - minimum) / (maximum - minimum) * 4
  }
}

export function createCommissionTrendScene(
  canvas: HTMLCanvasElement,
  onLabels: (labels: TrendAxisLabel[]) => void
) {
  const renderer = new THREE.WebGLRenderer({ canvas, antialias: true, alpha: true, powerPreference: 'low-power' })
  renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 1.5))
  renderer.setClearColor(0x000000, 0)
  const scene = new THREE.Scene()
  const camera = new THREE.OrthographicCamera(-8, 8, 5, -5, 0.1, 100)
  camera.position.set(0, 6.2, 15)
  camera.lookAt(0, 2, 0)
  camera.updateMatrixWorld()
  let content = new THREE.Group()
  scene.add(content)
  let options: TrendSceneOptions | null = null
  let width = 0
  let height = 0
  let plotWidth = 12
  let active = true
  let disposed = false
  let frame = 0
  let startTime = 0
  let animate = false
  let ribbon = new THREE.Group()
  let baseline = 0
  let samples: THREE.Vector3[] = []
  let cursor: THREE.Mesh | null = null
  let focus: THREE.Line | null = null
  const raycaster = new THREE.Raycaster()
  const pointer = new THREE.Vector2()
  const inspectionDepth = 0.65
  const hitPlane = new THREE.Plane(new THREE.Vector3(0, 0, 1), -inspectionDepth)
  const hit = new THREE.Vector3()

  function disposeContent() {
    content.traverse(object => {
      if (object instanceof THREE.Mesh || object instanceof THREE.Line) {
        object.geometry.dispose()
        const materials = Array.isArray(object.material) ? object.material : [object.material]
        materials.forEach(material => material.dispose())
      }
    })
    scene.remove(content)
  }

  function line(points: THREE.Vector3[], color: THREE.ColorRepresentation, opacity = 1) {
    const geometry = new THREE.BufferGeometry().setFromPoints(points)
    const object = new THREE.Line(geometry, new THREE.LineBasicMaterial({ color, transparent: opacity < 1, opacity }))
    content.add(object)
    return object
  }

  function xAt(index: number) {
    return options && options.points.length > 1 ? -plotWidth / 2 + index / (options.points.length - 1) * plotWidth : 0
  }

  function project(x: number, y: number, z: number) {
    const point = new THREE.Vector3(x, y, z).project(camera)
    return { x: (point.x + 1) * 50, y: (1 - point.y) * 50 }
  }

  function updateLabels() {
    if (!options) return
    const scale = buildTrendScale(options.points.map(point => point.value))
    const labels: TrendAxisLabel[] = scale.ticks.map(value => ({
      kind: 'amount', value, ...project(-plotWidth / 2, scale.position(value), inspectionDepth)
    }))
    const last = options.points.length - 1
    const intervals = Math.min(last, width < 500 ? 3 : 6)
    for (let tick = 0; tick <= intervals; tick++) {
      const index = intervals ? Math.round(tick * last / intervals) : 0
      labels.push({ kind: 'date', value: options.points[index].date.slice(5), ...project(xAt(index), -0.45, 0.65) })
    }
    onLabels(labels)
  }

  function render(time: number) {
    frame = 0
    if (!active || disposed) return
    const progress = animate ? Math.min(1, (time - startTime) / 280) : 1
    const eased = 1 - (1 - progress) ** 3
    ribbon.scale.y = eased
    ribbon.position.y = baseline * (1 - eased)
    renderer.render(scene, camera)
    if (progress < 1) frame = requestAnimationFrame(render)
  }

  function requestRender() {
    if (active && !disposed && !frame) frame = requestAnimationFrame(render)
  }

  function setFocus(date: string) {
    if (!options) return
    options.selectedDate = date
    const index = options.points.findIndex(point => point.date === date)
    if (cursor) {
      cursor.visible = index >= 0
      if (index >= 0) cursor.position.copy(samples[index])
    }
    if (focus) {
      focus.visible = index >= 0
      focus.position.x = xAt(index)
    }
    requestRender()
  }

  function rebuild() {
    if (!options || disposed || !width || !height) return
    disposeContent()
    content = new THREE.Group()
    scene.add(content)
    ribbon = new THREE.Group()
    content.add(ribbon)
    const scale = buildTrendScale(options.points.map(point => point.value))
    baseline = scale.position(0)
    const ink = trendPalette(options.metric, options.dark).line
    const tint = new THREE.Color(ink)
    const grid = options.dark ? 0x63757a : 0xaebfb9
    const back = inspectionDepth - 0.9
    scale.ticks.forEach(value => {
      const y = scale.position(value)
      line([new THREE.Vector3(-plotWidth / 2, y, inspectionDepth), new THREE.Vector3(plotWidth / 2, y, inspectionDepth)], grid, value === 0 ? 0.5 : 0.22)
    })
    samples = options.points.map((point, i) => new THREE.Vector3(xAt(i), scale.position(point.value), inspectionDepth))
    const vertices: number[] = []
    const colors: number[] = []
    const indices: number[] = []
    // Each sample contributes a baseline, a front crest, and a back crest.
    samples.forEach(({ x, y }, i) => {
      vertices.push(x, baseline, inspectionDepth, x, y, inspectionDepth, x, y, back)
      for (const alpha of [0.03, 0.5, 0.95]) colors.push(tint.r, tint.g, tint.b, alpha)
      if (i === 0) return
      const a = (i - 1) * 3
      indices.push(a, a + 3, a + 1, a + 1, a + 3, a + 4, a + 1, a + 4, a + 2, a + 2, a + 4, a + 5)
    })
    if (samples.length > 1) {
      const geometry = new THREE.BufferGeometry()
      geometry.setAttribute('position', new THREE.Float32BufferAttribute(vertices, 3))
      geometry.setAttribute('color', new THREE.Float32BufferAttribute(colors, 4))
      geometry.setIndex(indices)
      ribbon.add(new THREE.Mesh(geometry, new THREE.MeshBasicMaterial({ vertexColors: true, transparent: true, depthWrite: false, side: THREE.DoubleSide })))
      ribbon.add(line(samples, ink))
      ribbon.add(line(samples.map(({ x, y }) => new THREE.Vector3(x, y, back)), ink, 0.65))
    }
    cursor = new THREE.Mesh(new THREE.SphereGeometry(0.065, 12, 8), new THREE.MeshBasicMaterial({ color: ink, depthTest: false }))
    cursor.renderOrder = 2
    ribbon.add(cursor)
    focus = line([new THREE.Vector3(0, 0, inspectionDepth), new THREE.Vector3(0, 4, inspectionDepth)], ink, 0.4)
    setFocus(options.selectedDate)
    updateLabels()
  }

  function resize(nextWidth: number, nextHeight: number) {
    if (disposed || nextWidth <= 0 || nextHeight <= 0 || (nextWidth === width && nextHeight === height)) return
    width = nextWidth
    height = nextHeight
    const aspect = width / height
    plotWidth = Math.min(19, Math.max(7, aspect * 5.5))
    const plotPixels = Math.max(1, width - 68)
    camera.left = -plotWidth / 2 - 48 * plotWidth / plotPixels
    camera.right = plotWidth / 2 + 20 * plotWidth / plotPixels
    camera.top = 2.4
    camera.bottom = -3.18
    camera.updateProjectionMatrix()
    renderer.setSize(width, height, false)
    rebuild()
    requestRender()
  }

  return {
    resize,
    update(next: TrendSceneOptions) {
      options = { ...next }
      animate = !next.reducedMotion
      startTime = performance.now()
      rebuild()
      requestRender()
    },
    setFocus,
    pick(clientX: number, clientY: number) {
      if (!options?.points.length) return null
      const rect = canvas.getBoundingClientRect()
      if (!rect.width || !rect.height) return null
      pointer.set((clientX - rect.left) / rect.width * 2 - 1, -(clientY - rect.top) / rect.height * 2 + 1)
      raycaster.setFromCamera(pointer, camera)
      if (!raycaster.ray.intersectPlane(hitPlane, hit) || hit.y < -0.5 || hit.y > 4.7 || Math.abs(hit.x) > plotWidth / 2 + 0.5) return null
      const index = Math.round((hit.x / plotWidth + 0.5) * (options.points.length - 1))
      return options.points[Math.max(0, Math.min(options.points.length - 1, index))]?.date ?? null
    },
    setActive(value: boolean) {
      if (active === value) return
      active = value
      if (!active) { cancelAnimationFrame(frame); frame = 0 }
      else { animate = false; requestRender() }
    },
    dispose() {
      disposed = true
      cancelAnimationFrame(frame)
      disposeContent()
      renderer.dispose()
      renderer.forceContextLoss()
    }
  }
}
