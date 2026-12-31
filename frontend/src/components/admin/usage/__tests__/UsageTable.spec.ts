const ipGeoMocks = vi.hoisted(() => ({
  getEntry: vi.fn(() => ({ status: 'idle' as const })),
  fetchOne: vi.fn(),
  fetchBatch: vi.fn(),
}))

const appStoreMocks = vi.hoisted(() => ({
  showSuccess: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('@/utils/ipGeoLookup', () => ipGeoMocks)
vi.mock('@/stores/app', () => ({ useAppStore: () => appStoreMocks }))

import { describe, expect, it, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'

import en from '@/i18n/locales/en/admin/resources'
import zh from '@/i18n/locales/zh/admin/resources'
import UsageTable from '../UsageTable.vue'
import IpGeoCell from '@/components/common/IpGeoCell.vue'
import IpGeoBatchToolbar from '@/components/common/IpGeoBatchToolbar.vue'

let locale: 'en' | 'zh' = 'en'
const localizedMessages: Record<'en' | 'zh', Record<string, string>> = {
  en: {
    'admin.usage.longContext': en.usage.longContext,
    'admin.usage.longContextPricingTooltip': en.usage.longContextPricingTooltip,
  },
  zh: {
    'admin.usage.longContext': zh.usage.longContext,
    'admin.usage.longContextPricingTooltip': zh.usage.longContextPricingTooltip,
  },
}

const messages: Record<string, string> = {
  'usage.outputTps': 'Output TPS',
  'usage.tokensUnreported': 'Not reported',
  'usage.billingPendingReview': 'Pending review',
  'usage.customerInputPendingHint': 'Verifying the original request input count.',
  'usage.billingPendingReviewHint': 'Usage and charges are being checked. This record will be updated when confirmed.',
  'usage.tokensEstimated': 'Estimated',
  'usage.billedTokens': 'Billed Tokens',
  'usage.billedInputTokens': 'Billed Input Tokens',
  'usage.billedOutputTokens': 'Billed Output Tokens',
  'usage.billedTokensUnavailable': 'Billing quantity unavailable',
  'usage.inputTokensUnreportedHint': 'Input usage was not reported; no input charge.',
  'usage.outputTokensEstimatedHint': 'Estimated from received response content, including reasoning; not the upstream bill.',
  'usage.tokensSourceUnknownHint': 'The source was not recorded; the stored count is shown.',
  'usage.tokensSourceUpstream': 'Upstream report',
  'usage.tokensSourceUnknown': 'Unknown source',
  'usage.recordedTokensSubtotal': 'Recorded token subtotal',
  'admin.usage.userDeletedBadge': 'Deleted',
  'usage.costDetails': 'Cost Breakdown',
  'usage.cacheTtlOverriddenLabel': 'TTL Override',
  'usage.cacheTtlOverridden5m': 'Billed as 5m',
  'usage.cacheTtlOverridden1h': 'Billed as 1h',
  'admin.usage.inputCost': 'Input Cost',
  'admin.usage.outputCost': 'Output Cost',
  'admin.usage.cacheCreationCost': 'Cache Creation Cost',
  'admin.usage.cacheReadCost': 'Cache Read Cost',
  'usage.inputTokenPrice': 'Input price',
  'usage.outputTokenPrice': 'Output price',
  'usage.perMillionTokens': '/ 1M tokens',
  'usage.serviceTier': 'Service tier',
  'usage.serviceTierPriority': 'Fast',
  'usage.serviceTierUltrafast': 'Ultrafast',
  'usage.serviceTierFlex': 'Flex',
  'usage.serviceTierStandard': 'Standard',
  'usage.rate': 'Rate',
  'usage.accountMultiplier': 'Account rate',
  'usage.original': 'Original',
  'usage.userBilled': 'User billed',
  'usage.accountBilled': 'Account billed',
  'usage.imageUnit': ' images',
  'usage.imageCount': 'Image count',
  'usage.imageBillingSize': 'Billing size',
  'usage.imageInputSize': 'Input size',
  'usage.imageOutputSize': 'Output size',
  'usage.imageSizeSource': 'Size source',
  'usage.imageSizeBreakdown': 'Size breakdown',
  'usage.imageSizeSourceOutput': 'Upstream output',
  'usage.imageSizeSourceInput': 'Request input',
  'usage.imageSizeSourceDefault': 'Default billing tier',
  'usage.imageSizeSourceLegacy': 'Legacy record',
  'usage.imageSizeSourceMissing': 'Not recorded',
  'usage.imageSizeNotRecorded': 'not recorded',
  'usage.imageSizeLegacyUnstandardized': 'legacy unstandardized',
  'usage.imageSizeUnknown': 'unknown',
  'usage.imageUnitPrice': 'Per-image price',
  'usage.imageTotalPrice': 'Image total price',
  'usage.stream': 'Stream',
  'usage.sync': 'Sync',
  'usage.nativeCompactionV2': 'Compaction',
  'admin.usage.billingModeToken': 'Token',
  'admin.usage.billingModePerRequest': 'Per request',
  'admin.usage.billingModeImage': 'Image',
	'admin.usage.requestIdCopied': 'Request ID copied',
	'admin.usage.upstreamRequestIdCopied': 'Upstream ID copied',
	'keys.copied': 'Copied',
	'keys.copyToClipboard': 'Copy to clipboard',
	'common.copyFailed': 'Copy failed',
	'usage.requestedModel': 'Requested',
	'usage.sentUpstreamModel': 'Sent upstream',
	'usage.upstreamResponseModel': 'Upstream response',
	'usage.modelVariant': 'Possible version variant',
	'usage.modelMismatch': 'Different model',
  'usage.emptyResponse.action': 'Claim low-output/empty response',
  'usage.emptyResponse.actionHint': 'Applies to empty replies or responses with 10 output tokens or fewer',
  'usage.tokensNotReturned': 'Usage not returned',
  'usage.requestInterrupted': 'Interrupted',
  'usage.requestFailed': 'Failed',
  'usage.requestEmpty': 'Empty reply',
  'usage.emptyResponse.refunded': 'Refunded',
  'usage.emptyResponse.netCharge': 'Net charge',
}

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => localizedMessages[locale][key] ?? messages[key] ?? key,
    }),
  }
})

const DataTableStub = {
  props: ['data'],
  template: `
    <div>
      <div v-for="row in data" :key="row.request_id" :data-request-id="row.request_id">
        <slot name="cell-model" :row="row" :value="row.model" />
        <slot name="cell-group" :row="row" :value="row.group" />
        <slot name="cell-stream" :row="row" />
        <slot name="cell-reasoning_effort" :row="row" :value="row.reasoning_effort" />
        <slot name="cell-billing_mode" :row="row" />
        <slot name="cell-tokens" :row="row" />
        <slot name="cell-latency" :row="row" />
        <slot name="cell-cost" :row="row" />
        <slot name="cell-request_id" :row="row" />
        <slot name="cell-upstream_request_id" :row="row" />
      </div>
    </div>
  `,
}

const baseImageRow = {
  request_id: 'req-admin-image',
  model: 'gpt-image-2',
  actual_cost: 0.4,
  total_cost: 0.4,
  account_rate_multiplier: 1,
  rate_multiplier: 1,
  service_tier: null,
  input_cost: 0,
  output_cost: 0,
  cache_creation_cost: 0,
  cache_read_cost: 0,
  input_tokens: 0,
  output_tokens: 0,
  cache_creation_tokens: 0,
  cache_read_tokens: 0,
  cache_creation_5m_tokens: 0,
  cache_creation_1h_tokens: 0,
  cache_ttl_overridden: false,
  billing_mode: 'image',
  image_count: 2,
  image_size: '2K',
  image_input_size: null,
  image_output_size: null,
  image_size_source: null,
  image_size_breakdown: null,
}

