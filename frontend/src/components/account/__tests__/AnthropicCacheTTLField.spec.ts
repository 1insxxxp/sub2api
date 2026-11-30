import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import AnthropicCacheTTLField from '../AnthropicCacheTTLField.vue'
import Select from '@/components/common/Select.vue'
import { mergeAnthropicCacheTTL, readAnthropicCacheTTL } from '@/utils/anthropicCacheTTL'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

describe('AnthropicCacheTTLField', () => {
  it('only displays for Anthropic accounts', () => {
    const wrapper = mount(AnthropicCacheTTLField, { props: { platform: 'gemini' } })
    expect(wrapper.findComponent(Select).exists()).toBe(false)
  })

  it('displays the saved value and emits all supported choices', async () => {
    const wrapper = mount(AnthropicCacheTTLField, {
      props: { platform: 'anthropic', modelValue: '1h' },
      global: { stubs: { Select: true } }
    })
    const select = wrapper.getComponent(Select)
    expect(select.props('modelValue')).toBe('1h')
    expect(select.props('options').map(option => option.value)).toEqual(['', '5m', '1h'])
    for (const ttl of ['5m', '1h', '']) {
      select.vm.$emit('update:modelValue', ttl)
      await wrapper.vm.$nextTick()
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
