import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import OpsSystemLogTable from '../OpsSystemLogTable.vue'
import LogRetentionSelect from '../LogRetentionSelect.vue'
import { PDataTable, PDialog, PNumberInput, PPagination, PSelect } from '@/components/passion'
import enLocale from '@/i18n/locales/en'
import zhLocale from '@/i18n/locales/zh'

const mockListSystemLogs = vi.fn()
const mockCleanupSystemLogs = vi.fn()
const mockGetSystemLogSinkHealth = vi.fn()
const mockGetRuntimeLogConfig = vi.fn()
const mockUpdateRuntimeLogConfig = vi.fn()
const mockResetRuntimeLogConfig = vi.fn()
const mockShowError = vi.fn()

vi.mock('@/api/admin/ops', () => ({
  opsAPI: {
    listSystemLogs: (...args: any[]) => mockListSystemLogs(...args),
    cleanupSystemLogs: (...args: any[]) => mockCleanupSystemLogs(...args),
    getSystemLogSinkHealth: (...args: any[]) => mockGetSystemLogSinkHealth(...args),
    getRuntimeLogConfig: (...args: any[]) => mockGetRuntimeLogConfig(...args),
    updateRuntimeLogConfig: (...args: any[]) => mockUpdateRuntimeLogConfig(...args),
    resetRuntimeLogConfig: (...args: any[]) => mockResetRuntimeLogConfig(...args),
  },
}))

