import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'

vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))
enableAutoUnmount(afterEach)


import OpsAlertRulesCard from '../OpsAlertRulesCard.vue'
import { ref } from 'vue'
const { createAlertRule } = vi.hoisted(() => ({ createAlertRule: vi.fn() }))
vi.mock('@vueuse/core', async (importOriginal) => ({ ...await importOriginal<typeof import('@vueuse/core')>(), useMediaQuery: () => ref(true) }))
vi.mock('@/api', () => ({ adminAPI: { groups: { getAll: vi.fn().mockResolvedValue([]) } } }))
vi.mock('@/api/admin/ops', () => ({ opsAPI: { listAlertRules: vi.fn().mockResolvedValue([]), createAlertRule } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: vi.fn(), showSuccess: vi.fn() }) }))

async function openRule() {
  const wrapper = mount(OpsAlertRulesCard, {
    global: { stubs: { PDialog: { props: ['open'], template: '<div v-if="open"><slot /><slot name="footer" /></div>' } } },
  })
  await flushPromises()
  await wrapper.findAll('button').find(b => b.text().includes('admin.ops.alertRules.create'))!.trigger('click')
  await wrapper.get('form input').setValue('Error rate')
  return wrapper
}
function numericField(wrapper: Awaited<ReturnType<typeof openRule>>, key: string) {
  const label = wrapper.findAll('label').find(item => item.text() === `admin.ops.alertRules.form.${key}`)!
  return wrapper.get(`input[id="${label.attributes('for')}"]`)
}
describe('alert rule integer durations', () => {
  beforeEach(() => { vi.clearAllMocks() })
  it.each(['1.5', '0.5'])('rejects fractional duration %s before submitting', async value => {
    const wrapper = await openRule()
    const input = numericField(wrapper, value === '1.5' ? 'sustained' : 'cooldown')
    await input.setValue(value)
    expect(wrapper.text()).toContain(value === '1.5' ? 'admin.ops.alertRules.validation.sustainedRange' : 'admin.ops.alertRules.validation.cooldownRange')
    await wrapper.get('form').trigger('submit')
    expect(createAlertRule).not.toHaveBeenCalled()
  })
  it('allows whole-minute boundaries and a fractional metric threshold', async () => {
    const wrapper = await openRule()
    await numericField(wrapper, 'sustained').setValue('1440')
    await numericField(wrapper, 'cooldown').setValue('0')
    await numericField(wrapper, 'threshold').setValue('1.25')
    const save = wrapper.findAll('button').find(b => b.text() === 'common.save')!
    expect(save.attributes('disabled')).toBeUndefined()
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(createAlertRule).toHaveBeenCalledWith(expect.objectContaining({ sustained_minutes: 1440, cooldown_minutes: 0, threshold: 1.25 }))
  })
  it('does not turn a cleared threshold into zero', async () => {
    const wrapper = await openRule()
    await numericField(wrapper, 'threshold').setValue('')
    await wrapper.get('form').trigger('submit')
    expect(wrapper.text()).toContain('admin.ops.alertRules.validation.thresholdRequired')
    expect(createAlertRule).not.toHaveBeenCalled()
  })
})
