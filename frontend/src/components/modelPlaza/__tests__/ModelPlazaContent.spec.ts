import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import type { ModelPlazaGroup } from '@/api/modelPlaza'
import ModelPlazaContent from '../ModelPlazaContent.vue'
import PlazaGroupSection from '../PlazaGroupSection.vue'

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key })
}))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ isAuthenticated: false }) }))

function group(id: number, platform: string, rate: number, userRate?: number): ModelPlazaGroup {
  return {
    id, name: `${platform}-${id}`, platform, description: '', subscription_type: 'standard',
    rate_multiplier: rate, user_rate_multiplier: userRate, is_exclusive: false,
    peak_rate_enabled: false, peak_start: '', peak_end: '', peak_rate_multiplier: 1,
    image_rate_independent: false, image_rate_multiplier: 1, video_rate_independent: false,
    video_rate_multiplier: 1, long_context_pricing_enabled: true,
    models: ['Alpha', 'Beta'].map(name => ({ name: `${platform}/${name}`, platform, pricing: null, official_pricing: null }))
  }
}

function mountContent() {
  return mount(ModelPlazaContent, {
    props: { loading: false, error: false, response: {
      description: '**Price** <script>bad()</script>',
      groups: [group(1, 'gemini', 1), group(2, 'openai', 2, 0), group(3, 'gemini', 0.5)]
    } },
    global: { stubs: { PlazaGroupSection: true } }
  })
}

describe('ModelPlazaContent', () => {
  it('keeps the workspace structure on one shared surface rhythm', () => {
    const page = mountContent()
    expect(page.get('.plaza-content').classes()).toContain('plaza-content')
    expect(page.get('.plaza-description').attributes('class')).toContain('plaza-description')
    page.unmount()
  })

  it('uses the effective rate including zero, disables incompatible choices and resets all facets', async () => {
    const page = mountContent()
    const ids = () => page.findAllComponents(PlazaGroupSection).map(item => item.props('group').id)
    expect(ids()).toEqual([2, 3, 1])
    const [platform, groupId, rate] = page.findAll('[role=listbox]')
    await rate.findAll('[role=option]')[1].trigger('click')
    expect(ids()).toEqual([2])
    expect(platform.findAll('[role=option]')[1].attributes('aria-disabled')).toBe('true')
    expect(groupId.findAll('[role=option]')[1].attributes('aria-disabled')).toBe('true')
    await groupId.findAll('[role=option]')[1].trigger('click')
    expect(ids()).toEqual([2])
    await rate.findAll('[role=option]')[0].trigger('click')
    await platform.findAll('[role=option]')[1].trigger('click')
    expect(ids()).toEqual([3, 1])
    await groupId.findAll('[role=option]')[3].trigger('click')
    expect(ids()).toEqual([3])
    await page.get('input').setValue(' bETA ')
    expect(page.getComponent(PlazaGroupSection).props('group').models.map(m => m.name)).toEqual(['gemini/Beta'])
    await page.get('input').setValue('unlisted')
    expect(page.get('.p-empty').text()).toContain('modelPlaza.noSearchResult')
    await page.get('.p-empty button').trigger('click')
    expect(ids()).toEqual([2, 3, 1])
    expect(page.get('input').element.value).toBe('')
    page.unmount()
  })

  it('sanitizes the description, separates empty and failed responses, and requests retry', async () => {
    const page = mountContent()
    expect(page.get('.p-prose strong').text()).toBe('Price')
    expect(page.find('.p-prose script').exists()).toBe(false)
    await page.setProps({ response: { description: '', groups: [] } })
    expect(page.get('.p-empty').text()).toContain('modelPlaza.empty')
    expect(page.find('input').exists()).toBe(false)
    await page.setProps({ response: null, error: true })
    await page.get('[role=alert] button').trigger('click')
    expect(page.emitted('retry')).toHaveLength(1)
    await page.setProps({ loading: true })
    expect(page.get('[role=status]').text()).toContain('modelPlaza.loading')
    expect(page.find('[role=alert]').exists()).toBe(false)
    page.unmount()
  })
})