vi.mock('@/stores', () => ({
  useAppStore: () => ({
    showError: (...args: any[]) => mockShowError(...args),
    showSuccess: vi.fn(),
  }),
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

const DialogStub = defineComponent({
  props: { open: Boolean, dismissible: Boolean },
  emits: ['update:open'],
  template: '<section v-if="open" role="dialog"><slot /></section>'
})
const wrappers: ReturnType<typeof mount>[] = []
const mountTable = () => {
  const wrapper = mount(OpsSystemLogTable, { global: { stubs: { PDialog: DialogStub } } })
  wrappers.push(wrapper)
  return wrapper
}
const button = (wrapper: ReturnType<typeof mount>, key: string) => wrapper.findAll('button').find(item => item.text() === key)!
afterEach(() => { wrappers.splice(0).forEach(wrapper => wrapper.unmount()) })

const setViewport = (desktop: boolean) => {
  Object.defineProperty(window, 'matchMedia', {
    configurable: true,
    value: (query: string) => ({
      matches: desktop,
      media: query,
      onchange: null,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      addListener: vi.fn(),
      removeListener: vi.fn(),
      dispatchEvent: vi.fn()
    })
  })
}

const runtimeConfig = {
  level: 'info',
  persist_access_logs: false,
  enable_sampling: false,
  sampling_initial: 100,
  sampling_thereafter: 100,
  caller: true,
  stacktrace_level: 'error',
  retention_days: 30,
  request_retention_days: 90,
}

const sinkHealth = {
  queue_depth: 0,
  queue_capacity: 5000,
  dropped_count: 0,
  write_failed_count: 0,
  written_count: 1,
  avg_write_delay_ms: 0,
}

describe('OpsSystemLogTable host support', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockListSystemLogs.mockResolvedValue({
      items: [
        {
          id: 1,
          created_at: '2026-07-14T00:10:01Z',
          host: 'api-node-1',
          level: 'warn',
          component: 'app',
          message: 'request failed',
        },
      ],
      total: 1,
      page: 1,
      page_size: 20,
    })
    mockCleanupSystemLogs.mockResolvedValue({ deleted: 1 })
    mockGetSystemLogSinkHealth.mockResolvedValue(sinkHealth)
    mockGetRuntimeLogConfig.mockResolvedValue(runtimeConfig)
    mockUpdateRuntimeLogConfig.mockImplementation(async config => config)
    mockResetRuntimeLogConfig.mockResolvedValue(runtimeConfig)
  })

  it.each([
    ['mobile', false],
    ['desktop', true]
  ] as const)('uses the shared data table for %s system logs', async (_viewport, desktop) => {
    setViewport(desktop)
    const wrapper = mountTable()
    await flushPromises()

    const table = wrapper.getComponent(PDataTable)
    expect(table.props('rows')).toHaveLength(1)
    expect(table.props('caption')).toBe('admin.ops.systemLogs.title')
    expect(table.props('resizableColumns')).toBe(true)

    if (desktop) {
      expect(wrapper.get('table').text()).toContain('api-node-1')
      expect(wrapper.get('table').text()).toContain('request failed')
      expect(wrapper.findAll('.data-table-column-resizer')).toHaveLength(4)
    } else {
      expect(wrapper.find('.data-table-column-resizer').exists()).toBe(false)
      const record = wrapper.get('[data-mobile-table-row]')
      expect(record.get('[data-test="mobile-record-title"]').text()).toContain('2026')
      expect(record.get('[data-test="mobile-record-summary"]').text()).toContain('request failed')
      expect(record.get('details').text()).toContain('api-node-1')
    }
  })

  it('renders the host and sends it with list and cleanup filters', async () => {
    const wrapper = mountTable()
    await flushPromises()

    expect(wrapper.text()).toContain('api-node-1')

    expect(wrapper.find('#ops-log-filters').exists()).toBe(false)
    await wrapper.get('button[aria-controls="ops-log-filters"]').trigger('click')
    await wrapper.get('#ops-log-host').setValue(' api-node-2 ')

    const searchButton = wrapper.findAll('button').find((button) => button.text() === 'admin.ops.systemLogs.search')
    expect(searchButton).toBeDefined()
    await wrapper.get('.ops-log-toolbar').trigger('submit')
    await flushPromises()

    expect(mockListSystemLogs).toHaveBeenLastCalledWith(expect.objectContaining({ host: 'api-node-2' }))

    const cleanupButton = wrapper.get('button[aria-label="admin.ops.systemLogs.cleanCurrentFilters"]')
    await cleanupButton.trigger('click')
    expect(mockCleanupSystemLogs).not.toHaveBeenCalled()
    await button(wrapper, 'common.cancel').trigger('click')
    expect(mockCleanupSystemLogs).not.toHaveBeenCalled()
    await cleanupButton.trigger('click')
    await button(wrapper, 'common.confirm').trigger('click')
    await flushPromises()

    expect(mockCleanupSystemLogs).toHaveBeenCalledWith(expect.objectContaining({ host: 'api-node-2' }))
  })

  it('keeps database access-log persistence opt-in', async () => {
    const wrapper = mountTable()
    await flushPromises()

    const label = wrapper.findAll('[role="switch"]').find((item) => item.text().includes('admin.ops.systemLogs.persistAccessLogs'))
    expect(label).toBeDefined()
    expect(label!.attributes('aria-checked')).toBe('false')
  })

  it.each([
    ['zh', zhLocale],
    ['en', enLocale],
  ])('defines the Host translation for %s', (_name, locale) => {
    expect(locale.admin.ops.systemLogs.host).toBe('Host')
    expect(locale.admin.ops.systemLogs.healthLoadFailed).toBeTruthy()
    expect(locale.admin.ops.systemLogs.pageSize).toBeTruthy()
  })
})


