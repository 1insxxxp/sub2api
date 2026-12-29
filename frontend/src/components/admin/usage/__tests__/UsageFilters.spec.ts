import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import UsageFilters from '../UsageFilters.vue'

const { searchUsers, searchApiKeys, accounts, groups } = vi.hoisted(() => ({ searchUsers: vi.fn(), searchApiKeys: vi.fn(), accounts: vi.fn(), groups: vi.fn() }))
vi.mock('@/api/admin', () => ({ adminAPI: { usage: { searchUsers, searchApiKeys }, accounts: { list: accounts }, groups: { list: groups } } }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
const Combo = defineComponent({
  name: 'PCombobox', props: ['modelValue', 'query', 'options', 'label', 'loading'], emits: ['update:query', 'update:modelValue', 'search', 'update:open'],
  template: `<div><input :aria-label="label" :value="query" @focus="$emit('update:open', true)" @input="$emit('update:query', $event.target.value); $emit('search', $event.target.value)" /><button v-for="o in options" :key="o.value" @click="$emit('update:modelValue', o.value)">{{ o.label }}</button></div>`,
})
const Select = defineComponent({ name: 'PSelect', props: ['options', 'modelValue', 'label'], emits: ['update:modelValue'], template: '<div />' })
const defaults = () => ({ user_id: undefined as number | undefined, api_key_id: undefined as number | undefined, account_id: undefined as number | undefined, model: null, native_compaction_v2: null, upstream_model_mismatch: null, billing_type: null, group_id: null })
const mounted: ReturnType<typeof mount>[] = []
function create(filters = defaults()) {
  const wrapper = mount(UsageFilters, { props: { modelValue: filters, exporting: false, startDate: '2026-05-01', endDate: '2026-05-28', modelOptions: ['claude-3', 'gpt-4o'] }, global: { stubs: { PCombobox: Combo, PSelect: Select } } })
  mounted.push(wrapper)
  return wrapper
}
function deferred<T>() { let resolve!: (value: T) => void; const promise = new Promise<T>(r => { resolve = r }); return { promise, resolve } }
async function search(wrapper: ReturnType<typeof create>, label: string, text: string) {
  await wrapper.get('input[aria-label="' + label + '"]').setValue(text)
  await vi.advanceTimersByTimeAsync(300)
  await flushPromises()
}
beforeEach(() => { vi.useFakeTimers(); searchUsers.mockReset().mockResolvedValue([]); searchApiKeys.mockReset().mockResolvedValue([]); accounts.mockReset().mockResolvedValue({ items: [] }); groups.mockReset().mockResolvedValue({ items: [] }) })
afterEach(() => { for (const wrapper of mounted.splice(0)) wrapper.unmount(); vi.useRealTimers() })

describe('UsageFilters Passion controls', () => {
  it('keeps filters expanded by default and retains mode-specific fields', async () => {
    const wrapper = create()
    expect(wrapper.findComponent({ name: 'PListToolbar' }).props('filtersOpen')).toBe(true)
    expect(wrapper.findAllComponents(Select).some(c => c.props('label') === 'usage.compactionFilter')).toBe(true)
    await wrapper.setProps({ mode: 'errors' })
    expect(wrapper.findAllComponents(Select).some(c => c.props('label') === 'usage.compactionFilter')).toBe(false)
    const status = wrapper.findAllComponents(Select).find(c => c.props('label') === 'admin.ops.errorLog.status')!
    expect(status.props('options')).toContainEqual({ value: '200', label: '200' })
    expect(wrapper.findAllComponents(Select).flatMap(c => c.props('options')).some(o => o.value === '"client_cancel"')).toBe(false)
  })
  it('collapses the filter grid by default on phone-sized viewports', () => {
    const previousWidth = window.innerWidth
    Object.defineProperty(window, 'innerWidth', { configurable: true, value: 390 })
    const wrapper = create()
    expect(wrapper.findComponent({ name: 'PListToolbar' }).props('filtersOpen')).toBe(false)
    Object.defineProperty(window, 'innerWidth', { configurable: true, value: previousWidth })
  })
  it('preserves numeric zero, boolean true and false, and null as distinct API values', async () => {
    const filters = defaults(); const wrapper = create(filters)
    const pick = async (label: string, value: string) => { wrapper.findAllComponents(Select).find(c => c.props('label') === label)!.vm.$emit('update:modelValue', value); await flushPromises() }
    await pick('usage.compactionFilter', 'true'); expect(filters.native_compaction_v2).toBe(true)
    await pick('admin.usage.upstreamModelAudit', 'false'); expect(filters.upstream_model_mismatch).toBe(false)
    await pick('admin.usage.billingType', '0'); expect(filters.billing_type).toBe(0)
    await pick('usage.compactionFilter', 'null'); expect(filters.native_compaction_v2).toBeNull()
  })
  it('uses passed model options without fetching model stats', () => {
    const wrapper = create()
    expect(wrapper.findAllComponents(Combo).find(c => c.props('label') === 'usage.model')!.props('options')).toEqual([
      { value: 'null', label: 'admin.usage.allModels' }, { value: '"claude-3"', label: 'claude-3' }, { value: '"gpt-4o"', label: 'gpt-4o' },
    ])
  })
  it('sorts active users first and labels deleted users before selecting a user', async () => {
    searchUsers.mockResolvedValue([{ id: 2, email: 'gone@test.com', deleted: true }, { id: 1, email: 'active@test.com', deleted: false }])
    const filters = defaults(); const wrapper = create(filters)
    await search(wrapper, 'admin.usage.userFilter', 'test')
    const combo = wrapper.findAllComponents(Combo)[0]
    expect(combo.props('options')).toEqual([{ value: 1, label: 'active@test.com' }, { value: 2, label: 'gone@test.com (admin.usage.userDeletedBadge)' }])
    combo.vm.$emit('update:modelValue', 1); await flushPromises()
    expect(filters.user_id).toBe(1)
    expect(wrapper.emitted('change')).toHaveLength(1)
  })
  it('ignores outdated user search responses and responses after clearing', async () => {
    const a = deferred<any[]>(); const b = deferred<any[]>()
    searchUsers.mockReturnValueOnce(a.promise).mockReturnValueOnce(b.promise)
    const wrapper = create()
    await search(wrapper, 'admin.usage.userFilter', 'a'); await search(wrapper, 'admin.usage.userFilter', 'ab')
    b.resolve([{ id: 2, email: 'ab@test.com', deleted: false }]); await flushPromises()
    a.resolve([{ id: 1, email: 'a@test.com', deleted: false }]); await flushPromises()
    expect(wrapper.findAllComponents(Combo)[0].props('options')).toEqual([{ value: 2, label: 'ab@test.com' }])
    await search(wrapper, 'admin.usage.userFilter', '')
    expect(wrapper.findAllComponents(Combo)[0].props('options')).toEqual([])
  })
  it('retains a routed selected email independently of the search query', async () => {
    const filters = defaults(); filters.user_id = 42
    const wrapper = create(filters)
    ;(wrapper.vm as any).setUserKeyword('route@test.com'); await flushPromises()
    expect(wrapper.findAllComponents(Combo)[0].props('options')).toContainEqual({ value: 42, label: 'route@test.com' })
  })
  it('does not restore stale API keys after changing the selected user', async () => {
    const oldKeys = deferred<any[]>()
    searchApiKeys.mockReturnValueOnce(oldKeys.promise).mockResolvedValue([{ id: 22, name: 'new key' }])
    const filters = defaults(); filters.user_id = 1
    const wrapper = create(filters)
    await search(wrapper, 'usage.apiKeyFilter', 'old')
    searchUsers.mockResolvedValue([{ id: 2, email: 'new@test.com', deleted: false }])
    await search(wrapper, 'admin.usage.userFilter', 'new')
    wrapper.findAllComponents(Combo)[0].vm.$emit('update:modelValue', 2)
    await vi.advanceTimersByTimeAsync(300); await flushPromises()
    oldKeys.resolve([{ id: 11, name: 'old key' }]); await flushPromises()
    expect(wrapper.findAllComponents(Combo).find(c => c.props('label') === 'usage.apiKeyFilter')!.props('options')).toEqual([{ value: 22, label: 'new key' }])
    expect(filters.api_key_id).toBeUndefined()
  })
  it('ignores stale account search responses after newer input', async () => {
    const old = deferred<any>(); accounts.mockReturnValueOnce(old.promise).mockResolvedValue({ items: [{ id: 2, name: 'new' }] })
    const wrapper = create()
    await search(wrapper, 'admin.usage.account', 'old'); await search(wrapper, 'admin.usage.account', 'new')
    old.resolve({ items: [{ id: 1, name: 'old' }] }); await flushPromises()
    expect(wrapper.findAllComponents(Combo).find(c => c.props('label') === 'admin.usage.account')!.props('options')).toEqual([{ value: 2, label: 'new' }])
  })
  it('invalidates pending key and account lookups when filters are reset externally', async () => {
    const oldKeys = deferred<any[]>(); const oldAccounts = deferred<any>()
    searchApiKeys.mockReturnValueOnce(oldKeys.promise)
    accounts.mockReturnValueOnce(oldAccounts.promise)
    const filters = defaults(); filters.api_key_id = 3; filters.account_id = 4
    const wrapper = create(filters)
    await search(wrapper, 'usage.apiKeyFilter', 'old')
    await search(wrapper, 'admin.usage.account', 'old')
    await wrapper.setProps({ modelValue: defaults() })
    oldKeys.resolve([{ id: 3, name: 'old key' }])
    oldAccounts.resolve({ items: [{ id: 4, name: 'old account' }] })
    await flushPromises()
    for (const label of ['usage.apiKeyFilter', 'admin.usage.account']) {
      expect(wrapper.findAllComponents(Combo).find(c => c.props('label') === label)!.props('options')).toEqual([])
    }
  })
})
