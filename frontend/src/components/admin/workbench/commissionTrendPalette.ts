export function trendPalette(metric: 'commission' | 'actual', dark: boolean) {
  const earnings = dark ? '#4ddbd1' : '#087f7b'
  const spending = dark ? '#deb675' : '#a66520'
  const line = metric === 'actual' ? spending : earnings
  return {
    line,
    fill: line + (dark ? '28' : '16'),
    text: dark ? '#d1d5db' : '#4b5563',
    grid: dark ? '#354345' : '#d5e5e4'
  }
}
