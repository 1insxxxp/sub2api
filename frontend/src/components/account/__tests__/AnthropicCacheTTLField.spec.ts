import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import AnthropicCacheTTLField from '../AnthropicCacheTTLField.vue'
import { PRadioGroup } from '@/components/passion'
import { mergeAnthropicCacheTTL, readAnthropicCacheTTL } from '@/utils/anthropicCacheTTL'

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

describe('AnthropicCacheTTLField', () => {
  it('only displays for Anthropic accounts', () => {
    const wrapper = mount(AnthropicCacheTTLField, { props: { platform: 'gemini' } })
    expect(wrapper.findComponent(PRadioGroup).exists()).toBe(false)
  })

  it('displays the saved value and emits all supported choices', async () => {
    const wrapper = mount(AnthropicCacheTTLField, {
      props: { platform: 'anthropic', modelValue: '1h' },
    })
    const select = wrapper.getComponent(PRadioGroup)
    expect(select.props('modelValue')).toBe('1h')
    expect(select.props('options').map(option => option.value)).toEqual(['', '5m', '1h'])
    for (const ttl of ['5m', '1h', '']) {
      const index = ['', '5m', '1h'].indexOf(ttl)
      await wrapper.findAll('input')[index].setValue(true)
      await wrapper.setProps({ modelValue: ttl })
      expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([ttl])
    }
    expect(wrapper.text()).toContain('admin.accounts.defaultCacheTTL.hint')
  })

  it('preserves unrelated configuration and removes a cleared default', () => {
    const original = { keep: true, anthropic_default_cache_ttl: '1h' }
    expect(readAnthropicCacheTTL(original)).toBe('1h')
    expect(readAnthropicCacheTTL({ anthropic_default_cache_ttl: '2h' })).toBe('')
    expect(mergeAnthropicCacheTTL(original, '5m')).toEqual({ keep: true, anthropic_default_cache_ttl: '5m' })
    expect(mergeAnthropicCacheTTL(original, '')).toEqual({ keep: true })
    expect(original.anthropic_default_cache_ttl).toBe('1h')
  })
})
