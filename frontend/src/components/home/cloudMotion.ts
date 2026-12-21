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
  { duration: 176_000, delay: -71_000, phase: 1.86, horizontal: 4.2, vertical: 2.4, scale: 0.018, opacity: 0.06, baseOpacity: 0.82 },
  { duration: 92_000, delay: -19_000, phase: 0.84, horizontal: 7.8, vertical: 1.4, scale: 0.022, opacity: 0.025, baseOpacity: 0.18 },
  { duration: 218_000, delay: -102_000, phase: 2.42, horizontal: 3.1, vertical: 1.6, scale: 0.011, opacity: 0.045, baseOpacity: 0.34 },
]

export function cloudDriftFrames(drift: CloudDrift, steps = 180): Keyframe[] {
  const frames = Array.from({ length: steps }, (_, index) => {
    const offset = index / steps
    const angle = offset * Math.PI * 2
    // Use a closed, uneven wind field instead of a straight ping-pong track.
    // The low-frequency term carries the cloud while the smaller terms make the
    // silhouette breathe without introducing a visible jump at the loop seam.
    const flow = Math.sin(angle + drift.phase) * 0.58
      + Math.sin(angle * 2 - drift.phase * 0.7) * 0.24
      + Math.sin(angle * 3 + drift.phase * 1.3) * 0.1
      + Math.sin(angle * 5 - drift.phase * 0.35) * 0.04
    const lift = Math.cos(angle * 2 + drift.phase * 0.8) * 0.54
      + Math.sin(angle + drift.phase * 1.4) * 0.27
      + Math.cos(angle * 3 - drift.phase) * 0.13
      + Math.sin(angle * 4 + drift.phase) * 0.06
    const billow = Math.sin(angle + drift.phase) * 0.5
      + Math.cos(angle * 2 - drift.phase * 0.4) * 0.36
      + Math.sin(angle * 4 + drift.phase * 0.9) * 0.14

    return {
      offset,
      transform: `translate3d(${(flow * drift.horizontal).toFixed(3)}%, ${(lift * drift.vertical).toFixed(3)}%, 0) scale(${(1 + billow * drift.scale).toFixed(5)})`,
      opacity: Number((drift.baseOpacity + billow * drift.opacity).toFixed(4)),
    }
  })

  return [...frames, { ...frames[0], offset: 1 }]
}
