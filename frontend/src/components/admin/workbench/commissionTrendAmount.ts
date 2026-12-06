const detail = new Intl.NumberFormat('en-US', {
  style: 'currency',
  currency: 'USD',
  minimumFractionDigits: 2,
  maximumFractionDigits: 10
})

export function formatTrendAmount(value: number | null) {
  return value !== null && Number.isFinite(value) ? detail.format(value) : '—'
}
