import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount, type VueWrapper } from '@vue/test-utils'
import { PFormField, PInput, PSegmentedControl } from '@/components/passion'
import AccountModelMode from '../AccountModelMode.vue'
import ModelMappingRow from '../ModelMappingRow.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
const mounted: VueWrapper[] = []
function render(component: typeof AccountModelMode | typeof ModelMappingRow, props: Record<string, unknown>) {
  const view = mount(component, { props, attachTo: document.body })
  mounted.push(view)
  return view
}
afterEach(() => mounted.splice(0).forEach(view => view.unmount()))

describe('account model mode', () => {
  it('uses one named public radio group for the existing mode values', async () => {
    const view = render(AccountModelMode, { modelValue: 'whitelist' })
    expect(view.findComponent(PSegmentedControl).exists()).toBe(true)
    expect(view.get('[role="radiogroup"]').attributes('aria-label')).toBe('admin.accounts.modelRestriction')
    expect(view.findAll('input[type="radio"]').map(input => input.attributes('value'))).toEqual(['whitelist', 'mapping'])
    expect(view.get<HTMLInputElement>('input[value="whitelist"]').element.checked).toBe(true)
    await view.get('input[value="mapping"]').setValue(true)
    expect(view.emitted('update:modelValue')).toEqual([['mapping']])
  })

  it('preserves group disabling without generating command buttons', () => {
    const view = render(AccountModelMode, { modelValue: 'mapping', disabled: true })
    expect(view.findAll('button')).toHaveLength(0)
    expect(view.findAll('input').every(input => (input.element as HTMLInputElement).disabled)).toBe(true)
  })
})

describe('model mapping row', () => {
  it('associates public fields with stable labels and preserves exact text', async () => {
    const view = render(ModelMappingRow, { index: 0, from: 'client/model', to: 'provider/model' })
    expect(view.findAllComponents(PFormField)).toHaveLength(2)
    expect(view.findAllComponents(PInput)).toHaveLength(2)
    for (const field of view.findAllComponents(PFormField)) {
      expect(field.get('label').attributes('for')).toBe(field.get('input').attributes('id'))
    }
    const field = view.get('input[placeholder="admin.accounts.requestModel"]')
    const originalId = field.attributes('id')
    await field.setValue(' <script>raw model</script> ')
    expect(view.emitted('update:from')).toEqual([[' <script>raw model</script> ']])
    expect(view.props('from')).toBe('client/model')
    expect(field.attributes('id')).toBe(originalId)
    expect(view.findAll('script')).toHaveLength(0)
    await view.get('input[placeholder="admin.accounts.actualModel"]').setValue('new-target')
    expect(view.emitted('update:to')).toEqual([['new-target']])
  })

  it('names removal and supports existing provider-specific labels', async () => {
    const view = render(ModelMappingRow, { index: 2, from: '', to: '', fromLabel: 'Request 3', toLabel: 'Target 3',
      removeLabel: 'Remove mapping 3', fromPlaceholder: 'From model', toPlaceholder: 'To model' })
    expect(view.findAll('label').map(label => label.text())).toEqual(['Request 3', 'Target 3'])
    expect(view.get('input[placeholder="From model"]').exists()).toBe(true)
    await view.get('button[aria-label="Remove mapping 3"]').trigger('click')
    expect(view.emitted('remove')).toEqual([[]])
  })

  it('keeps fields and removal disabled together', () => {
    const view = render(ModelMappingRow, { index: 0, from: '', to: '', disabled: true })
    expect(view.findAll('input').every(input => (input.element as HTMLInputElement).disabled)).toBe(true)
    expect(view.get<HTMLButtonElement>('button').element.disabled).toBe(true)
  })

  it('associates separate validation errors with their fields and clears resolved errors', async () => {
    const view = render(ModelMappingRow, { index: 0, from: '*invalid', to: 'target*',
      fromError: 'Wildcard must be at the end', toError: 'Target cannot contain a wildcard',
      inputTestId: 'compact-model-input' })
    const inputs = view.findAll('input')
    expect(inputs).toHaveLength(2)
    for (const input of inputs) {
      expect(input.attributes('aria-invalid')).toBe('true')
      expect(input.attributes('data-testid')).toBe('compact-model-input')
      const message = view.get(`#${input.attributes('aria-describedby')}`)
      expect(message.attributes('role')).toBe('alert')
    }
    expect(view.get(`#${inputs[0].attributes('aria-describedby')}`).text()).toBe('Wildcard must be at the end')
    expect(view.get(`#${inputs[1].attributes('aria-describedby')}`).text()).toBe('Target cannot contain a wildcard')
    const id = inputs[0].attributes('id')
    await view.setProps({ fromError: undefined })
    expect(inputs[0].attributes('aria-invalid')).toBe('false')
    expect(inputs[0].attributes('aria-describedby')).toBeUndefined()
    expect(inputs[0].attributes('id')).toBe(id)
    expect(inputs[1].attributes('aria-invalid')).toBe('true')
    expect(view.findAll('[role="alert"]')).toHaveLength(1)
  })

  it('uses unique field IDs across rows and retains them after reordering', async () => {
    const view = mount({ components: { ModelMappingRow }, data: () => ({ rows: [{ id: 'a' }, { id: 'b' }] }),
      template: '<section><ModelMappingRow v-for="(row, index) in rows" :key="row.id" :index="index" :from="row.id" to="target" /></section>' })
    mounted.push(view)
    const ids = view.findAll('input').map(input => input.attributes('id'))
    expect(new Set(ids).size).toBe(4)
    await view.setData({ rows: [{ id: 'b' }, { id: 'a' }] })
    expect(view.findAll('input').map(input => input.attributes('id'))).toEqual([...ids.slice(2), ...ids.slice(0, 2)])
  })
})
