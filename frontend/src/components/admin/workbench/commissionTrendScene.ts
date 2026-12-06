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

export interface TrendFocusLabel extends TrendPoint {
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

export interface TrendColumn {
  date: string
  value: number
  x: number
  bottom: number
  top: number
  centerY: number
  height: number
  width: number
  depth: number
}

const columnDepth = 0.55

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

export function buildTrendColumns(points: TrendPoint[], scale: ReturnType<typeof buildTrendScale>, plotWidth: number): TrendColumn[] {
  const baseline = scale.position(0)
  const slotWidth = points.length > 1 ? plotWidth / (points.length - 1) : plotWidth
  const width = Math.min(0.58, Math.max(0.08, slotWidth * 0.58))

  return points.map((point, index) => {
    const valueY = scale.position(point.value)
    const bottom = Math.min(baseline, valueY)
    const top = Math.max(baseline, valueY)
    const height = Math.max(top - bottom, 0.045)
    return {
      date: point.date,
      value: point.value,
      x: points.length > 1 ? -plotWidth / 2 + index / (points.length - 1) * plotWidth : 0,
      bottom,
      top,
      centerY: top === bottom ? baseline + height / 2 : (bottom + top) / 2,
      height,
      width,
      depth: columnDepth
    }
  })
}

export function createCommissionTrendScene(
  canvas: HTMLCanvasElement,
  onLabels: (labels: TrendAxisLabel[]) => void,
  onFocus?: (label: TrendFocusLabel | null) => void
) {
  const renderer = new THREE.WebGLRenderer({ canvas, antialias: true, alpha: true, powerPreference: 'low-power' })
  renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 1.5))
  renderer.setClearColor(0x000000, 0)
  const scene = new THREE.Scene()
  scene.add(new THREE.HemisphereLight(0xffffff, 0x495955, 1.55))
  const keyLight = new THREE.DirectionalLight(0xffffff, 2.1)
  keyLight.position.set(-5, 8, 9)
  scene.add(keyLight)
  const camera = new THREE.PerspectiveCamera(24, 1, 0.1, 100)
  const target = new THREE.Vector3(0, 1.85, 0)
  camera.position.set(0, 6.5, 15)
  camera.lookAt(target)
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
  let columnsRoot = new THREE.Group()
  let baseline = 0
  let samples: THREE.Vector3[] = []
  let columnMeshes: THREE.Mesh[] = []
  let cursor: THREE.Mesh | null = null
  let focus: THREE.Line | null = null
  let scale = buildTrendScale([])
  const raycaster = new THREE.Raycaster()
  const pointer = new THREE.Vector2()
  const rearDepth = -1.15
  const frontDepth = columnDepth / 2
  const hitPlane = new THREE.Plane(new THREE.Vector3(0, 0, 1), -frontDepth)
  const hit = new THREE.Vector3()

  function disposeContent() {
    const geometries = new Set<THREE.BufferGeometry>()
    const materials = new Set<THREE.Material>()
    content.traverse(object => {
      if (object instanceof THREE.Mesh || object instanceof THREE.Line) {
        geometries.add(object.geometry)
        const objectMaterials = Array.isArray(object.material) ? object.material : [object.material]
        objectMaterials.forEach(material => materials.add(material))
      }
    })
    geometries.forEach(geometry => geometry.dispose())
    materials.forEach(material => material.dispose())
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
    const labels: TrendAxisLabel[] = scale.ticks.map(value => ({
      kind: 'amount', value, ...project(-plotWidth / 2, scale.position(value), frontDepth)
    }))
    const last = options.points.length - 1
    const intervals = Math.min(last, width < 500 ? 3 : 6)
    for (let tick = 0; tick <= intervals; tick++) {
      const index = intervals ? Math.round(tick * last / intervals) : 0
      labels.push({ kind: 'date', value: options.points[index].date.slice(5), ...project(xAt(index), -0.47, frontDepth) })
    }
    onLabels(labels)
  }

  function render(time: number) {
    frame = 0
    if (!active || disposed) return
    const progress = animate ? Math.min(1, (time - startTime) / 360) : 1
    const eased = 1 - (1 - progress) ** 3
    columnsRoot.scale.y = eased
    columnsRoot.position.y = baseline * (1 - eased)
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
    const sample = samples[index]
    if (cursor) {
      cursor.visible = !!sample
      if (sample) cursor.position.copy(sample)
    }
    if (focus) {
      focus.visible = index >= 0
      focus.position.x = xAt(index)
    }
    onFocus?.(sample ? { ...options.points[index], ...project(sample.x, sample.y, sample.z) } : null)
    requestRender()
  }

  function rebuild() {
    if (!options || disposed || !width || !height) return
    disposeContent()
    content = new THREE.Group()
    scene.add(content)
    columnsRoot = new THREE.Group()
    content.add(columnsRoot)
    scale = buildTrendScale(options.points.map(point => point.value))
    baseline = scale.position(0)
    const palette = trendPalette(options.metric, options.dark)
    const accent = new THREE.Color(palette.line)
    const bright = accent.clone().lerp(new THREE.Color(0xffffff), options.dark ? 0.42 : 0.28)
    const side = accent.clone().multiplyScalar(options.dark ? 0.82 : 0.78)
    const shade = accent.clone().multiplyScalar(options.dark ? 0.55 : 0.62)
    const grid = options.dark ? 0x77908a : 0x8ba19a

    scale.ticks.forEach(value => {
      const y = scale.position(value)
      line([new THREE.Vector3(-plotWidth / 2, y, rearDepth), new THREE.Vector3(plotWidth / 2, y, rearDepth)], grid, value === 0 ? 0.42 : 0.2)
    })

    const depthSteps = 4
    for (let step = 0; step <= depthSteps; step += 1) {
      const z = rearDepth + step / depthSteps * (frontDepth - rearDepth)
      line([new THREE.Vector3(-plotWidth / 2, baseline, z), new THREE.Vector3(plotWidth / 2, baseline, z)], grid, step === depthSteps ? 0.38 : 0.16)
    }
    for (let step = 0; step <= 4; step += 1) {
      const x = -plotWidth / 2 + step / 4 * plotWidth
      line([new THREE.Vector3(x, baseline, rearDepth), new THREE.Vector3(x, baseline, frontDepth)], grid, 0.2)
    }
    line([
      new THREE.Vector3(-plotWidth / 2, baseline, rearDepth),
      new THREE.Vector3(-plotWidth / 2, scale.position(scale.maximum), rearDepth),
      new THREE.Vector3(plotWidth / 2, scale.position(scale.maximum), rearDepth),
      new THREE.Vector3(plotWidth / 2, baseline, rearDepth)
    ], grid, 0.28)

    const columns = buildTrendColumns(options.points, scale, plotWidth)
    samples = columns.map(column => new THREE.Vector3(column.x, scale.position(column.value), frontDepth))
    const materials = [
      new THREE.MeshStandardMaterial({ color: side, roughness: 0.42, metalness: 0.16 }),
      new THREE.MeshStandardMaterial({ color: shade, roughness: 0.46, metalness: 0.12 }),
      new THREE.MeshStandardMaterial({ color: bright, roughness: 0.34, metalness: 0.2 }),
      new THREE.MeshStandardMaterial({ color: shade, roughness: 0.5, metalness: 0.1 }),
      new THREE.MeshStandardMaterial({ color: accent, roughness: 0.38, metalness: 0.16 }),
      new THREE.MeshStandardMaterial({ color: shade, roughness: 0.48, metalness: 0.12 })
    ]
    const endpointGeometry = new THREE.SphereGeometry(0.045, 8, 6)
    const endpointMaterial = new THREE.MeshBasicMaterial({ color: bright })
    columnMeshes = columns.map((column, index) => {
      const mesh = new THREE.Mesh(new THREE.BoxGeometry(column.width, column.height, column.depth), materials)
      mesh.userData.index = index
      mesh.position.set(column.x, column.centerY, 0)
      columnsRoot.add(mesh)
      const endpoint = new THREE.Mesh(endpointGeometry, endpointMaterial)
      endpoint.position.set(column.x, scale.position(column.value), frontDepth)
      columnsRoot.add(endpoint)
      return mesh
    })
    columnsRoot.updateMatrixWorld(true)

    cursor = new THREE.Mesh(new THREE.SphereGeometry(0.085, 12, 8), new THREE.MeshBasicMaterial({ color: bright, depthTest: false }))
    cursor.renderOrder = 2
    content.add(cursor)
    focus = line([new THREE.Vector3(0, 0, frontDepth + 0.02), new THREE.Vector3(0, 4, frontDepth + 0.02)], palette.line, 0.85)
    setFocus(options.selectedDate)
    updateLabels()
  }

  function resize(nextWidth: number, nextHeight: number) {
    if (disposed || nextWidth <= 0 || nextHeight <= 0 || (nextWidth === width && nextHeight === height)) return
    width = nextWidth
    height = nextHeight
    const aspect = width / height
    plotWidth = Math.min(19, Math.max(7, aspect * 5.5))
    camera.aspect = aspect
    const viewHeight = Math.max(5.4, (plotWidth + 2.2) / aspect)
    const distance = viewHeight / (2 * Math.tan(THREE.MathUtils.degToRad(camera.fov / 2)))
    camera.position.set(0, target.y + distance * 0.24, distance * 0.97)
    camera.lookAt(target)
    camera.updateProjectionMatrix()
    camera.updateMatrixWorld()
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
      const column = raycaster.intersectObjects(columnMeshes, false)[0]?.object
      if (column) return options.points[column.userData.index].date
      if (!raycaster.ray.intersectPlane(hitPlane, hit) || hit.y < -0.55 || hit.y > 4.55 || Math.abs(hit.x) > plotWidth / 2 + 0.5) return null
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
