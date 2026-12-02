import * as THREE from 'three'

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
  camera.position.set(3, 6.5, 15)
  camera.lookAt(0, 1.8, 0)
  camera.updateMatrixWorld()
  scene.add(new THREE.AmbientLight(0xffffff, 2))
  const light = new THREE.DirectionalLight(0xffffff, 3)
  light.position.set(-4, 9, 6)
  scene.add(light)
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
  let bars: THREE.Mesh<THREE.BoxGeometry, THREE.MeshStandardMaterial>[] = []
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

  function line(points: THREE.Vector3[], color: number, opacity = 1) {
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
      kind: 'amount', value, ...project(-plotWidth / 2 - 0.65, scale.position(value), -0.8)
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
    bars.forEach(bar => {
      bar.scale.y = Math.max(0.001, bar.userData.height * eased)
      bar.position.y = bar.userData.baseline + bar.userData.direction * bar.scale.y / 2
    })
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
    bars.forEach((bar, barIndex) => {
      bar.material.emissive.setHex(options!.metric === 'actual' ? 0x1664a6 : 0x08715a)
      bar.material.emissiveIntensity = barIndex === index ? 0.4 : 0
      bar.material.opacity = index < 0 || barIndex === index ? 1 : 0.76
    })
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
    bars = []
    const scale = buildTrendScale(options.points.map(point => point.value))
    const baseline = scale.position(0)
    const color = options.metric === 'actual' ? 0x428cd9 : 0x21a98b
    const grid = options.dark ? 0x47535c : 0xb7c6c9
    const floor = new THREE.Mesh(new THREE.PlaneGeometry(plotWidth + 1.1, 2.5), new THREE.MeshStandardMaterial({
      color: options.dark ? 0x1d282b : 0xe7efef, roughness: 0.8, metalness: 0.08, side: THREE.DoubleSide
    }))
    floor.rotation.x = -Math.PI / 2
    floor.position.set(0, -0.04, 0.2)
    content.add(floor)
    scale.ticks.forEach(value => {
      const y = scale.position(value)
      line([new THREE.Vector3(-plotWidth / 2 - 0.2, y, 1.3), new THREE.Vector3(-plotWidth / 2 - 0.2, y, -0.8), new THREE.Vector3(plotWidth / 2 + 0.2, y, -0.8)], grid, value === 0 ? 0.8 : 0.35)
    })
    const spacing = options.points.length > 1 ? plotWidth / (options.points.length - 1) : 1
    const barWidth = Math.min(0.8, spacing * 0.65)
    const ridge: THREE.Vector3[] = []
    options.points.forEach((point, index) => {
      const y = scale.position(point.value)
      const x = xAt(index)
      line([new THREE.Vector3(x, 0, -0.8), new THREE.Vector3(x, 0, 1.3)], grid, 0.25)
      const bar = new THREE.Mesh(new THREE.BoxGeometry(barWidth, 1, 0.65), new THREE.MeshStandardMaterial({
        color, metalness: 0.25, roughness: 0.35, transparent: true
      }))
      bar.userData = { height: Math.abs(y - baseline), baseline, direction: y >= baseline ? 1 : -1 }
      bar.position.x = x
      bars.push(bar)
      content.add(bar)
      ridge.push(new THREE.Vector3(x, y + 0.025, 0.4))
      const marker = new THREE.Mesh(new THREE.SphereGeometry(0.045, 8, 6), new THREE.MeshBasicMaterial({ color }))
      marker.position.set(x, y + 0.025, 0.4)
      content.add(marker)
    })
    if (ridge.length > 1) line(ridge, options.dark ? 0xa0f4d8 : 0x246c64)
    focus = line([new THREE.Vector3(0, 0, inspectionDepth), new THREE.Vector3(0, 4.3, inspectionDepth)], options.dark ? 0xb2d7d2 : 0x4e7871, 0.65)
    setFocus(options.selectedDate)
    updateLabels()
  }

  function resize(nextWidth: number, nextHeight: number) {
    if (disposed || nextWidth <= 0 || nextHeight <= 0 || (nextWidth === width && nextHeight === height)) return
    width = nextWidth
    height = nextHeight
    const aspect = width / height
    plotWidth = Math.min(19, Math.max(7, aspect * 5.5))
    const vertical = Math.max(3.4, (plotWidth + 3) / aspect / 2)
    camera.left = -vertical * aspect
    camera.right = vertical * aspect
    camera.top = vertical
    camera.bottom = -vertical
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
