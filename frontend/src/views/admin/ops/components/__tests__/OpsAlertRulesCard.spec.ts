import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import OpsAlertRulesCard from '../OpsAlertRulesCard.vue'
import { PNumberInput } from '@/components/passion'
import type { AlertRule } from '@/api/admin/ops'

const api = vi.hoisted(() => ({ listAlertRules: vi.fn(), createAlertRule: vi.fn(), updateAlertRule: vi.fn(), deleteAlertRule: vi.fn() }))
const groups = vi.hoisted(() => vi.fn())
const showSuccess = vi.hoisted(() => vi.fn())
vi.mock('@/api/admin/ops', () => ({ opsAPI: api }))
vi.mock('@/api', () => ({ adminAPI: { groups: { getAll: groups } } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showSuccess }) }))
vi.mock('@vueuse/core', async original => ({ ...await original<typeof import('@vueuse/core')>(), useMediaQuery: () => ref(true) }))
vi.mock('vue-i18n', async original => ({ ...await original<typeof import('vue-i18n')>(), useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)

function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason: unknown) => void
  const promise = new Promise<T>((res, rej) => { resolve = res; reject = rej })
  return { promise, resolve, reject }
}
const rule = (id = 1): AlertRule => ({ id, name: `Rule ${id}`, description: 'Threshold rule', enabled: true,
  metric_type: 'error_rate', operator: '>', threshold: 1, window_minutes: 1, sustained_minutes: 2,
  severity: 'P1', cooldown_minutes: 10, notify_email: true })
type View = {
  rules: AlertRule[]; draft: AlertRule; draftGroupId: number | null; groupError: string; loadError: string;
  saveError: string; deleteError: string; showEditor: boolean; showDeleteConfirm: boolean;
  load: () => Promise<void>; loadGroups: () => Promise<void>; openCreate: () => void; openEdit: (rule: AlertRule) => void;
  save: () => Promise<void>; closeEditor: () => void; requestDelete: (rule: AlertRule) => void;
  confirmDelete: () => Promise<void>; cancelDelete: () => void;
}
function mountCard() {
  const wrapper = mount(OpsAlertRulesCard, { global: { stubs: {
    PDialog: { props: ['open', 'dismissible'], template: '<section v-if="open" role="dialog"><slot /><slot name="footer" /></section>' }
  } } })
  return { wrapper, vm: wrapper.vm as unknown as View }
}
beforeEach(() => {
  vi.resetAllMocks()
  api.listAlertRules.mockResolvedValue([rule()])
  groups.mockResolvedValue([{ id: 12, name: 'Primary' }])
  api.createAlertRule.mockResolvedValue(rule(2))
  api.updateAlertRule.mockResolvedValue(rule())
  api.deleteAlertRule.mockResolvedValue(undefined)
})

