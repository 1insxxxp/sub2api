import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import type { VueWrapper } from '@vue/test-utils'
import type { EmailNotificationConfig, OpsAdvancedSettings } from '../../types'

vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))
enableAutoUnmount(afterEach)

function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason: unknown) => void
  const promise = new Promise<T>((res, rej) => { resolve = res; reject = rej })
  return { promise, resolve, reject }
}

import OpsSettingsDialog from '../OpsSettingsDialog.vue'
const { opsAPI, showError } = vi.hoisted(() => ({
  opsAPI: {
    getAlertRuntimeSettings: vi.fn(), getEmailNotificationConfig: vi.fn(),
    getAdvancedSettings: vi.fn(), getMetricThresholds: vi.fn(),
    updateAlertRuntimeSettings: vi.fn(), updateEmailNotificationConfig: vi.fn(),
    updateAdvancedSettings: vi.fn(), updateMetricThresholds: vi.fn(),
  }, showError: vi.fn(),
}))
vi.mock('@/api/admin/ops', () => ({ opsAPI }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError, showSuccess: vi.fn() }) }))
async function openDialog() {
  const wrapper = mount(OpsSettingsDialog, {
    props: { show: false },
    global: { stubs: { PDialog: { props: ['open', 'dismissible'], template: '<div v-if="open"><slot /><slot name="footer" /></div>' } } },
  })
  await wrapper.setProps({ show: true })
  return wrapper
}
type View = {
  saveAllSettings: () => Promise<void>; loadAllSettings: () => Promise<void>; close: () => void;
  runtimeSettings: { evaluation_interval_seconds: number }; emailConfig: EmailNotificationConfig;
  advancedSettings: OpsAdvancedSettings; saveError: string; saving: boolean;
}
function field(wrapper: VueWrapper, label: string) {
  const match = wrapper.findAll('label').find(item => item.text() === `admin.ops.settings.${label}`)
  expect(match).toBeTruthy()
  return wrapper.get(`input[id="${match!.attributes('for')}"]`)
}
describe('ops settings load guard', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    vi.spyOn(console, 'error').mockImplementation(() => {})
    opsAPI.getAlertRuntimeSettings.mockResolvedValue({ evaluation_interval_seconds: 30 })
    opsAPI.getEmailNotificationConfig.mockImplementation(async () => ({
      alert: { enabled: true, recipients: ['admin@example.invalid'], min_severity: 'warning', rate_limit_per_hour: 20,
        batching_window_seconds: 30, include_resolved_alerts: true },
      report: { enabled: true, recipients: [], daily_summary_enabled: true, daily_summary_schedule: '0 9 * * *',
        weekly_summary_enabled: false, weekly_summary_schedule: '0 9 * * 1', error_digest_enabled: true,
        error_digest_schedule: '0 * * * *', error_digest_min_count: 5, account_health_enabled: true,
        account_health_schedule: '0 8 * * *', account_health_error_rate_threshold: 10 }
    }))
    opsAPI.getAdvancedSettings.mockImplementation(async () => ({
      data_retention: { cleanup_enabled: true, cleanup_schedule: '0 2 * * *', error_log_retention_days: 7,
        minute_metrics_retention_days: 7, hourly_metrics_retention_days: 7 },
      aggregation: { aggregation_enabled: true },
      openai_account_quota_auto_pause: { default_threshold_5h: 0.825, default_threshold_7d: 0 },
      ignore_count_tokens_errors: true, ignore_context_canceled: false, ignore_no_available_accounts: true,
      ignore_invalid_api_key_errors: true, ignore_insufficient_balance_errors: false,
      display_openai_token_stats: true, display_alert_events: true, auto_refresh_enabled: true, auto_refresh_interval_seconds: 30
    }))
    opsAPI.getMetricThresholds.mockResolvedValue({ sla_percent_min: 98 })
  })
  afterEach(() => { vi.restoreAllMocks() })
  it('blocks saving while any settings request is still loading', async () => {
    const pending = deferred<object>()
    opsAPI.getMetricThresholds.mockReturnValueOnce(pending.promise)
    const wrapper = await openDialog()
    expect(wrapper.get('button[data-variant="primary"]').attributes('disabled')).toBeDefined()
    await (wrapper.vm as unknown as View).saveAllSettings()
    expect(opsAPI.updateMetricThresholds).not.toHaveBeenCalled()
    pending.resolve({ sla_percent_min: 98 })
    await flushPromises()
    expect(wrapper.get('button[data-variant="primary"]').attributes('disabled')).toBeUndefined()
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(opsAPI.updateMetricThresholds).toHaveBeenCalledWith(expect.objectContaining({ sla_percent_min: 98 }))
    expect(wrapper.emitted('saved')).toHaveLength(1)
  })
  it('does not save default thresholds after a failed initial load', async () => {
    opsAPI.getMetricThresholds.mockRejectedValueOnce(new Error('load failed'))
    const wrapper = await openDialog()
    await flushPromises()
    expect(wrapper.get('button[data-variant="primary"]').attributes('disabled')).toBeDefined()
    await (wrapper.vm as unknown as View).saveAllSettings()
    expect(opsAPI.updateMetricThresholds).not.toHaveBeenCalled()
    expect(wrapper.emitted('saved')).toBeUndefined()
  })
  it('blocks saving stale settings after a failed reopen and allows a later retry', async () => {
    const wrapper = await openDialog()
    await flushPromises()
    await wrapper.setProps({ show: false })
    opsAPI.getMetricThresholds.mockRejectedValueOnce(new Error('refresh failed'))
    await wrapper.setProps({ show: true })
    await flushPromises()
    expect(wrapper.get('button[data-variant="primary"]').attributes('disabled')).toBeDefined()
    await (wrapper.vm as unknown as View).saveAllSettings()
    expect(opsAPI.updateAlertRuntimeSettings).not.toHaveBeenCalled()
    await wrapper.setProps({ show: false })
    await wrapper.setProps({ show: true })
    await flushPromises()
    expect(wrapper.get('button[data-variant="primary"]').attributes('disabled')).toBeUndefined()
  })

  it('loads an initially open dialog and retries inline after failure', async () => {
    opsAPI.getMetricThresholds.mockRejectedValueOnce(new Error('offline'))
    const wrapper = mount(OpsSettingsDialog, { props: { show: true }, global: { stubs: {
      PDialog: { template: '<div><slot /><slot name="footer" /></div>' }
    } } })
    await flushPromises()
    expect(wrapper.find('.p-alert[data-tone="danger"]').exists()).toBe(true)
    expect(wrapper.find('form').exists()).toBe(false)
    await wrapper.get('.p-alert button').trigger('click')
    await flushPromises()
    expect(wrapper.find('form').exists()).toBe(true)
  })

  it('ignores settings from an earlier open cycle', async () => {
    const pending = deferred<{ evaluation_interval_seconds: number }>()
    opsAPI.getAlertRuntimeSettings.mockReturnValueOnce(pending.promise)
    const wrapper = await openDialog()
    await wrapper.setProps({ show: false })
    await wrapper.setProps({ show: true })
    await flushPromises()
    pending.resolve({ evaluation_interval_seconds: 500 })
    await flushPromises()
    expect((wrapper.vm as unknown as View).runtimeSettings.evaluation_interval_seconds).toBe(30)
  })

  it('converts quota percentages and keeps hidden configuration fields', async () => {
    const wrapper = await openDialog()
    await flushPromises()
    expect(field(wrapper, 'openaiQuotaAutoPauseDefault5h').element).toHaveProperty('value', '82.5')
    await field(wrapper, 'openaiQuotaAutoPauseDefault5h').setValue('65.5')
    await field(wrapper, 'openaiQuotaAutoPauseDefault7d').setValue('40')
    await (wrapper.vm as unknown as View).saveAllSettings()
    expect(opsAPI.updateAdvancedSettings).toHaveBeenCalledWith(expect.objectContaining({
      openai_account_quota_auto_pause: { default_threshold_5h: 0.655, default_threshold_7d: 0.4 },
      ignore_no_available_accounts: true, ignore_invalid_api_key_errors: true,
      ignore_insufficient_balance_errors: false
    }))
    expect(opsAPI.updateEmailNotificationConfig).toHaveBeenCalledWith(expect.objectContaining({
      alert: expect.objectContaining({ enabled: true, rate_limit_per_hour: 20, batching_window_seconds: 30 }),
      report: expect.objectContaining({ enabled: false, error_digest_enabled: true, account_health_enabled: true })
    }))
  })

  it('supports old payloads without quota settings and rejects invalid numeric values', async () => {
    const old = await opsAPI.getAdvancedSettings()
    delete old.openai_account_quota_auto_pause
    opsAPI.getAdvancedSettings.mockResolvedValueOnce(old)
    const wrapper = await openDialog()
    await flushPromises()
    expect(field(wrapper, 'openaiQuotaAutoPauseDefault5h').element).toHaveProperty('value', '')
    await field(wrapper, 'openaiQuotaAutoPauseDefault5h').setValue('-1')
    await (wrapper.vm as unknown as View).saveAllSettings()
    expect(opsAPI.updateAdvancedSettings).not.toHaveBeenCalled()
    await field(wrapper, 'openaiQuotaAutoPauseDefault5h').setValue('')
    await field(wrapper, 'evaluationInterval').setValue('')
    await (wrapper.vm as unknown as View).saveAllSettings()
    expect(opsAPI.updateAlertRuntimeSettings).not.toHaveBeenCalled()
    await field(wrapper, 'evaluationInterval').setValue('30')
    await field(wrapper, 'errorLogRetentionDays').setValue('')
    await (wrapper.vm as unknown as View).saveAllSettings()
    expect(opsAPI.updateAdvancedSettings).not.toHaveBeenCalled()
  })

  it('keeps optional empty thresholds distinct from explicit zero', async () => {
    const wrapper = await openDialog()
    await flushPromises()
    await field(wrapper, 'slaMinPercent').setValue('')
    await field(wrapper, 'ttftP99MaxMs').setValue('0')
    await (wrapper.vm as unknown as View).saveAllSettings()
    expect(opsAPI.updateMetricThresholds).toHaveBeenCalledWith(expect.objectContaining({ sla_percent_min: null, ttft_p99_ms_max: 0 }))
  })

  it('does not submit the previous valid value while a numeric field contains incomplete text', async () => {
    const wrapper = await openDialog()
    await flushPromises()
    const input = field(wrapper, 'evaluationInterval')
    await input.setValue('-')
    expect(input.element).toHaveProperty('value', '-')
    expect(wrapper.get('button[data-variant="primary"]').attributes('disabled')).toBeDefined()
    await (wrapper.vm as unknown as View).saveAllSettings()
    expect(opsAPI.updateAlertRuntimeSettings).not.toHaveBeenCalled()
    await input.setValue('30')
    expect(wrapper.get('button[data-variant="primary"]').attributes('disabled')).toBeUndefined()
    await (wrapper.vm as unknown as View).saveAllSettings()
    expect(opsAPI.updateAlertRuntimeSettings).toHaveBeenCalledWith(expect.objectContaining({ evaluation_interval_seconds: 30 }))
  })

  it('validates, normalizes and deduplicates recipient addresses', async () => {
    const wrapper = await openDialog()
    await flushPromises()
    const input = field(wrapper, 'alertRecipients')
    await input.setValue('invalid')
    await input.trigger('keydown', { key: 'Enter' })
    expect(wrapper.text()).toContain('common.invalidEmail')
    await input.setValue('ADMIN@EXAMPLE.INVALID')
    await input.trigger('keydown', { key: 'Enter' })
    const vm = wrapper.vm as unknown as View
    expect(vm.emailConfig.alert.recipients).toEqual(['admin@example.invalid'])
    await input.setValue('second@example.invalid')
    await input.trigger('keydown', { key: 'Enter' })
    expect(vm.emailConfig.alert.recipients).toHaveLength(2)
    await wrapper.get('.ops-recipients button').trigger('click')
    expect(vm.emailConfig.alert.recipients).toEqual(['second@example.invalid'])
  })

  it('waits for every write to settle before allowing a partial-save retry', async () => {
    const pending = deferred<object>()
    opsAPI.updateAlertRuntimeSettings.mockRejectedValueOnce(new Error('offline'))
    opsAPI.updateAdvancedSettings.mockReturnValueOnce(pending.promise)
    const wrapper = await openDialog()
    await flushPromises()
    const vm = wrapper.vm as unknown as View
    const first = vm.saveAllSettings()
    await flushPromises()
    expect(vm.saving).toBe(true)
    vm.close()
    await vm.saveAllSettings()
    expect(wrapper.emitted('close')).toBeUndefined()
    expect(opsAPI.updateAdvancedSettings).toHaveBeenCalledTimes(1)
    pending.resolve({})
    await first
    expect(vm.saveError).toBe('admin.ops.settings.partialSaveFailed')
    expect(wrapper.emitted('saved')).toBeUndefined()
    await vm.saveAllSettings()
    expect(wrapper.emitted('saved')).toHaveLength(1)
    expect(wrapper.emitted('close')).toHaveLength(1)
  })

  it('keeps unsaved notification preferences and exposes errors when every write fails', async () => {
    for (const operation of [opsAPI.updateAlertRuntimeSettings, opsAPI.updateEmailNotificationConfig,
      opsAPI.updateAdvancedSettings, opsAPI.updateMetricThresholds]) {
      operation.mockRejectedValueOnce(new Error('settings write offline'))
    }
    const wrapper = await openDialog()
    await flushPromises()
    const vm = wrapper.vm as unknown as View
    await vm.saveAllSettings()
    expect(vm.saveError).toBe('admin.ops.settings.saveFailed')
    expect(wrapper.text()).toContain('settings write offline')
    expect(vm.emailConfig.report.enabled).toBe(true)
    expect(vm.saving).toBe(false)
    expect(wrapper.emitted('saved')).toBeUndefined()
    await vm.saveAllSettings()
    expect(wrapper.emitted('saved')).toHaveLength(1)
  })
})
