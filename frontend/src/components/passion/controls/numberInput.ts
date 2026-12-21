export type NumberInputInvalidReason = 'syntax' | 'range' | 'precision'
export type NumberInputResult = { valid: true; value: number | null } | { valid: false; reason: NumberInputInvalidReason }

export function numberNotation(locale?: string) {
  const digits = Array.from({ length: 10 }, (_, value) => String(value))
  let decimal = '.'
  let minus = '-'
  if (locale) {
    try {
      const formatter = new Intl.NumberFormat(locale, { useGrouping: false })
      decimal = formatter.formatToParts(1.1).find(part => part.type === 'decimal')?.value || '.'
      minus = formatter.formatToParts(-1).find(part => part.type === 'minusSign')?.value || '-'
      for (let value = 0; value < 10; value++) {
        digits[value] = formatter.formatToParts(value).find(part => part.type === 'integer')?.value || String(value)
      }
    } catch { /* An invalid locale retains the portable decimal notation. */ }
  }
  return {
    format(value: number | null) {
      if (value === null || !Number.isFinite(value)) return ''
      return String(value).replace(/[0-9.-]/g, char => char === '.' ? decimal : char === '-' ? minus : digits[Number(char)])
    },
    normalize(text: string) {
      let normalized = text.trim()
      for (const [value, digit] of digits.entries()) {
        if (digit !== String(value)) normalized = normalized.split(digit).join(String(value))
      }
      if (decimal !== '.') {
        if (normalized.includes('.')) return null
        normalized = normalized.split(decimal).join('.')
      }
      if (minus !== '-') normalized = normalized.split(minus).join('-')
      return normalized
    },
  }
}

export function parseNumberInput(text: string, constraints: { min?: number; max?: number; precision?: number }): NumberInputResult {
  if (!text) return { valid: true, value: null }
  if (!/^[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:e[+-]?\d+)?$/i.test(text)) return { valid: false, reason: 'syntax' }
  const value = Number(text)
  if (!Number.isFinite(value)) return { valid: false, reason: 'syntax' }
  if ((constraints.min !== undefined && value < constraints.min) || (constraints.max !== undefined && value > constraints.max)) {
    return { valid: false, reason: 'range' }
  }
  if (constraints.precision !== undefined) {
    const [coefficient, exponent = '0'] = text.toLowerCase().split('e')
    const fractionLength = coefficient.split('.')[1]?.length || 0
    const trailingZeros = coefficient.replace('.', '').match(/0+$/)?.[0].length || 0
    const precision = /^[+\-0.]+$/.test(coefficient) ? 0 : Math.max(0, fractionLength - trailingZeros - Number(exponent))
    if (precision > constraints.precision) return { valid: false, reason: 'precision' }
  }
  return { valid: true, value }
}

function decimalParts(value: number) {
  const [coefficient, exponent = '0'] = String(value).toLowerCase().split('e')
  return { coefficient: BigInt(coefficient.replace('.', '')), scale: (coefficient.split('.')[1]?.length || 0) - Number(exponent) }
}

export function stepNumber(value: number, step: number) {
  const left = decimalParts(value)
  const right = decimalParts(step)
  const scale = Math.max(left.scale, right.scale)
  const sum = left.coefficient * 10n ** BigInt(scale - left.scale) + right.coefficient * 10n ** BigInt(scale - right.scale)
  return Number(`${sum}e${-scale}`)
}
