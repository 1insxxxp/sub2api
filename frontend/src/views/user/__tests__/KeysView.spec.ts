import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { nextTick } from 'vue'

import type { ApiKey } from '@/types'
import { keysAPI } from '@/api'
import { PCombobox } from '@/components/passion'
import KeysView from '../KeysView.vue'

const {
  listKeys,
  updateKey,
  getPublicSettings,
  getDashboardApiKeysUsage,
  getAvailableGroups,
  getUserGroupRates,
  showError,
  showSuccess,
  copyToClipboard,
  isCurrentStep,
  nextStep,
} = vi.hoisted(() => ({
  listKeys: vi.fn(),
  updateKey: vi.fn(),
  getPublicSettings: vi.fn(),
  getDashboardApiKeysUsage: vi.fn(),
  getAvailableGroups: vi.fn(),
  getUserGroupRates: vi.fn(),
  showError: vi.fn(),
  showSuccess: vi.fn(),
  copyToClipboard: vi.fn(),
  isCurrentStep: vi.fn(),
  nextStep: vi.fn(),
}))

const messages: Record<string, string> = {
  'common.actions': 'Actions',
  'common.name': 'Name',
  'common.refresh': 'Refresh',
  'common.status': 'Status',
  'keys.apiKey': 'API Key',
  'keys.allGroups': 'All Groups',
  'keys.allStatus': 'All Status',
  'keys.columnSettings': 'Column Settings',
  'keys.createKey': 'Create API Key',
  'keys.created': 'Created',
  'keys.expiresAt': 'Expires',
  'keys.group': 'Group',
  'keys.id': 'ID',
  'keys.currentConcurrency': 'Current Concurrency',
  'keys.lastUsedAt': 'Last Used',
  'keys.lastUsedIP': 'Last Used IP',
  'keys.rateLimitColumn': 'Rate Limit',
  'keys.searchPlaceholder': 'Search name or key...',
  'keys.status.active': 'Active',
  'keys.status.expired': 'Expired',
  'keys.status.inactive': 'Inactive',
  'keys.status.quota_exhausted': 'Quota exhausted',
  'keys.usage': 'Usage',
}

vi.mock('@/api', () => ({
  keysAPI: {
    list: listKeys,
    create: vi.fn(),
    update: updateKey,
    delete: vi.fn(),
    toggleStatus: vi.fn(),
  },
  authAPI: {
    getPublicSettings,
  },
  usageAPI: {
    getDashboardApiKeysUsage,
  },
  userGroupsAPI: {
    getAvailable: getAvailableGroups,
    getUserGroupRates,
  },
}))

vi.mock('@/api/customGroups', () => ({
  customGroupsAPI: { list: vi.fn().mockResolvedValue([]) },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showError,
    showSuccess,
  }),
}))

vi.mock('@/stores/onboarding', () => ({
  useOnboardingStore: () => ({
    isCurrentStep,
    nextStep,
  }),
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({
    copyToClipboard,
  }),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => messages[key] ?? key,
    }),
  }
})

const createApiKey = (): ApiKey => ({
  id: 1,
  user_id: 1,
  key: 'sk-test-key',
  name: 'test-key',
  group_id: null,
  status: 'active',
  ip_whitelist: [],
  ip_blacklist: [],
  last_used_at: null,
  last_used_ip: null,
  quota: 0,
  quota_used: 0,
  expires_at: null,
  created_at: '2026-06-27T00:00:00Z',
  updated_at: '2026-06-27T00:00:00Z',
  current_concurrency: 3,
  rate_limit_5h: 0,
  rate_limit_1d: 0,
  rate_limit_7d: 0,
  usage_5h: 0,
  usage_1d: 0,
  usage_7d: 0,
  window_5h_start: null,
  window_1d_start: null,
  window_7d_start: null,
  reset_5h_at: null,
  reset_1d_at: null,
  reset_7d_at: null,
})

const AppLayoutStub = {
  template: '<div><slot /></div>',
}

const TablePageLayoutStub = {
  template: `
    <div>
      <slot name="filters" />
      <slot name="actions" />
      <slot name="table" />
      <slot name="pagination" />
    </div>
  `,
}

const DataTableStub = {
  name: 'DataTable',
  props: { columns: Array, data: Array, selectedKeys: Array, selectable: Boolean, loading: Boolean },
  emits: ['sort', 'update:selectedKeys'],
  template: `
    <div>
      <div data-test="columns">{{ columns.map((col) => col.key).join(',') }}</div>
      <div data-test="columns-meta">{{ JSON.stringify(columns.map((col) => ({ key: col.key, sortable: !!col.sortable }))) }}</div>
      <button data-test="sort-current-concurrency" @click="$emit('sort', 'current_concurrency', 'asc')">
        Sort Current Concurrency
      </button>
      <div v-for="row in data" :key="row.id">
        <div
          v-if="columns.some((col) => col.key === 'id')"
          data-test="key-id"
        >
          <slot name="cell-id" :value="row.id" :row="row" />
        </div>
        <slot name="cell-name" :value="row.name" :row="row" />
        <div data-test="group-cell">
          <slot name="cell-group" :row="row" />
        </div>
        <slot name="cell-actions" :row="row" />
        <div data-test="current-concurrency">
          <slot name="cell-current_concurrency" :value="row.current_concurrency" :row="row" />
        </div>
        <div data-test="usage">
          <slot name="cell-usage" :row="row" />
        </div>
        <div
          v-if="columns.some((col) => col.key === 'last_used_ip')"
          data-test="last-used-ip"
        >
          <slot name="cell-last_used_ip" :value="row.last_used_ip" :row="row" />
        </div>
      </div>
      <slot v-if="!loading && !data.length" name="empty" />
    </div>
  `,
}

const SelectStub = {
  name: 'Select',
  props: ['modelValue', 'options'],
  emits: ['update:modelValue'],
  template: '<select :value="modelValue" @change="$emit(\'update:modelValue\', $event.target.value)"></select>',
}

const PaginationStub = {
  name: 'Pagination',
  props: ['page', 'total', 'pageSize'],
  emits: ['update:page', 'update:pageSize'],
  template: `
    <div>
      <button data-test="page-size-50" @click="$emit('update:pageSize', 50)">50</button>
      <button data-test="page-2" @click="$emit('update:page', 2)">Page 2</button>
    </div>
  `,
}

const IconStub = {
  props: ['name'],
  template: '<span data-test="icon">{{ name }}</span>',
}

const mountView = async () => {
  const wrapper = mount(KeysView, {
    global: {
      stubs: {
        AppLayout: AppLayoutStub,
        TablePageLayout: TablePageLayoutStub,
        DataTable: DataTableStub,
        Pagination: PaginationStub,
        BaseDialog: {
          props: ['show', 'title'],
          emits: ['close'],
          template: '<div v-if="show" role="dialog"><button data-test="close-dialog" @click="$emit(\'close\')">Close</button><slot /><slot name="footer" /></div>',
        },
        ConfirmDialog: true,
        Select: SelectStub,
        Icon: IconStub,
        UseKeyModal: true,
        BulkEditKeysModal: true,
        CustomGroupsManager: true,
        EndpointPopover: true,
        GroupBadge: true,
        GroupOptionItem: true,
        Teleport: true,
      },
    },
  })
  await flushPromises()
  await nextTick()
  return wrapper
}