describe('operations alert rules', () => {
  it.each([
    ['threshold', 0, '1.25', 1.25],
    ['sustained_minutes', 1, '3', 3],
    ['cooldown_minutes', 2, '0', 0],
  ] as const)('does not submit a stale %s while the numeric buffer is invalid', async (key, index, text, value) => {
    const { wrapper, vm } = mountCard()
    await flushPromises()
    vm.openEdit(rule())
    await flushPromises()
    const input = wrapper.findAllComponents(PNumberInput)[index]!.get('input')
    await input.setValue('-')
    expect(input.element.value).toBe('-')
    await vm.save()
    expect(api.updateAlertRule).not.toHaveBeenCalled()
    await input.setValue(text)
    await vm.save()
    expect(api.updateAlertRule).toHaveBeenCalledWith(1, expect.objectContaining({ [key]: value }))
  })

  it('clears invalid buffered text when the same rule is reopened', async () => {
    const { wrapper, vm } = mountCard()
    await flushPromises()
    vm.openEdit(rule())
    await flushPromises()
    await wrapper.getComponent(PNumberInput).get('input').setValue('-')
    vm.closeEditor()
    vm.openEdit(rule())
    await flushPromises()
    expect(wrapper.getComponent(PNumberInput).get('input').element.value).toBe('1')
    await vm.save()
    expect(api.updateAlertRule).toHaveBeenCalledWith(1, expect.objectContaining({ threshold: 1 }))
  })

  it('keeps usable rows on refresh failure and ignores stale list responses', async () => {
    const { vm } = mountCard()
    await flushPromises()
    api.listAlertRules.mockRejectedValueOnce(new Error('offline'))
    await vm.load()
    expect(vm.rules).toHaveLength(1)
    expect(vm.loadError).toBeTruthy()
    const old = deferred<AlertRule[]>()
    api.listAlertRules.mockReturnValueOnce(old.promise).mockResolvedValueOnce([rule(3)])
    const first = vm.load()
    await vm.load()
    old.resolve([rule(2)])
    await first
    expect(vm.rules[0].id).toBe(3)
    expect(vm.loadError).toBe('')
  })

  it('keeps a failed group query available for retry', async () => {
    groups.mockRejectedValueOnce(new Error('offline'))
    const { vm } = mountCard()
    await flushPromises()
    expect(vm.groupError).toBeTruthy()
    await vm.loadGroups()
    expect(vm.groupError).toBe('')
  })

  it('edits an independent copy and preserves existing extra filters', async () => {
    const original = { ...rule(), filters: { platform: 'gemini', region: 'local', group_id: 12 } }
    const { vm } = mountCard()
    await flushPromises()
    vm.openEdit(original)
    vm.draft.name = 'Updated rule'
    vm.draftGroupId = 0
    await vm.save()
    expect(original.name).toBe('Rule 1')
    expect(original.filters.group_id).toBe(12)
    expect(api.updateAlertRule).toHaveBeenCalledWith(1, expect.objectContaining({ name: 'Updated rule', filters: { platform: 'gemini', region: 'local' } }))
  })

  it('requires a group for a group metric and sends numeric group ids', async () => {
    const { vm } = mountCard()
    await flushPromises()
    vm.openCreate()
    vm.draft.name = 'Group availability'
    vm.draft.metric_type = 'group_available_accounts'
    await vm.save()
    expect(api.createAlertRule).not.toHaveBeenCalled()
    expect(vm.saveError).toBe('admin.ops.alertRules.validation.groupIdRequired')
    vm.draftGroupId = 12
    await vm.save()
    expect(api.createAlertRule).toHaveBeenCalledWith(expect.objectContaining({ filters: { group_id: 12 } }))
  })

  it('blocks duplicate saves and keeps the current draft on failure', async () => {
    const pending = deferred<AlertRule>()
    const { vm } = mountCard()
    await flushPromises()
    vm.openEdit(rule())
    vm.draft.name = 'Edited'
    api.updateAlertRule.mockReturnValueOnce(pending.promise)
    const first = vm.save()
    await vm.save()
    vm.closeEditor()
    expect(vm.showEditor).toBe(true)
    expect(api.updateAlertRule).toHaveBeenCalledTimes(1)
    pending.reject(new Error('save unavailable'))
    await first
    expect(vm.draft.name).toBe('Edited')
    expect(vm.saveError).toBeTruthy()
    await vm.save()
    expect(vm.showEditor).toBe(false)
  })

  it('keeps deletion open on failure and blocks duplicate submissions', async () => {
    const pending = deferred<void>()
    const { vm } = mountCard()
    await flushPromises()
    vm.requestDelete(rule())
    api.deleteAlertRule.mockReturnValueOnce(pending.promise)
    const first = vm.confirmDelete()
    await vm.confirmDelete()
    vm.cancelDelete()
    expect(vm.showDeleteConfirm).toBe(true)
    expect(api.deleteAlertRule).toHaveBeenCalledTimes(1)
    pending.reject(new Error('delete unavailable'))
    await first
    expect(vm.deleteError).toBeTruthy()
    await vm.confirmDelete()
    expect(vm.showDeleteConfirm).toBe(false)
  })

  it('does not report a saved rule as failed when refreshing the list fails', async () => {
    const { vm } = mountCard()
    await flushPromises()
    vm.openEdit(rule())
    api.listAlertRules.mockRejectedValueOnce(new Error('refresh unavailable'))
    await vm.save()
    expect(vm.showEditor).toBe(false)
    expect(vm.loadError).toBeTruthy()
    expect(showSuccess).toHaveBeenCalledWith('admin.ops.alertRules.saveSuccess')
  })

  it('does not refresh or notify after an unmounted save completes', async () => {
    const pending = deferred<AlertRule>()
    const { vm, wrapper } = mountCard()
    await flushPromises()
    vm.openEdit(rule())
    api.updateAlertRule.mockReturnValueOnce(pending.promise)
    const saving = vm.save()
    wrapper.unmount()
    pending.resolve(rule())
    await saving
    expect(api.listAlertRules).toHaveBeenCalledTimes(1)
    expect(showSuccess).not.toHaveBeenCalled()
  })
})
