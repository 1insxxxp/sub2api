import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { describe, expect, it, vi, beforeEach } from 'vitest'
import ModelRankingView from './ModelRankingView.vue'
import { fetchModelRanking } from '@/api/modelRanking'
import { keysAPI } from '@/api/keys'

vi.mock('@/api/modelRanking', () => ({
  fetchModelRanking: vi.fn()
}))

vi.mock('@/api/keys', () => ({ keysAPI: { create: vi.fn() } }))
const { showError, copyToClipboard, appStore } = vi.hoisted(() => ({ showError: vi.fn(), copyToClipboard: vi.fn(), appStore: { apiBaseUrl: '' } }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ ...appStore, showError }) }))

const messages = {
  en: {
    common: { loading: 'Loading' },
    modelRanking: {
      eyebrow: 'Usage heat', title: 'Model Ranking', description: 'Description', refresh: 'Refresh', rangeLabel: 'Range',
      range24h: '24h', range7d: '7d', range30d: '30d', searchPlaceholder: 'Search', rank: 'Rank', model: 'Model',
      group: 'Group', heat: 'Heat', level: 'Level', heatLevel5: 'Very hot', heatLevel4: 'Hot', heatLevel3: 'Warm',
      loadMore: 'Load more', heatLevel2: 'Cool', heatLevel1: 'Cold', createKey: 'Quick use', creating: 'Creating', createdTitle: 'Created', createdDescription: 'Description', apiUrl: 'API URL', apiUrlHint: 'Use the path for your protocol', key: 'Key', copy: 'Copy', keyScope: 'Group scope', manageKeys: 'Manage', createFailed: 'Failed', empty: 'Empty', noMatch: 'No match', loadFailed: 'Failed', retry: 'Retry', unknownGroup: 'Unknown'
    }
  }
}

