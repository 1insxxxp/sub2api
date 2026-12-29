import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import ModelRankingView from '../ModelRankingView.vue'
import type { ModelRankingItem, ModelRankingResponse } from '@/api/modelRanking'

const { fetchModelRanking, create, copyToClipboard, showError } = vi.hoisted(() => ({
  fetchModelRanking: vi.fn(), create: vi.fn(), copyToClipboard: vi.fn(), showError: vi.fn(),
}))
vi.mock('@/api/modelRanking', () => ({ fetchModelRanking }))
vi.mock('@/api/keys', () => ({ keysAPI: { create } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ apiBaseUrl: ' https://api.example.invalid/// ', showError }) }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard }) }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'), useI18n: () => ({ t: (key: string) => key }),
}))

const items: ModelRankingItem[] = [
  { rank: 1, model: 'gemini-fixture', group_id: 19, group_name: 'Blue group', heat_level: 5, heat_ratio: 97.5 },
  { rank: 2, model: 'claude-fixture', group_id: 22, group_name: '', heat_level: 2, heat_ratio: 12 },
]
const wrappers: ReturnType<typeof mount>[] = []
function render() {
  const wrapper = mount(ModelRankingView, { global: { stubs: {
    AppLayout: { template: '<main><slot /></main>' },
    RouterLink: { template: '<a><slot /></a>' },
    PDialog: { props: { open: Boolean, title: String }, emits: ['close'],
      template: '<section v-if="open" role="dialog" :aria-label="title"><slot /><slot name="footer" /></section>' },
  } } })
  wrappers.push(wrapper)
  return wrapper
}
beforeEach(() => {
  vi.clearAllMocks()
  fetchModelRanking.mockResolvedValue({ range: '7d', family: 'gemini', group_count: 2, items })
  create.mockResolvedValue({ key: 'fixture-key-must-stay-masked' })
})
afterEach(() => { wrappers.splice(0).forEach(wrapper => wrapper.unmount()) })

