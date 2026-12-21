import { describe, expect, it } from 'vitest'
import { cloudDriftFrames, cloudDrifts } from '../cloudMotion'
import { cloudNoise, skyResolution } from '../daySky'

describe('Home cloud drift', () => {
  it('keeps cloud layers on distinct, continuous wind paths', () => {
    const paths = cloudDrifts.map(drift => cloudDriftFrames(drift))

    expect(cloudDrifts[0].duration).not.toBe(cloudDrifts[1].duration)
    expect(paths.every(path => path.length === 181)).toBe(true)
    paths.forEach(path => {
      expect(path[0].transform).toBe(path.at(-1)?.transform)
      expect(path[0].opacity).toBe(path.at(-1)?.opacity)
      expect(new Set(path.map(frame => frame.transform)).size).toBeGreaterThan(150)
      expect(path[1].transform).not.toBe(path[0].transform)
      expect(path.at(-2)?.transform).not.toBe(path.at(-1)?.transform)
    })
    expect(paths[0][36].transform).not.toBe(paths[1][36].transform)
  })
})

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