describe('rolling log retention settings', () => {
  const saveButton = (wrapper: ReturnType<typeof mountTable>) => button(wrapper, 'admin.ops.systemLogs.saveAndApply')

  beforeEach(() => {
    vi.clearAllMocks()
    mockListSystemLogs.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 20 })
    mockGetSystemLogSinkHealth.mockResolvedValue(sinkHealth)
    mockGetRuntimeLogConfig.mockResolvedValue(runtimeConfig)
    mockUpdateRuntimeLogConfig.mockImplementation(async config => config)
    mockResetRuntimeLogConfig.mockResolvedValue(runtimeConfig)
  })

  it.each(['sampling_initial', 'sampling_thereafter'])('preserves invalid %s text and blocks stale settings', async key => {
    const wrapper = mountTable()
    await flushPromises()
    const id = key === 'sampling_initial' ? 'ops-sampling-initial' : 'ops-sampling-thereafter'
    const input = wrapper.get(`#${id}`)
    for (const value of ['-', '1.5', '0']) {
      await input.setValue(value)
      expect(saveButton(wrapper).attributes('disabled')).toBeDefined()
      await wrapper.get('.ops-log-runtime-form').trigger('submit')
      expect(mockUpdateRuntimeLogConfig).not.toHaveBeenCalled()
    }
    expect(wrapper.findAllComponents(PNumberInput)).toHaveLength(2)
    await input.setValue('12')
    await wrapper.get('.ops-log-runtime-form').trigger('submit')
    await flushPromises()
    expect(mockUpdateRuntimeLogConfig).toHaveBeenCalledWith(expect.objectContaining({ [key]: 12 }))
  })

  it('blocks invalid custom retention buffers and restores validity with a preset', async () => {
    const wrapper = mountTable()
    await flushPromises()
    const retention = wrapper.findAllComponents(LogRetentionSelect)[0]!
    retention.getComponent(PSelect).vm.$emit('update:modelValue', 'custom')
    await flushPromises()
    await retention.get('input').setValue('-')
    expect(saveButton(wrapper).attributes('disabled')).toBeDefined()
    await wrapper.get('.ops-log-runtime-form').trigger('submit')
    expect(mockUpdateRuntimeLogConfig).not.toHaveBeenCalled()
    retention.getComponent(PSelect).vm.$emit('update:modelValue', 7)
    await flushPromises()
    expect(saveButton(wrapper).attributes('disabled')).toBeUndefined()
    await wrapper.get('.ops-log-runtime-form').trigger('submit')
    await flushPromises()
    expect(mockUpdateRuntimeLogConfig).toHaveBeenCalledWith(expect.objectContaining({ retention_days: 7 }))
  })

  it('clears an invalid sampling buffer when defaults restore the same value', async () => {
    const wrapper = mountTable()
    await flushPromises()
    await wrapper.get('#ops-sampling-initial').setValue('-')
    expect(saveButton(wrapper).attributes('disabled')).toBeDefined()
    await button(wrapper, 'admin.ops.systemLogs.resetDefaults').trigger('click')
    await button(wrapper, 'common.confirm').trigger('click')
    await flushPromises()
    expect(wrapper.get('#ops-sampling-initial').element).toHaveProperty('value', '100')
    expect(saveButton(wrapper).attributes('disabled')).toBeUndefined()
  })

  it('loads and saves separate operations and request retention windows', async () => {
    const wrapper = mountTable()
    await flushPromises()
    const fields = wrapper.findAllComponents(LogRetentionSelect)
    expect(fields.map(field => field.props('modelValue'))).toEqual([30, 90])
    fields[0]!.vm.$emit('update:modelValue', 7)
    fields[1]!.vm.$emit('update:modelValue', 180)
    await wrapper.get('.ops-log-runtime-form').trigger('submit')
    await flushPromises()
    expect(mockUpdateRuntimeLogConfig).toHaveBeenCalledWith(expect.objectContaining({ retention_days: 7, request_retention_days: 180 }))
  })

  it('supports forever and rejects fractional or empty custom days', async () => {
    const wrapper = mountTable()
    await flushPromises()
    const requestField = wrapper.findAllComponents(LogRetentionSelect)[1]!
    requestField.vm.$emit('update:modelValue', 0)
    await wrapper.get('.ops-log-runtime-form').trigger('submit')
    await flushPromises()
    expect(mockUpdateRuntimeLogConfig).toHaveBeenCalledWith(expect.objectContaining({ request_retention_days: 0 }))
    mockUpdateRuntimeLogConfig.mockClear()
    for (const value of [1.5, Number.NaN, -1, 3651]) {
      requestField.vm.$emit('update:modelValue', value)
      await wrapper.get('.ops-log-runtime-form').trigger('submit')
    }
    expect(mockUpdateRuntimeLogConfig).not.toHaveBeenCalled()
    expect(mockShowError).toHaveBeenCalledWith('admin.ops.systemLogs.retentionDaysInvalid')
  })

  it('does not overwrite saved retention with defaults after a load failure', async () => {
    mockGetRuntimeLogConfig.mockRejectedValue(new Error('unavailable'))
    const wrapper = mountTable()
    await flushPromises()
    expect(saveButton(wrapper).attributes('disabled')).toBeDefined()
    await wrapper.get('.ops-log-runtime-form').trigger('submit')
    expect(mockUpdateRuntimeLogConfig).not.toHaveBeenCalled()
    mockGetRuntimeLogConfig.mockResolvedValueOnce(runtimeConfig)
    await button(wrapper, 'common.retry').trigger('click')
    await flushPromises()
    await wrapper.get('.ops-log-runtime-form').trigger('submit')
    await flushPromises()
    expect(mockUpdateRuntimeLogConfig).toHaveBeenCalledTimes(1)
  })

  it('retains settings on save failure and reset confirmation on reset failure', async () => {
    const wrapper = mountTable()
    await flushPromises()
    mockUpdateRuntimeLogConfig.mockRejectedValueOnce(new Error('offline'))
    wrapper.findAllComponents(LogRetentionSelect)[0]!.vm.$emit('update:modelValue', 7)
    await wrapper.get('.ops-log-runtime-form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('admin.ops.systemLogs.runtimeConfigSaveFailed')
    expect(wrapper.findAllComponents(LogRetentionSelect)[0]!.props('modelValue')).toBe(7)
    mockResetRuntimeLogConfig.mockRejectedValueOnce(new Error('offline'))
    await button(wrapper, 'admin.ops.systemLogs.resetDefaults').trigger('click')
    expect(mockResetRuntimeLogConfig).not.toHaveBeenCalled()
    await button(wrapper, 'common.confirm').trigger('click')
    await flushPromises()
    expect(wrapper.get('[role="dialog"]').text()).toContain('admin.ops.systemLogs.runtimeConfigResetFailed')
    await button(wrapper, 'common.confirm').trigger('click')
    await flushPromises()
    expect(mockResetRuntimeLogConfig).toHaveBeenCalledTimes(2)
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
  })

  it('uses the public retention selector for custom days and forever', async () => {
    const wrapper = mount(LogRetentionSelect, { props: { modelValue: 90, label: 'retention', allowForever: true } })
    wrappers.push(wrapper)
    wrapper.getComponent(PSelect).vm.$emit('update:modelValue', 'custom')
    await flushPromises()
    await wrapper.get('input').setValue('42')
    expect(wrapper.emitted('update:modelValue')!.at(-1)).toEqual([42])
    await wrapper.get('input').setValue('')
    expect(wrapper.emitted('update:modelValue')!.at(-1)).toEqual([Number.NaN])
    wrapper.getComponent(PSelect).vm.$emit('update:modelValue', 0)
    await flushPromises()
    expect(wrapper.emitted('update:modelValue')!.at(-1)).toEqual([0])
  })
})

