import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import ScheduledTestsPanel from '../ScheduledTestsPanel.vue'
import ScheduledTestPlanForm from '../ScheduledTestPlanForm.vue'
import { PCombobox } from '@/components/passion'

const api = vi.hoisted(() => ({
  listByAccount: vi.fn(), listResults: vi.fn(), create: vi.fn(), update: vi.fn(), delete: vi.fn()
}))
const showSuccess = vi.hoisted(() => vi.fn())
vi.mock('@/api/admin', () => ({ adminAPI: { scheduledTests: api } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showSuccess }) }))
vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key })
}))
enableAutoUnmount(afterEach)

const plan = { id: 1, account_id: 5, model_id: 'model-one', cron_expression: '*/30 * * * *', enabled: true, auto_recover: true, max_results: 100, last_run_at: '2026-12-25T00:00:00Z', next_run_at: '2026-12-25T00:30:00Z' }
const options = [{ label: 'Model One', value: 'model-one' }, { label: 'Model Two', value: 'model-two' }]
function mountPanel() {
  return mount(ScheduledTestsPanel, {
    props: { show: true, accountId: 5, modelOptions: options },
    global: { stubs: {
      BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' },
      ConfirmDialog: { props: ['show'], emits: ['confirm', 'cancel'], template: '<div v-if="show" data-testid="confirmation"><button @click="$emit(\'confirm\')">delete</button><button @click="$emit(\'cancel\')">cancel</button></div>' }
    } }
  })
}

