import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import ModelRankingView from '../ModelRankingView.vue'
import type { ModelRankingItem, ModelRankingResponse } from '@/api/modelRanking'

const {
  fetchModelRanking,
  create,
  copyToClipboard,
  showError,
  getAdminRankingSettings,
  updateAdminRankingSettings,
  getGroups,
  authStoreState,
} = vi.hoisted(() => ({
  fetchModelRanking: vi.fn(),
  create: vi.fn(),
  copyToClipboard: vi.fn(),
  showError: vi.fn(),
  getAdminRankingSettings: vi.fn(),
  updateAdminRankingSettings: vi.fn(),
  getGroups: vi.fn(),
  authStoreState: { isAdmin: false },
}))
const getAvailable = vi.hoisted(() => vi.fn())
vi.mock('@/api/groups', () => ({ userGroupsAPI: { getAvailable } }))
vi.mock('@/api/modelRanking', () => ({ fetchModelRanking }))
vi.mock('@/api/keys', () => ({ keysAPI: { create } }))
vi.mock('@/api/admin/modelRanking', () => {
  const modelRankingAPI = {
    getSettings: getAdminRankingSettings,
    updateSettings: updateAdminRankingSettings,
  }
  return { modelRankingAPI, default: modelRankingAPI }
})
vi.mock('@/api/admin/groups', () => {
  const groupsAPI = { getAllIncludingInactive: getGroups }
  return { groupsAPI, default: groupsAPI }
})
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ apiBaseUrl: ' https://api.example.invalid/// ', showError }) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => authStoreState }))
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
    PSettingsSection: { template: '<section><slot /></section>' },
    PInput: { template: '<input />' },
    PNumberInput: { template: '<input type="number" />' },
    PDialog: { props: { open: Boolean, title: String }, emits: ['close'],
      template: '<section v-if="open" role="dialog" :aria-label="title"><slot /><slot name="footer" /></section>' },
  } } })
  wrappers.push(wrapper)
  return wrapper
}
beforeEach(() => {
  getAvailable.mockResolvedValue([{ id: 19, platform: 'openai', key_display_category: 'anthropic' }])
  vi.clearAllMocks()
  authStoreState.isAdmin = false
  fetchModelRanking.mockResolvedValue({ range: '7d', family: 'gemini', group_count: 2, items })
  create.mockResolvedValue({ key: 'fixture-key-must-stay-masked' })
  getAdminRankingSettings.mockResolvedValue({ gemini_group_ids: [], claude_group_ids: [], model_weights: {} })
  updateAdminRankingSettings.mockResolvedValue({ gemini_group_ids: [], claude_group_ids: [], model_weights: {} })
  getGroups.mockResolvedValue([])
})
afterEach(() => { wrappers.splice(0).forEach(wrapper => wrapper.unmount()) })

