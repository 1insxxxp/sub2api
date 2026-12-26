import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { h } from 'vue'
import UpstreamRequestIdHeaderField from '../UpstreamRequestIdHeaderField.vue'

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) =>
        params?.platform ? `${key}:${String(params.platform)}` : key,
    }),
  }
})

function mountField(props: { platform?: string; type?: string; modelValue?: string }) {
  return mount(UpstreamRequestIdHeaderField, {
    props,
    global: {
      stubs: { Teleport: true },
    },
  })
}

describe('UpstreamRequestIdHeaderField', () => {
  it('lists relay and official header examples for API key accounts', () => {
    const wrapper = mountField({ platform: 'openai', type: 'apikey' })
    const text = wrapper.text()

    expect(text).toContain('admin.accounts.upstreamRequestIdHeaderHelp.intro')
    expect(text).toContain('admin.accounts.upstreamRequestIdHeaderHelp.examplesTitle')
    expect(text).toContain('X-Client-Request-ID')
    expect(text).toContain('admin.accounts.upstreamRequestIdHeaderHelp.sub2apiNote')
    expect(text).toContain('X-Oneapi-Request-Id')
    expect(text).toContain('admin.accounts.upstreamRequestIdHeaderHelp.official:OpenAI')
    expect(text).toContain('x-request-id')
  })

  it('lists only the official header for accounts that connect to the platform directly', () => {
    const wrapper = mountField({ platform: 'anthropic', type: 'oauth' })
    const text = wrapper.text()

    expect(text).toContain('admin.accounts.upstreamRequestIdHeaderHelp.official:Anthropic')
    expect(text).toContain('request-id')
    expect(text).not.toContain('X-Client-Request-ID')
    expect(text).not.toContain('X-Oneapi-Request-Id')
  })

  it('omits the examples section when no header is known for the platform', () => {
    const wrapper = mountField({ platform: 'kimi', type: 'oauth' })
    const text = wrapper.text()

    expect(text).toContain('admin.accounts.upstreamRequestIdHeaderHelp.intro')
    expect(text).not.toContain('admin.accounts.upstreamRequestIdHeaderHelp.examplesTitle')
    expect(wrapper.findAll('code')).toHaveLength(0)
    expect(wrapper.find('details').exists()).toBe(false)
  })

  it('binds the header name through v-model', async () => {
    const wrapper = mountField({ platform: 'openai', type: 'apikey', modelValue: 'X-Request-ID' })
    const input = wrapper.get('[data-testid="upstream-request-id-header"]')
    expect((input.element as HTMLInputElement).value).toBe('X-Request-ID')

    await input.setValue('X-Oneapi-Request-Id')
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual(['X-Oneapi-Request-Id'])
  })

  it('associates the input with its visible label and persistent help', () => {
    const wrapper = mountField({ platform: 'gemini', type: 'apikey' })
    const input = wrapper.get('input')
    expect(wrapper.get(`label[for="${input.attributes('id')}"]`).text()).toBe('admin.accounts.upstreamRequestIdHeader')
    expect(wrapper.get(`#${input.attributes('aria-describedby')}`).text()).toBe('admin.accounts.upstreamRequestIdHeaderHelp.intro')
    expect(input.attributes('placeholder')).toBe('admin.accounts.upstreamRequestIdHeaderPlaceholder')
    expect(wrapper.get('details summary').text()).toBe('admin.accounts.upstreamRequestIdHeaderHelp.examplesTitle')
    expect(wrapper.get('details').attributes('open')).toBeUndefined()
    expect(wrapper.find('[role="tooltip"]').exists()).toBe(false)
  })

  it('keeps independent field identities and raw drafts across multiple editors', async () => {
    const wrapper = mount({ render: () => h('div', [1, 2].map(() => h(UpstreamRequestIdHeaderField))) })
    const ids = wrapper.findAll('[id]').map(node => node.attributes('id'))
    expect(new Set(ids).size).toBe(ids.length)
    const fields = wrapper.findAllComponents(UpstreamRequestIdHeaderField)
    await fields[0].get('input').setValue(' X-Custom-ID ')
    expect(fields[0].emitted('update:modelValue')?.at(-1)).toEqual([' X-Custom-ID '])
    expect(fields[1].emitted('update:modelValue')).toBeUndefined()
    await fields[0].get('input').setValue('')
    expect(fields[0].emitted('update:modelValue')?.at(-1)).toEqual([''])
  })
})