describe('admin UsageTable tooltip', () => {
  it('keeps usage group badges on one line and truncates long names', () => {
    const groupName = 'Gemini 临时分组 with a long display name'
    const wrapper = mount(UsageTable, {
      props: {
        data: [{ ...baseImageRow, group: { name: groupName } }],
        loading: false,
        columns: [],
      },
      global: { stubs: { DataTable: DataTableStub, EmptyState: true, Icon: true, Teleport: true } },
    })

    const badge = wrapper.get('[title="' + groupName + '"]')
    expect(badge.classes()).toContain('whitespace-nowrap')
    expect(badge.find('.truncate').text()).toBe(groupName)
  })

  it('pins the same inline preview on click and switches details without a modal or admin fields', async () => {
    const row = { ...baseImageRow, image_count: 0, billing_mode: 'token', cache_read_tokens: 456, input_tokens: 123 }
    const wrapper = mount(UsageTable, {
      props: { data: [row], columns: [], passion: true, showUsageDiagnostics: false, showAccountBilling: false },
      global: { stubs: { DataTable: DataTableStub, Icon: true } },
    })
    try {
      const tokens = wrapper.get('button[aria-label="usage.tokenDetails"]')
      const visiblePanel = () => document.querySelector('[role="tooltip"].usage-breakdown')
      await tokens.trigger('mouseenter')
      const preview = visiblePanel()
      expect(preview?.textContent).toContain('456')
      await tokens.trigger('click')
      await tokens.trigger('mouseleave')
      expect(document.querySelector('dialog, [role="dialog"]')).toBeNull()
      expect(visiblePanel()).toBe(preview)
      expect(preview?.textContent).not.toContain('usage.inputTokensSource')
      expect(tokens.attributes('aria-describedby')).toBe(preview?.id)
      const cost = wrapper.get('button[aria-label="Cost Breakdown"]')
      await cost.trigger('click')
      expect(document.querySelectorAll('.usage-breakdown')).toHaveLength(1)
      expect(visiblePanel()?.textContent).toContain('$0.40000000')
      expect(visiblePanel()?.textContent).not.toContain('Account billed')
      expect(document.querySelector('dialog, [role="dialog"]')).toBeNull()
      await cost.trigger('click')
      expect(visiblePanel()).toBeNull()
      await tokens.trigger('click')
      await wrapper.setProps({ data: [] })
      expect(visiblePanel()).toBeNull()
    } finally {
      wrapper.unmount()
    }
  })

  it('dismisses pinned details on outside press, Escape, Tab or table scroll, not inside the panel', async () => {
    const wrapper = mount(UsageTable, {
      attachTo: document.body,
      props: { data: [{ ...baseImageRow, image_count: 0, billing_mode: 'token' }], columns: [] },
      global: { stubs: { DataTable: DataTableStub, Icon: true, Teleport: true } },
    })
    try {
      const cost = wrapper.get('button[aria-label="Cost Breakdown"]')
      await cost.trigger('focus')
      expect(wrapper.find('[role="tooltip"]').exists()).toBe(false)
      await cost.trigger('mouseenter')
      await cost.trigger('mouseleave')
      expect(wrapper.find('[role="tooltip"]').exists()).toBe(false)
      for (const event of [
        new Event('pointerdown'),
        new KeyboardEvent('keydown', { key: 'Escape' }),
        new KeyboardEvent('keydown', { key: 'Tab' }),
        new Event('scroll'),
      ]) {
        await cost.trigger('click')
        const preview = wrapper.get('[role="tooltip"]')
        await preview.trigger('pointerdown')
        await preview.trigger('scroll')
        expect(wrapper.find('[role="tooltip"]').exists()).toBe(true)
        document.dispatchEvent(event)
        await nextTick()
        expect(wrapper.find('[role="tooltip"]').exists()).toBe(false)
      }
    } finally {
      wrapper.unmount()
    }
  })

  it('shows the two OpenAI cache-write buckets without Anthropic lifetime labels', async () => {
    const row = { ...baseImageRow, image_count: 0, billing_mode: 'token', cache_creation_tokens: 2399, cache_creation_30m_tokens: 9, cache_creation_12h_tokens: 2390 }
    const wrapper = mount(UsageTable, {
      props: { data: [row], loading: false, columns: [] },
      global: { stubs: { DataTable: DataTableStub, EmptyState: true, Icon: true, Teleport: true } },
    })
    try {
      await wrapper.find('.group.relative').trigger('mouseenter')
      await nextTick()
      const text = wrapper.get('.fixed').text()
      expect(text).toContain('30m')
      expect(text).toContain('12h')
      expect(text).toContain('2,390')
      expect(text).not.toContain('5m')
      expect(text).not.toMatch(/\b1h\b/)
    } finally {
      wrapper.unmount()
    }
  })

  it('shows stream phase timing to administrators with missing values for historical records', () => {
    const row = { ...baseImageRow, stream: true, upstream_first_event_ms: 100, upstream_first_reasoning_ms: 250, upstream_first_text_ms: 1500, downstream_first_content_ms: 1600 }
    const historical = { ...baseImageRow, stream: true, request_id: 'historical' }
    const wrapper = mount(UsageTable, {
      props: { data: [row, historical], loading: false, columns: [{ key: 'latency', label: 'Latency' }] },
      global: { stubs: { DataTable: DataTableStub, EmptyState: true, Icon: true, Teleport: true } },
    })
    const phases = wrapper.findAll('[data-testid="stream-phases"]')
    expect(phases).toHaveLength(2)
    for (const value of ['100ms', '250ms', '1.50s', '1.60s']) expect(phases[0].text()).toContain(value)
    expect(phases[1].text().match(/—/g)).toHaveLength(4)
    wrapper.unmount()

    const userWrapper = mount(UsageTable, {
      props: { data: [row], loading: false, columns: [{ key: 'latency', label: 'Latency' }], showUsageDiagnostics: false },
      global: { stubs: { DataTable: DataTableStub, EmptyState: true, Icon: true, Teleport: true } },
    })
    expect(userWrapper.find('[data-testid="stream-phases"]').exists()).toBe(false)
    userWrapper.unmount()
  })

  it('shows output TPS in the latency cell using total duration', () => {
    const row = { ...baseImageRow, image_count: 0, billing_mode: 'token', output_tokens: 1000, duration_ms: 20_000, first_token_ms: 10_000 }
    const wrapper = mount(UsageTable, {
      props: {
        data: [row, { ...row, request_id: 'no-duration', duration_ms: null }, { ...row, request_id: 'image', image_count: 1 }],
        loading: false,
        columns: [{ key: 'latency', label: 'Latency' }],
      },
      global: { stubs: { DataTable: DataTableStub, EmptyState: true, Icon: true, Teleport: true } },
    })
    expect(wrapper.findAll('[data-testid="output-tps"]').map(cell => cell.text())).toEqual(['50.0 tok/s', '—', '—'])
    expect(wrapper.text()).toContain('Output TPS')
  })

  beforeEach(() => {
    locale = 'en'
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue({
      x: 0,
      y: 0,
      top: 20,
      left: 20,
      right: 120,
      bottom: 40,
      width: 100,
      height: 20,
      toJSON: () => ({}),
    } as DOMRect)
  })

  it.each([
    ['en', 'Long context', 'Long-context pricing was applied. Input and output rates depend on the pricing tier, not a uniform multiplier.'],
    ['zh', '长上下文', '已应用长上下文计费。输入和输出费率取决于定价档位，并非统一倍率。'],
  ] as const)('marks only applied long-context billing with localized text in %s', (language, label, tooltip) => {
    locale = language
    const wrapper = mount(UsageTable, {
      props: {
        data: [
          {
            ...baseImageRow,
            request_id: 'req-long-context-enabled',
            long_context_billing_applied: true,
          },
          {
            ...baseImageRow,
            request_id: 'req-long-context-disabled',
            long_context_billing_applied: false,
          },
          {
            ...baseImageRow,
            request_id: 'req-long-context-absent',
          },
        ],
        loading: false,
        columns: [],
      },
      global: {
        stubs: {
          DataTable: DataTableStub,
          EmptyState: true,
          Icon: true,
          Teleport: true,
        },
      },
    })

    expect(wrapper.findAll('[data-testid="long-context-billing-marker"]')).toHaveLength(1)
    const marker = wrapper.get('[data-request-id="req-long-context-enabled"] [data-testid="long-context-billing-marker"]')
    expect(marker.text()).toBe(label)
    expect(marker.attributes('title')).toBe(tooltip)
    expect(wrapper.find('[data-request-id="req-long-context-disabled"] [data-testid="long-context-billing-marker"]').exists()).toBe(false)
    expect(wrapper.find('[data-request-id="req-long-context-absent"] [data-testid="long-context-billing-marker"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('x2')
  })

  it('keeps the request type badge and adds a separate badge only for native compaction rows', () => {
    const DataTableStreamStub = {
      props: ['data'],
      template: `
        <div>
          <div v-for="row in data" :key="row.request_id">
            <slot name="cell-stream" :row="row" />
          </div>
        </div>
      `,
    }
    const wrapper = mount(UsageTable, {
      props: {
        data: [
          {
            ...baseImageRow,
            request_id: 'req-compaction-stream',
            request_type: 'stream',
            stream: true,
            native_compaction_v2: true,
          },
          {
            ...baseImageRow,
            request_id: 'req-historical-sync',
            request_type: 'sync',
            stream: false,
            native_compaction_v2: false,
          },
        ],
        loading: false,
        columns: [],
      },
      global: {
        stubs: {
          DataTable: DataTableStreamStub,
          EmptyState: true,
          Icon: true,
          Teleport: true,
        },
      },
    })

    const requestBadges = wrapper.findAll('[data-testid="request-type-badge"]')
    expect(requestBadges).toHaveLength(2)
    expect(requestBadges[0].text()).toBe('Stream')
    expect(requestBadges[1].text()).toBe('Sync')
    expect(wrapper.findAll('[data-testid="native-compaction-badge"]')).toHaveLength(1)
    expect(wrapper.get('[data-testid="native-compaction-badge"]').text()).toBe('Compaction')
  })

  it.each([
    [0, '0.0x'],
    [0.5, '0.50x'],
    [undefined, '1.00x'],
  ])('shows the stored user rate %s in cost details', async (rate, expected) => {
    const wrapper = mount(UsageTable, {
      props: { data: [{ ...baseImageRow, rate_multiplier: rate }], loading: false, columns: [] },
      global: { stubs: { DataTable: DataTableStub, EmptyState: true, Icon: true, Teleport: true } },
    })
    const triggers = wrapper.findAll('.group.relative')
    await triggers[triggers.length - 1].trigger('mouseenter')
    const rateLabel = wrapper.get('.fixed').findAll('span').find(span => span.text() === 'Rate')!
    expect(rateLabel.element.parentElement?.textContent).toContain(expected)
    wrapper.unmount()
  })

  it('keeps the cost tooltip inside a narrow mobile viewport', async () => {
    const originalWidth = window.innerWidth
    const rectSpy = vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (this: HTMLElement) {
      // 浮层宽 260，触发图标贴在 375px 视口右侧
      if (this.classList.contains('fixed')) return { left: 0, top: 0, right: 260, bottom: 200, width: 260, height: 200 } as DOMRect
      return { left: 340, top: 100, right: 356, bottom: 116, width: 16, height: 16 } as DOMRect
    })
    Object.defineProperty(window, 'innerWidth', { configurable: true, value: 375 })
    const wrapper = mount(UsageTable, {
      props: { data: [{ ...baseImageRow, billing_mode: 'token', image_count: 0, input_cost: 0.01, input_tokens: 100 }], loading: false, columns: [] },
      global: { stubs: { DataTable: DataTableStub, EmptyState: true, Icon: true, Teleport: true } },
    })
    try {
      const triggers = wrapper.findAll('.group.relative')
      await triggers[triggers.length - 1].trigger('click')
      await nextTick()
      await nextTick()
      const style = wrapper.get('.fixed').attributes('style') ?? ''
      const left = Number(style.match(/left:\s*([\d.]+)px/)?.[1])
      const top = Number(style.match(/top:\s*([\d.]+)px/)?.[1])
      expect(left).toBe(340 - 8 - 260)
      expect(left + 260).toBeLessThanOrEqual(375)
      // 与图标垂直居中（108 - 100），再夹到视口上边距 8
      expect(top).toBe(8)
    } finally {
      wrapper.unmount()
      rectSpy.mockRestore()
      Object.defineProperty(window, 'innerWidth', { configurable: true, value: originalWidth })
    }
  })

  it('shows service tier and billing breakdown in cost tooltip', async () => {
    const row = {
      request_id: 'req-admin-1',
      actual_cost: 0.092883,
      total_cost: 0.092883,
      account_rate_multiplier: 1,
      rate_multiplier: 1,
      service_tier: 'priority',
      input_cost: 0.020285,
      output_cost: 0.00303,
      cache_creation_cost: 0,
      cache_read_cost: 0.069568,
      input_tokens: 4057,
      output_tokens: 101,
    }

    const wrapper = mount(UsageTable, {
      props: {
        data: [row],
        loading: false,
        columns: [],
      },
      global: {
        stubs: {
          DataTable: DataTableStub,
          EmptyState: true,
          Icon: true,
          Teleport: true,
        },
      },
    })

    const tooltipTriggers = wrapper.findAll('.group.relative')
    await tooltipTriggers[tooltipTriggers.length - 1].trigger('mouseenter')
    await nextTick()

    const text = wrapper.text()
    expect(text).toContain('Service tier')
    expect(text).toContain('Fast')
    expect(text).toContain('Rate')
    expect(text).toContain('1.00x')
    expect(text).toContain('Account rate')
    expect(text).toContain('User billed')
    expect(text).toContain('Account billed')
    expect(text).toContain('$0.092883')
    expect(text).toContain('$5.0000 / 1M tokens')
    expect(text).toContain('$30.0000 / 1M tokens')
    expect(text).toContain('$0.069568')
  })

  it.each(['token', 'image', 'per_request'])('keeps eight decimal places in %s cost details', async (billingMode) => {
    const row = {
      ...baseImageRow,
      billing_mode: billingMode,
      image_count: billingMode === 'image' ? 2 : 0,
      input_cost: 0.00000001,
      image_input_cost: 0.00000002,
      output_cost: 0.00000003,
      image_output_cost: 0.00000004,
      cache_creation_cost: 0.00000005,
      cache_read_cost: 0.00000006,
      total_cost: 0.00000022,
      actual_cost: 0.00000042,
      account_stats_cost: 0.00000012,
      account_rate_multiplier: 1.5,
    }
    const wrapper = mount(UsageTable, {
      props: { data: [row], loading: false, columns: [] },
      global: { stubs: { DataTable: DataTableStub, EmptyState: true, Icon: true, Teleport: true } },
    })
    const triggers = wrapper.findAll('.group.relative')
    await triggers[triggers.length - 1].trigger('mouseenter')
    const amounts = wrapper.get('.fixed').findAll('span').map(span => span.text())
    expect(amounts).toEqual(expect.arrayContaining([
      '$0.00000001', '$0.00000002', '$0.00000003', '$0.00000004',
      '$0.00000005', '$0.00000006', '$0.00000022', '$0.00000042', '$0.00000018',
    ]))
    if (billingMode === 'image') expect(amounts).toContain('$0.00000011')
    wrapper.unmount()
  })

  it('uses eight decimal places for missing cost values', async () => {
    const wrapper = mount(UsageTable, {
      props: {
        data: [{ ...baseImageRow, billing_mode: 'per_request', image_count: 0, total_cost: undefined, actual_cost: undefined }],
        loading: false,
        columns: [],
      },
      global: { stubs: { DataTable: DataTableStub, EmptyState: true, Icon: true, Teleport: true } },
    })
    const triggers = wrapper.findAll('.group.relative')
    await triggers[triggers.length - 1].trigger('mouseenter')
    const amounts = wrapper.get('.fixed').findAll('span').map(span => span.text()).filter(text => text.startsWith('$'))
    expect(amounts).toEqual(['$0.00000000', '$0.00000000', '$0.00000000', '$0.00000000'])
    wrapper.unmount()
  })

  it('shows requested and upstream models separately for admin rows', () => {
    const row = {
      request_id: 'req-admin-model-1',
      model: 'claude-sonnet-4',
      upstream_model: 'claude-sonnet-4-20250514',
      actual_cost: 0,
      total_cost: 0,
      account_rate_multiplier: 1,
      rate_multiplier: 1,
      input_cost: 0,
      output_cost: 0,
      cache_creation_cost: 0,
      cache_read_cost: 0,
      input_tokens: 0,
      output_tokens: 0,
    }

    const wrapper = mount(UsageTable, {
      props: {
        data: [row],
        loading: false,
        columns: [],
      },
      global: {
        stubs: {
          DataTable: DataTableStub,
          EmptyState: true,
          Icon: true,
          Teleport: true,
        },
      },
    })

    const text = wrapper.text()
    expect(text).toContain('claude-sonnet-4')
    expect(text).toContain('claude-sonnet-4-20250514')
  })

  it('shows a low-output compensation action and emits the selected row', async () => {
    const row = {
      request_id: 'req-low-output',
      model: 'gemini-2.5-pro',
      actual_cost: 0.09375,
      total_cost: 0.09375,
      compensated_cost: 0,
      net_actual_cost: 0.09375,
      account_rate_multiplier: 1,
      rate_multiplier: 1,
      input_cost: 0,
      output_cost: 0,
      cache_creation_cost: 0,
      cache_read_cost: 0,
      input_tokens: 66219,
      output_tokens: 10,
      compensation_eligible: true,
      compensation_eligibility: 'eligible',
    }

    const wrapper = mount(UsageTable, {
      props: {
        data: [row],
        loading: false,
        columns: [],
        showCompensationAction: true,
      },
      global: {
        stubs: {
          DataTable: DataTableStub,
          EmptyState: true,
          Icon: true,
          Teleport: true,
        },
      },
    })

    const button = wrapper.get('button[title="Applies to empty replies or responses with 10 output tokens or fewer"]')
    expect(button.text()).toBe('Claim low-output/empty response')

    await button.trigger('click')

    expect(wrapper.emitted('compensationClaim')?.[0]).toEqual([row])
  })


  it.each([
    ['shows', 'gpt-5.5-2026-01-01', true],
    ['hides', null, false],
  ])('%s the actual response model for user rows', (_label, responseModel, visible) => {
    const row = {
      request_id: 'req-user-model-1',
      model: 'gpt-5.5',
      response_model: responseModel,
      actual_cost: 0,
      total_cost: 0,
      rate_multiplier: 1,
      input_cost: 0,
      output_cost: 0,
      cache_creation_cost: 0,
      cache_read_cost: 0,
      input_tokens: 0,
      output_tokens: 0,
    }

    const wrapper = mount(UsageTable, {
      props: {
        data: [row],
        loading: false,
        columns: [],
        showAccountBilling: false,
      },
      global: {
        stubs: {
          DataTable: DataTableStub,
          EmptyState: true,
          Icon: true,
          Teleport: true,
        },
      },
    })

    const text = wrapper.text()
    expect(text).toContain('gpt-5.5')
    expect(text.includes('↳gpt-5.5-2026-01-01') || text.includes('↳ gpt-5.5-2026-01-01')).toBe(visible)
  })

  it('shows requested and forwarded reasoning effort separately when they differ', () => {
    const wrapper = mount(UsageTable, {
      props: {
        data: [{
          request_id: 'req-admin-effort-1',
          model: 'gpt-5.4',
          reasoning_effort: 'max',
          upstream_reasoning_effort: 'xhigh',
        }],
        loading: false,
        columns: [],
      },
      global: {
        stubs: {
          DataTable: DataTableStub,
          EmptyState: true,
          Icon: true,
          Teleport: true,
        },
      },
    })

    const text = wrapper.text()
    expect(text).toContain('Max')
    expect(text).toContain('XHigh')
    expect(text).toContain('↳')
  })

  it('shows a single reasoning effort when requested matches forwarded', () => {
    const wrapper = mount(UsageTable, {
      props: {
        data: [{
          request_id: 'req-admin-effort-2',
          model: 'gpt-5.6-sol',
          reasoning_effort: 'max',
        }],
        loading: false,
        columns: [],
      },
      global: {
        stubs: {
          DataTable: DataTableStub,
          EmptyState: true,
          Icon: true,
          Teleport: true,
        },
      },
    })

    const text = wrapper.text()
    expect(text).toContain('Max')
    expect(text).not.toContain('↳')
  })

  it('hides mapped reasoning effort for user rows that only have the requested value', () => {
    const wrapper = mount(UsageTable, {
      props: {
        data: [{
          request_id: 'req-user-effort-1',
          model: 'gpt-5.4',
          reasoning_effort: 'max',
        }],
        loading: false,
        columns: [],
      },
      global: {
        stubs: {
          DataTable: DataTableStub,
          EmptyState: true,
          Icon: true,
          Teleport: true,
        },
      },
    })

    expect(wrapper.text()).toContain('Max')
    expect(wrapper.text()).not.toContain('XHigh')
    expect(wrapper.text()).not.toContain('↳')
  })

	it.each([
		{
			name: 'possible version variant',
			responseModel: 'gpt-5.5-2026-08-01',
			expectedBadge: 'Possible version variant',
		},
		{
			name: 'different upstream model',
			responseModel: 'gpt-5.4',
			expectedBadge: 'Different model',
		},
	])('shows a compact upstream response audit marker for $name', ({ responseModel, expectedBadge }) => {
		const wrapper = mount(UsageTable, {
			props: {
				data: [{
					request_id: `req-${responseModel}`,
					model: 'gpt-5.6-sol',
					upstream_model: 'gpt-5.5',
					model_mapping_chain: 'gpt-5.6-sol→gpt-5.5',
					upstream_response_model: responseModel,
					upstream_model_mismatch: true,
				}],
				loading: false,
				columns: [],
			},
			global: {
				stubs: {
					DataTable: DataTableStub,
					EmptyState: true,
					Icon: true,
					Teleport: true,
				},
			},
		})

		const text = wrapper.text()
		expect(text).toContain('gpt-5.6-sol')
		expect(text).toContain('gpt-5.5')
		expect(text).toContain(responseModel)
		expect(text).toContain(expectedBadge)
	})

	it.each([
		{ sent: 'gemini-4-carbon-high', responseModel: 'gemini-4-carbon', expectedBadge: 'Possible version variant' },
		{ sent: 'gemini-4-neon-xhigh', responseModel: 'gemini-4-neon', expectedBadge: 'Possible version variant' },
		{ sent: 'gemini-4-neon-high', responseModel: 'gemini-4-neon-low', expectedBadge: 'Different model' },
		{ sent: 'gemini-4-carbon-high', responseModel: 'gemini-4-neon', expectedBadge: 'Different model' },
	])('classifies legacy Gemini tier audit rows $sent -> $responseModel', ({ sent, responseModel, expectedBadge }) => {
		const wrapper = mount(UsageTable, {
			props: {
				data: [{
					request_id: `req-${sent}-${responseModel}`,
					model: sent,
					upstream_model: sent,
					upstream_response_model: responseModel,
					upstream_model_mismatch: true,
				}],
				loading: false,
				columns: [],
			},
			global: {
				stubs: {
					DataTable: DataTableStub,
					EmptyState: true,
					Icon: true,
					Teleport: true,
				},
			},
		})

		const text = wrapper.text()
		expect(text).toContain(responseModel)
		expect(text).toContain(expectedBadge)
	})

  it.each([
    {
      name: 'defaulted row',
      row: {
        ...baseImageRow,
        request_id: 'req-admin-default-image',
        image_size: '2K',
        image_input_size: 'auto',
        image_output_size: null,
        image_size_source: 'default',
      },
      expected: ['2K', 'Default billing tier', 'auto', 'unknown'],
    },
    {
      name: 'output-sourced row',
      row: {
        ...baseImageRow,
        request_id: 'req-admin-output-image',
        image_size: '4K',
        image_input_size: '1024x1024',
        image_output_size: '3840x2160',
        image_size_source: 'output',
        image_size_breakdown: { '4K': 1 },
      },
      expected: ['4K', 'Upstream output', '1024x1024', '3840x2160', '4K x 1'],
    },
    {
      name: 'input-sourced row',
      row: {
        ...baseImageRow,
        request_id: 'req-admin-input-image',
        image_size: '1K',
        image_input_size: '1024x1024',
        image_output_size: null,
        image_size_source: 'input',
      },
      expected: ['1K', 'Request input', '1024x1024', 'unknown'],
    },
    {
      name: 'legacy unstandardized row',
      row: {
        ...baseImageRow,
        request_id: 'req-admin-legacy-unstandardized-image',
        image_size: '512x512',
        image_input_size: null,
        image_output_size: null,
        image_size_source: null,
      },
      expected: ['legacy unstandardized: 512x512', 'Legacy record', 'unknown'],
    },
  ])('shows image usage metadata for $name', async ({ row, expected }) => {
    const wrapper = mount(UsageTable, {
      props: {
        data: [row],
        loading: false,
        columns: [],
      },
      global: {
        stubs: {
          DataTable: DataTableStub,
          EmptyState: true,
          Icon: true,
          Teleport: true,
        },
      },
    })

    await wrapper.find('.group.relative').trigger('mouseenter')
    await nextTick()

    const text = wrapper.text()
    expect(text).toContain('Image count')
    expect(text).toContain('Billing size')
    expect(text).toContain('Size source')
    expect(text).toContain('Input size')
    expect(text).toContain('Output size')
    expect(text).toContain('Per-image price')
    expect(text).toContain('Image total price')
    for (const value of expected) {
      expect(text).toContain(value)
    }
  })

  it('displays historical image rows with missing billing_mode as image usage without a 2K fallback', async () => {
    const wrapper = mount(UsageTable, {
      props: {
        data: [
          {
            ...baseImageRow,
            request_id: 'req-admin-legacy-missing-image',
            billing_mode: null,
            image_size: null,
            image_input_size: null,
            image_output_size: null,
            image_size_source: null,
            image_size_breakdown: null,
          },
        ],
        loading: false,
        columns: [],
      },
      global: {
        stubs: {
          DataTable: DataTableStub,
          EmptyState: true,
          Icon: true,
          Teleport: true,
        },
      },
    })

    await wrapper.find('.group.relative').trigger('mouseenter')
    await nextTick()

    const text = wrapper.text()
    expect(text).toContain('Image')
    expect(text).toContain('Image count')
    expect(text).toContain('Per-image price')
    expect(text).toContain('not recorded')
    expect(text).not.toContain('(2K)')
  })
})

describe('admin UsageTable request ID column', () => {
  beforeEach(() => {
    appStoreMocks.showSuccess.mockReset()
    appStoreMocks.showError.mockReset()
  })

  it('renders and copies the request ID', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('navigator', { clipboard: { writeText } })

    const wrapper = mount(UsageTable, {
      props: {
        data: [{ ...baseImageRow, request_id: 'req-admin-visible-id' }],
        loading: false,
        columns: [{ key: 'request_id', label: 'Request ID' }],
      },
      global: {
        stubs: {
          DataTable: DataTableStub,
          EmptyState: true,
          Icon: true,
          Teleport: true,
        },
      },
    })

    expect(wrapper.text()).toContain('req-admin-visible-id')
    await wrapper.get('button[title="Copy to clipboard"]').trigger('click')

    expect(writeText).toHaveBeenCalledWith('req-admin-visible-id')
    expect(appStoreMocks.showSuccess).toHaveBeenCalledWith('Request ID copied')
  })

  it('renders and copies the upstream ID', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('navigator', { clipboard: { writeText } })

    const wrapper = mount(UsageTable, {
      props: {
        data: [{ ...baseImageRow, request_id: '', upstream_request_id: '20260903082826779695' }],
        loading: false,
        columns: [{ key: 'upstream_request_id', label: 'Upstream ID' }],
      },
      global: {
        stubs: {
          DataTable: DataTableStub,
          EmptyState: true,
          Icon: true,
          Teleport: true,
        },
      },
    })

    expect(wrapper.text()).toContain('20260903082826779695')
    const copyButtons = wrapper.findAll('button[title="Copy to clipboard"]')
    expect(copyButtons).toHaveLength(1)
    await copyButtons[0].trigger('click')

    expect(writeText).toHaveBeenCalledWith('20260903082826779695')
    expect(appStoreMocks.showSuccess).toHaveBeenCalledWith('Upstream ID copied')
  })
})

