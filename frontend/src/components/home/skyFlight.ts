// Positions relative to the lead bird at rest, in CSS pixels.
export const flock = [
  { x: 0, y: 18, size: 32, period: 4.2, phase: 0.48 },
  { x: 38, y: 1, size: 22, period: 3.5, phase: 1.72 },
  { x: 50, y: 36, size: 26, period: 4.6, phase: 3.21 },
  { x: 83, y: 16, size: 18, period: 3.9, phase: 2.14 },
  { x: 101, y: 46, size: 15, period: 4.4, phase: 0.91 },
]

export function flightFrames(width: number, height: number, bird: typeof flock[number], titleTop: number) {
  const compact = width < 760
  const scale = Math.min(compact ? 0.74 : 1, Math.max(0.6, (titleTop - 78) / 88))
  const altitude = Math.min(titleTop - 72 * scale, Math.max(84, height * (compact ? 0.17 : 0.208)))
  const lift = Math.max(0, Math.min(42, (altitude - 90) / 1.5, (titleTop - altitude - 72 * scale) / 1.5))
  const span = width + 192 * scale
  // The flock rides one thermal. Each follower banks and gains lift slightly later.
  return Array.from({ length: 121 }, (_, index) => {
    const offset = index / 120
    const phase = (offset - bird.x * scale / span) * Math.PI * 2
    const glide = phase * 4 + bird.phase * 2
    const x = width + 44 * scale - span * offset + scale * (bird.x + 6 * Math.cos(glide))
    const y = altitude + lift * (Math.cos(phase + 1.4) + 0.43 * Math.sin(2 * phase))
      + scale * (bird.y + 7 * Math.sin(glide) + 3 * Math.cos(1.7 * glide))
    const bank = 7 * Math.cos(glide) + 5 * Math.sin(phase)
    const depth = scale * (1 + 0.1 * Math.sin(phase - 0.7))
    return { offset, transform: `translate3d(${x}px,${y}px,0) rotate(${bank}deg) scale(${depth})` }
  })
}
