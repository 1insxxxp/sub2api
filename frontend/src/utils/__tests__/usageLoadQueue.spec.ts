import { describe, expect, it, vi } from 'vitest'
import type { Account } from '@/types'
import { enqueueUsageRequest } from '../usageLoadQueue'

function makeAccount(overrides: Partial<Account> = {}): Account {
  return {
    id: 1,
    name: 'account',
    platform: 'anthropic',
    type: 'oauth',
    proxy_id: null,
    concurrency: 1,
    priority: 1,
    status: 'active',
    error_message: null,
    last_used_at: null,
    expires_at: null,
    auto_pause_on_expired: true,
    created_at: '2026-12-03T00:00:00Z',
    updated_at: '2026-12-03T00:00:00Z',
    schedulable: true,
    rate_limited_at: null,
    rate_limit_reset_at: null,
    overload_until: null,
    temp_unschedulable_until: null,
    temp_unschedulable_reason: null,
    session_window_start: null,
    session_window_end: null,
    session_window_status: null,
    ...overrides,
  }
}

function deferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((done) => { resolve = done })
  return { promise, resolve }
}

describe('usageLoadQueue', () => {
  it.each([1, null])('starts requests sharing proxy %s immediately while previous requests are pending', async (proxyId) => {
    const pending = deferred<string>()
    const fetchUsage = vi.fn(() => pending.promise)

    const requests = [1, 2, 3].map(id =>
      enqueueUsageRequest(makeAccount({ id, proxy_id: proxyId }), fetchUsage)
    )

    expect(fetchUsage).toHaveBeenCalledTimes(3)
    pending.resolve('ok')
    await expect(Promise.all(requests)).resolves.toEqual(['ok', 'ok', 'ok'])
  })

  it('starts requests across platforms and proxies immediately', async () => {
    const pending = deferred<string>()
    const fetchUsage = vi.fn(() => pending.promise)
    const accounts = [
      makeAccount({ id: 1, proxy_id: 1 }),
      makeAccount({ id: 2, proxy_id: 2 }),
      makeAccount({ id: 3, platform: 'gemini', proxy_id: 1 }),
    ]

    const requests = accounts.map(account => enqueueUsageRequest(account, fetchUsage))

    expect(fetchUsage).toHaveBeenCalledTimes(3)
    pending.resolve('ok')
    await expect(Promise.all(requests)).resolves.toEqual(['ok', 'ok', 'ok'])
  })

  it('propagates rejection without blocking a subsequent request', async () => {
    const account = makeAccount()
    const fetchUsage = vi.fn(async () => 'ok')

    const failed = enqueueUsageRequest(account, async () => { throw new Error('fail') })
    const successful = enqueueUsageRequest(account, fetchUsage)

    expect(fetchUsage).toHaveBeenCalledOnce()
    await expect(failed).rejects.toThrow('fail')
    await expect(successful).resolves.toBe('ok')
  })

  it('preserves the returned value', async () => {
    const usage = { usage: 42 }
    const result = await enqueueUsageRequest(makeAccount(), async () => usage)
    expect(result).toBe(usage)
  })
})