describe('admin UsageTable IP geolocation batch toolbar', () => {
  const DataTableStubWithIp = {
    props: ['data'],
    template: `
      <div>
        <div v-for="row in data" :key="row.request_id">
          <slot name="cell-ip_address" :row="row" />
        </div>
      </div>
    `,
  }

  beforeEach(() => {
    ipGeoMocks.getEntry.mockReset()
    ipGeoMocks.fetchOne.mockReset()
    ipGeoMocks.fetchBatch.mockReset()
    ipGeoMocks.getEntry.mockReturnValue({ status: 'idle' })
  })

  it('does not render the batch toolbar when the ip_address column is not visible', () => {
    const wrapper = mount(UsageTable, {
      props: {
        data: [{ request_id: 'r1', ip_address: '8.8.8.8' }],
        loading: false,
        columns: [],
      },
      global: { stubs: { DataTable: DataTableStubWithIp, EmptyState: true, Teleport: true } },
    })
    expect(wrapper.text()).not.toContain('usage.ipGeo.batchFetch')
  })

  it('renders the batch toolbar with a pending count when the ip_address column is visible', () => {
    const wrapper = mount(UsageTable, {
      props: {
        data: [
          { request_id: 'r1', ip_address: '8.8.8.8' },
          { request_id: 'r2', ip_address: '8.8.8.8' },
          { request_id: 'r3', ip_address: '1.1.1.1' },
        ],
        loading: false,
        columns: [{ key: 'ip_address', label: 'IP' }],
      },
      global: { stubs: { DataTable: DataTableStubWithIp, EmptyState: true, Teleport: true } },
    })
    expect(wrapper.text()).toContain('usage.ipGeo.pending')
    const button = wrapper.find('button')
    expect(button.exists()).toBe(true)
    expect((button.element as HTMLButtonElement).disabled).toBe(false)
  })

  it('keeps single-IP lookup working without the batch toolbar on user records', async () => {
    const wrapper = mount(UsageTable, {
      props: {
        data: [{ ...baseImageRow, ip_address: '192.0.2.1' }],
        columns: [{ key: 'ip_address', label: 'IP' }],
        passion: true, showIpGeoBatch: false,
      },
      global: { stubs: { DataTable: DataTableStubWithIp } },
    })
    expect(wrapper.findComponent(IpGeoBatchToolbar).exists()).toBe(false)
    await wrapper.getComponent(IpGeoCell).get('button').trigger('click')
    expect(ipGeoMocks.fetchOne).toHaveBeenCalledWith('192.0.2.1')
    expect(ipGeoMocks.fetchBatch).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('fetches deduplicated IPs from the current page when the batch button is clicked', async () => {
    ipGeoMocks.fetchBatch.mockResolvedValue(true)
    const wrapper = mount(UsageTable, {
      props: {
        data: [
          { request_id: 'r1', ip_address: '8.8.8.8' },
          { request_id: 'r2', ip_address: '8.8.8.8' },
          { request_id: 'r3', ip_address: '1.1.1.1' },
        ],
        loading: false,
        columns: [{ key: 'ip_address', label: 'IP' }],
      },
      global: { stubs: { DataTable: DataTableStubWithIp, EmptyState: true, Teleport: true } },
    })
    await wrapper.find('button').trigger('click')
    expect(ipGeoMocks.fetchBatch).toHaveBeenCalledWith(['8.8.8.8', '1.1.1.1'])
    expect(wrapper.emitted('ipGeoBatchFailed')).toBeUndefined()
  })

  it('emits ipGeoBatchFailed when the batch request reports a network-level failure', async () => {
    ipGeoMocks.fetchBatch.mockResolvedValue(false)
    const wrapper = mount(UsageTable, {
      props: {
        data: [{ request_id: 'r1', ip_address: '8.8.8.8' }],
        loading: false,
        columns: [{ key: 'ip_address', label: 'IP' }],
      },
      global: { stubs: { DataTable: DataTableStubWithIp, EmptyState: true, Teleport: true } },
    })
    await wrapper.find('button').trigger('click')
    expect(wrapper.emitted('ipGeoBatchFailed')).toHaveLength(1)
  })

  it('renders IpGeoCell content for ip_address cells', () => {
    ipGeoMocks.getEntry.mockReturnValue({ status: 'success', label: 'CN · Guangdong · Shenzhen', detail: {} })
    const wrapper = mount(UsageTable, {
      props: {
        data: [{ request_id: 'r1', ip_address: '121.35.47.43' }],
        loading: false,
        columns: [{ key: 'ip_address', label: 'IP' }],
      },
      global: { stubs: { DataTable: DataTableStubWithIp, EmptyState: true, Teleport: true } },
    })
    expect(wrapper.text()).toContain('121.35.47.43')
    expect(wrapper.text()).toContain('CN · Guangdong · Shenzhen')
  })

  it('reuses the Passion lookup controls when the table opts in', async () => {
    ipGeoMocks.fetchBatch.mockResolvedValue(false)
    const wrapper = mount(UsageTable, {
      props: {
        data: [{ request_id: 'r1', ip_address: '192.0.2.1' }],
        loading: false,
        columns: [{ key: 'ip_address', label: 'IP' }],
        passion: true,
      },
      global: { stubs: { DataTable: DataTableStubWithIp, EmptyState: true, Teleport: true } },
    })
    expect(wrapper.getComponent(IpGeoCell).props('passion')).toBe(true)
    const toolbar = wrapper.getComponent(IpGeoBatchToolbar)
    expect(toolbar.props('passion')).toBe(true)
    toolbar.vm.$emit('failed')
    expect(wrapper.emitted('ipGeoBatchFailed')).toHaveLength(1)
    wrapper.unmount()
  })
})

// A DataTable stub that also renders cell-user, so the deleted badge can be asserted.
const DataTableStubWithUser = {
  props: ['data'],
  template: `
    <div>
      <div v-for="row in data" :key="row.request_id">
        <slot name="cell-user" :row="row" />
        <slot name="cell-model" :row="row" :value="row.model" />
        <slot name="cell-reasoning_effort" :row="row" :value="row.reasoning_effort" />
        <slot name="cell-billing_mode" :row="row" />
        <slot name="cell-tokens" :row="row" />
        <slot name="cell-cost" :row="row" />
      </div>
    </div>
  `,
}

describe('admin UsageTable deleted-user badge', () => {
  it('renders deleted badge for a soft-deleted user row', () => {
    const row = {
      request_id: 'req-deleted-user-1',
      model: 'claude-3',
      user_id: 2,
      user: { id: 2, email: 'd@test.com', deleted_at: '2026-05-28T00:00:00Z' },
      actual_cost: 0,
      total_cost: 0,
      input_cost: 0,
      output_cost: 0,
      rate_multiplier: 1,
      input_tokens: 1,
      output_tokens: 1,
    }

    const wrapper = mount(UsageTable, {
      props: {
        data: [row],
        loading: false,
        columns: [{ key: 'user', label: 'User' }],
      },
      global: {
        stubs: {
          DataTable: DataTableStubWithUser,
          EmptyState: true,
          Icon: true,
          Teleport: true,
        },
      },
    })

    expect(wrapper.text()).toContain('Deleted')
    expect(wrapper.text()).toContain('d@test.com')
  })

  it('does NOT render deleted badge for an active user row', () => {
    const row = {
      request_id: 'req-active-user-1',
      model: 'claude-3',
      user_id: 3,
      user: { id: 3, email: 'active@test.com', deleted_at: null },
      actual_cost: 0,
      total_cost: 0,
      input_cost: 0,
      output_cost: 0,
      rate_multiplier: 1,
      input_tokens: 1,
      output_tokens: 1,
    }

    const wrapper = mount(UsageTable, {
      props: {
        data: [row],
        loading: false,
        columns: [{ key: 'user', label: 'User' }],
      },
      global: {
        stubs: {
          DataTable: DataTableStubWithUser,
          EmptyState: true,
          Icon: true,
          Teleport: true,
        },
      },
    })

    expect(wrapper.text()).not.toContain('Deleted')
    expect(wrapper.text()).toContain('active@test.com')
  })
})

describe('usage mobile cards', () => {
  it('shows all selected user fields inline without duplicating the header or exposing hidden fields', async () => {
    const originalMatchMedia = window.matchMedia
    const mediaSpy = vi.spyOn(window, 'matchMedia').mockImplementation(query => ({
      ...originalMatchMedia(query), matches: false,
    }))
    const fields = ['latency', 'billing_mode', 'reasoning_effort', 'endpoint', 'ip_address']
    const columns = ['model', 'api_key', 'stream', ...fields].map(key => ({ key, label: key }))
    const wrapper = mount(UsageTable, {
      props: {
        data: [{ ...baseImageRow, request_type: 'sync', inbound_endpoint: '/v1/chat/completions' }],
        compactMobile: true, passion: true, inlineMobileDetails: true, showUpstreamEndpoint: false, showUsageDiagnostics: false,
        columns,
      },
      global: { stubs: { EmptyState: true, Icon: true, Teleport: true } },
    })
    try {
      const summary = wrapper.get('[data-test="mobile-record-summary"]')
      expect(wrapper.find('details').exists()).toBe(false)
      expect(summary.findAll('[data-field]').map(item => item.attributes('data-field'))).toEqual(fields)
      expect(summary.get('[data-field="endpoint"]').text()).toContain('/v1/chat/completions')
      expect(summary.find('[data-field="latency"] [data-testid="output-tps"]').exists()).toBe(true)
      const mode = wrapper.get('[data-testid="request-type-badge"]')
      expect(mode.attributes('data-kind')).toBe('sync')
      expect(mode.find('.p-icon').exists()).toBe(true)
      await wrapper.setProps({ data: [{ ...baseImageRow, request_type: 'stream', inbound_endpoint: '/v1/chat/completions' }] })
      expect(wrapper.get('[data-testid="request-type-badge"]').attributes('data-kind')).toBe('stream')
      await wrapper.setProps({ columns: columns.filter(column => column.key !== 'endpoint') })
      expect(wrapper.text()).not.toContain('/v1/chat/completions')
      expect(wrapper.find('details').exists()).toBe(false)
    } finally {
      wrapper.unmount()
      mediaSpy.mockRestore()
    }
  })

  it.each([true, false])('keeps interrupted status and missing counts in mobile cards (admin=%s)', (admin) => {
    const originalMatchMedia = window.matchMedia
    const mediaSpy = vi.spyOn(window, 'matchMedia').mockImplementation(query => ({
      ...originalMatchMedia(query), matches: false,
    }))
    const wrapper = mount(UsageTable, {
      props: {
        data: [{ ...baseImageRow, image_count: 0, billing_mode: 'token', request_status: 'interrupted', input_tokens: 0, output_tokens: 0, input_tokens_known: false, output_tokens_known: false, user_id: 7, user: { email: 'long-user@example.com' }, model: 'a-very-long-model-name', ip_address: '240e:1234:5678:1234:5678:1234:5678:1234' } as any],
        compactMobile: true, showUsageDiagnostics: admin, showAccountBilling: admin,
        columns: ['user', 'model', 'stream', 'tokens', 'cost', 'latency', 'created_at', 'ip_address'].map(key => ({ key, label: key })),
      },
      global: { stubs: { EmptyState: true, Icon: true, Teleport: true } },
    })
    expect(wrapper.find('[data-test="mobile-record-title"]').exists()).toBe(true)
    expect(wrapper.get('[data-test="mobile-record-title"]').text()).toContain('long-user@example.com')
    expect(wrapper.get('[data-test="mobile-record-summary"]').find('[data-field="tokens"]').exists()).toBe(true)
    expect(wrapper.get('details').text()).toContain('240e:1234')
    expect(wrapper.get('[data-testid="usage-request-status"]').text()).toBe('Interrupted')
    expect(wrapper.get('[data-testid="input-token-count"]').text()).toBe('—')
    expect(wrapper.get('[data-testid="output-token-count"]').text()).toBe('—')
    wrapper.unmount()
    mediaSpy.mockRestore()
  })
})


describe('ordinary user billed token presentation', () => {
  const mountBilled = (row: object) => mount(UsageTable, {
    props: { data: [{ ...baseImageRow, image_count: 0, billing_mode: 'token', ...row }] as never[], columns: [], showAccountBilling: false, showUsageDiagnostics: false, showBilledTokens: true, compactMobile: true },
    global: { stubs: { DataTable: DataTableStub, EmptyState: true, Icon: true, Teleport: true } },
  })

  it('shows persisted charged counts even when measurement availability hides them', async () => {
    const wrapper = mountBilled({ input_tokens: 136, output_tokens: 71, input_tokens_known: false, output_tokens_known: false, input_tokens_source: 'unreported', output_tokens_source: 'unknown', input_cost: 0.001, output_cost: 0.002, actual_cost: 0.003 })
    expect(wrapper.get('[data-testid="input-token-count"]').text()).toBe('136')
    expect(wrapper.get('[data-testid="output-token-count"]').text()).toBe('71')
    expect(wrapper.get('[data-testid="input-token-count"]').attributes('title')).toBeUndefined()
    await wrapper.find('.group.relative').trigger('mouseenter')
    expect(wrapper.get('[data-testid="token-total"]').text()).toBe('207')
    expect(wrapper.text()).toContain('Billed Input Tokens')
    expect(wrapper.text()).toContain('Billed Output Tokens')
    expect(wrapper.text()).not.toContain('Estimated')
    expect(wrapper.text()).not.toContain('Usage not returned')
    expect(wrapper.get('[data-testid="usage-primary-charge"]').text()).toContain('0.003000')
    wrapper.unmount()
  })

  it('shows settled zero counts without hiding a separate cached charge', async () => {
    const wrapper = mountBilled({ input_tokens: 0, output_tokens: 0, input_tokens_known: false, output_tokens_known: false, input_tokens_source: 'unknown', output_tokens_source: 'unknown', cache_read_tokens: 500, cache_read_cost: 0.001, actual_cost: 0.001 })
    expect(wrapper.get('[data-testid="input-token-count"]').text()).toBe('0')
    expect(wrapper.get('[data-testid="output-token-count"]').text()).toBe('0')
    expect(wrapper.get('[data-testid="usage-primary-charge"]').text()).toContain('0.001000')
    await wrapper.find('.group.relative').trigger('mouseenter')
    expect(wrapper.get('[data-testid="token-total"]').text()).toBe('500')
    wrapper.unmount()
  })

  it('keeps per-request charges visible when settled token quantities are zero', () => {
    const wrapper = mountBilled({ billing_mode: 'per_request', input_tokens_known: false, output_tokens_known: false, actual_cost: 0.02 })
    expect(wrapper.get('[data-testid="input-token-count"]').text()).toBe('0')
    expect(wrapper.get('[data-testid="output-token-count"]').text()).toBe('0')
    expect(wrapper.get('[data-testid="usage-primary-charge"]').text()).toContain('0.020000')
    expect(wrapper.text()).toContain('Per request')
    wrapper.unmount()
  })

  it('keeps historical unsettled quantities pending instead of presenting a settled zero', async () => {
    const wrapper = mountBilled({ id: -42, billing_status: 'pending_review', input_tokens_known: false, output_tokens_known: false })
    expect(wrapper.get('[data-testid="input-token-count"]').text()).toBe('Pending review')
    expect(wrapper.get('[data-testid="output-token-count"]').text()).toBe('Pending review')
    await wrapper.find('.group.relative').trigger('mouseenter')
    expect(wrapper.get('[data-testid="token-total"]').text()).toBe('Pending review')
    wrapper.unmount()
  })

  it('does not fabricate zero for an invalid persisted quantity', async () => {
    const wrapper = mountBilled({ input_tokens: undefined, output_tokens: Number.NaN })
    expect(wrapper.get('[data-testid="input-token-count"]').text()).toBe('Billing quantity unavailable')
    expect(wrapper.get('[data-testid="output-token-count"]').text()).toBe('Billing quantity unavailable')
    await wrapper.find('.group.relative').trigger('mouseenter')
    expect(wrapper.get('[data-testid="token-total"]').text()).toBe('Billing quantity unavailable')
    wrapper.unmount()
  })
})

describe('usage token measurement sources', () => {
  const mountSources = (rows: object[], showAccountBilling = true) => mount(UsageTable, {
    props: { data: rows as never[], columns: [], showAccountBilling, showUsageDiagnostics: showAccountBilling, compactMobile: true },
    global: { stubs: { DataTable: DataTableStub, EmptyState: true, Icon: true, Teleport: true } },
  })

  it.each([true, false])('does not present missing zero counts as reported usage (admin=%s)', async (admin) => {
    const row = { ...baseImageRow, image_count: 0, billing_mode: 'token', input_tokens: 0, output_tokens: 0, input_tokens_known: false, output_tokens_known: false, input_tokens_source: admin ? 'estimated' : 'unknown', output_tokens_source: admin ? 'estimated' : 'unknown' }
    const wrapper = mountSources([row], admin)
    expect(wrapper.get('[data-testid="input-token-count"]').text()).toBe('—')
    expect(wrapper.get('[data-testid="output-token-count"]').text()).toBe('—')
    expect(wrapper.get('[data-testid="input-token-count"]').attributes('title')).toBe('Usage not returned')
    expect(wrapper.find('[data-testid="output-token-estimated"]').exists()).toBe(false)
    await wrapper.find('.group.relative').trigger('mouseenter')
    expect(wrapper.get('[data-testid="token-total"]').text()).toBe('—')
    if (!admin) expect(wrapper.text()).not.toContain('Estimated')
    wrapper.unmount()
  })

  it.each([true, false])('shows safe interruption, failure and empty status without invented success (admin=%s)', (admin) => {
    const rows = ['interrupted', 'failed', 'empty', 'completed', 'unknown'].map(request_status => ({ ...baseImageRow, request_id: request_status, request_status }))
    const wrapper = mountSources(rows, admin)
    for (const [status, text] of [['interrupted', 'Interrupted'], ['failed', 'Failed'], ['empty', 'Empty reply']]) {
      expect(wrapper.get(`[data-request-id="${status}"] [data-testid="usage-request-status"]`).text()).toBe(text)
    }
    for (const status of ['completed', 'unknown']) expect(wrapper.find(`[data-request-id="${status}"] [data-testid="usage-request-status"]`).exists()).toBe(false)
  })

  it.each([true, false])('makes net charge primary after a refund (admin=%s)', async (admin) => {
    const wrapper = mountSources([{ ...baseImageRow, actual_cost: 6, compensated_cost: 2.75, net_actual_cost: 3.25 }], admin)
    expect(wrapper.get('[data-testid="usage-primary-charge"]').text()).toContain('3.250000')
    expect(wrapper.get('[data-testid="usage-primary-charge"]').text()).not.toContain('6.000000')
    expect(wrapper.text()).toContain('Refunded $2.750000')
    expect(wrapper.text()).toContain('Net charge')
    await wrapper.find('.group.relative').trigger('mouseenter')
    expect(wrapper.get('[data-testid="usage-tooltip-net-charge"]').text()).toContain('3.25000000')
    wrapper.unmount()
  })

  it.each([true, false])('distinguishes unreported input from measured zero (admin=%s)', (admin) => {
    const row = { ...baseImageRow, image_count: 0, billing_mode: 'token', input_tokens: 0 }
    const wrapper = mountSources([
      { ...row, request_id: 'missing', input_tokens_source: 'unreported' },
      { ...row, request_id: 'zero', input_tokens_source: 'upstream' },
      { ...row, request_id: 'cached', input_tokens_source: 'upstream', cache_read_tokens: 21916 },
    ], admin)
    const missing = wrapper.get('[data-request-id="missing"] [data-testid="input-token-count"]')
    expect(missing.text()).toBe('—')
    expect(missing.attributes('title')).toBe('Usage not returned')
    expect(wrapper.get('[data-request-id="zero"] [data-testid="input-token-count"]').text()).toBe('0')
    expect(wrapper.get('[data-request-id="cached"] [data-testid="input-token-count"]').text()).toBe('0')
    expect(wrapper.get('[data-request-id="cached"]').text()).not.toContain('Not reported')
  })

  it.each([true, false])('shows a pending request in ordinary history without claiming zero cost (admin=%s)', async (admin) => {
    const row = { ...baseImageRow, id: -42, image_count: 0, billing_mode: 'token', billing_status: 'pending_review', billing_pending_reason: 'upstream_usage_missing', input_tokens: 0, output_tokens: 0, input_tokens_source: 'unreported', output_tokens_source: 'unreported', actual_cost: 0, total_cost: 0, compensation_eligible: true }
    const wrapper = mountSources([row], admin)
    expect(wrapper.get('[data-testid="input-token-count"]').text()).toBe('—')
    expect(wrapper.get('[data-testid="output-token-count"]').text()).toBe('—')
    expect(wrapper.get('[data-testid="usage-billing-pending"]').text()).toBe('Pending review')
    expect(wrapper.get('[data-testid="usage-billing-pending"]').attributes('title')).toContain('being checked')
    expect(wrapper.text()).not.toContain('$0.000000')
    expect(wrapper.find('[data-testid="usage-billing-pending"]').classes().join(' ')).not.toMatch(/red|rose/)
    await wrapper.find('.group.relative').trigger('mouseenter')
    expect(wrapper.get('[data-testid="token-total"]').text()).toBe('—')
    expect(wrapper.text()).not.toContain('$0.000000')
    wrapper.unmount()
  })

  it.each([true, false])('explains a pending original input count (admin=%s)', (admin) => {
    const row = { ...baseImageRow, image_count: 0, billing_mode: 'token', billing_status: 'pending_review', billing_pending_reason: 'customer_input_unavailable', input_tokens: 0, input_tokens_source: 'unreported' }
    const wrapper = mountSources([row], admin)
    expect(wrapper.get('[data-testid="usage-billing-pending"]').attributes('title')).toContain('original request input')
    expect(wrapper.get('[data-testid="input-token-count"]').attributes('title')).toContain('original request input')
    wrapper.unmount()
  })

  it('marks a delivered output estimate and keeps the numeric count', async () => {
    const wrapper = mountSources([{ ...baseImageRow, image_count: 0, billing_mode: 'token', input_tokens_source: 'unreported', output_tokens_source: 'estimated', output_tokens: 5071 }])
    expect(wrapper.get('[data-testid="output-token-count"]').text()).toContain('5,071')
    expect(wrapper.get('[data-testid="output-token-estimated"]').text()).toBe('Estimated')
    expect(wrapper.get('[data-testid="output-token-estimated"]').attributes('title')).toContain('including reasoning')
    await wrapper.find('.group.relative').trigger('mouseenter')
    expect(wrapper.text()).toContain('Input usage was not reported; no input charge.')
    expect(wrapper.text()).toContain('Estimated from received response content, including reasoning; not the upstream bill.')
    expect(wrapper.text()).toContain('Recorded token subtotal')
  })


  it('keeps historical counts but hides internal provenance from ordinary users, including tooltip and title', async () => {
    const wrapper = mountSources([{ ...baseImageRow, image_count: 0, billing_mode: 'token', input_tokens: 21916, input_tokens_source: 'upstream', output_tokens_source: 'estimated', output_tokens: 5071 }], false)
    expect(wrapper.get('[data-testid="output-token-count"]').text()).toContain('5,071')
    expect(wrapper.find('[data-testid="output-token-estimated"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="input-token-count"]').attributes('title')).toBeUndefined()
    expect(wrapper.get('[data-testid="output-token-count"]').attributes('title')).toBeUndefined()
    await wrapper.find('.group.relative').trigger('mouseenter')
    expect(wrapper.text()).not.toContain('Estimated')
    expect(wrapper.text()).not.toContain('including reasoning')
    expect(wrapper.text()).not.toContain('Upstream report')
    expect(wrapper.text()).not.toContain('Input usage source')
    expect(wrapper.text()).not.toContain('Output usage source')
    wrapper.unmount()
  })

  it('keeps legacy values without claiming upstream measurement', () => {
    const wrapper = mountSources([{ ...baseImageRow, image_count: 0, billing_mode: 'token', input_tokens: 21916, output_tokens: 4055 }])
    const input = wrapper.get('[data-testid="input-token-count"]')
    expect(input.text()).toBe('21,916')
    expect(input.attributes('title')).toBe('The source was not recorded; the stored count is shown.')
    expect(wrapper.find('[data-testid="output-token-estimated"]').exists()).toBe(false)
  })
})

describe('admin UsageTable username column', () => {
  const DataTableStubWithUsername = {
    props: ['data'],
    template: `
      <div>
        <div v-for="row in data" :key="row.request_id" :data-request-id="row.request_id">
          <slot name="cell-username" :row="row" />
        </div>
      </div>
    `,
  }

  it('renders trimmed username when present and falls back to "-" when empty or missing', () => {
    const wrapper = mount(UsageTable, {
      props: {
        data: [
          { ...baseImageRow, request_id: 'req-with-username', user_id: 1, user: { id: 1, email: 'alice@test.com', username: '  Alice  ' } },
          { ...baseImageRow, request_id: 'req-empty-username', user_id: 2, user: { id: 2, email: 'bob@test.com', username: '   ' } },
          { ...baseImageRow, request_id: 'req-no-user', user_id: 3 },
        ],
        loading: false,
        columns: [{ key: 'username', label: 'Username' }],
      },
      global: {
        stubs: {
          DataTable: DataTableStubWithUsername,
          EmptyState: true,
          Icon: true,
          Teleport: true,
        },
      },
    })

    expect(wrapper.get('[data-request-id="req-with-username"]').text()).toBe('Alice')
    expect(wrapper.get('[data-request-id="req-empty-username"]').text()).toBe('-')
    expect(wrapper.get('[data-request-id="req-no-user"]').text()).toBe('-')
  })
})