describe('scheduled plan workspace', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    api.listByAccount.mockResolvedValue([{ ...plan }])
    api.listResults.mockResolvedValue([])
  })

  it('renders semantic expand controls, times, status and results as escaped text', async () => {
    api.listResults.mockResolvedValue([{ id: 8, status: 'failed', latency_ms: 325, started_at: plan.last_run_at, error_message: '<img src=x onerror=alert(1)>', response_text: '' }])
    const wrapper = mountPanel()
    await flushPromises()
    const header = wrapper.get('[data-testid="scheduled-plan-expand"]')
    expect(header.element.tagName).toBe('BUTTON')
    expect(header.attributes('aria-expanded')).toBe('false')
    expect(wrapper.text()).toContain('admin.scheduledTests.nextRun')
    await header.trigger('click')
    await flushPromises()
    expect(header.attributes('aria-expanded')).toBe('true')
    expect(wrapper.find(`#${header.attributes('aria-controls')}`).exists()).toBe(true)
    const detail = wrapper.findAll('button').find(button => button.text() === 'admin.scheduledTests.errorMessage')!
    await detail.trigger('click')
    expect(wrapper.get('code').text()).toBe('*/30 * * * *')
    expect(wrapper.get('.p-code-block code').text()).toBe('<img src=x onerror=alert(1)>')
    expect(wrapper.find('img').exists()).toBe(false)
    expect(wrapper.text()).toContain('325ms')
  })

  it('distinguishes load and result failures from empty data and retries each', async () => {
    api.listByAccount.mockRejectedValueOnce(new Error('plan unavailable'))
    const wrapper = mountPanel()
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('plan unavailable')
    expect(wrapper.text()).not.toContain('admin.scheduledTests.noPlans')
    await wrapper.get('[role="alert"] button').trigger('click')
    await flushPromises()
    api.listResults.mockRejectedValueOnce(new Error('result unavailable'))
    await wrapper.get('[data-testid="scheduled-plan-expand"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('result unavailable')
    expect(wrapper.text()).not.toContain('admin.scheduledTests.noResults')
    await wrapper.get('[role="alert"] button').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('admin.scheduledTests.noResults')
    expect(api.listResults).toHaveBeenCalledTimes(2)
  })

  it('creates through the shared form, rejects duplicate submits and retains a failed draft', async () => {
    let reject!: (cause: Error) => void
    api.create.mockImplementationOnce(() => new Promise((_, fail) => { reject = fail }))
    const wrapper = mountPanel()
    await flushPromises()
    await wrapper.get('[data-testid="scheduled-add"]').trigger('click')
    const form = wrapper.getComponent(ScheduledTestPlanForm)
    const cronInput = form.findAll('input')[1]
    const descriptionId = cronInput.attributes('aria-describedby')
    expect(descriptionId).toBeTruthy()
    expect(form.find(`[id="${descriptionId}"]`).text()).toBe('admin.scheduledTests.cronHelp')
    expect(form.get('[role="combobox"]').attributes('aria-required')).toBe('true')
    await form.getComponent(PCombobox).vm.$emit('update:modelValue', 'model-two')
    await form.findAll('input')[1].setValue('0 * * * *')
    await form.findAll('input')[2].setValue('50')
    await form.findAll('[role="switch"]')[1].trigger('click')
    await form.get('form').trigger('submit')
    await form.get('form').trigger('submit')
    expect(api.create).toHaveBeenCalledTimes(1)
    expect(api.create).toHaveBeenCalledWith({ account_id: 5, model_id: 'model-two', cron_expression: '0 * * * *', max_results: 50, enabled: true, auto_recover: true })
    expect(form.findAll('input').every(input => input.attributes('disabled') !== undefined)).toBe(true)
    reject(new Error('create unavailable'))
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('create unavailable')
    expect((form.findAll('input')[1].element as HTMLInputElement).value).toBe('0 * * * *')
    await form.get('form').trigger('submit')
    await flushPromises()
    expect(wrapper.findComponent(ScheduledTestPlanForm).exists()).toBe(false)
    expect(showSuccess).toHaveBeenCalledWith('admin.scheduledTests.createSuccess')
  })

  it('edits the original plan and cancels without updating', async () => {
    api.update.mockResolvedValue({ ...plan, cron_expression: '0 9 * * *' })
    const wrapper = mountPanel()
    await flushPromises()
    const edit = wrapper.get('button[aria-label="admin.scheduledTests.editPlan model-one"]')
    await edit.trigger('click')
    let form = wrapper.getComponent(ScheduledTestPlanForm)
    expect(form.props('modelValue')).toMatchObject({ model_id: 'model-one', max_results: '100', auto_recover: true })
    await form.findAll('button').find(button => button.text() === 'common.cancel')!.trigger('click')
    expect(api.update).not.toHaveBeenCalled()
    await edit.trigger('click')
    form = wrapper.getComponent(ScheduledTestPlanForm)
    await form.findAll('input')[1].setValue('0 9 * * *')
    await form.get('form').trigger('submit')
    await flushPromises()
    expect(api.update).toHaveBeenCalledWith(1, { model_id: 'model-one', cron_expression: '0 9 * * *', max_results: 100, enabled: true, auto_recover: true })
    expect(wrapper.findComponent(ScheduledTestPlanForm).exists()).toBe(false)
    expect(wrapper.get('[data-testid="scheduled-plan-expand"]').text()).toContain('0 9 * * *')
  })

  it('locks an enabled toggle until its request completes and keeps the old value after failure', async () => {
    let reject!: (cause: Error) => void
    api.update.mockImplementationOnce(() => new Promise((_, fail) => { reject = fail }))
    const wrapper = mountPanel()
    await flushPromises()
    const toggle = wrapper.get('[role="switch"]')
    await toggle.trigger('click')
    await toggle.trigger('click')
    expect(api.update).toHaveBeenCalledTimes(1)
    expect(toggle.attributes('disabled')).toBeDefined()
    reject(new Error('toggle unavailable'))
    await flushPromises()
    expect(toggle.attributes('aria-checked')).toBe('true')
    expect(toggle.attributes('disabled')).toBeUndefined()
    expect(wrapper.get('[role="alert"]').text()).toContain('toggle unavailable')
  })

  it('requires confirmation and only removes the confirmed plan', async () => {
    const wrapper = mountPanel()
    await flushPromises()
    const remove = wrapper.get('button[aria-label="admin.scheduledTests.deletePlan model-one"]')
    await remove.trigger('click')
    expect(api.delete).not.toHaveBeenCalled()
    await wrapper.get('[data-testid="confirmation"] button:last-child').trigger('click')
    expect(api.delete).not.toHaveBeenCalled()
    await remove.trigger('click')
    await wrapper.get('[data-testid="confirmation"] button').trigger('click')
    await flushPromises()
    expect(api.delete).toHaveBeenCalledWith(1)
    expect(wrapper.text()).toContain('admin.scheduledTests.noPlans')
  })

  it('ignores plans loaded for a previous account', async () => {
    let finish!: (data: (typeof plan)[]) => void
    api.listByAccount.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
    const wrapper = mountPanel()
    await wrapper.setProps({ accountId: 6 })
    await flushPromises()
    finish([{ ...plan, model_id: 'obsolete-model' }])
    await flushPromises()
    expect(wrapper.text()).not.toContain('obsolete-model')
    expect(wrapper.get('[data-testid="scheduled-plan-expand"]').text()).toContain('model-one')
  })

  it('retains the edited draft on failure and keeps a cancelled edit local', async () => {
    api.update.mockRejectedValueOnce(new Error('edit unavailable'))
    const wrapper = mountPanel()
    await flushPromises()
    await wrapper.get('button[aria-label="admin.scheduledTests.editPlan model-one"]').trigger('click')
    const form = wrapper.getComponent(ScheduledTestPlanForm)
    await form.findAll('input')[1].setValue('0 12 * * *')
    await form.get('form').trigger('submit')
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('edit unavailable')
    expect((form.findAll('input')[1].element as HTMLInputElement).value).toBe('0 12 * * *')
    expect(wrapper.get('[data-testid="scheduled-plan-expand"]').text()).toContain('*/30 * * * *')
    await form.findAll('button').find(button => button.text() === 'common.cancel')!.trigger('click')
    expect(api.update).toHaveBeenCalledTimes(1)
  })

  it.each(['resolve', 'reject'] as const)('ignores an old account create that later %ss', async outcome => {
    let finish!: () => void
    api.create.mockImplementationOnce(() => new Promise((resolve, reject) => {
      finish = () => outcome === 'resolve' ? resolve({ id: 2 }) : reject(new Error('obsolete failure'))
    }))
    const wrapper = mountPanel()
    await flushPromises()
    await wrapper.get('[data-testid="scheduled-add"]').trigger('click')
    const form = wrapper.getComponent(ScheduledTestPlanForm)
    await form.getComponent(PCombobox).vm.$emit('update:modelValue', 'model-two')
    await form.findAll('input')[1].setValue('0 * * * *')
    await form.get('form').trigger('submit')
    await wrapper.setProps({ accountId: 6 })
    await flushPromises()
    const current = wrapper.html()
    finish()
    await flushPromises()
    expect(wrapper.html()).toBe(current)
    expect(api.listByAccount).toHaveBeenCalledTimes(2)
    expect(showSuccess).not.toHaveBeenCalled()
  })

  it('normalizes legacy model choices without treating non-model values as options', async () => {
    const wrapper = mountPanel()
    await wrapper.setProps({ modelOptions: [...options, { value: 123, label: 'Numeric model' }, { value: null, label: 'No model' }, { value: true, label: 'Legacy marker' }] })
    await flushPromises()
    await wrapper.get('[data-testid="scheduled-add"]').trigger('click')
    const choices = wrapper.getComponent(PCombobox).props('options')
    expect(choices.map(choice => choice.value)).toEqual(['model-one', 'model-two', '123'])
  })
})