describe('operations log loading and actions', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockListSystemLogs.mockResolvedValue({ items: [{ id: 1, created_at: '', level: 'info', message: 'initial result' }], total: 1 })
    mockGetSystemLogSinkHealth.mockResolvedValue(sinkHealth)
    mockGetRuntimeLogConfig.mockResolvedValue(runtimeConfig)
    mockCleanupSystemLogs.mockResolvedValue({ deleted: 1 })
  })

  it('retains matching results during a refresh failure and supports retry', async () => {
    const wrapper = mountTable()
    await flushPromises()
    mockListSystemLogs.mockRejectedValueOnce(new Error('offline'))
    await wrapper.get('button[aria-label="common.refresh"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('initial result')
    expect(wrapper.text()).toContain('admin.ops.systemLogs.loadFailed')
    await button(wrapper, 'common.retry').trigger('click')
    await flushPromises()
    expect(wrapper.text()).not.toContain('admin.ops.systemLogs.loadFailed')
  })

  it('clears mismatched rows and ignores a query that finishes late', async () => {
    const wrapper = mountTable()
    await flushPromises()
    let resolveOld!: (value: unknown) => void
    mockListSystemLogs.mockImplementationOnce(() => new Promise(resolve => { resolveOld = resolve }))
    await wrapper.get('.ops-log-toolbar input').setValue('old')
    await wrapper.get('.ops-log-toolbar').trigger('submit')
    expect(wrapper.text()).not.toContain('initial result')
    mockListSystemLogs.mockResolvedValueOnce({ items: [{ id: 2, level: 'info', message: 'new result' }], total: 1 })
    await wrapper.get('.ops-log-toolbar input').setValue('new')
    await wrapper.get('.ops-log-toolbar').trigger('submit')
    await flushPromises()
    resolveOld({ items: [{ id: 3, message: 'old result' }], total: 1 })
    await flushPromises()
    expect(wrapper.text()).toContain('new result')
    expect(wrapper.text()).not.toContain('old result')
  })

  it('preserves filter types, pagination, and paging size', async () => {
    const wrapper = mountTable()
    await flushPromises()
    await wrapper.get('button[aria-controls="ops-log-filters"]').trigger('click')
    for (const [key, value] of Object.entries({ component: 'http.access', request_id: 'request-a', client_request_id: 'client-a', user_id: '12', api_key_id: '13', account_id: '14', platform: 'gemini', model: 'model-a' })) {
      await wrapper.get(`#ops-log-${key}`).setValue(value)
    }
    await wrapper.get('.ops-log-toolbar').trigger('submit')
    await flushPromises()
    expect(mockListSystemLogs).toHaveBeenLastCalledWith(expect.objectContaining({ component: 'http.access', request_id: 'request-a', client_request_id: 'client-a', user_id: 12, api_key_id: 13, account_id: 14, platform: 'gemini', model: 'model-a' }))
    wrapper.getComponent(PPagination).vm.$emit('update:page', 2)
    await flushPromises()
    expect(mockListSystemLogs).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2, page_size: 20 }))
    wrapper.getComponent(PPagination).vm.$emit('update:pageSize', 50)
    await flushPromises()
    expect(mockListSystemLogs).toHaveBeenLastCalledWith(expect.objectContaining({ page: 1, page_size: 50 }))
  })

  it('does not show missing health readings as zero and preserves the latest error', async () => {
    mockGetSystemLogSinkHealth.mockRejectedValueOnce(new Error('offline'))
    const wrapper = mountTable()
    await flushPromises()
    expect(wrapper.findAll('.ops-log-metrics dd').map(item => item.text())).toEqual(['-', '-', '-', '-'])
    mockGetSystemLogSinkHealth.mockResolvedValueOnce({ ...sinkHealth, last_error: 'fixture write failure' })
    await button(wrapper, 'common.retry').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('fixture write failure')
    expect(wrapper.findAll('.ops-log-metrics dd')[1]!.text()).toBe('1')
  })

  it('keeps failed cleanup open and locks duplicate writes while retrying', async () => {
    const wrapper = mountTable()
    await flushPromises()
    mockCleanupSystemLogs.mockRejectedValueOnce(new Error('offline'))
    await wrapper.get('button[aria-label="admin.ops.systemLogs.cleanCurrentFilters"]').trigger('click')
    await button(wrapper, 'common.confirm').trigger('click')
    await flushPromises()
    expect(wrapper.get('[role="dialog"]').text()).toContain('offline')
    let finish!: (value: { deleted: number }) => void
    mockCleanupSystemLogs.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
    await button(wrapper, 'common.confirm').trigger('click')
    expect(wrapper.getComponent(PDialog).props('dismissible')).toBe(false)
    expect(button(wrapper, 'common.confirm').attributes('disabled')).toBeDefined()
    finish({ deleted: 1 })
    await flushPromises()
    expect(mockCleanupSystemLogs).toHaveBeenCalledTimes(2)
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
  })
})
