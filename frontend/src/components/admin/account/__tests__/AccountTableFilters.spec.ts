import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import AccountTableFilters from '../AccountTableFilters.vue'
import AccountFilterSelect from '../AccountFilterSelect.vue'
import { PCombobox } from '@/components/passion'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key })
}))

const filters = {
  platform: 'openai',
  type: 'oauth',
  status: 'active',
  privacy_mode: 'training_off',
  group: '42',
  search: 'production'
}

function mountFilters() {
  return mount(AccountTableFilters, {
    props: {
      filters,
      groups: Array.from({ length: 8 }, (_, index) => ({ id: index + 1, name: `Group ${index + 1}` })) as any
    }
  })
}

describe('AccountTableFilters', () => {
  it('keeps only the five filter controls in the disclosure row', () => {
    const wrapper = mountFilters()
    const controls = wrapper.findAllComponents(AccountFilterSelect)
    expect(controls).toHaveLength(5)
    expect(controls.map(control => control.props('label'))).toEqual([
      'admin.accounts.allPlatforms',
      'admin.accounts.allTypes',
      'admin.accounts.allStatus',
      'admin.accounts.allPrivacyModes',
      'admin.accounts.allGroups'
    ])
    expect(controls.filter(control => control.find('.p-combobox').exists())).toHaveLength(3)
    expect(controls.filter(control => control.find('.p-select').exists())).toHaveLength(2)
    expect(wrapper.findAll('input[role="combobox"]')).toHaveLength(3)
  })

  it.each([
    ['platform', 'anthropic'],
    ['type', 'setup-token'],
    ['status', 'temp_unschedulable'],
    ['privacy_mode', '__unset__'],
    ['group', 'ungrouped']
  ])('updates %s without dropping other filters or search', async (key, value) => {
    const wrapper = mountFilters()
    const label = {
      platform: 'admin.accounts.allPlatforms',
      type: 'admin.accounts.allTypes',
      status: 'admin.accounts.allStatus',
      privacy_mode: 'admin.accounts.allPrivacyModes',
      group: 'admin.accounts.allGroups'
    }[key]
    const select = wrapper.findAllComponents(AccountFilterSelect).find(control => control.props('label') === label)!
    expect(select.props('modelValue')).toBe(filters[key as keyof typeof filters])
    select.vm.$emit('update:modelValue', value)

    expect(wrapper.emitted('update:filters')).toEqual([[{ ...filters, [key]: value }]])
    expect(wrapper.emitted('change')).toHaveLength(1)
    expect(filters.search).toBe('production')
  })

  it('searches long platform options and commits only an explicit match', async () => {
    const wrapper = mountFilters()
    const platform = wrapper.findAllComponents(AccountFilterSelect)[0].findComponent(PCombobox)
    const input = platform.get<HTMLInputElement>('[role="combobox"]')

    await input.trigger('click')
    await input.setValue('gem')
    expect(platform.findAll('[role="option"]').map(option => option.text())).toEqual(['Gemini'])
    expect(wrapper.emitted('update:filters')).toBeUndefined()

    await platform.get('[role="option"]').trigger('click')
    expect(wrapper.emitted('update:filters')).toEqual([[{ ...filters, platform: 'gemini' }]])
    expect(wrapper.emitted('change')).toHaveLength(1)
  })
})
