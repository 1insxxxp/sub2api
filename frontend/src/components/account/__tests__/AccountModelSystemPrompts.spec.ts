import { mount } from '@vue/test-utils'
import { defineComponent, h, reactive } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import AccountModelSystemPrompts from '../AccountModelSystemPrompts.vue'

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

const fixtureRows = () => [{ id: 4, model: 'fixture-model', prompt: 'First line\nSecond line' }]

describe('AccountModelSystemPrompts', () => {
  it('labels each field and keeps the original five-line multiline editor', () => {
    const wrapper = mount(AccountModelSystemPrompts, { props: { rows: fixtureRows() } })
    const model = wrapper.get<HTMLInputElement>('input')
    const prompt = wrapper.get<HTMLTextAreaElement>('textarea')
    for (const [field, name] of [[model, 'modelSystemPromptModelPlaceholder'], [prompt, 'modelSystemPromptTextPlaceholder']] as const) {
      expect(wrapper.get(`label[for="${field.attributes('id')}"]`).text()).toBe(`admin.accounts.${name}`)
      expect(field.attributes('required')).toBeUndefined()
    }
    expect(model.element.value).toBe('fixture-model')
    expect(prompt.element.value).toBe('First line\nSecond line')
    expect(prompt.attributes('rows')).toBe('5')
    expect(wrapper.get('.p-settings').attributes('aria-labelledby')).toBeTruthy()
    wrapper.unmount()
  })

  it('preserves raw drafts and empty input for parent-owned validation', async () => {
    const rows = reactive(fixtureRows())
    const wrapper = mount(AccountModelSystemPrompts, { props: { rows } })
    await wrapper.get('input').setValue('  custom-model  ')
    await wrapper.get('textarea').setValue('  line one\nline two  ')
    expect(rows[0]).toEqual({ id: 4, model: '  custom-model  ', prompt: '  line one\nline two  ' })
    await wrapper.get('textarea').setValue('')
    expect(rows[0].prompt).toBe('')
    wrapper.unmount()
  })

  it('delegates adding and indexed removal without submitting a parent form', async () => {
    const submit = vi.fn()
    const wrapper = mount(defineComponent({
      render: () => h('form', { onSubmit: submit }, [h(AccountModelSystemPrompts, { rows: fixtureRows() })]),
    }))
    const add = wrapper.get('[data-testid="add-model-system-prompt"]')
    const remove = wrapper.get('[data-testid="remove-model-system-prompt-0"]')
    for (const button of [add, remove]) {
      expect(button.attributes('type')).toBe('button')
      await button.trigger('click')
    }
    expect(remove.attributes('aria-label')).toBe('admin.accounts.removeModelSystemPrompt')
    expect(remove.attributes('title')).toBe(remove.attributes('aria-label'))
    expect(wrapper.getComponent(AccountModelSystemPrompts).emitted('add')).toEqual([[]])
    expect(wrapper.getComponent(AccountModelSystemPrompts).emitted('remove')).toEqual([[0]])
    expect(submit).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('keeps IDs independent of editable names and row positions', async () => {
    const rows = reactive([...fixtureRows(), { id: 9, model: 'second', prompt: 'Second prompt' }])
    const wrapper = mount(AccountModelSystemPrompts, { props: { rows } })
    const secondId = wrapper.get('[data-testid="model-system-prompt-model-1"]').attributes('id')
    rows.splice(0, 1)
    await wrapper.vm.$nextTick()
    expect(wrapper.get('input').attributes('id')).toBe(secondId)
    await wrapper.get('input').setValue('renamed')
    expect(wrapper.get('input').attributes('id')).toBe(secondId)
    wrapper.unmount()
  })

  it('isolates IDs across coexisting editors and follows external resets', async () => {
    const wrapper = mount(defineComponent({
      render: () => h('div', [1, 2].map(() => h(AccountModelSystemPrompts, { rows: fixtureRows() }))),
    }))
    const ids = wrapper.findAll('[id]').map(element => element.attributes('id'))
    expect(new Set(ids).size).toBe(ids.length)
    wrapper.unmount()
    const editor = mount(AccountModelSystemPrompts, { props: { rows: fixtureRows() } })
    await editor.setProps({ rows: [{ id: 14, model: 'replacement', prompt: 'New prompt' }] })
    expect(editor.get<HTMLInputElement>('input').element.value).toBe('replacement')
    expect(editor.get<HTMLTextAreaElement>('textarea').element.value).toBe('New prompt')
    editor.unmount()
  })
})
