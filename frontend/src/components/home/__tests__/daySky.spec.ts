import { describe, expect, it } from 'vitest'
import { cloudNoise, skyResolution } from '../daySky'

describe('Home sky volume', () => {
  it('builds a repeatable three-dimensional density texture without network assets', () => {
    const data = cloudNoise(12)
    expect(data).toHaveLength(12 ** 3)
    expect(data).toEqual(cloudNoise(12))
    expect(new Set(data).size).toBeGreaterThan(80)
  })

  it.each([[1440, 960, 2, 680_000], [390, 850, 3, 340_000], [3840, 2160, 2, 680_000]])(
    'caps fragment work for %s by %s at DPR %s', (width, height, ratio, budget) => {
      const result = skyResolution(width, height, ratio)
      expect(result.width * result.height).toBeLessThanOrEqual(budget)
      expect(result.width / result.height).toBeCloseTo(width / height, 2)
    },
  )
})
