import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { describe, expect, it, vi, beforeEach } from 'vitest'
import ModelRankingView from './ModelRankingView.vue'
import { fetchModelRanking } from '@/api/modelRanking'

vi.mock('@/api/modelRanking', () => ({
  fetchModelRanking: vi.fn()
}))

const messages = {
  en: {
    common: { loading: 'Loading' },
    modelRanking: {
      eyebrow: 'Usage heat', title: 'Model Ranking', description: 'Description', refresh: 'Refresh', rangeLabel: 'Range',
      range24h: '24h', range7d: '7d', range30d: '30d', searchPlaceholder: 'Search', rank: 'Rank', model: 'Model',
      group: 'Group', heat: 'Heat', level: 'Level', heatLevel5: 'Very hot', heatLevel4: 'Hot', heatLevel3: 'Warm',
      heatLevel2: 'Cool', heatLevel1: 'Cold', empty: 'Empty', noMatch: 'No match', loadFailed: 'Failed', retry: 'Retry', unknownGroup: 'Unknown'
    }
  }
}

describe('ModelRankingView', () => {
  beforeEach(() => vi.clearAllMocks())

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
        stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true }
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
})
