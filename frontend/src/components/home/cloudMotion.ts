export interface CloudDrift {
  duration: number
  delay: number
  phase: number
  horizontal: number
  vertical: number
  scale: number
  opacity: number
  baseOpacity: number
}

export const cloudDrifts: CloudDrift[] = [
  { duration: 132_000, delay: -38_000, phase: 0.22, horizontal: 4.6, vertical: 2.8, scale: 0.016, opacity: 0.07, baseOpacity: 0.43 },
  { duration: 176_000, delay: -71_000, phase: 1.86, horizontal: 3.4, vertical: 1.9, scale: 0.012, opacity: 0.04, baseOpacity: 0.96 },
]

export function cloudDriftFrames(drift: CloudDrift, steps = 180): Keyframe[] {
  const frames = Array.from({ length: steps }, (_, index) => {
    const offset = index / steps
    const angle = offset * Math.PI * 2
    const flow = Math.sin(angle + drift.phase) * 0.68
      + Math.sin(angle * 2 - drift.phase * 0.7) * 0.22
      + Math.sin(angle * 3 + drift.phase * 1.3) * 0.1
    const lift = Math.cos(angle * 2 + drift.phase * 0.8) * 0.62
      + Math.sin(angle + drift.phase * 1.4) * 0.25
      + Math.cos(angle * 3 - drift.phase) * 0.13
    const billow = Math.sin(angle + drift.phase) * 0.58
      + Math.cos(angle * 2 - drift.phase * 0.4) * 0.42

    return {
      offset,
      transform: `translate3d(${(flow * drift.horizontal).toFixed(3)}%, ${(lift * drift.vertical).toFixed(3)}%, 0) scale(${(1 + billow * drift.scale).toFixed(5)})`,
      opacity: Number((drift.baseOpacity + billow * drift.opacity).toFixed(4)),
    }
  })

  return [...frames, { ...frames[0], offset: 1 }]
}