describe('ModelRankingView', () => {
  beforeEach(() => { vi.clearAllMocks(); appStore.apiBaseUrl = '' })

  it('loads the default range and filters by model or group', async () => {
    vi.mocked(fetchModelRanking).mockResolvedValue({
      range: '7d',
      items: [
        { rank: 1, model: 'gpt-5', group_id: 1, group_name: 'Primary', heat_level: 5, heat_ratio: 100 },
        { rank: 2, model: 'claude-opus', group_id: 2, group_name: 'Claude', heat_level: 3, heat_ratio: 50 }
      ]
    })
    const wrapper = mount(ModelRankingView, {
      global: {
        plugins: [createI18n({ legacy: false, locale: 'en', messages })],
        stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true, BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /></div>' }, RouterLink: { template: '<a><slot /></a>' } }
      }
    })
    await flushPromises()
    expect(fetchModelRanking).toHaveBeenCalledWith('7d')
    expect(wrapper.text()).toContain('gpt-5')
    expect(wrapper.findAll('thead th').map(header => header.text())).toEqual(['Model', 'Group', 'Heat'])
    expect(wrapper.find('.model-ranking-model-cell').text()).toContain('1')
    expect(wrapper.text()).not.toContain('Very hot')

    await wrapper.find('input[type="search"]').setValue('claude')
    expect(wrapper.text()).toContain('claude-opus')
    expect(wrapper.text()).not.toContain('gpt-5')
  })

  it('creates a key bound to the selected model group and displays the result', async () => {
    appStore.apiBaseUrl = 'https://api.example.com/root/'
    vi.mocked(fetchModelRanking).mockResolvedValue({ range: '7d', items: [
      { rank: 1, model: 'gpt-5', group_id: 7, group_name: 'Primary', heat_level: 5, heat_ratio: 100 }
    ] })
    vi.mocked(keysAPI.create).mockResolvedValue({ key: 'generated-key' } as never)
    const wrapper = mount(ModelRankingView, {
      global: {
        plugins: [createI18n({ legacy: false, locale: 'en', messages })],
        stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true, BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /></div>' }, RouterLink: { template: '<a><slot /></a>' } }
      }
    })
    await flushPromises()
    expect(wrapper.find('.model-ranking-create').text()).toBe('Quick use')
    await wrapper.find('.model-ranking-create').trigger('click')
    await flushPromises()
    expect(keysAPI.create).toHaveBeenCalledWith('gpt-5', 7)
    expect(wrapper.text()).not.toContain('generated-key')
    const keyRow = wrapper.findAll('.model-ranking-created-row').find(row => row.text().startsWith('Key'))!
    expect(keyRow.text()).toContain('••••••••••••••••')
    await keyRow.find('button').trigger('click')
    expect(copyToClipboard).toHaveBeenCalledWith('generated-key')
    expect(wrapper.text()).toContain('Group scope')
    const apiRow = wrapper.findAll('.model-ranking-created-row').find(row => row.text().includes('API URL'))!
    expect(apiRow.text()).toContain('https://api.example.com/root')
    await apiRow.find('button').trigger('click')
    expect(copyToClipboard).toHaveBeenCalledWith('https://api.example.com/root')
  })

  it('prevents repeated requests while creating and reports an error', async () => {
    vi.mocked(fetchModelRanking).mockResolvedValue({ range: '7d', items: [
      { rank: 1, model: 'gpt-5', group_id: 7, group_name: 'Primary', heat_level: 5, heat_ratio: 100 }
    ] })
    let rejectCreate!: (error: Error) => void
    vi.mocked(keysAPI.create).mockImplementation(() => new Promise((_, reject) => { rejectCreate = reject }))
    const wrapper = mount(ModelRankingView, {
      global: {
        plugins: [createI18n({ legacy: false, locale: 'en', messages })],
        stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true, BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /></div>' }, RouterLink: { template: '<a><slot /></a>' } }
      }
    })
    await flushPromises()
    const buttons = wrapper.findAll('.model-ranking-create')
    await buttons[0].trigger('click')
    expect(buttons.every(button => button.attributes('disabled') !== undefined)).toBe(true)
    await buttons[1].trigger('click')
    expect(keysAPI.create).toHaveBeenCalledTimes(1)
    rejectCreate(new Error('Unable to create key'))
    await flushPromises()
    expect(showError).toHaveBeenCalledWith('Unable to create key')
    expect(buttons[0].attributes('disabled')).toBeUndefined()
  })

  it('uses the current origin when no public API address is configured', async () => {
    vi.mocked(fetchModelRanking).mockResolvedValue({ range: '7d', items: [
      { rank: 1, model: 'gpt-5', group_id: 7, group_name: 'Primary', heat_level: 5, heat_ratio: 100 }
    ] })
    vi.mocked(keysAPI.create).mockResolvedValue({ key: 'generated-key' } as never)
    const wrapper = mount(ModelRankingView, {
      global: {
        plugins: [createI18n({ legacy: false, locale: 'en', messages })],
        stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true, BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /></div>' }, RouterLink: { template: '<a><slot /></a>' } }
      }
    })
    await flushPromises()
    await wrapper.find('.model-ranking-create').trigger('click')
    await flushPromises()
    const apiRow = wrapper.findAll('.model-ranking-created-row').find(row => row.text().includes('API URL'))!
    expect(apiRow.text()).toContain(window.location.origin)
    await apiRow.find('button').trigger('click')
    expect(copyToClipboard).toHaveBeenCalledWith(window.location.origin)
  })

  it('shows thirty items initially, loads more, and searches all results', async () => {
    vi.mocked(fetchModelRanking).mockResolvedValue({ range: '7d', items: Array.from({ length: 35 }, (_, index) => ({
      rank: index + 1, model: `model-${index + 1}`, group_id: 1, group_name: 'Primary', heat_level: 3, heat_ratio: 50
    })) })
    const wrapper = mount(ModelRankingView, {
      global: {
        plugins: [createI18n({ legacy: false, locale: 'en', messages })],
        stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true, BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /></div>' }, RouterLink: { template: '<a><slot /></a>' } }
      }
    })
    await flushPromises()
    expect(wrapper.findAll('tbody tr')).toHaveLength(30)
    await wrapper.find('.model-ranking-more').trigger('click')
    expect(wrapper.findAll('tbody tr')).toHaveLength(35)
    await wrapper.find('input[type="search"]').setValue('model-35')
    expect(wrapper.findAll('tbody tr')).toHaveLength(1)
    expect(wrapper.text()).toContain('model-35')
  })

  it('ignores responses from an earlier range selection', async () => {
    let resolveFirst!: (value: any) => void
    vi.mocked(fetchModelRanking).mockImplementationOnce(() => new Promise(resolve => { resolveFirst = resolve }))
      .mockResolvedValueOnce({ range: '30d', items: [{ rank: 1, model: 'new-range', group_id: 1, group_name: 'Primary', heat_level: 5, heat_ratio: 100 }] })
    const wrapper = mount(ModelRankingView, {
      global: {
        plugins: [createI18n({ legacy: false, locale: 'en', messages })],
        stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true, BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /></div>' }, RouterLink: { template: '<a><slot /></a>' } }
      }
    })
    await wrapper.findAll('.model-ranking-range-button')[2].trigger('click')
    await flushPromises()
    resolveFirst({ range: '7d', items: [{ rank: 1, model: 'old-range', group_id: 1, group_name: 'Primary', heat_level: 5, heat_ratio: 100 }] })
    await flushPromises()
    expect(wrapper.text()).toContain('new-range')
    expect(wrapper.text()).not.toContain('old-range')
  })

})