describe('model ranking presentation', () => {
  it('preserves the initial range, model and group names, ranks and recommendation ratios', async () => {
    const wrapper = render()
    await flushPromises()
    expect(fetchModelRanking).toHaveBeenCalledWith('7d', 'gemini')
    const rows = wrapper.findAll('tbody tr')
    expect(rows).toHaveLength(2)
    expect(rows[0].text()).toContain('gemini-fixture')
    expect(rows[0].text()).toContain('Blue group')
    expect(rows[0].get('.p-badge').text()).toBe('1')
    expect(rows[0].get('progress').attributes('value')).toBe('97.5')
    expect(rows[0].get('progress').attributes('aria-valuetext')).toBe('97.5%')
    expect(rows[1].text()).toContain('modelRanking.unknownGroup')
    expect(wrapper.findAll('.model-ranking-mobile article')).toHaveLength(2)
  })

  it('filters models and groups locally and restores them when search is cleared', async () => {
    const wrapper = render()
    await flushPromises()
    const search = wrapper.get('input[type=search]')
    await search.setValue(' BLUE ')
    expect(wrapper.findAll('tbody tr')).toHaveLength(1)
    expect(wrapper.get('tbody tr').text()).toContain('gemini-fixture')
    await search.setValue('CLAUDE')
    expect(wrapper.get('tbody tr').text()).toContain('claude-fixture')
    await search.setValue('not-found')
    expect(wrapper.text()).toContain('modelRanking.noMatch')
    await wrapper.get('button[aria-label="common.clear"]').trigger('click')
    expect(wrapper.findAll('tbody tr')).toHaveLength(2)
    expect(fetchModelRanking).toHaveBeenCalledTimes(1)
  })

  it('discards older range responses when the selected range changes', async () => {
    let resolveOld!: (value: ModelRankingResponse) => void
    fetchModelRanking.mockReturnValueOnce(new Promise<ModelRankingResponse>(resolve => { resolveOld = resolve }))
    const wrapper = render()
    await wrapper.get('input[type=radio][value="30d"]').setValue()
    await flushPromises()
    expect(fetchModelRanking).toHaveBeenLastCalledWith('30d', 'gemini')
    resolveOld({ range: '7d', family: 'gemini', group_count: 2, items: [] })
    await flushPromises()
    expect(wrapper.findAll('tbody tr')).toHaveLength(2)
  })

  it('offers inline retry after failure and distinguishes an empty response', async () => {
    fetchModelRanking.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce({ range: '7d', family: 'gemini', group_count: 2, items: [] })
    const wrapper = render()
    await flushPromises()
    expect(wrapper.get('[role=alert] p').text()).toBe('modelRanking.loadFailed')
    await wrapper.get('[role=alert] button').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('modelRanking.empty')
    expect(wrapper.find('[role=alert]').exists()).toBe(false)
    expect(wrapper.get('.model-ranking-empty .p-icon').exists()).toBe(true)
    expect(wrapper.find('.model-ranking-empty .p-illustration').exists()).toBe(false)
  })

  it('requests the chosen family and explains when no groups are configured', async () => {
    fetchModelRanking.mockResolvedValueOnce({ range: '7d', family: 'gemini', group_count: 2, items })
    fetchModelRanking.mockResolvedValueOnce({ range: '7d', family: 'claude', group_count: 0, items: [] })
    const wrapper = render()
    await flushPromises()
    await wrapper.get('[role="tab"][data-value="claude"]').trigger('click')
    await flushPromises()
    expect(fetchModelRanking).toHaveBeenLastCalledWith('7d', 'claude')
    expect(wrapper.text()).toContain('modelRanking.noGroups')
  })

  it('creates the key for the original group and supports copying without exposing the secret', async () => {
    const wrapper = render()
    await flushPromises()
    await wrapper.get('tbody tr button').trigger('click')
    await flushPromises()
    expect(create).toHaveBeenCalledWith('gemini-fixture', 19)
    const dialog = wrapper.get('[role=dialog]')
    expect(dialog.text()).toContain('Blue group')
    expect(dialog.text()).toContain('gemini-fixture')
    expect(dialog.html()).not.toContain('fixture-key-must-stay-masked')
    await dialog.get('button[aria-label="modelRanking.copy modelRanking.apiUrl"]').trigger('click')
    expect(copyToClipboard).toHaveBeenLastCalledWith('https://api.example.invalid')
    await dialog.get('button[aria-label="modelRanking.copy modelRanking.key"]').trigger('click')
    expect(copyToClipboard).toHaveBeenLastCalledWith('fixture-key-must-stay-masked')
  })

  it('keeps the existing UTF-8 name bound and prevents simultaneous duplicate creation', async () => {
    const model = '模型名'.repeat(20)
    fetchModelRanking.mockResolvedValueOnce({ range: '7d', items: [{ ...items[0], model }] })
    let resolveKey!: (value: { key: string }) => void
    create.mockReturnValueOnce(new Promise<{ key: string }>(resolve => { resolveKey = resolve }))
    const wrapper = render()
    await flushPromises()
    await wrapper.get('tbody tr button').trigger('click')
    expect(wrapper.get('tbody tr button').attributes('disabled')).toBeDefined()
    await wrapper.get('.model-ranking-mobile button').trigger('click')
    expect(create).toHaveBeenCalledTimes(1)
    expect(create).toHaveBeenCalledWith(Array.from(model).slice(0, 25).join(''), 19)
    resolveKey({ key: 'fixture-only' })
    await flushPromises()
    expect(wrapper.find('[role=dialog]').exists()).toBe(true)
  })

  it('keeps the list usable when creation fails and reports the original error', async () => {
    create.mockRejectedValueOnce({ response: { data: { detail: 'fixture creation refused' } } })
    const wrapper = render()
    await flushPromises()
    await wrapper.get('tbody tr button').trigger('click')
    await flushPromises()
    expect(showError).toHaveBeenCalledWith('modelRanking.createFailed')
    expect(wrapper.find('[role=dialog]').exists()).toBe(false)
    expect(wrapper.get('tbody tr button').attributes('disabled')).toBeUndefined()
  })

  it('uses a localized conflict message for an API key collision', async () => {
    create.mockRejectedValueOnce({ reason: 'API_KEY_EXISTS', message: 'api key already exists' })
    const wrapper = render()
    await flushPromises()
    await wrapper.get('tbody tr button').trigger('click')
    await flushPromises()
    expect(showError).toHaveBeenCalledWith('modelRanking.keyCreateConflict')
    expect(showError).not.toHaveBeenCalledWith('api key already exists')
  })
})