describe('model ranking presentation', () => {
  it('shows model and channel details with a secondary light-theme action but no heat indicators', async () => {
    const wrapper = render()
    await flushPromises()
    expect(fetchModelRanking).toHaveBeenCalledWith('7d', 'gemini')
    expect(wrapper.get('.model-ranking-header h1').text()).toBe('modelRanking.title')
    expect(wrapper.find('.model-ranking-header .p-page-description').exists()).toBe(false)
    expect(wrapper.get('thead').text()).not.toContain('modelRanking.heat')
    expect(wrapper.findAll('thead th')).toHaveLength(3)
    const rows = wrapper.findAll('tbody tr')
    expect(rows).toHaveLength(2)
    expect(rows[0].text()).toContain('gemini-fixture')
    expect(rows[0].text()).toContain('Blue group')
    expect(rows[0].get('.p-badge').text()).toBe('1')
    expect(rows[0].get('.channel-mark').attributes('data-provider')).toBe('anthropic')
    expect(wrapper.get('.model-ranking-mobile .channel-mark').attributes('data-provider')).toBe('anthropic')
    expect(rows[1].get('.channel-mark').attributes('data-provider')).toBe('gemini')
    expect(wrapper.find('progress').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('97.5%')
    expect(rows[1].text()).toContain('modelRanking.unknownGroup')
    expect(wrapper.findAll('.model-ranking-mobile article')).toHaveLength(2)
    for (const layout of ['.model-ranking-desktop', '.model-ranking-mobile']) {
      const action = wrapper.get(layout + ' .model-ranking-create')
      expect(action.attributes('data-variant')).toBe('secondary')
      expect(action.attributes('data-size')).toBe('compact')
      expect(action.text()).toBe('modelRanking.createKey')
    }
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
    const claude = wrapper.get('[role="tab"][data-value="claude"]')
    expect(claude.attributes('aria-selected')).toBe('false')
    await claude.trigger('click')
    await flushPromises()
    expect(claude.attributes('aria-selected')).toBe('true')
    expect(wrapper.get('[role="tab"][data-value="gemini"]').attributes('aria-selected')).toBe('false')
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

  it('keeps ranking settings hidden from regular users', async () => {
    const wrapper = render()
    await flushPromises()
    expect(wrapper.find('button[aria-label="modelRanking.adminSettings"]').exists()).toBe(false)
    expect(getAdminRankingSettings).not.toHaveBeenCalled()
  })

  it('lets an admin configure the first group when an older server returns null lists', async () => {
    authStoreState.isAdmin = true
    fetchModelRanking.mockResolvedValueOnce({ range: '7d', family: 'gemini', group_count: 0, items: [] })
    getAdminRankingSettings.mockResolvedValueOnce({ gemini_group_ids: null, claude_group_ids: null, model_weights: {} })
    getGroups.mockResolvedValue([
      { id: 19, name: 'Blue group', platform: 'gemini', status: 'active' },
      { id: 22, name: 'Disabled group', platform: 'claude', status: 'inactive' },
    ])
    updateAdminRankingSettings.mockResolvedValueOnce({ gemini_group_ids: [19], claude_group_ids: null, model_weights: {} })
    const wrapper = render()
    await flushPromises()
    await wrapper.get('button[aria-label="modelRanking.adminSettings"]').trigger('click')
    const dialog = wrapper.get('[role=dialog]')
    const choices = dialog.findAll('input[type=checkbox]')
    expect(choices).toHaveLength(2)
    expect(dialog.text()).not.toContain('Disabled group')
    await choices[0].setValue(true)
    await dialog.findAll('button').find(button => button.text().includes('modelRanking.adminSaveSettings'))!.trigger('click')
    await flushPromises()
    expect(updateAdminRankingSettings).toHaveBeenCalledWith({ gemini_group_ids: [19], claude_group_ids: [], model_weights: {} })
    expect(showError).not.toHaveBeenCalled()
    expect(wrapper.find('[role=dialog]').exists()).toBe(false)
    expect(fetchModelRanking).toHaveBeenCalledTimes(2)
    expect(wrapper.text()).toContain('gemini-fixture')
  })

  it('blocks saving after settings fail to load and restores selections on retry', async () => {
    authStoreState.isAdmin = true
    getAdminRankingSettings.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce({
      gemini_group_ids: null, claude_group_ids: [22], model_weights: {},
    })
    getGroups.mockResolvedValue([{ id: 22, name: 'Claude group', platform: 'claude', status: 'active' }])
    const wrapper = render()
    await flushPromises()
    await wrapper.get('button[aria-label="modelRanking.adminSettings"]').trigger('click')
    const dialog = wrapper.get('[role=dialog]')
    const save = dialog.findAll('button').find(button => button.text().includes('modelRanking.adminSaveSettings'))!
    expect(save.attributes('disabled')).toBeDefined()
    expect(dialog.get('[role=alert]').text()).toContain('modelRanking.adminLoadFailed')
    await dialog.get('[role=alert] button').trigger('click')
    await flushPromises()
    expect(dialog.find('[role=alert]').exists()).toBe(false)
    expect(save.attributes('disabled')).toBeUndefined()
    expect(dialog.findAll<HTMLInputElement>('input[type=checkbox]').map(box => box.element.checked)).toEqual([false, true])
    expect(updateAdminRankingSettings).not.toHaveBeenCalled()
  })

  it('opens ranking settings in a modal for super administrators and closes after saving', async () => {
    authStoreState.isAdmin = true
    getAdminRankingSettings.mockResolvedValue({
      gemini_group_ids: [19],
      claude_group_ids: [22],
      model_weights: { 'gemini-fixture': 1.5 },
    })
    getGroups.mockResolvedValue([
      { id: 19, name: 'Blue group', platform: 'gemini', status: 'active' },
      { id: 22, name: 'Claude group', platform: 'claude', status: 'active' },
    ])
    updateAdminRankingSettings.mockResolvedValue({
      gemini_group_ids: [19],
      claude_group_ids: [22],
      model_weights: { 'gemini-fixture': 1.5 },
    })

    const wrapper = render()
    await flushPromises()
    await wrapper.get('button[aria-label="modelRanking.adminSettings"]').trigger('click')
    expect(wrapper.find('[role="dialog"][aria-label="modelRanking.adminSettings"]').exists()).toBe(true)

    const dialog = wrapper.get('[role="dialog"][aria-label="modelRanking.adminSettings"]')
    const saveButton = dialog.findAll('button').find(button => button.text().includes('modelRanking.adminSaveSettings'))
    expect(saveButton).toBeDefined()
    await saveButton!.trigger('click')
    await flushPromises()

    expect(updateAdminRankingSettings).toHaveBeenCalledWith({
      gemini_group_ids: [19],
      claude_group_ids: [22],
      model_weights: { 'claude-fixture': 1, 'gemini-fixture': 1.5 },
    })
    expect(wrapper.find('[role="dialog"][aria-label="modelRanking.adminSettings"]').exists()).toBe(false)
  })
})
