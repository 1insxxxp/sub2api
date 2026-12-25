export interface DateRange { start: string; end: string }
export interface DateRangePreset { key: string; label: string; value: DateRange }

// Operate on civil days, not instants: crossing a DST boundary must not skip a date.
export const civilDate = (day: string) => new Date(`${day}T00:00:00Z`)
const iso = (date: Date) => date.toISOString().slice(0, 10)
export function validDay(day: string) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(day) || day < '0001-01-01') return false
  const date = civilDate(day)
  return Number.isFinite(date.getTime()) && iso(date) === day
}
export function addDays(day: string, count: number) {
  const date = civilDate(day)
  date.setUTCDate(date.getUTCDate() + count)
  if (date.getUTCFullYear() < 1) return '0001-01-01'
  return date.getUTCFullYear() > 9999 ? '9999-12-31' : iso(date)
}
export function moveMonth(day: string, count: number) {
  const date = civilDate(day)
  const original = date.getUTCDate()
  date.setUTCMonth(date.getUTCMonth() + count + 1, 0)
  date.setUTCDate(Math.min(original, date.getUTCDate()))
  if (date.getUTCFullYear() < 1) return '0001-01-01'
  return date.getUTCFullYear() > 9999 ? '9999-12-31' : iso(date)
}
export function todayIn(timeZone: string) {
  const parts = new Intl.DateTimeFormat('en-US', { timeZone, year: 'numeric', month: '2-digit', day: '2-digit' })
    .formatToParts(new Date())
  return ['year', 'month', 'day'].map(key => parts.find(part => part.type === key)?.value).join('-')
}
