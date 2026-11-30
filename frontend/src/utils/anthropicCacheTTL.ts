export function readAnthropicCacheTTL(extra?: Record<string, unknown> | null): string {
  const ttl = extra?.anthropic_default_cache_ttl
  return ttl === '5m' || ttl === '1h' ? ttl : ''
}

export function mergeAnthropicCacheTTL(extra: Record<string, unknown> | undefined, ttl: string): Record<string, unknown> {
  const merged = { ...extra }
  if (ttl === '5m' || ttl === '1h') {
    merged.anthropic_default_cache_ttl = ttl
  } else {
    delete merged.anthropic_default_cache_ttl
  }
  return merged
}