const visibleColumnKeys = (wrapper: VueWrapper) =>
  wrapper.get('[data-test="columns"]').text().split(',').filter(Boolean)

const visibleColumnMeta = (wrapper: VueWrapper): Array<{ key: string; sortable: boolean }> =>
  JSON.parse(wrapper.get('[data-test="columns-meta"]').text())

const getButtonByText = (wrapper: VueWrapper, text: string) => {
  const button = wrapper.findAll('button').find((item) => item.text().includes(text) || item.attributes('aria-label') === text)
  if (!button) {
    throw new Error(`Button not found: ${text}`)
  }
  return button
}

describe('user KeysView column settings', () => {
  beforeEach(() => {
    localStorage.clear()

    listKeys.mockReset()
    updateKey.mockReset()
    vi.mocked(keysAPI.create).mockReset()
    getPublicSettings.mockReset()
    getDashboardApiKeysUsage.mockReset()
    getAvailableGroups.mockReset()
    getUserGroupRates.mockReset()
    showError.mockReset()
    showSuccess.mockReset()
    copyToClipboard.mockReset()
    isCurrentStep.mockReset()
    nextStep.mockReset()

    listKeys.mockResolvedValue({
      items: [createApiKey()],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    getPublicSettings.mockResolvedValue({})
    getDashboardApiKeysUsage.mockResolvedValue({ stats: {} })
    getAvailableGroups.mockResolvedValue([])
    getUserGroupRates.mockResolvedValue({})
    isCurrentStep.mockReturnValue(false)
  })

  it('keeps search, filter and create commands in one toolbar', async () => {
    const wrapper = await mountView()
    expect(wrapper.findAll('.p-toolbar')).toHaveLength(1)
    const toolbar = wrapper.get('.p-toolbar')
    expect(toolbar.find('input[type="search"]').exists()).toBe(true)
    expect(toolbar.find('button[aria-controls]').exists()).toBe(true)
    expect(toolbar.get('[data-test="keys-create-entry"]').attributes('data-variant')).toBe('primary')
    wrapper.unmount()
  })

  it('distinguishes a failed load, a first key and a filtered empty result', async () => {
    const empty = { items: [], total: 0, page: 1, page_size: 20, pages: 0 }
    listKeys.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce(empty).mockResolvedValueOnce(empty)
    const wrapper = await mountView()
    expect(wrapper.find('.p-empty').exists()).toBe(false)
    await wrapper.get('.p-error-state button').trigger('click')
    await flushPromises()
    expect(wrapper.get('.p-empty').text()).toContain('keys.noKeysYet')
    const search = wrapper.get('input[type="search"]')
    await search.setValue('missing')
    await search.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(wrapper.get('.p-empty').text()).toContain('keys.noMatches')
    await wrapper.get('.p-empty button').trigger('click')
    await flushPromises()
    expect(listKeys.mock.lastCall?.[2]).not.toHaveProperty('search')
    expect(wrapper.find('.p-empty').exists()).toBe(false)
    wrapper.unmount()
  })

  it('combines rapid typing into one search and ignores a late failure after clearing', async () => {
    const wrapper = await mountView()
    let reject!: (error: Error) => void
    listKeys.mockImplementationOnce(() => new Promise((_, fail) => { reject = fail }))
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    try {
      const search = wrapper.get('input[type="search"]')
      await search.setValue('one')
      await search.setValue('two')
      vi.advanceTimersByTime(299)
      expect(listKeys).toHaveBeenCalledTimes(1)
      vi.advanceTimersByTime(1)
      expect(listKeys.mock.lastCall?.[2]).toMatchObject({ search: 'two' })
      await wrapper.get('.p-query-clear').trigger('click')
      reject(new Error('late'))
      await flushPromises()
      vi.advanceTimersByTime(300)
      expect(listKeys).toHaveBeenCalledTimes(3)
      expect(wrapper.find('.p-alert').exists()).toBe(false)
      expect(wrapper.find('.p-error-state').exists()).toBe(false)
    } finally {
      vi.useRealTimers()
      wrapper.unmount()
    }
  })

  it('keeps collapsed filters active and clears them without losing the search', async () => {
    const wrapper = await mountView()
    const toggle = wrapper.get('.p-controls > button[aria-controls]')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('true')

    await wrapper.get('input[type="search"]').setValue('target')
    const selects = wrapper.findAllComponents({ name: 'PSelect' })
    selects[0].vm.$emit('update:modelValue', 0)
    selects[1].vm.$emit('update:modelValue', 'inactive')
    await flushPromises()
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(toggle.text()).toContain('2')
    expect(listKeys).toHaveBeenLastCalledWith(1, expect.any(Number), expect.objectContaining({
      search: 'target', group_id: 0, status: 'inactive',
    }), expect.any(Object))

    await toggle.trigger('click')
    await wrapper.get('[data-test="keys-clear-filters"]').trigger('click')
    await flushPromises()
    expect(toggle.text()).not.toContain('2')
    expect(listKeys.mock.lastCall?.[2]).toMatchObject({ search: 'target' })
    expect(listKeys.mock.lastCall?.[2]).not.toHaveProperty('group_id')
    expect(listKeys.mock.lastCall?.[2]).not.toHaveProperty('status')
    wrapper.unmount()
  })

  it('keeps toolbar select-all in sync with individual key selection', async () => {
    const items = [createApiKey(), { ...createApiKey(), id: 2 }]
    listKeys.mockResolvedValue({ items, total: 2, page: 1, page_size: 20, pages: 1 })
    const wrapper = await mountView()
    const checkbox = wrapper.get<HTMLInputElement>('[data-test="keys-select-all-toolbar"]')
    const table = wrapper.findComponent({ name: 'DataTable' })
    expect(checkbox.element.checked).toBe(false)
    expect(checkbox.element.indeterminate).toBe(false)
    await checkbox.setValue(true)
    expect(table.props('selectedKeys')).toEqual([1, 2])
    table.vm.$emit('update:selectedKeys', [2])
    await nextTick()
    expect(checkbox.element.checked).toBe(false)
    expect(checkbox.element.indeterminate).toBe(true)
    await checkbox.setValue(true)
    await checkbox.setValue(false)
    expect(table.props('selectedKeys')).toEqual([])
    wrapper.unmount()
  })

  it('opens configured routes in a non-modal popover and toggles it from the trigger', async () => {
    getPublicSettings.mockResolvedValue({ api_base_url: 'https://example.test/v1', custom_endpoints: [] })
    const wrapper = await mountView()
    const trigger = wrapper.get('[data-test="keys-endpoints-toggle"]')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    await trigger.trigger('click')
    const popover = wrapper.get('[data-test="keys-endpoint-popover"]')
    expect(popover.attributes('aria-modal')).toBe('false')
    expect(popover.findComponent({ name: 'EndpointPopover' }).props('apiBaseUrl')).toBe('https://example.test/v1')
    expect(popover.findComponent({ name: 'EndpointPopover' }).props('inlineDetails')).toBe(true)
    expect(popover.find('[data-test="close-dialog"]').exists()).toBe(false)
    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    await vi.waitFor(() => expect(wrapper.find('[data-test="keys-endpoint-popover"]').exists()).toBe(false))
    wrapper.unmount()
  })

  it('dismisses routes on Escape, outside click, resize, or opening more actions', async () => {
    getPublicSettings.mockResolvedValue({ api_base_url: 'https://example.test/v1', custom_endpoints: [] })
    const wrapper = await mountView()
    const trigger = wrapper.get('[data-test="keys-endpoints-toggle"]')
    try {
      await trigger.trigger('keydown', { key: 'ArrowDown' })
      await flushPromises()
      await wrapper.get('[data-test="keys-endpoint-popover"]').trigger('keydown', { key: 'Escape' })
      expect(trigger.attributes('aria-expanded')).toBe('false')

      for (const action of ['outside', 'resize', 'more']) {
        await trigger.trigger('click')
        await flushPromises()
        expect(trigger.attributes('aria-expanded')).toBe('true')
        if (action === 'outside') document.body.dispatchEvent(new MouseEvent('click', { bubbles: true }))
        else if (action === 'resize') window.dispatchEvent(new Event('resize'))
        else await wrapper.get('[data-test="keys-more-toggle"]').trigger('click')
        await flushPromises()
        expect(trigger.attributes('aria-expanded'), action).toBe('false')
      }
    } finally {
      wrapper.unmount()
    }
  })

  it('exposes refresh and custom groups directly while keeping column settings in more', async () => {
    const wrapper = await mountView()
    const originalWidth = window.innerWidth
    Object.defineProperty(window, 'innerWidth', { configurable: true, value: 390 })
    try {
      await wrapper.get('[data-test="keys-refresh-entry"]').trigger('click')
      await flushPromises()
      expect(listKeys).toHaveBeenCalledTimes(2)
      expect(wrapper.find('[data-test="keys-tools-menu"]').exists()).toBe(false)
      await wrapper.get('[data-test="keys-mobile-custom-groups"]').trigger('click')
      expect(wrapper.find('[data-test="custom-groups-dialog"]').exists()).toBe(true)
      await wrapper.get('[data-test="custom-groups-dialog"] [data-test="close-dialog"]').trigger('click')
      await wrapper.get('[data-test="keys-more-toggle"]').trigger('click')
      expect(wrapper.get('[data-test="keys-tools-menu"]').attributes('role')).toBe('menu')
      await wrapper.get('[data-test="keys-mobile-columns"]').trigger('click')
      await flushPromises()
      expect(wrapper.find('[data-test="keys-tools-menu"]').exists()).toBe(false)
      expect(wrapper.find('[data-test="column-selector-sheet"]').exists()).toBe(true)
    } finally {
      Object.defineProperty(window, 'innerWidth', { configurable: true, value: originalWidth })
      wrapper.unmount()
    }
  })

  it('dismisses the more menu on Escape, outside click and viewport changes', async () => {
    const wrapper = await mountView()
    const trigger = wrapper.get('[data-test="keys-more-toggle"]')
    try {
      await trigger.trigger('keydown', { key: 'ArrowDown' })
      await flushPromises()
      expect(trigger.attributes('aria-expanded')).toBe('true')
      await wrapper.get('[data-test="keys-mobile-columns"]').trigger('keydown', { key: 'Escape' })
      expect(trigger.attributes('aria-expanded')).toBe('false')

      for (const event of [new MouseEvent('click'), new Event('resize')]) {
        await trigger.trigger('click')
        await flushPromises()
        expect(wrapper.find('[role="menu"]').exists()).toBe(true)
        if (event.type === 'click') document.body.dispatchEvent(new MouseEvent('click', { bubbles: true }))
        else window.dispatchEvent(event)
        await flushPromises()
        expect(trigger.attributes('aria-expanded'), `collapse on ${event.type}`).toBe('false')
        await vi.waitFor(() => expect(wrapper.find('[role="menu"]').exists(), `dismiss on ${event.type}`).toBe(false))
      }
    } finally {
      wrapper.unmount()
    }
  })

  it.each([
    { platform: 'openai', choice: 'codexHttp', app: 'codex', webSocket: false },
    { platform: 'openai', choice: 'codexWebSocket', app: 'codex', webSocket: true },
    { platform: 'antigravity', choice: 'geminiCli', app: 'gemini', webSocket: undefined },
  ])('imports a $platform key to CC Switch after choosing $choice', async ({ platform, choice, app, webSocket }) => {
    listKeys.mockResolvedValueOnce({
      items: [{ ...createApiKey(), group_id: 1, group: { id: 1, name: 'Test group', platform } }],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    const wrapper = await mountView()
    const open = vi.spyOn(window, 'open').mockReturnValue(null)

    try {
      const importButton = getButtonByText(wrapper, 'keys.importToCcSwitch')
      await importButton.trigger('click')
      expect(wrapper.find('[role="dialog"]').exists()).toBe(true)
      await wrapper.get('[data-test="close-dialog"]').trigger('click')
      expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
      expect(open).not.toHaveBeenCalled()

      await importButton.trigger('click')
      await getButtonByText(wrapper, `keys.ccsClientSelect.${choice}`).trigger('click')
      expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
      expect(open).toHaveBeenCalledTimes(1)
      expect(open).toHaveBeenCalledWith(expect.stringMatching(/^ccswitch:\/\/v1\/import\?/), '_self')
      const params = new URL(open.mock.calls[0][0] as string).searchParams
      expect(params.get('app')).toBe(app)

      if (webSocket === undefined) {
        expect(params.get('endpoint')).toBe(`${window.location.origin}/antigravity`)
        expect(params.has('config')).toBe(false)
      } else {
        const { config } = JSON.parse(atob(params.get('config') || '')) as { config: string }
        const [, provider] = config.split('[model_providers.sub2api]\n')
        expect(provider).toContain(`\nsupports_websockets = ${webSocket}\n`)
        expect(provider).toContain(`base_url = "${window.location.origin}"`)
        expect(provider).toContain('experimental_bearer_token = "sk-test-key"')
      }
    } finally {
      open.mockRestore()
      wrapper.unmount()
    }
  })

  it.each([
    { choice: 'claudeCode', app: 'claude' },
    { choice: 'codexHttp', app: 'codex' },
    { choice: 'geminiCli', app: 'gemini' },
  ])('imports a composite key to CC Switch as $app after choosing $choice', async ({ choice, app }) => {
    listKeys.mockResolvedValueOnce({
      items: [{ ...createApiKey(), group_id: 1, group: { id: 1, name: 'Composite group', platform: 'composite' } }],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    const wrapper = await mountView()
    const open = vi.spyOn(window, 'open').mockReturnValue(null)

    try {
      await getButtonByText(wrapper, 'keys.importToCcSwitch').trigger('click')
      expect(wrapper.find('[role="dialog"]').exists()).toBe(true)
      expect(open).not.toHaveBeenCalled()
      const dialogText = wrapper.get('[role="dialog"]').text()
      expect(dialogText).toContain('keys.ccsClientSelect.claudeCode')
      expect(dialogText).toContain('keys.ccsClientSelect.codexHttp')
      expect(dialogText).toContain('keys.ccsClientSelect.geminiCli')
      expect(dialogText).not.toContain('keys.ccsClientSelect.codexWebSocket')

      await getButtonByText(wrapper, `keys.ccsClientSelect.${choice}`).trigger('click')
      expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
      expect(open).toHaveBeenCalledTimes(1)
      const params = new URL(open.mock.calls[0][0] as string).searchParams
      expect(params.get('app')).toBe(app)

      if (app === 'claude' || app === 'gemini') {
        expect(params.get('endpoint')).toBe(window.location.origin)
        expect(params.has('config')).toBe(false)
      } else {
        const { config } = JSON.parse(atob(params.get('config') || '')) as { config: string }
        const [, provider] = config.split('[model_providers.sub2api]\n')
        expect(provider).toContain('\nsupports_websockets = false\n')
        expect(provider).toContain(`base_url = "${window.location.origin}"`)
      }
    } finally {
      open.mockRestore()
      wrapper.unmount()
    }
  })

  it.each([
    { initialStatus: 'quota_exhausted', status: 'active', formStatus: 'active' },
    { initialStatus: 'inactive', status: 'inactive', formStatus: 'inactive' },
    { initialStatus: 'active', status: 'active', formStatus: 'inactive' },
  ] as const)('syncs quota reset from $initialStatus to $status with form status $formStatus', async ({ initialStatus, status, formStatus }) => {
    const key: ApiKey = {
      ...createApiKey(), group_id: 1, quota: 10, quota_used: 10,
      status: initialStatus,
    }
    listKeys.mockResolvedValueOnce({ items: [key], total: 1, page: 1, page_size: 20, pages: 1 })
    updateKey.mockResolvedValue({ ...key, status, quota_used: 0 })
    const wrapper = await mountView()
    await getButtonByText(wrapper, 'common.edit').trigger('click')
    await wrapper.get('[data-tour="key-form-name"]').setValue('Unsaved name')
    const statusSelect = wrapper.findAllComponents({ name: 'PSelect' })
      .find((select) => select.props('options').length === 2 &&
        select.props('options')[0].value === 'active')!
    await statusSelect.get('button').trigger('click')
    await statusSelect.findAll('[role="option"]')[1].trigger('click')
    await wrapper.get('button[title="keys.resetQuotaUsed"]').trigger('click')
    const confirmation = wrapper.findAllComponents({ name: 'ConfirmDialog' })
      .find((dialog) => dialog.props('title') === 'keys.resetQuotaTitle')!
    confirmation.vm.$emit('confirm')
    await flushPromises()

    expect(updateKey).toHaveBeenNthCalledWith(1, key.id, { reset_quota: true })
    expect(wrapper.findComponent({ name: 'DataTable' }).props('data')[0])
      .toMatchObject({ status, quota_used: 0 })
    expect(statusSelect.props('modelValue')).toBe(formStatus)
    expect((wrapper.get('[data-tour="key-form-name"]').element as HTMLInputElement).value)
      .toBe('Unsaved name')

    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(updateKey).toHaveBeenNthCalledWith(2, key.id, expect.objectContaining({ name: 'Unsaved name', status: formStatus }))
    wrapper.unmount()
  })

  it('uses the default API key columns with low-frequency columns hidden', async () => {
    const wrapper = await mountView()

    expect(visibleColumnKeys(wrapper)).toEqual([
      'name',
      'key',
      'group',
      'current_concurrency',
      'usage',
      'expires_at',
      'status',
      'created_at',
      'actions',
    ])
    expect(visibleColumnKeys(wrapper)).not.toContain('rate_limit')
    expect(visibleColumnKeys(wrapper)).not.toContain('last_used_at')
    expect(visibleColumnKeys(wrapper)).not.toContain('last_used_ip')
    expect(visibleColumnKeys(wrapper)).not.toContain('id')
  })

  it('opens bulk editing with only selected visible keys', async () => {
    const wrapper = await mountView()
    const table = wrapper.findComponent({ name: 'DataTable' })
    expect(table.props('selectable')).toBe(true)
    table.vm.$emit('update:selectedKeys', [1, 99])
    await nextTick()
    await wrapper.get('[data-test="bulk-edit-keys"]').trigger('click')
    const modal = wrapper.findComponent({ name: 'BulkEditKeysModal' })
    expect(modal.props('show')).toBe(true)
    expect(modal.props('selectedKeys').map((key: ApiKey) => key.id)).toEqual([1])
    wrapper.unmount()
  })

  it.each(['filter', 'page size', 'sort'])('clears selection on %s changes', async (change) => {
    const wrapper = await mountView()
    const table = wrapper.findComponent({ name: 'DataTable' })
    table.vm.$emit('update:selectedKeys', [1])
    await nextTick()
    if (change === 'filter') {
      await wrapper.get('input[type="search"]').trigger('keydown', { key: 'Enter' })
    } else if (change === 'page size') {
      await wrapper.get('[data-test="page-size-50"]').trigger('click')
    } else {
      table.vm.$emit('sort', 'created_at', 'asc')
    }
    await flushPromises()
    expect(table.props('selectedKeys')).toEqual([])
    expect(wrapper.find('[data-test="bulk-edit-keys"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('removes successful keys from the selection and refreshes the table', async () => {
    listKeys.mockResolvedValue({
      items: [createApiKey(), { ...createApiKey(), id: 2, name: 'Second' }],
      total: 2, pages: 1
    })
    const wrapper = await mountView()
    const table = wrapper.findComponent({ name: 'DataTable' })
    table.vm.$emit('update:selectedKeys', [1, 2])
    await nextTick()
    await wrapper.get('[data-test="bulk-edit-keys"]').trigger('click')
    wrapper.findComponent({ name: 'BulkEditKeysModal' }).vm.$emit('updated', [1])
    await flushPromises()
    expect(listKeys).toHaveBeenCalledTimes(2)
    expect(table.props('selectedKeys')).toEqual([2])
    wrapper.unmount()
  })

  it('drops keys that are no longer visible after a refresh', async () => {
    const wrapper = await mountView()
    const table = wrapper.findComponent({ name: 'DataTable' })
    table.vm.$emit('update:selectedKeys', [1])
    await nextTick()
    listKeys.mockResolvedValue({ items: [], total: 0, pages: 0 })
    await wrapper.get('button[title="Refresh"]').trigger('click')
    await flushPromises()
    expect(table.props('selectedKeys')).toEqual([])
    wrapper.unmount()
  })

  it('shows a hidden column when toggled and persists the preference', async () => {
    const wrapper = await mountView()

    await wrapper.get('button[title="Column Settings"]').trigger('click')
    await getButtonByText(wrapper, 'Rate Limit').trigger('click')
    await nextTick()

    expect(visibleColumnKeys(wrapper)).toContain('rate_limit')
    expect(localStorage.getItem('api-key-hidden-columns')).toBe(
      JSON.stringify(['id', 'last_used_at', 'last_used_ip'])
    )
    expect(localStorage.getItem('api-key-column-settings-version')).toBe('3')
  })

  it('shows the API key ID column when toggled', async () => {
    const wrapper = await mountView()

    await wrapper.get('button[title="Column Settings"]').trigger('click')
    await getButtonByText(wrapper, 'ID').trigger('click')
    await nextTick()

    expect(visibleColumnKeys(wrapper)).toContain('id')
    expect(wrapper.get('[data-test="key-id"]').text()).toBe('#1')
    expect(visibleColumnMeta(wrapper).find((column) => column.key === 'id')?.sortable).toBe(true)
  })

  it('shows the last used IP column when toggled', async () => {
    listKeys.mockResolvedValueOnce({
      items: [{ ...createApiKey(), last_used_ip: '203.0.113.10' }],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    const wrapper = await mountView()

    await wrapper.get('button[title="Column Settings"]').trigger('click')
    await getButtonByText(wrapper, 'Last Used IP').trigger('click')
    await nextTick()

    expect(visibleColumnKeys(wrapper)).toContain('last_used_ip')
    expect(wrapper.get('[data-test="last-used-ip"]').text()).toBe('203.0.113.10')
  })

  it('restores column preferences from localStorage on mount', async () => {
    localStorage.setItem('api-key-hidden-columns', JSON.stringify(['group', 'created_at']))
    localStorage.setItem('api-key-column-settings-version', '1')

    const wrapper = await mountView()

    expect(visibleColumnKeys(wrapper)).toEqual([
      'name',
      'key',
      'current_concurrency',
      'usage',
      'rate_limit',
      'expires_at',
      'status',
      'last_used_at',
      'actions',
    ])
    expect(localStorage.getItem('api-key-hidden-columns')).toBe(
      JSON.stringify(['group', 'created_at', 'last_used_ip', 'id'])
    )
    expect(localStorage.getItem('api-key-column-settings-version')).toBe('3')
  })

  it('does not include always-visible columns in the toggleable menu', async () => {
    const wrapper = await mountView()

    await wrapper.get('button[title="Column Settings"]').trigger('click')
    await nextTick()

    const columnMenuText = wrapper.text()
    expect(columnMenuText).toContain('API Key')
    expect(columnMenuText).toContain('ID')
    expect(columnMenuText).toContain('Current Concurrency')
    expect(columnMenuText).toContain('Rate Limit')
    expect(columnMenuText).toContain('Last Used IP')
    expect(columnMenuText).not.toContain('Name')
    expect(columnMenuText).not.toContain('Actions')
  })

  it('renders the current concurrency value', async () => {
    const wrapper = await mountView()

    expect(wrapper.get('[data-test="current-concurrency"]').text()).toBe('3')
  })

  it('closes an open group selector after a resize event', async () => {
    const wrapper = await mountView()
    await wrapper.get('[data-test="group-selector-trigger"]').trigger('click')
    expect(wrapper.find('.fixed.z-\\[100000020\\]').exists()).toBe(true)

    window.dispatchEvent(new Event('resize'))
    await nextTick()

    expect(wrapper.find('.fixed.z-\\[100000020\\]').exists()).toBe(false)
    wrapper.unmount()
  })

  it.each([320, 390, 693])('uses a full-width bottom sheet at a %dpx viewport', async (width) => {
    Object.defineProperty(window, 'innerWidth', { configurable: true, value: width })
    const wrapper = await mountView()
    const trigger = wrapper.get('[data-test="group-selector-trigger"]')
    trigger.element.getBoundingClientRect = () => ({
      top: 80,
      right: width,
      bottom: 104,
      left: width - 24,
      width: 24,
      height: 24,
      x: width - 24,
      y: 80,
      toJSON: () => ({}),
    })

    await trigger.trigger('click')

    expect(wrapper.get('.fixed.z-\\[100000020\\]').classes()).toContain('inset-x-2')
    expect(wrapper.get('.fixed.z-\\[100000020\\]').classes()).toContain('bottom-2')
    expect(wrapper.get('[data-test="group-selector-backdrop"]')).toBeTruthy()
    expect(wrapper.get('.fixed.z-\\[100000020\\]').attributes('style') ?? '').not.toContain('left:')
    wrapper.unmount()
  })

  it('keeps the group selector anchored to its trigger on desktop', async () => {
    Object.defineProperty(window, 'innerWidth', { configurable: true, value: 1024 })
    const wrapper = await mountView()
    const trigger = wrapper.get('[data-test="group-selector-trigger"]')
    trigger.element.getBoundingClientRect = () => ({
      top: 80,
      right: 1000,
      bottom: 104,
      left: 976,
      width: 24,
      height: 24,
      x: 976,
      y: 80,
      toJSON: () => ({}),
    })

    await trigger.trigger('click')

    expect(wrapper.get('.fixed.z-\\[100000020\\]').attributes('style')).toContain('left: 376px')
    expect(wrapper.find('[data-test="group-selector-backdrop"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('marks current concurrency as sortable', async () => {
    const wrapper = await mountView()

    const currentConcurrencyColumn = visibleColumnMeta(wrapper).find(
      (column) => column.key === 'current_concurrency'
    )
    expect(currentConcurrencyColumn?.sortable).toBe(true)
  })

  it.each([
    { key: 'current_concurrency', order: 'asc' },
    { key: 'group', order: 'asc' },
    { key: 'group', order: 'desc' },
  ] as const)('keeps filters and resets pagination and selection when sorting $key $order', async ({ key, order }) => {
    getAvailableGroups.mockResolvedValue([{ id: 42, name: 'OpenAI' }])
    const wrapper = await mountView()

    await wrapper.get('[data-test="page-size-50"]').trigger('click')
    await flushPromises()

    await wrapper.get('input[type="search"]').setValue('target')
    await wrapper.get('input[type="search"]').trigger('keydown', { key: 'Enter' })
    await flushPromises()

    const selects = wrapper.findAllComponents({ name: 'PSelect' })
    await selects[0].vm.$emit('update:modelValue', 42)
    await flushPromises()
    await selects[1].vm.$emit('update:modelValue', 'active')
    await flushPromises()

    await wrapper.get('[data-test="page-2"]').trigger('click')
    await flushPromises()
    const table = wrapper.findComponent({ name: 'DataTable' })
    table.vm.$emit('update:selectedKeys', [1])
    await nextTick()
    expect(table.props('selectedKeys')).toEqual([1])
    expect(visibleColumnMeta(wrapper).find((column) => column.key === key)?.sortable).toBe(true)
    listKeys.mockClear()

    table.vm.$emit('sort', key, order)
    await flushPromises()

    expect(table.props('selectedKeys')).toEqual([])
    expect(listKeys).toHaveBeenLastCalledWith(
      1,
      50,
      {
        search: 'target',
        status: 'active',
        group_id: 42,
        sort_by: key,
        sort_order: order,
      },
      expect.objectContaining({ signal: expect.any(AbortSignal) })
    )
  })

  describe('quick group selector provider filters', () => {
    const availableGroups = [
      { id: 31, platform: 'openai', key_display_category: 'domestic', description: 'Batch friendly' },
      { id: 32, platform: 'anthropic' },
      { id: 33, platform: 'composite', key_display_category: 'anthropic' },
      { id: 34, platform: 'openai', key_display_category: '' },
      { id: 35, platform: 'deepseek', key_display_category: 'future-category' },
      { id: 36, platform: 'gemini' },
      { id: 37, platform: 'grok' },
      { id: 38, platform: 'anthropic', key_display_category: 'other' },
      { id: 39, platform: 'gemini', key_display_category: 'image' },
      { id: 40, platform: 'openai', tag: 'image' },
      { id: 41, platform: 'openai', tag: 'image', key_display_category: 'gemini' },
    ].map((group) => ({
      name: `Shared group ${group.id}`,
      rate_multiplier: 1,
      subscription_type: 'standard',
      ...group,
    }))
    const providerButton = (wrapper: VueWrapper, provider: string) =>
      wrapper.get(`[data-test="group-selector-provider"][data-provider="${provider}"]`)
    const optionNames = (wrapper: VueWrapper) => wrapper.findAll('[data-test="group-selector-option"]')
      .map((option) => option.findComponent({ name: 'GroupOptionItem' }).props('name'))
    const expectedNames = (...ids: number[]) => ids.map((id) => `Shared group ${id}`)
    const openSelector = async () => {
      const wrapper = await mountView()
      await wrapper.get('[data-test="group-selector-trigger"]').trigger('click')
      return wrapper
    }

    beforeEach(() => {
      getAvailableGroups.mockResolvedValue(availableGroups)
    })

    it('defaults to all providers and preserves the available group order', async () => {
      const wrapper = await openSelector()
      try {
        expect(wrapper.findAll('[data-test="group-selector-provider"]')
          .map((button) => button.attributes('data-provider')))
          .toEqual(['all', 'anthropic', 'openai', 'gemini', 'grok', 'domestic', 'image', 'other'])
        expect(providerButton(wrapper, 'all').attributes('aria-pressed')).toBe('true')
        for (const provider of ['anthropic', 'openai', 'gemini', 'grok', 'domestic', 'image', 'other']) {
          expect(providerButton(wrapper, provider).attributes('aria-pressed')).toBe('false')
        }
        expect(optionNames(wrapper)).toEqual(availableGroups.map((group) => group.name))
      } finally {
        wrapper.unmount()
      }
    })

    it('uses explicit display categories before platform and falls back for automatic or unknown categories', async () => {
      const wrapper = await openSelector()
      try {
        const cases: Array<[string, number[]]> = [
          ['anthropic', [32, 33]],
          ['openai', [34]],
          ['gemini', [36, 41]],
          ['grok', [37]],
          ['domestic', [31, 35]],
          ['image', [39, 40]],
          ['other', [38]],
        ]
        for (const [provider, ids] of cases) {
          await providerButton(wrapper, provider).trigger('click')
          expect(providerButton(wrapper, provider).attributes('aria-pressed')).toBe('true')
          expect(optionNames(wrapper)).toEqual(expectedNames(...ids))
        }
        await providerButton(wrapper, 'all').trigger('click')
        expect(optionNames(wrapper)).toEqual(availableGroups.map((group) => group.name))
      } finally {
        wrapper.unmount()
      }
    })

    it('combines provider filters with name or description search and keeps empty categories selectable', async () => {
      getAvailableGroups.mockResolvedValue(availableGroups.filter((group) => group.id !== 34))
      const wrapper = await openSelector()
      try {
        expect(providerButton(wrapper, 'openai').attributes('disabled')).toBeUndefined()
        await providerButton(wrapper, 'openai').trigger('click')
        expect(optionNames(wrapper)).toEqual([])
        expect(wrapper.text()).toContain('keys.noGroupFound')

        await providerButton(wrapper, 'domestic').trigger('click')
        const search = wrapper.get('[data-test="group-selector-search"]')
        await search.setValue('shared')
        expect(optionNames(wrapper)).toEqual(expectedNames(31, 35))
        await search.setValue('  BATCH  ')
        expect(optionNames(wrapper)).toEqual(expectedNames(31))
        await providerButton(wrapper, 'anthropic').trigger('click')
        expect(optionNames(wrapper)).toEqual([])
        await search.setValue('  SHARED GROUP 33  ')
        expect(optionNames(wrapper)).toEqual(expectedNames(33))
        await search.setValue('missing group')
        expect(optionNames(wrapper)).toEqual([])
        expect(wrapper.text()).toContain('keys.noGroupFound')
        await search.setValue('')
        expect(optionNames(wrapper)).toEqual(expectedNames(32, 33))
      } finally {
        wrapper.unmount()
      }
    })

    it('only updates the original group ID when a filtered group is selected', async () => {
      updateKey.mockResolvedValue({ ...createApiKey(), group_id: 31 })
      const wrapper = await openSelector()
      try {
        await providerButton(wrapper, 'domestic').trigger('click')
        await wrapper.get('[data-test="group-selector-search"]').setValue('batch')
        expect(updateKey).not.toHaveBeenCalled()
        expect(optionNames(wrapper)).toEqual(expectedNames(31))

        await wrapper.get('[data-test="group-selector-option"]').trigger('click')
        await flushPromises()
        expect(updateKey).toHaveBeenCalledOnce()
        expect(updateKey).toHaveBeenCalledWith(1, { group_id: 31 })
        expect(wrapper.find('[data-test="group-selector-provider"]').exists()).toBe(false)
      } finally {
        wrapper.unmount()
      }
    })

    it('resets provider and search each time the group selector is reopened', async () => {
      const wrapper = await openSelector()
      try {
        await providerButton(wrapper, 'domestic').trigger('click')
        await wrapper.get('[data-test="group-selector-search"]').setValue('batch')
        expect(optionNames(wrapper)).toEqual(expectedNames(31))

        const trigger = wrapper.get('[data-test="group-selector-trigger"]')
        await trigger.trigger('click')
        expect(wrapper.find('[data-test="group-selector-provider"]').exists()).toBe(false)
        await trigger.trigger('click')
        expect(providerButton(wrapper, 'all').attributes('aria-pressed')).toBe('true')
        expect(wrapper.get<HTMLInputElement>('[data-test="group-selector-search"]').element.value).toBe('')
        expect(optionNames(wrapper)).toEqual(availableGroups.map((group) => group.name))
        expect(updateKey).not.toHaveBeenCalled()
      } finally {
        wrapper.unmount()
      }
    })
  })

  describe('create provider selection', () => {
    it('automatically selects each category default, keeps a manual choice, and leaves existing keys untouched', async () => {
      const defaults = [
        { id: 90, name: 'Anthropic 默认分组', platform: 'composite', key_display_category: 'anthropic', is_category_default: true },
        { id: 91, name: 'Gemini 默认分组', platform: 'composite', key_display_category: 'gemini', is_category_default: true },
      ]
      getAvailableGroups.mockResolvedValue([...availableGroups, ...defaults])
      const wrapper = await openCreate()
      expect(groupSelect(wrapper).props('modelValue')).toBe(90)
      expect(optionIds(wrapper)[0]).toBe(90)
      groupSelect(wrapper).vm.$emit('update:modelValue', 1)
      await nextTick()
      expect(groupSelect(wrapper).props('modelValue')).toBe(1)
      await chooseProvider(wrapper, 'gemini')
      expect(groupSelect(wrapper).props('modelValue')).toBe(91)
      await wrapper.get('[data-test="close-dialog"]').trigger('click')
      await getButtonByText(wrapper, 'common.edit').trigger('click')
      expect(groupSelect(wrapper).props('modelValue')).toBeNull()
      expect(updateKey).not.toHaveBeenCalled()
      wrapper.unmount()
    })
    const platforms = ['anthropic', 'openai', 'kimi', 'zhipu', 'deepseek', 'minimax', 'gemini', 'grok', 'antigravity', 'composite', 'opencode_go', 'typesafe']
    const availableGroups = [
      ...platforms.map((platform, index) => ({
        id: index + 1,
        // Deliberately ambiguous names: classification must follow the platform.
        name: `Shared group ${index + 1}`,
        platform,
        rate_multiplier: 1,
        subscription_type: 'standard',
      })),
      { id: 13, name: 'Shared group 13', platform: 'openai', key_display_category: 'image', rate_multiplier: 1, subscription_type: 'standard' },
      { id: 14, name: 'Shared group 14', platform: 'gemini', tag: 'image', rate_multiplier: 1, subscription_type: 'standard' },
    ]
    const groupSelect = (wrapper: VueWrapper) => wrapper.findAllComponents(PCombobox)
      .find((combobox) => combobox.find('[data-tour="key-form-group"]').exists())!
    const optionIds = (wrapper: VueWrapper) => groupSelect(wrapper).props('options').map((option: { value: number }) => option.value)
    const chooseProvider = (wrapper: VueWrapper, value: string) => wrapper.get(`input[name="key-provider"][value="${value}"]`).setValue()
    const openCreate = async () => {
      const wrapper = await mountView()
      await wrapper.get('[data-tour="keys-create-btn"]').trigger('click')
      return wrapper
    }

    beforeEach(() => {
      getAvailableGroups.mockResolvedValue(availableGroups)
    })

    it('keeps effective rate and peak details visible while searching key groups', async () => {
      getAvailableGroups.mockResolvedValue([{
        id: 1,
        name: 'Shared group',
        platform: 'anthropic',
        rate_multiplier: 2,
        subscription_type: 'standard',
        peak_rate_enabled: true,
        peak_start: '14:00',
        peak_end: '18:00',
        peak_rate_multiplier: 3,
      }])
      const wrapper = await openCreate()
      const selector = groupSelect(wrapper)
      const input = selector.get<HTMLInputElement>('[data-tour="key-form-group"]')

      expect(selector.props('options')[0].displayLabel).toBe('Shared group · 2x · 14:00-18:00 ×3')
      await input.trigger('click')
      await input.setValue('shared')
      expect(selector.findAll('[role="option"]')).toHaveLength(1)
      await selector.get('[role="option"]').trigger('click')
      expect(input.element.value).toBe('Shared group · 2x · 14:00-18:00 ×3')
      expect(keysAPI.create).not.toHaveBeenCalled()
      wrapper.unmount()
    })

    it('blocks stale or over-precise amounts, and allows blank quota with disabled windows', async () => {
      const wrapper = await openCreate()
      await wrapper.get('[data-tour="key-form-name"]').setValue('Quota draft')
      groupSelect(wrapper).vm.$emit('update:modelValue', 1)
      const quota = wrapper.get('[data-test="key-quota"]')
      await quota.setValue('15.55')
      await quota.setValue('15.555')
      await wrapper.get('#key-form').trigger('submit')
      expect(keysAPI.create).not.toHaveBeenCalled()
      await quota.setValue('')
      const rate = wrapper.findAll('#key-form [role="switch"]')[2]
      await rate.trigger('click')
      const daily = wrapper.get('[data-test="rate_limit_1d"]')
      await daily.setValue('2')
      await daily.setValue('2x')
      await wrapper.get('#key-form').trigger('submit')
      expect(keysAPI.create).not.toHaveBeenCalled()
      await rate.trigger('click')
      vi.mocked(keysAPI.create).mockResolvedValue({ ...createApiKey(), group_id: 1 })
      await wrapper.get('#key-form').trigger('submit')
      expect(keysAPI.create).toHaveBeenCalledOnce()
      expect(vi.mocked(keysAPI.create).mock.calls[0][5]).toBe(0)
      expect(vi.mocked(keysAPI.create).mock.calls[0][7]).toEqual({ rate_limit_5h: 0, rate_limit_1d: 0, rate_limit_7d: 0 })
    })

    it('classifies all configured platforms and retains the complete table filter', async () => {
      const wrapper = await openCreate()
      expect(wrapper.findAll('input[name="key-provider"]').map((input) => input.attributes('value')))
        .toEqual(['anthropic', 'openai', 'gemini', 'grok', 'domestic', 'image', 'other'])
      expect(optionIds(wrapper)).toEqual([1])
      await chooseProvider(wrapper, 'openai')
      expect(optionIds(wrapper)).toEqual([2])
      await chooseProvider(wrapper, 'gemini')
      expect(optionIds(wrapper)).toEqual([7])
      await chooseProvider(wrapper, 'grok')
      expect(optionIds(wrapper)).toEqual([8])
      await chooseProvider(wrapper, 'domestic')
      expect(optionIds(wrapper)).toEqual([3, 4, 5, 6])
      await chooseProvider(wrapper, 'image')
      expect(optionIds(wrapper)).toEqual([13, 14])
      await chooseProvider(wrapper, 'other')
      expect(optionIds(wrapper)).toEqual([9, 10, 11, 12])
      expect(wrapper.findAllComponents({ name: 'PSelect' })[0].props('options')).toHaveLength(16)
    })

    it('enables explicit categories, filters their groups, and creates with the original group ID', async () => {
      getAvailableGroups.mockResolvedValue([
        { ...availableGroups[1], id: 42, name: 'Claude domestic hybrid', tag: 'openai', key_display_category: 'domestic' },
        { ...availableGroups[9], id: 43, key_display_category: 'anthropic' },
        { ...availableGroups[0], id: 44, key_display_category: 'other' },
      ])
      const wrapper = await openCreate()
      expect(wrapper.get<HTMLInputElement>('input[value="anthropic"]').element.disabled).toBe(false)
      expect(wrapper.get<HTMLInputElement>('input[value="openai"]').element.disabled).toBe(true)
      expect(wrapper.get<HTMLInputElement>('input[value="domestic"]').element.disabled).toBe(false)
      expect(optionIds(wrapper)).toEqual([43])
      await chooseProvider(wrapper, 'other')
      expect(optionIds(wrapper)).toEqual([44])
      await chooseProvider(wrapper, 'domestic')
      expect(optionIds(wrapper)).toEqual([42])
      await wrapper.get('[data-tour="key-form-name"]').setValue('Domestic key')
      groupSelect(wrapper).vm.$emit('update:modelValue', 42)
      vi.mocked(keysAPI.create).mockResolvedValue({ ...createApiKey(), group_id: 42 })
      await wrapper.get('#key-form').trigger('submit')
      await flushPromises()
      expect(vi.mocked(keysAPI.create).mock.calls[0].slice(0, 2)).toEqual(['Domestic key', 42])
      wrapper.unmount()
    })

    it('keeps automatic and unknown categories on their platform and preserves the edit binding', async () => {
      getAvailableGroups.mockResolvedValue([
        { ...availableGroups[1], id: 42, key_display_category: '' },
        { ...availableGroups[4], id: 43, key_display_category: 'future-category' },
        { ...availableGroups[9], id: 44 },
      ])
      listKeys.mockResolvedValue({ items: [{ ...createApiKey(), group_id: 43 }], total: 1, page: 1, page_size: 20, pages: 1 })
      const wrapper = await openCreate()
      expect(optionIds(wrapper)).toEqual([42])
      await chooseProvider(wrapper, 'domestic')
      expect(optionIds(wrapper)).toEqual([43])
      await chooseProvider(wrapper, 'other')
      expect(optionIds(wrapper)).toEqual([44])
      await wrapper.get('[data-test="close-dialog"]').trigger('click')
      await getButtonByText(wrapper, 'common.edit').trigger('click')
      expect(wrapper.find('[data-tour="key-form-provider"]').exists()).toBe(false)
      expect(optionIds(wrapper)).toEqual([42, 43, 44])
      expect(groupSelect(wrapper).props('modelValue')).toBe(43)
      updateKey.mockResolvedValue({ ...createApiKey(), group_id: 43 })
      await wrapper.get('#key-form').trigger('submit')
      await flushPromises()
      expect(updateKey).toHaveBeenCalledWith(1, expect.objectContaining({ group_id: 43 }))
      wrapper.unmount()
    })

    it('clears the previous group on provider change and submits only the newly selected group', async () => {
      const wrapper = await openCreate()
      await wrapper.get('[data-tour="key-form-name"]').setValue('My key')
      await groupSelect(wrapper).vm.$emit('update:modelValue', 1)
      await chooseProvider(wrapper, 'domestic')
      expect(groupSelect(wrapper).props('modelValue')).toBeNull()
      await wrapper.get('#key-form').trigger('submit')
      expect(keysAPI.create).not.toHaveBeenCalled()
      expect(showError).toHaveBeenCalledWith('keys.groupRequired')

      await groupSelect(wrapper).vm.$emit('update:modelValue', 5)
      vi.mocked(keysAPI.create).mockResolvedValue({ ...createApiKey(), group_id: 5 })
      await wrapper.get('#key-form').trigger('submit')
      await flushPromises()
      expect(keysAPI.create).toHaveBeenCalledOnce()
      expect(vi.mocked(keysAPI.create).mock.calls[0].slice(0, 2)).toEqual(['My key', 5])
    })

    it('defaults to a provider with available groups and disables empty categories', async () => {
      getAvailableGroups.mockResolvedValue([availableGroups[5]])
      const wrapper = await openCreate()
      expect(wrapper.get<HTMLInputElement>('input[value="domestic"]').element.checked).toBe(true)
      expect(wrapper.get<HTMLInputElement>('input[value="anthropic"]').element.disabled).toBe(true)
      expect(optionIds(wrapper)).toEqual([6])
    })

    it('shows the empty state when no groups are available', async () => {
      getAvailableGroups.mockResolvedValue([])
      const wrapper = await openCreate()
      expect(wrapper.get('[data-tour="key-form-provider"]').text()).toContain('common.noGroupsAvailable')
      expect(optionIds(wrapper)).toEqual([])
      expect(wrapper.findAll<HTMLInputElement>('input[name="key-provider"]').every((input) => input.element.disabled)).toBe(true)
    })

    it('selects an available provider when groups arrive after opening', async () => {
      let resolveGroups!: (value: typeof availableGroups) => void
      getAvailableGroups.mockReturnValue(new Promise((resolve) => { resolveGroups = resolve }))
      const wrapper = await openCreate()
      resolveGroups([availableGroups[1]])
      await flushPromises()
      expect(wrapper.get<HTMLInputElement>('input[value="openai"]').element.checked).toBe(true)
      expect(optionIds(wrapper)).toEqual([2])
    })

    it('resets provider and group when reopening create, and preserves edit options', async () => {
      const wrapper = await openCreate()
      await chooseProvider(wrapper, 'domestic')
      await groupSelect(wrapper).vm.$emit('update:modelValue', 5)
      await wrapper.get('[data-test="close-dialog"]').trigger('click')
      await wrapper.get('[data-tour="keys-create-btn"]').trigger('click')
      expect(optionIds(wrapper)).toEqual([1])
      expect(groupSelect(wrapper).props('modelValue')).toBeNull()
      await wrapper.get('[data-test="close-dialog"]').trigger('click')
      await getButtonByText(wrapper, 'common.edit').trigger('click')
      expect(wrapper.find('[data-tour="key-form-provider"]').exists()).toBe(false)
      expect(optionIds(wrapper)).toHaveLength(14)
    })
  })

  describe('usage stats loading', () => {
    it('renders the key list without waiting for slow usage stats', async () => {
      let resolveUsage!: (value: { stats: Record<string, unknown> }) => void
      getDashboardApiKeysUsage.mockReturnValue(new Promise((resolve) => { resolveUsage = resolve }))
      const wrapper = await mountView()

      const table = wrapper.findComponent({ name: 'DataTable' })
      expect(table.props('loading')).toBe(false)
      expect(table.props('data')).toHaveLength(1)
      expect(wrapper.find('[data-test="usage-pending"]').exists()).toBe(true)

      resolveUsage({
        stats: { 1: { api_key_id: 1, today_actual_cost: 0.5, total_actual_cost: 12.25 } },
      })
      await flushPromises()
      expect(wrapper.find('[data-test="usage-pending"]').exists()).toBe(false)
      expect(wrapper.get('[data-test="usage"]').text()).toContain('$12.2500')
    })

    it('stops showing usage placeholders when the usage request fails', async () => {
      const consoleError = vi.spyOn(console, 'error').mockImplementation(() => {})
      getDashboardApiKeysUsage.mockRejectedValue(new Error('timeout'))
      const wrapper = await mountView()

      expect(wrapper.find('[data-test="usage-pending"]').exists()).toBe(false)
      const usage = () => wrapper.get('[data-test="usage"]').text()
      expect(usage()).not.toContain('$')
      expect(usage()).toContain('—')

      getDashboardApiKeysUsage.mockResolvedValueOnce({
        stats: { 1: { api_key_id: 1, today_actual_cost: 0, total_actual_cost: 12 } },
      })
      await wrapper.get('button[title="Refresh"]').trigger('click')
      await flushPromises()
      expect(usage()).toContain('$0.0000')
      expect(usage()).toContain('$12.0000')

      await wrapper.get('button[title="Refresh"]').trigger('click')
      await flushPromises()
      expect(usage()).not.toContain('$')
      consoleError.mockRestore()
    })
  })
})
