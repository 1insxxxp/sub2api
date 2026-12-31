import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  BUILTIN_PLATFORM_CATALOG,
  resetPlatformCatalog,
  setPlatformCatalog,
} from '@/constants/platformCatalog'

const {
  createAccountMock,
  probeUpstreamBillingMock,
  previewUpstreamGroup,
  syncUpstreamModelsMock,
  showWarningMock,
  importCodexSessionMock,
  createOpenAICodexPATMock,
  authIsSimpleMode,
  geminiCapabilitiesMock,
  geminiGenerateAuthUrlMock,
} = vi.hoisted(() => ({
  createAccountMock: vi.fn(),
  probeUpstreamBillingMock: vi.fn(),
  previewUpstreamGroup: vi.fn(),
  syncUpstreamModelsMock: vi.fn(),
  showWarningMock: vi.fn(),
  importCodexSessionMock: vi.fn(),
  createOpenAICodexPATMock: vi.fn(),
  authIsSimpleMode: { value: true },
  geminiCapabilitiesMock: vi.fn(),
  geminiGenerateAuthUrlMock: vi.fn(),
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showError: vi.fn(),
    showSuccess: vi.fn(),
    showWarning: showWarningMock,
  }),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({
    get isSimpleMode() {
      return authIsSimpleMode.value
    },
  }),
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    accounts: {
      create: createAccountMock,
      probeUpstreamBilling: probeUpstreamBillingMock,
      previewUpstreamGroup,
      syncUpstreamModels: syncUpstreamModelsMock,
      checkMixedChannelRisk: vi.fn().mockResolvedValue({ has_risk: false }),
      importCodexSession: importCodexSessionMock,
      createOpenAICodexPAT: createOpenAICodexPATMock,
    },
    antigravity: {
      refreshAntigravityToken: vi.fn().mockResolvedValue({ access_token: 'test-access-token' }),
    },
    gemini: {
      getCapabilities: geminiCapabilitiesMock,
      generateAuthUrl: geminiGenerateAuthUrlMock,
    },
    settings: {
      getWebSearchEmulationConfig: vi.fn().mockResolvedValue({ enabled: false, providers: [] }),
      getSettings: vi.fn().mockResolvedValue({}),
    },
    tlsFingerprintProfiles: {
      list: vi.fn().mockResolvedValue([]),
    },
  },
}))

vi.mock('@/api/admin/accounts', () => ({
  getAntigravityDefaultModelMapping: vi.fn().mockResolvedValue([]),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

import CreateAccountModal from '../CreateAccountModal.vue'
import ModelMappingRow from '../ModelMappingRow.vue'
import { PSelect } from '@/components/passion'

const BaseDialogStub = defineComponent({
  name: 'BaseDialog',
  props: { show: { type: Boolean, default: false } },
  template: '<div v-if="show"><slot /><slot name="footer" /></div>',
})

const OAuthAuthorizationFlowStub = defineComponent({
  name: 'OAuthAuthorizationFlow',
  props: {
    showManualOption: Boolean,
    showCodexSessionImportOption: Boolean,
    showAgentIdentityOption: Boolean,
    showCodexPatOption: Boolean,
    initialInputMethod: String,
  },
  data: () => ({ inputMethod: 'manual' }),
  emits: ['import-codex-session', 'import-codex-pat', 'validate-refresh-token', 'generate-url'],
  template: `
    <div>
      <button data-testid="import-codex-session" @click="$emit('import-codex-session', 'session-json')">session</button>
      <button data-testid="import-codex-pat" @click="$emit('import-codex-pat', 'pat-token')">pat</button>
      <button data-testid="generate-oauth-url" @click="$emit('generate-url')">authorize</button>
    </div>
  `,
})

const GroupSelectorStub = defineComponent({
  name: 'GroupSelector',
  props: {
    modelValue: {
      type: Array,
      default: () => [],
    },
  },
  emits: ['update:modelValue'],
  template: `
    <button
      type="button"
      data-testid="select-pricing-groups"
      @click="$emit('update:modelValue', [1, 2])"
    >
      groups
    </button>
  `,
})

const ModelWhitelistSelectorStub = defineComponent({
  name: 'ModelWhitelistSelector',
  props: {
    modelValue: {
      type: Array,
      default: () => [],
    },
    platform: String,
    syncCredentials: Object,
  },
  emits: ['update:modelValue', 'upstream-synced'],
  template: `<button
    type="button"
    data-testid="model-whitelist-selector"
    @click="$emit('update:modelValue', ['public-glm']); $emit('upstream-synced')"
  >models</button>`,
})

function mountModal(groups: any[] = []) {
  return mount(CreateAccountModal, {
    props: { show: true, proxies: [], groups },
    global: {
      stubs: {
        BaseDialog: BaseDialogStub,
        OAuthAuthorizationFlow: OAuthAuthorizationFlowStub,
        ConfirmDialog: true,
        Select: true,
        Icon: true,
        PlatformIcon: true,
        ProxySelector: true,
        ProxyAdBanner: true,
        GroupSelector: GroupSelectorStub,
        ModelWhitelistSelector: ModelWhitelistSelectorStub,
        QuotaLimitCard: true,
      },
    },
  })
}

describe('advanced shared account fields', () => {
  it('keeps Zhipu team drafts when switching modes and trims them only on submit', async () => {
    createAccountMock.mockReset().mockResolvedValue({ id: 42 })
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Zhipu GLM')
    await selectControlByText(wrapper, 'admin.accounts.cnProviders.accountMode.coding')
    await wrapper.get('[data-testid="zhipu-organization"]').setValue('  org-fixture  ')
    await wrapper.get('[data-testid="zhipu-project"]').setValue('  proj-fixture  ')
    await selectControlByText(wrapper, 'admin.accounts.cnProviders.accountMode.payg')
    expect(wrapper.find('[data-testid="zhipu-organization"]').exists()).toBe(false)
    await selectControlByText(wrapper, 'admin.accounts.cnProviders.accountMode.coding')
    expect(wrapper.get<HTMLInputElement>('[data-testid="zhipu-organization"]').element.value).toBe('  org-fixture  ')
    await wrapper.get('[data-tour="account-form-name"]').setValue('Team fixture')
    await wrapper.get('input[type="password"]').setValue('synthetic-secret')
    await wrapper.get('#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock.mock.calls[0]?.[0]?.credentials).toMatchObject({ zhipu_organization: 'org-fixture', zhipu_project: 'proj-fixture' })
    wrapper.unmount()
  })

  it('preserves scheduling numbers and optional load factor in the create payload', async () => {
    createAccountMock.mockReset().mockResolvedValue({ id: 42 })
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')
    await wrapper.get('[data-tour="account-form-name"]').setValue('Scheduling fixture')
    await wrapper.get('input[type="password"]').setValue('synthetic-secret')
    await wrapper.get('[data-testid="account-concurrency"]').setValue('0')
    await wrapper.get('[data-testid="account-load-factor"]').setValue('4')
    await wrapper.get('[data-testid="account-priority"]').setValue('7')
    await wrapper.get('[data-testid="account-rate-multiplier"]').setValue('0.125')
    await wrapper.get('#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock.mock.calls[0]?.[0]).toMatchObject({ concurrency: 1, load_factor: 4, priority: 7, rate_multiplier: 0.125 })
    wrapper.unmount()
  })

  it.each([0, 4])('keeps a pool retry count of %i in the API-key creation payload', async (retryCount) => {
    createAccountMock.mockReset().mockResolvedValue({ id: 42 })
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')
    await wrapper.get('[data-tour="account-form-name"]').setValue('Pool fixture')
    await wrapper.get('input[type="password"]').setValue('synthetic-secret')
    await wrapper.get('[data-testid="pool-mode-toggle"]').trigger('click')
    await wrapper.get('[data-testid="pool-mode-retry-count"]').setValue(String(retryCount))
    await wrapper.get('[data-testid="pool-mode-retry-status-codes"]').setValue('401, 503')
    await wrapper.get('#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock.mock.calls[0]?.[0]?.credentials).toMatchObject({ pool_mode: true, pool_mode_retry_count: retryCount, pool_mode_retry_status_codes: [401, 503] })
    wrapper.unmount()
  })
})

describe('specialized model editor fields', () => {
  it('uses shared Antigravity mapping rows with immediate field-specific validation', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Antigravity')
    await flushPromises()
    const add = wrapper.findAll('button').find(button => button.text().trim() === 'admin.accounts.addMapping')
    expect(add).toBeDefined()
    await add!.trigger('click')
    const row = wrapper.findAllComponents(ModelMappingRow).at(-1)!
    expect(row).toBeDefined()
    await row.findAll('input')[0].setValue('invalid*middle')
    await row.findAll('input')[1].setValue('target*')
    expect(row.props('fromError')).toBe('admin.accounts.wildcardOnlyAtEnd')
    expect(row.props('toError')).toBe('admin.accounts.targetNoWildcard')
    await row.findAll('input')[0].setValue('valid*')
    await row.findAll('input')[1].setValue('target')
    expect(row.findAll('[role="alert"]')).toHaveLength(0)
    wrapper.unmount()
  })

  it('uses the public Compact selector and preserves separate compact mapping submission', async () => {
    createAccountMock.mockClear()
    createAccountMock.mockResolvedValue({ id: 42 })
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')
    await wrapper.get('[data-tour="account-form-name"]').setValue('Compact fixture')
    await wrapper.get('input[type="password"]').setValue('synthetic-secret')
    const region = wrapper.get('[data-testid="create-compact-settings"]')
    const select = region.getComponent(PSelect)
    expect(select.props('label')).toBe('admin.accounts.openai.compactMode')
    select.vm.$emit('update:modelValue', 'force_off')
    await region.get('button[data-testid="compact-mapping-add"]').trigger('click')
    const row = region.getComponent(ModelMappingRow)
    await row.findAll('input')[0].setValue('gpt-client')
    await row.findAll('input')[1].setValue('gpt-compact')
    await wrapper.get('#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock.mock.calls[0]?.[0]).toMatchObject({
      extra: { openai_compact_mode: 'force_off' },
      credentials: { compact_model_mapping: { 'gpt-client': 'gpt-compact' } },
    })
    wrapper.unmount()
  })
})

async function selectControlByText(wrapper: ReturnType<typeof mountModal>, text: string) {
  const radio = wrapper.findAll('label').find(candidate =>
    candidate.find('input[type="radio"]').exists() && candidate.text().includes(text))
  if (radio) {
    await radio.get('input[type="radio"]').setValue(true)
    return
  }
  const button = wrapper.findAll('button').find((candidate) => candidate.text().includes(text))
  expect(button).toBeDefined()
  await button?.trigger('click')
}

async function selectPlatform(wrapper: ReturnType<typeof mountModal>, label: string) {
  const field = wrapper.get('[data-tour="account-form-platform"]')
  await field.get('[role="combobox"]').setValue(label)
  const option = field.findAll('[role="option"]').find(candidate => candidate.text().trim() === label)
  expect(option).toBeDefined()
  await option!.trigger('click')
}

async function submitApiKeyAccount(
  platform: 'openai' | 'anthropic',
  enableLongContextBilling = false,
  disableUpstreamBillingProbe = false
) {
  const wrapper = mountModal()
  if (platform === 'openai') await selectPlatform(wrapper, 'OpenAI')
  else await selectControlByText(wrapper, 'admin.accounts.claudeConsole')
  if (platform === 'openai') {
    await selectControlByText(wrapper, 'API Key')
  }
  await wrapper.get('form#create-account-form input[type="text"]').setValue(`${platform} account`)
  await wrapper.get('form#create-account-form input[type="password"]').setValue('test-api-key')
  if (enableLongContextBilling) {
    await wrapper.get('[data-testid="openai-long-context-billing-toggle"]').trigger('click')
  }
  if (disableUpstreamBillingProbe) {
    await wrapper.get('[data-testid="upstream-billing-auto-probe"]').trigger('click')
  }
  await wrapper.get('form#create-account-form').trigger('submit.prevent')
  await flushPromises()
  return wrapper
}

async function configureContinuationRule(wrapper: ReturnType<typeof mountModal>, model = 'long-text') {
  await wrapper.get('[data-testid="anti-truncation-account-enabled"]').setValue(true)
  await wrapper.get('[data-testid="anti-truncation-add-rule"]').trigger('click')
  await wrapper.get('[data-testid="anti-truncation-model-0"]').setValue(model)
}

async function openCodexImportStep(toggleClicks = 0, continuation = false) {
  const wrapper = mountModal()
  await selectPlatform(wrapper, 'OpenAI')
  for (let click = 0; click < toggleClicks; click += 1) {
    await wrapper.get('[data-testid="openai-long-context-billing-toggle"]').trigger('click')
  }
  if (continuation) await configureContinuationRule(wrapper)
  await wrapper.get('form#create-account-form input[type="text"]').setValue('Codex import')
  await wrapper.get('form#create-account-form').trigger('submit.prevent')
  return wrapper
}

describe('CreateAccountModal API credential controls', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    createAccountMock.mockResolvedValue({ id: 1 })
    probeUpstreamBillingMock.mockResolvedValue({})
  })

  it('links the shared endpoint and required secret fields to their labels and hints', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')
    const fields = wrapper.get('[data-testid="create-api-credentials"]')
    const endpoint = fields.get<HTMLInputElement>('input[type="text"]')
    const secret = fields.get<HTMLInputElement>('input[type="password"]')
    for (const input of [endpoint, secret]) {
      expect(input.element.parentElement?.classList.contains('p-input')).toBe(true)
      expect(input.attributes('id')).toBeTruthy()
      expect(fields.find(`label[for="${input.attributes('id')}"]`).exists()).toBe(true)
    }
    expect(secret.attributes('required')).toBeDefined()
    expect(secret.element.value).toBe('')
    expect(createAccountMock).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('groups all adaptive endpoints with individually named shared controls', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Kimi')
    const endpoints = wrapper.get('[data-testid="create-api-endpoints"]')
    expect(endpoints.element.tagName).toBe('FIELDSET')
    expect(endpoints.get('legend').text()).toBe('admin.accounts.cnProviders.apiProtocol.endpoints')
    for (const input of endpoints.findAll('input')) {
      expect(input.element.parentElement?.classList.contains('p-input')).toBe(true)
      expect(endpoints.find(`label[for="${input.attributes('id')}"]`).exists()).toBe(true)
    }
    expect(endpoints.findAll('input').length).toBeGreaterThan(1)
    wrapper.unmount()
  })

  it('selects the image protocol with the shared radio group without losing credentials', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')
    const secret = wrapper.get('form#create-account-form input[type="password"]')
    await secret.setValue('fixture-key')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('Image fixture')
    const group = wrapper.get('[data-testid="create-openai-image-protocol"]')
    expect(group.attributes('role')).toBe('radiogroup')
    await group.get('input[value="novelai"]').setValue(true)
    expect((secret.element as HTMLInputElement).value).toBe('fixture-key')
    expect(createAccountMock).not.toHaveBeenCalled()
    await wrapper.get('[data-testid="upstream-billing-auto-probe"]').trigger('click')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock.mock.calls[0]?.[0]?.credentials?.image_protocol).toBe('novelai')
    wrapper.unmount()
  })
})

describe('CreateAccountModal Antigravity credentials', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    createAccountMock.mockResolvedValue({ id: 42, platform: 'antigravity', type: 'apikey' })
    probeUpstreamBillingMock.mockResolvedValue({})
  })

  it('uses a named neutral radio group and linked optional project field', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Antigravity')
    const group = wrapper.get('[data-testid="antigravity-account-type"]')
    expect(group.attributes('role')).toBe('radiogroup')
    expect(group.get('legend').text()).toBe('admin.accounts.accountType')
    expect(group.findAll('input[type="radio"]').map(input => input.attributes('value'))).toEqual(['oauth', 'upstream'])
    const project = wrapper.get('[data-testid="antigravity-project-id-input"]')
    expect(project.element.parentElement?.classList.contains('p-input')).toBe(true)
    expect(wrapper.get(`label[for="${project.attributes('id')}"]`).text()).toBe('admin.accounts.antigravityProjectIdLabel')
    expect(wrapper.get(`#${project.attributes('aria-describedby')}`).text()).toBe('admin.accounts.antigravityProjectIdHint')
    expect(project.attributes('required')).toBeUndefined()
    wrapper.unmount()
  })

  it('retains independent credential drafts across type changes and preserves the create payload', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Antigravity')
    await wrapper.get('[data-tour="account-form-name"]').setValue('Cloud fixture')
    await wrapper.get('[data-testid="antigravity-project-id-input"]').setValue('  project-draft  ')
    await selectControlByText(wrapper, 'admin.accounts.types.antigravityApikey')
    const fields = wrapper.get('[data-testid="antigravity-credentials"]')
    const base = fields.get('[data-testid="antigravity-upstream-base-url"]')
    const key = fields.get('[data-testid="antigravity-upstream-api-key"]')
    for (const input of [base, key]) {
      expect(input.attributes('required')).toBeDefined()
      expect(input.element.parentElement?.classList.contains('p-input')).toBe(true)
      expect(fields.find(`label[for="${input.attributes('id')}"]`).exists()).toBe(true)
    }
    expect(key.attributes('type')).toBe('password')
    expect(key.attributes('autocomplete')).toBe('new-password')
    await base.setValue('  https://relay.invalid/custom  ')
    await key.setValue('  synthetic-secret  ')
    await selectControlByText(wrapper, 'admin.accounts.types.antigravityOauth')
    expect((wrapper.get('[data-testid="antigravity-project-id-input"]').element as HTMLInputElement).value).toBe('  project-draft  ')
    await selectControlByText(wrapper, 'admin.accounts.types.antigravityApikey')
    expect((wrapper.get('[data-testid="antigravity-upstream-base-url"]').element as HTMLInputElement).value).toBe('  https://relay.invalid/custom  ')
    expect((wrapper.get('[data-testid="antigravity-upstream-api-key"]').element as HTMLInputElement).value).toBe('  synthetic-secret  ')
    expect(createAccountMock).not.toHaveBeenCalled()
    const probe = wrapper.get('[data-testid="upstream-billing-auto-probe-antigravity"]')
    expect(probe.attributes('aria-checked')).toBe('true')
    expect(wrapper.get(`#${probe.attributes('aria-describedby')}`).text()).toBe('admin.accounts.upstreamBilling.autoProbeHint')
    await probe.trigger('click')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock.mock.calls[0]?.[0]).toMatchObject({
      platform: 'antigravity', type: 'apikey', upstream_billing_probe_enabled: false,
      credentials: { base_url: 'https://relay.invalid/custom', api_key: 'synthetic-secret' },
    })
    expect(createAccountMock.mock.calls[0]?.[0]?.credentials).not.toHaveProperty('antigravity_project_id')
    wrapper.unmount()
  })
})

describe('CreateAccountModal Gemini OAuth controls', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    geminiCapabilitiesMock.mockResolvedValue({ ai_studio_oauth_enabled: false, required_redirect_uris: [] })
    geminiGenerateAuthUrlMock.mockResolvedValue({ auth_url: 'https://example.invalid/oauth', session_id: 'fixture', state: 'fixture' })
  })

  async function openGemini() {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Gemini')
    await flushPromises()
    return wrapper
  }

  async function chooseTier(wrapper: ReturnType<typeof mountModal>, value: string) {
    const field = wrapper.get('[data-testid="gemini-oauth-tier"]')
    await field.get('[role="combobox"]').trigger('click')
    const option = field.findAll('[role="option"]').find(item => item.text().includes(value))
    expect(option).toBeDefined()
    await option!.trigger('click')
  }

  it('uses a named radio group and neutral tier selector with the original default', async () => {
    const wrapper = await openGemini()
    const group = wrapper.get('[data-testid="gemini-oauth-type"]')
    expect(group.attributes('role')).toBe('radiogroup')
    expect(group.get('legend').text()).toBe('admin.accounts.oauth.gemini.oauthTypeLabel')
    expect(group.findAll('input[type="radio"]').map(input => input.attributes('value'))).toEqual(['google_one', 'code_assist'])
    expect(group.get('input:checked').attributes('value')).toBe('google_one')
    expect(group.findAll('input[tabindex="0"]')).toHaveLength(1)
    expect(group.findAll('label a')).toHaveLength(0)
    expect(wrapper.get('[data-testid="gemini-gcp-project-link"]').attributes('href')).toContain('console.cloud.google.com')
    const tiers = wrapper.get('[data-testid="gemini-oauth-tier"]')
    expect(tiers.get('[role="combobox"]').text()).toContain('admin.accounts.gemini.tier.googleOne.free')
    expect(tiers.get('label').attributes('for')).toBe(tiers.get('[role="combobox"]').attributes('id'))
    expect(tiers.get('[role="combobox"]').attributes('aria-describedby')).toBe(tiers.get('.p-help').attributes('id'))
    expect(tiers.find('select').exists()).toBe(false)
    expect(createAccountMock).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('falls back to Code Assist when capabilities no longer allow the selected custom OAuth client', async () => {
    geminiCapabilitiesMock.mockResolvedValue({ ai_studio_oauth_enabled: true, required_redirect_uris: [] })
    const wrapper = await openGemini()
    await wrapper.get('[data-testid="gemini-oauth-advanced"]').trigger('click')
    await wrapper.get('input[type="radio"][value="ai_studio"]').setValue(true)
    await chooseTier(wrapper, 'aiStudio.paid')
    geminiCapabilitiesMock.mockResolvedValue({ ai_studio_oauth_enabled: false, required_redirect_uris: [] })
    await selectControlByText(wrapper, 'admin.accounts.gemini.accountType.apiKeyTitle')
    await selectControlByText(wrapper, 'admin.accounts.gemini.accountType.oauthTitle')
    await flushPromises()
    expect(wrapper.get('[data-testid="gemini-oauth-type"] input:checked').attributes('value')).toBe('code_assist')
    expect(wrapper.get('[data-testid="gemini-oauth-type"] input[value="ai_studio"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-testid="gemini-oauth-tier"] [role="combobox"]').text()).toContain('gcp.standard')
    expect(createAccountMock).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('shows the unavailable custom OAuth reason without relying on hover', async () => {
    const wrapper = await openGemini()
    const toggle = wrapper.get('[data-testid="gemini-oauth-advanced"]')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(wrapper.get(`[id="${toggle.attributes('aria-controls')}"]`).exists()).toBe(true)
    const advanced = wrapper.get('input[type="radio"][value="ai_studio"]')
    expect(advanced.attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-testid="gemini-oauth-unavailable"]').text()).toContain('admin.accounts.oauth.gemini.aiStudioNotConfiguredTip')
    expect(wrapper.get('[data-testid="gemini-oauth-type"] input:checked').attributes('value')).toBe('google_one')
    expect(geminiGenerateAuthUrlMock).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('preserves independent tiers and sends the selected OAuth type and tier to authorization', async () => {
    geminiCapabilitiesMock.mockResolvedValue({ ai_studio_oauth_enabled: true, required_redirect_uris: [] })
    const wrapper = await openGemini()
    await chooseTier(wrapper, 'googleOne.ultra')
    await wrapper.get('input[type="radio"][value="code_assist"]').setValue(true)
    await chooseTier(wrapper, 'gcp.enterprise')
    await wrapper.get('[data-testid="gemini-oauth-advanced"]').trigger('click')
    await wrapper.get('input[type="radio"][value="ai_studio"]').setValue(true)
    await chooseTier(wrapper, 'aiStudio.paid')
    await wrapper.get('input[type="radio"][value="google_one"]').setValue(true)
    expect(wrapper.get('[data-testid="gemini-oauth-tier"] [role="combobox"]').text()).toContain('googleOne.ultra')
    await wrapper.get('input[type="radio"][value="code_assist"]').setValue(true)
    expect(wrapper.get('[data-testid="gemini-oauth-tier"] [role="combobox"]').text()).toContain('gcp.enterprise')
    await wrapper.get('input[type="radio"][value="ai_studio"]').setValue(true)
    expect(wrapper.get('[data-testid="gemini-oauth-tier"] [role="combobox"]').text()).toContain('aiStudio.paid')
    await wrapper.get('[data-tour="account-form-name"]').setValue('Gemini OAuth fixture')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await wrapper.get('[data-testid="generate-oauth-url"]').trigger('click')
    await flushPromises()
    expect(geminiGenerateAuthUrlMock).toHaveBeenCalledWith({ oauth_type: 'ai_studio', tier_id: 'aistudio_paid' })
    expect(createAccountMock).not.toHaveBeenCalled()
    wrapper.unmount()
  })
})

describe('CreateAccountModal account choice controls', () => {
  beforeEach(() => vi.clearAllMocks())

  it.each([
    ['Anthropic', ['oauth-based', 'apikey', 'bedrock', 'service_account']],
    ['OpenAI', ['oauth-based', 'apikey']],
    ['Grok', ['oauth-based', 'apikey']],
    ['Gemini', ['oauth-based', 'apikey', 'service_account']],
  ])('offers the original %s categories as a named radio group', async (platform, values) => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, platform as string)
    const group = wrapper.get('[data-tour="account-form-type"]')
    expect(group.attributes('role')).toBe('radiogroup')
    expect(group.get('legend').text()).toBe('admin.accounts.accountType')
    expect(group.findAll('input[type="radio"]').map(input => input.attributes('value'))).toEqual(values)
    expect(group.findAll('input[tabindex="0"]')).toHaveLength(1)
    expect(group.findAll('button')).toHaveLength(0)
    expect(createAccountMock).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it.each([
    ['Kimi', ['payg', 'coding']],
    ['Zhipu GLM', ['payg', 'coding']],
    ['DeepSeek', ['payg']],
    ['OpenCode', ['zen', 'go']],
    ['Ollama', ['ollama_legacy', 'ollama_credits']],
  ])('keeps the %s mode values and descriptions in one group', async (platform, values) => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, platform as string)
    const group = wrapper.get('[data-tour="account-form-mode"]')
    expect(group.attributes('role')).toBe('radiogroup')
    expect(group.findAll('input[type="radio"]').map(input => input.attributes('value'))).toEqual(values)
    expect(group.findAll('.p-radio-description')).toHaveLength((values as string[]).length)
    wrapper.unmount()
  })

  it('moves within the protocol group using arrows without losing drafts or submitting', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Kimi')
    const name = wrapper.get('[data-tour="account-form-name"]')
    await name.setValue('Preserved account draft')
    const group = wrapper.get('[data-tour="account-form-protocol"]')
    const radios = group.findAll<HTMLInputElement>('input[type="radio"]')
    expect(radios.map(input => input.attributes('value'))).toEqual(['adaptive', 'chat_completions', 'anthropic', 'responses'])
    await radios[0].trigger('keydown', { key: 'ArrowRight' })
    expect(radios[1].element.checked).toBe(true)
    expect(radios[0].element.checked).toBe(false)
    expect(group.findAll('input[tabindex="0"]')).toHaveLength(1)
    expect((name.element as HTMLInputElement).value).toBe('Preserved account draft')
    expect(createAccountMock).not.toHaveBeenCalled()
    wrapper.unmount()
  })
})

describe('CreateAccountModal OpenAI long-context billing', () => {
  it('does not take over legacy anti-truncation rules unless the administrator configures the account', async () => {
    await submitApiKeyAccount('openai')
    expect(createAccountMock.mock.calls[0]?.[0]?.extra).not.toHaveProperty('anti_truncation')
  })

  it('saves account continuation rules for Anthropic API keys', async () => {
    const wrapper = mountModal()
    await selectControlByText(wrapper, 'admin.accounts.claudeConsole')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('anthropic')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('test-key')
    await configureContinuationRule(wrapper)
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock.mock.calls[0]?.[0]?.extra?.anti_truncation?.rules[0]?.model).toBe('long-text')
  })

  it('saves the Anthropic cache default and resets it on reopen', async () => {
    const wrapper = mountModal()
    await selectControlByText(wrapper, 'admin.accounts.claudeConsole')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('anthropic')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('test-key')
    wrapper.getComponent({ name: 'AnthropicCacheTTLField' }).vm.$emit('update:modelValue', '5m')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock.mock.calls[0]?.[0]?.extra?.anthropic_default_cache_ttl).toBe('5m')
    await wrapper.setProps({ show: false })
    await wrapper.setProps({ show: true })
    expect(wrapper.getComponent({ name: 'AnthropicCacheTTLField' }).props('modelValue')).toBe('')
  })

  it('saves account-specific anti-truncation rules alongside existing extra', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('account')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('test-key')
    await wrapper.get('[data-testid="anti-truncation-account-enabled"]').setValue(true)
    await wrapper.get('[data-testid="anti-truncation-add-rule"]').trigger('click')
    await wrapper.get('[data-testid="anti-truncation-model-0"]').setValue('long-gemini')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock.mock.calls[0]?.[0]?.extra).toMatchObject({
      openai_long_context_billing_enabled: false,
      anti_truncation: { version: 1, rules: [{ model: 'long-gemini', enabled: true, max_output_tokens: 0 }] }
    })
  })
  beforeEach(() => {
    authIsSimpleMode.value = true
    createAccountMock.mockReset().mockResolvedValue({ id: 42, platform: 'openai', type: 'apikey' })
    probeUpstreamBillingMock.mockReset().mockResolvedValue({})
    syncUpstreamModelsMock.mockReset().mockResolvedValue({ models: [], metadata: {} })
    showWarningMock.mockReset()
    importCodexSessionMock.mockReset().mockResolvedValue({
      created: 1,
      updated: 0,
      skipped: 0,
      failed: 0,
      errors: [],
      warnings: [],
    })
    createOpenAICodexPATMock.mockReset().mockResolvedValue({})
  })

  afterEach(() => vi.useRealTimers())

  it('fills the name and notes from the unsaved API key and its adaptive Chat URL', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Kimi')
    await wrapper.get('[data-testid="cn-adaptive-base-url-chat_completions"]').setValue('https://relay.example/v1')
    await wrapper.get('form input[type="password"]').setValue('test-key')
    previewUpstreamGroup.mockResolvedValue({ name: '标准组', notes: '共享账号' })

    await selectControlByText(wrapper, 'admin.accounts.upstreamBilling.syncGroup')
    await flushPromises()

    expect(previewUpstreamGroup).toHaveBeenCalledWith({
      platform: 'kimi', base_url: 'https://relay.example/v1', api_key: 'test-key', proxy_id: null
    }, expect.anything())
    expect(wrapper.get<HTMLInputElement>('[data-tour="account-form-name"]').element.value).toBe('标准组')
    expect(wrapper.get<HTMLTextAreaElement>('textarea').element.value).toBe('共享账号')
    expect(createAccountMock).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('creates an API key account with group sync only after opt-in', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')
    await wrapper.get('[data-tour="account-form-name"]').setValue('local')
    await wrapper.get('form input[type="password"]').setValue('synthetic-key')
    const group = wrapper.get('[data-testid="upstream-billing-group-sync"]')
    const probe = wrapper.get('[data-testid="upstream-billing-auto-probe"]')
    expect(group.attributes('aria-checked')).toBe('false')
    await probe.trigger('click')
    await group.trigger('click')
    expect(probe.attributes('aria-checked')).toBe('true')
    await wrapper.get('#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock.mock.calls[0]?.[0]).toMatchObject({
      upstream_billing_group_sync_enabled: true, upstream_billing_probe_enabled: true
    })
    wrapper.unmount()
  })

  it('can create a passthrough account with model filtering enabled', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('filtered passthrough')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('synthetic-key')
    await wrapper.get('[data-testid="create-openai-passthrough-toggle"]').trigger('click')
    await wrapper.get('[data-testid="create-openai-passthrough-model-filter"]').setValue(true)
    wrapper.getComponent(ModelWhitelistSelectorStub).vm.$emit('update:modelValue', ['qwen3.8-max'])
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    const payload = createAccountMock.mock.calls[0]?.[0]
    expect(payload.extra.openai_passthrough).toBe(true)
    expect(payload.extra.openai_passthrough_model_filter).toBe(true)
    expect(payload.credentials.model_mapping).toEqual({ 'qwen3.8-max': 'qwen3.8-max' })
    wrapper.unmount()
  })

  it('sets month and year expiry presets without submitting the account form', async () => {
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(new Date('2026-01-31T12:34:00'))
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('expiry account')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('test-api-key')
    const input = wrapper.get<HTMLInputElement>('input[type="datetime-local"]')

    for (const [label, expected] of [
      ['payment.oneMonth', '2026-02-28T12:34'],
      ['payment.oneYear', '2027-01-31T12:34'],
    ]) {
      const button = wrapper.findAll('button').find((candidate) => candidate.text() === label)!
      expect(button.attributes('type')).toBe('button')
      await button.trigger('click')
      expect(input.element.value).toBe(expected)
      expect(createAccountMock).not.toHaveBeenCalled()
    }

    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock.mock.calls[0]?.[0]?.expires_at).toBe(new Date('2027-01-31T12:34:00').getTime() / 1000)
    wrapper.unmount()
  })

  it('allows a manually entered expiry to override a preset before account creation', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('custom expiry account')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('test-api-key')
    await selectControlByText(wrapper, 'payment.oneMonth')
    await wrapper.get('input[type="datetime-local"]').setValue('2030-04-15T09:20')

    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock.mock.calls[0]?.[0]?.expires_at).toBe(new Date('2030-04-15T09:20:00').getTime() / 1000)
    wrapper.unmount()
  })

  it('hides only the redundant account toggle when every selected group enables tier pricing', async () => {
    authIsSimpleMode.value = false
    const wrapper = mountModal([
      { id: 1, long_context_pricing_enabled: true },
      { id: 2, long_context_pricing_enabled: true },
    ])

    await selectPlatform(wrapper, 'OpenAI')
    await wrapper.get('[data-testid="select-pricing-groups"]').trigger('click')

    expect(wrapper.find('[data-testid="openai-long-context-billing-toggle"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="create-openai-ws-mode"]').exists()).toBe(true)
  })

  it('keeps the account toggle when any selected group disables tier pricing', async () => {
    authIsSimpleMode.value = false
    const wrapper = mountModal([
      { id: 1, long_context_pricing_enabled: true },
      { id: 2, long_context_pricing_enabled: false },
    ])

    await selectPlatform(wrapper, 'OpenAI')
    await wrapper.get('[data-testid="select-pricing-groups"]').trigger('click')

    expect(wrapper.find('[data-testid="openai-long-context-billing-toggle"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="create-openai-ws-mode"]').exists()).toBe(true)
  })

  it('sends false explicitly for normal OpenAI account creation by default', async () => {
    await submitApiKeyAccount('openai')

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.extra?.openai_long_context_billing_enabled).toBe(false)
  })

  it('omits the upstream request id header from extra when left empty', async () => {
    await submitApiKeyAccount('openai')

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.extra).not.toHaveProperty('upstream_request_id_header')
  })

  it('sends the trimmed upstream request id header in extra when filled', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('openai account')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('test-api-key')
    await wrapper.get('[data-testid="upstream-request-id-header"]').setValue('  X-Oneapi-Request-Id  ')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.extra?.upstream_request_id_header).toBe('X-Oneapi-Request-Id')
  })

  it('omits images_url_to_b64_json from extra by default', async () => {
    await submitApiKeyAccount('openai')

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.extra).not.toHaveProperty('images_url_to_b64_json')
  })

  it('sends images_url_to_b64_json in extra when the toggle is enabled', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('openai account')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('test-api-key')
    await wrapper.get('[data-testid="openai-images-url-to-b64-json-toggle"]').trigger('click')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.extra?.images_url_to_b64_json).toBe(true)
  })

  it('omits image size tiers by default and sends restricted tiers when set', async () => {
    await submitApiKeyAccount('openai')
    expect(createAccountMock.mock.calls[0]?.[0]?.extra).not.toHaveProperty('openai_image_size_tiers')

    createAccountMock.mockClear()
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('openai account')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('test-api-key')
    await wrapper.get('[data-testid="openai-image-size-tier-1K"]').setValue(false)
    await wrapper.get('[data-testid="openai-image-size-tier-2K"]').setValue(false)
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.extra?.openai_image_size_tiers).toEqual(['4K'])
  })

  it('persists upstream model metadata after creating an account from preview', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('OpenCode account')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('test-api-key')
    await wrapper.get('[data-testid="model-whitelist-selector"]').trigger('click')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledOnce()
    expect(syncUpstreamModelsMock).toHaveBeenCalledWith(42)
  })

  it('includes the current concrete model mapping in preview credentials', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('test-api-key')
    await wrapper.get('[data-testid="model-whitelist-selector"]').trigger('click')
    await flushPromises()

    expect(wrapper.getComponent(ModelWhitelistSelectorStub).props('syncCredentials')).toMatchObject({
      model_mapping: { 'public-glm': 'public-glm' }
    })
  })

  it('runs formal capability sync after creating an account with explicit mappings', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('Mapped account')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('test-api-key')
    await selectControlByText(wrapper, 'admin.accounts.modelMapping')
    await selectControlByText(wrapper, 'admin.accounts.addMapping')
    await wrapper.get('input[placeholder="admin.accounts.requestModel"]').setValue('public-glm')
    await wrapper.get('input[placeholder="admin.accounts.actualModel"]').setValue('glm-5.3')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock.mock.calls[0]?.[0]?.credentials?.model_mapping).toEqual({
      'public-glm': 'glm-5.3'
    })
    expect(syncUpstreamModelsMock).toHaveBeenCalledWith(42)
  })

  it('warns when post-create capability metadata remains incomplete', async () => {
    syncUpstreamModelsMock.mockResolvedValue({
      models: ['x-preview-f-free'],
      warnings: [{ code: 'upstream_model_metadata_incomplete', message: 'metadata incomplete' }],
    })
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('OpenCode account')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('test-api-key')
    await wrapper.get('[data-testid="model-whitelist-selector"]').trigger('click')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(showWarningMock).toHaveBeenCalledWith(
      'admin.accounts.syncUpstreamModelsMetadataIncomplete'
    )
  })

  // namespace 摊平是仅 OAuth 的兼容开关：API Key 走 chat completions 回退桥时由桥自行摊平
  it('shows the Codex namespace flatten toggle only for OpenAI OAuth accounts', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')

    expect(wrapper.find('[data-testid="create-openai-flatten-namespaces-toggle"]').exists()).toBe(
      true
    )

    await selectControlByText(wrapper, 'API Key')
    expect(wrapper.find('[data-testid="create-openai-flatten-namespaces-toggle"]').exists()).toBe(
      false
    )
  })

  it('shows the Codex request compression toggle only for OpenAI OAuth accounts', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')

    expect(wrapper.find('[data-testid="create-codex-request-compression-toggle"]').exists()).toBe(
      true
    )

    await selectControlByText(wrapper, 'API Key')
    expect(wrapper.find('[data-testid="create-codex-request-compression-toggle"]').exists()).toBe(
      false
    )
  })

  it('sends Codex request compression only after the toggle is enabled', async () => {
    const untouched = await openCodexImportStep()
    await untouched.get('[data-testid="import-codex-session"]').trigger('click')
    await flushPromises()
    expect(importCodexSessionMock.mock.calls[0]?.[0]?.extra).not.toHaveProperty(
      'codex_request_compression'
    )

    importCodexSessionMock.mockClear()
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await wrapper.get('[data-testid="create-codex-request-compression-toggle"]').trigger('click')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('Codex import')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await wrapper.get('[data-testid="import-codex-session"]').trigger('click')
    await flushPromises()

    expect(importCodexSessionMock.mock.calls[0]?.[0]?.extra?.codex_request_compression).toBe(true)
  })

  it('shows and submits Codex video_read bridge override for OpenAI OAuth and explicit opt-in for OpenAI API Key accounts', async () => {
    const untouched = await openCodexImportStep()
    await untouched.get('[data-testid="import-codex-session"]').trigger('click')
    await flushPromises()
    expect(importCodexSessionMock.mock.calls[0]?.[0]?.extra).not.toHaveProperty('codex_video_read_bridge')
    untouched.unmount()

    importCodexSessionMock.mockClear()
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    expect(wrapper.find('[data-testid="create-codex-video-read-bridge-select"]').exists()).toBe(true)

    await wrapper.findComponent('[data-testid="create-codex-video-read-bridge-select"]').vm.$emit('update:modelValue', 'enabled')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('Codex Video OAuth')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await wrapper.get('[data-testid="import-codex-session"]').trigger('click')
    await flushPromises()
    expect(importCodexSessionMock.mock.calls[0]?.[0]?.extra?.codex_video_read_bridge).toBe(true)
    wrapper.unmount()

    // OpenAI API Key defaults to disabled (omits codex_video_read_bridge) and supports explicit opt-in.
    createAccountMock.mockClear()
    const apiKeyDefaultWrapper = await submitApiKeyAccount('openai')
    expect(createAccountMock.mock.calls[0]?.[0]?.extra).not.toHaveProperty('codex_video_read_bridge')
    apiKeyDefaultWrapper.unmount()

    createAccountMock.mockClear()
    const apiKeyWrapper = mountModal()
    await selectPlatform(apiKeyWrapper, 'OpenAI')
    await selectControlByText(apiKeyWrapper, 'API Key')
    const select = apiKeyWrapper.findComponent('[data-testid="create-codex-video-read-bridge-select"]')
    expect(select.exists()).toBe(true)
    expect(select.props('modelValue')).toBe('disabled')
    select.vm.$emit('update:modelValue', 'enabled')
    await flushPromises()
    expect(select.props('modelValue')).toBe('enabled')
    apiKeyWrapper.unmount()

    // Non-OpenAI API Key does not show the control.
    const anthropicWrapper = mountModal()
    await selectControlByText(anthropicWrapper, 'admin.accounts.claudeConsole')
    expect(anthropicWrapper.find('[data-testid="create-codex-video-read-bridge-select"]').exists()).toBe(false)
    anthropicWrapper.unmount()
  })

  it('enables upstream billing probes by default for new OpenAI API key accounts', async () => {
    await submitApiKeyAccount('openai')

    expect(createAccountMock.mock.calls[0]?.[0]?.upstream_billing_probe_enabled).toBe(true)
  })

  it('waits for the initial upstream billing probe before refreshing the account list', async () => {
    let resolveProbe: (() => void) | undefined
    probeUpstreamBillingMock.mockImplementationOnce(
      () => new Promise<void>((resolve) => {
        resolveProbe = resolve
      })
    )

    const wrapper = await submitApiKeyAccount('openai')

    expect(probeUpstreamBillingMock).toHaveBeenCalledWith(42)
    expect(wrapper.emitted('created')).toBeUndefined()

    resolveProbe?.()
    await flushPromises()

    expect(wrapper.emitted('created')).toHaveLength(1)
  })

  it('sends an explicit disabled state when the create toggle is turned off', async () => {
    await submitApiKeyAccount('openai', false, true)

    expect(createAccountMock.mock.calls[0]?.[0]?.upstream_billing_probe_enabled).toBe(false)
    expect(probeUpstreamBillingMock).not.toHaveBeenCalled()
  })

  describe('account scheduling threshold override', () => {
    const toggleSelector = '[data-testid="create-account-scheduling-threshold"]'
    const enabledSelector = '[data-testid="create-account-scheduling-threshold-enabled"]'
    const valueSelector = '[data-testid="create-account-scheduling-threshold-value"]'

    it('uses the shared settings section and labelled native threshold field while retaining drafts', async () => {
      const wrapper = mountModal()
      await selectPlatform(wrapper, 'OpenAI')
      await selectControlByText(wrapper, 'API Key')
      expect(wrapper.get(toggleSelector).classes()).toContain('p-settings')
      const enabled = wrapper.get<HTMLInputElement>(enabledSelector)
      expect(enabled.element.closest('label')?.textContent?.trim()).toBe('admin.accounts.accountSchedulingThresholdOverride')
      await enabled.setValue(true)
      const input = wrapper.get<HTMLInputElement>(valueSelector)
      expect(wrapper.get(`label[for="${input.attributes('id')}"]`).text()).toBe('admin.accounts.accountSchedulingThresholdOverrideValue')
      expect(input.attributes()).toMatchObject({ type: 'number', min: '1', max: '100' })
      await input.setValue('81')
      await enabled.setValue(false)
      await enabled.setValue(true)
      expect(wrapper.get<HTMLInputElement>(valueSelector).element.value).toBe('81')
      await wrapper.get(valueSelector).setValue('')
      expect(wrapper.get<HTMLInputElement>(valueSelector).element.value).toBe('')
      wrapper.unmount()
    })

    it('is hidden for OAuth-based creation, which never writes the threshold', async () => {
      const wrapper = mountModal()
      await selectPlatform(wrapper, 'OpenAI')
      expect(wrapper.find(toggleSelector).exists()).toBe(false)

      await selectControlByText(wrapper, 'API Key')
      expect(wrapper.find(toggleSelector).exists()).toBe(true)
    })

    it('writes the threshold into credentials for API key accounts', async () => {
      const wrapper = mountModal()
      await selectPlatform(wrapper, 'OpenAI')
      await selectControlByText(wrapper, 'API Key')
      await wrapper.get(enabledSelector).setValue(true)
      await wrapper.get(valueSelector).setValue(80)
      await wrapper.get('form#create-account-form input[type="text"]').setValue('threshold account')
      await wrapper.get('form#create-account-form input[type="password"]').setValue('test-api-key')
      await wrapper.get('form#create-account-form').trigger('submit.prevent')
      await flushPromises()

      expect(createAccountMock).toHaveBeenCalledTimes(1)
      expect(createAccountMock.mock.calls[0]?.[0]?.credentials?.account_scheduling_threshold).toBe(80)
    })

    it('does not carry the previous value over to the next created account', async () => {
      const wrapper = mountModal()
      await selectPlatform(wrapper, 'OpenAI')
      await selectControlByText(wrapper, 'API Key')
      await wrapper.get(enabledSelector).setValue(true)
      await wrapper.get(valueSelector).setValue(80)

      await wrapper.setProps({ show: false })
      await wrapper.setProps({ show: true })
      await selectPlatform(wrapper, 'OpenAI')
      await selectControlByText(wrapper, 'API Key')

      expect((wrapper.get(enabledSelector).element as HTMLInputElement).checked).toBe(false)
      await wrapper.get(enabledSelector).setValue(true)
      expect((wrapper.get(valueSelector).element as HTMLInputElement).value).toBe('100')
    })
  })

  it('submits OpenCode Zen default protocol rules with adaptive endpoints', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenCode')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('oc')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-opencode-zen')

    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.credentials).toMatchObject({
      account_mode: 'zen',
      api_protocol: 'adaptive',
      base_url: 'https://opencode.ai/zen/v1',
      api_base_urls: {
        chat_completions: 'https://opencode.ai/zen/v1',
        anthropic: 'https://opencode.ai/zen',
        responses: 'https://opencode.ai/zen/v1'
      },
      protocol_rules: [
        { pattern: 'grok-*', protocol: 'responses' },
        { pattern: 'gpt-*', protocol: 'responses' },
        { pattern: 'muse-spark-*', protocol: 'responses' },
        { pattern: 'claude-*', protocol: 'anthropic' },
        { pattern: 'qwen3.8-max', protocol: 'chat_completions' },
        { pattern: 'qwen*', protocol: 'anthropic' }
      ]
    })
  })

  it('submits OpenCode GO endpoints after switching account type', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenCode')
    await selectControlByText(wrapper, 'admin.accounts.opencodeGo.accountMode.go')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('oc-go')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-opencode-go')

    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.credentials).toMatchObject({
      account_mode: 'go',
      api_protocol: 'adaptive',
      base_url: 'https://opencode.ai/zen/go/v1',
      api_base_urls: {
        chat_completions: 'https://opencode.ai/zen/go/v1',
        anthropic: 'https://opencode.ai/zen/go',
        responses: 'https://opencode.ai/zen/go/v1'
      },
      protocol_rules: [
        { pattern: 'grok-*', protocol: 'responses' },
        { pattern: 'gpt-*', protocol: 'responses' },
        { pattern: 'muse-spark-*', protocol: 'responses' },
        { pattern: 'minimax-*', protocol: 'anthropic' },
        { pattern: 'qwen*', protocol: 'anthropic' }
      ]
    })
  })

  describe('providers using the generic form', () => {
    const serverOnlyProviders = {
      platforms: [
        ...BUILTIN_PLATFORM_CATALOG.platforms,
        {
          id: 'acme_router',
          display_name: 'Acme Router',
          gateway: 'openai',
          cn_provider: false,
          multi_protocol: {
            default_mode: 'standard',
            routing: 'by_model',
            modes: [
              {
                mode: 'standard',
                base_urls: {
                  chat_completions: 'https://api.acme-router.example/provider/v1',
                  anthropic: 'https://api.acme-router.example/provider',
                },
                protocol_rules: [{ pattern: 'claude-*', protocol: 'anthropic' }],
              },
              {
                mode: 'team',
                base_urls: {
                  chat_completions: 'https://team.acme-router.example/provider/v1',
                  anthropic: 'https://team.acme-router.example/provider',
                },
                protocol_rules: [{ pattern: 'sonnet-*', protocol: 'anthropic' }],
              },
            ],
          },
        },
        {
          id: 'acme_chat',
          display_name: 'Acme Chat',
          gateway: 'openai',
          cn_provider: false,
          multi_protocol: {
            default_mode: 'pass',
            routing: 'by_inbound',
            modes: [{ mode: 'pass', base_urls: { chat_completions: 'https://api.acme-chat.example/v1' } }],
          },
        },
      ],
      composite_precedence: [...BUILTIN_PLATFORM_CATALOG.composite_precedence, 'acme_router', 'acme_chat'],
    }

    beforeEach(() => {
      setPlatformCatalog(serverOnlyProviders)
    })

    afterEach(() => {
      resetPlatformCatalog()
    })

    it('creates a by-model provider account from its profile defaults', async () => {
      const wrapper = mountModal()
      await selectPlatform(wrapper, 'Acme Router')
      await wrapper.get('form#create-account-form input[type="text"]').setValue('cc')
      await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-cc')

      await wrapper.get('form#create-account-form').trigger('submit.prevent')
      await flushPromises()

      expect(createAccountMock).toHaveBeenCalledTimes(1)
      const payload = createAccountMock.mock.calls[0]?.[0]
      expect(payload?.platform).toBe('acme_router')
      expect(payload?.type).toBe('apikey')
      expect(payload?.credentials).toMatchObject({
        api_key: 'sk-cc',
        account_mode: 'standard',
        api_protocol: 'adaptive',
        base_url: 'https://api.acme-router.example/provider/v1',
        api_base_urls: {
          chat_completions: 'https://api.acme-router.example/provider/v1',
          anthropic: 'https://api.acme-router.example/provider',
        },
        protocol_rules: [{ pattern: 'claude-*', protocol: 'anthropic' }],
      })
      // 该供应商没有原生 Responses 端点，不下发 responses 基址。
      expect(payload?.credentials?.api_base_urls).not.toHaveProperty('responses')
      // 没有内置模型列表时不预填白名单，新账号不限制模型。
      expect(payload?.credentials).not.toHaveProperty('model_mapping')
    })

    it('switches endpoints and default rules with the provider mode', async () => {
      const wrapper = mountModal()
      await selectPlatform(wrapper, 'Acme Router')
      await wrapper.get('[data-testid="generic-account-mode"]').findAll('input[type="radio"]')[1].setValue(true)
      await wrapper.get('form#create-account-form input[type="text"]').setValue('cc-team')
      await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-cc')

      await wrapper.get('form#create-account-form').trigger('submit.prevent')
      await flushPromises()

      expect(createAccountMock.mock.calls[0]?.[0]?.credentials).toMatchObject({
        account_mode: 'team',
        base_url: 'https://team.acme-router.example/provider/v1',
        api_base_urls: {
          chat_completions: 'https://team.acme-router.example/provider/v1',
          anthropic: 'https://team.acme-router.example/provider',
        },
        protocol_rules: [{ pattern: 'sonnet-*', protocol: 'anthropic' }],
      })
    })

    it('creates a by-inbound provider account without protocol rules', async () => {
      const wrapper = mountModal()
      await selectPlatform(wrapper, 'Acme Chat')
      // 单一接入模式时不显示模式选择。
      expect(wrapper.find('[data-testid="generic-account-mode"]').exists()).toBe(false)
      await wrapper.get('form#create-account-form input[type="text"]').setValue('acme-chat')
      await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-acme-chat')

      await wrapper.get('form#create-account-form').trigger('submit.prevent')
      await flushPromises()

      const credentials = createAccountMock.mock.calls[0]?.[0]?.credentials
      expect(credentials).toMatchObject({
        account_mode: 'pass',
        api_protocol: 'adaptive',
        base_url: 'https://api.acme-chat.example/v1',
        api_base_urls: { chat_completions: 'https://api.acme-chat.example/v1' },
      })
      expect(credentials).not.toHaveProperty('protocol_rules')
    })

    it('falls back to the Kimi default mode after a server-only provider', async () => {
      const wrapper = mountModal()
      await selectPlatform(wrapper, 'Acme Router')
      await selectPlatform(wrapper, 'Kimi')
      await wrapper.get('form#create-account-form input[type="text"]').setValue('kimi')
      await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-kimi')

      await wrapper.get('form#create-account-form').trigger('submit.prevent')
      await flushPromises()

      expect(createAccountMock.mock.calls[0]?.[0]?.credentials).toMatchObject({
        account_mode: 'payg',
        base_url: 'https://api.moonshot.cn/v1',
      })
      expect(createAccountMock.mock.calls[0]?.[0]?.credentials).not.toHaveProperty('protocol_rules')
    })
  })

  it('exposes the existing platforms once in a labeled searchable field', async () => {
    const wrapper = mountModal()
    const field = wrapper.get('[data-tour="account-form-platform"]')
    const input = field.get<HTMLInputElement>('[role="combobox"]')
    expect(field.get('label').attributes('for')).toBe(input.attributes('id'))
    expect(input.element.value).toBe('Anthropic')
    await input.trigger('click')
    expect(field.findAll('[role="option"]').map(option => option.text().trim())).toEqual([
      'Anthropic', 'OpenAI', 'Gemini', 'Antigravity', 'Grok', 'TypeSafe / Jev',
      'Kimi', 'Zhipu GLM', 'DeepSeek', 'MiniMax', 'OpenCode', 'Command Code', 'Cline', 'Ollama',
    ])
    expect(field.findAll('[role="option"][aria-selected="true"]')).toHaveLength(1)
    expect(wrapper.find('[data-testid="platform-row-cn"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="platform-row-aggregators"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('keeps platform defaults when a search is dismissed or has no match', async () => {
    const wrapper = mountModal()
    const field = wrapper.get('[data-tour="account-form-platform"]')
    const input = field.get<HTMLInputElement>('[role="combobox"]')
    await input.setValue('unknown-provider')
    expect(field.findAll('[role="option"]')).toHaveLength(0)
    await input.trigger('keydown', { key: 'Enter' })
    expect(createAccountMock).not.toHaveBeenCalled()
    await input.trigger('keydown', { key: 'Escape' })
    expect(input.element.value).toBe('Anthropic')
    expect(wrapper.text()).toContain('admin.accounts.claudeCode')
    wrapper.unmount()
  })

  it('selects a platform with the keyboard without submitting the account', async () => {
    const wrapper = mountModal()
    const field = wrapper.get('[data-tour="account-form-platform"]')
    const input = field.get<HTMLInputElement>('[role="combobox"]')
    await input.setValue('OpenAI')
    await input.trigger('keydown', { key: 'Enter' })
    expect(input.element.value).toBe('OpenAI')
    expect(input.attributes('aria-expanded')).toBe('false')
    expect(createAccountMock).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('admin.accounts.types.chatgptOauth')
    wrapper.unmount()
  })

  it('clears a pending platform query when the account form is reopened', async () => {
    const wrapper = mountModal()
    await wrapper.get('[data-tour="account-form-platform"] [role="combobox"]').setValue('Kimi')
    await wrapper.setProps({ show: false })
    await wrapper.setProps({ show: true })
    const field = wrapper.get('[data-tour="account-form-platform"]')
    await field.get('[role="combobox"]').trigger('click')
    expect(field.findAll('[role="option"]')).toHaveLength(14)
    expect(field.findAll('[role="option"][aria-selected="true"]')[0].text()).toBe('Anthropic')
    wrapper.unmount()
  })

  it('preserves TypeSafe endpoint and model defaults through the platform field', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'TypeSafe / Jev')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('TypeSafe')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('fixture-only')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock.mock.calls[0]?.[0]).toMatchObject({
      platform: 'typesafe', type: 'apikey', credentials: {
        base_url: 'https://api.typesafe.ai', api_key: 'fixture-only', model_mapping: { 'jev-latest': 'jev-latest' },
      },
    })
    wrapper.unmount()
  })

  it('creates a Cline account without an account type and with only the Chat Completions endpoint', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Cline')
    // 积分与 ClinePass 共用同一个 Key，按模型计费，不需要选择账号类型。
    expect(wrapper.find('[data-testid="generic-account-mode"]').exists()).toBe(false)
    await wrapper.get('form#create-account-form input[type="text"]').setValue('cline')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-cline')

    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    const payload = createAccountMock.mock.calls[0]?.[0]
    expect(payload?.platform).toBe('cline')
    expect(payload?.credentials).toMatchObject({
      account_mode: 'payg',
      api_protocol: 'adaptive',
      base_url: 'https://api.cline.bot/api/v1',
      api_base_urls: { chat_completions: 'https://api.cline.bot/api/v1' },
    })
    expect(payload?.credentials).not.toHaveProperty('protocol_rules')
    expect(payload?.credentials?.api_base_urls).not.toHaveProperty('responses')
    expect(payload?.credentials?.api_base_urls).not.toHaveProperty('anthropic')
  })

  it('submits adaptive Kimi protocol endpoints', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Kimi')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('Kimi adaptive')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-kimi')

    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.credentials).toMatchObject({
      account_mode: 'payg',
      api_protocol: 'adaptive',
      base_url: 'https://api.moonshot.cn/v1',
      api_base_urls: {
        chat_completions: 'https://api.moonshot.cn/v1',
        anthropic: 'https://api.moonshot.cn/anthropic',
        responses: 'https://api.moonshot.cn/v1'
      }
    })
  })

  it('submits adaptive Kimi Coding Plan Responses endpoint', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Kimi')
    await selectControlByText(wrapper, 'admin.accounts.cnProviders.accountMode.coding')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('Kimi coding')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-kimi-coding')

    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.credentials).toMatchObject({
      account_mode: 'coding',
      api_protocol: 'adaptive',
      base_url: 'https://api.kimi.com/coding/v1',
      api_base_urls: {
        chat_completions: 'https://api.kimi.com/coding/v1',
        anthropic: 'https://api.kimi.com/coding',
        responses: 'https://api.kimi.com/coding/v1'
      }
    })
  })

  it('submits adaptive MiniMax protocol endpoints', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'MiniMax')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('MiniMax adaptive')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-minimax')

    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.credentials).toMatchObject({
      account_mode: 'payg',
      api_protocol: 'adaptive',
      base_url: 'https://api.minimaxi.com/v1',
      api_base_urls: {
        chat_completions: 'https://api.minimaxi.com/v1',
        anthropic: 'https://api.minimaxi.com/anthropic',
        responses: 'https://api.minimaxi.com/v1'
      }
    })
  })

  it('uses the edited adaptive Chat endpoint when previewing upstream models', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Kimi')
    await wrapper
      .get('[data-testid="cn-adaptive-base-url-chat_completions"]')
      .setValue('https://relay.example.com/v1')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-relay')

    expect(wrapper.getComponent(ModelWhitelistSelectorStub).props('syncCredentials')).toMatchObject({
      platform: 'kimi',
      type: 'apikey',
      base_url: 'https://relay.example.com/v1',
      api_key: 'sk-relay'
    })
  })

  it('exposes Agent Identity in the OpenAI authorization methods', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('OpenAI account')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')

    const flow = wrapper.getComponent(OAuthAuthorizationFlowStub)
    expect(flow.props('showManualOption')).toBe(true)
    expect(flow.props('showCodexSessionImportOption')).toBe(true)
    expect(flow.props('showAgentIdentityOption')).toBe(true)
    expect(flow.props('showCodexPatOption')).toBe(true)
    expect(flow.props('initialInputMethod')).toBe('manual')
  })

  it.each([
    ['camelCase', { authMode: 'agentIdentity', agentIdentity: { agentRuntimeId: 'runtime' } }],
    ['nested identity without auth_mode', { agent_identity: { agent_runtime_id: 'runtime' } }],
  ])('accepts backend-compatible %s Agent Identity imports', async (_name, content) => {
    const wrapper = await openCodexImportStep()
    const flow = wrapper.getComponent(OAuthAuthorizationFlowStub)
    flow.vm.inputMethod = 'agent_identity'

    flow.vm.$emit('import-codex-session', JSON.stringify(content))
    await flushPromises()

    expect(importCodexSessionMock).toHaveBeenCalledTimes(1)
  })

  it('sends true explicitly when OpenAI long-context billing is enabled', async () => {
    await submitApiKeyAccount('openai', true)

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.extra?.openai_long_context_billing_enabled).toBe(true)
  })

  it('omits the OpenAI setting for non-OpenAI account creation', async () => {
    await submitApiKeyAccount('anthropic')

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.extra?.openai_long_context_billing_enabled).toBeUndefined()
    // 上游倍率探测已放宽到全部 API-key 平台：非 OpenAI 平台与 OpenAI 一致，默认开启。
    expect(createAccountMock.mock.calls[0]?.[0]?.upstream_billing_probe_enabled).toBe(true)
  })

  it('sends an explicit disabled state when the non-OpenAI create toggle is turned off', async () => {
    await submitApiKeyAccount('anthropic', false, true)

    expect(createAccountMock.mock.calls[0]?.[0]?.upstream_billing_probe_enabled).toBe(false)
  })

  it('preserves Antigravity account options for every refresh token imported', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Antigravity')
    await wrapper.get('[data-tour="account-form-name"]').setValue('Antigravity import')
    for (const option of ['mixedScheduling', 'allowOverages']) {
      const label = wrapper.findAll('label').find(label => label.text() === `admin.accounts.${option}`)
      if (!label) throw new Error(`Missing ${option} checkbox`)
      await label.get('input').setValue(true)
    }
    await wrapper.get('[data-testid="upstream-request-id-header"]').setValue('x-trace-id')
    await wrapper.get('#create-account-form').trigger('submit.prevent')
    await flushPromises()
    wrapper.getComponent(OAuthAuthorizationFlowStub).vm.$emit('validate-refresh-token', 'test-one\ntest-two')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(2)
    for (const [payload] of createAccountMock.mock.calls) {
      expect(payload.extra).toEqual({
        mixed_scheduling: true,
        allow_overages: true,
        upstream_request_id_header: 'x-trace-id',
      })
    }
    wrapper.unmount()
  })

  it('antigravity upstream 创建默认携带上游倍率探测开关', async () => {
    // antigravity upstream 走独立创建 helper，
    // 也必须与其余 API-key 平台一样默认开启探测并传递开关。
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Antigravity')
    await selectControlByText(wrapper, 'admin.accounts.types.antigravityApikey')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('antigravity relay')
    const baseInput = wrapper
      .findAll('input')
      .find((candidate) => candidate.attributes('placeholder') === 'https://cloudcode-pa.googleapis.com')
    expect(baseInput).toBeDefined()
    await baseInput?.setValue('https://relay.example')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-upstream')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    const payload = createAccountMock.mock.calls[0]?.[0]
    expect(payload?.platform).toBe('antigravity')
    expect(payload?.type).toBe('apikey')
    expect(payload?.upstream_billing_probe_enabled).toBe(true)
    // 创建成功后前端立即发起一次首探（与其他 apikey 平台一致）。
    expect(probeUpstreamBillingMock).toHaveBeenCalledWith(42)
  })

  it('leaves Codex session import billing ownership to the backend', async () => {
    const wrapper = await openCodexImportStep()
    await wrapper.get('[data-testid="import-codex-session"]').trigger('click')
    await flushPromises()

    expect(importCodexSessionMock).toHaveBeenCalledTimes(1)
    expect(importCodexSessionMock.mock.calls[0]?.[0]?.extra?.openai_long_context_billing_enabled).toBeUndefined()
  })

  it('carries account rules through Codex session import', async () => {
    const wrapper = await openCodexImportStep(0, true)
    await wrapper.get('[data-testid="import-codex-session"]').trigger('click')
    await flushPromises()
    expect(importCodexSessionMock.mock.calls[0]?.[0]?.extra?.anti_truncation?.rules[0]?.model).toBe('long-text')
  })

  it('carries account rules through Codex PAT import', async () => {
    const wrapper = await openCodexImportStep(0, true)
    await wrapper.get('[data-testid="import-codex-pat"]').trigger('click')
    await flushPromises()
    expect(createOpenAICodexPATMock.mock.calls[0]?.[0]?.extra?.anti_truncation?.rules[0]?.model).toBe('long-text')
  })

  it('leaves Codex PAT import billing ownership to the backend', async () => {
    const wrapper = await openCodexImportStep()
    await wrapper.get('[data-testid="import-codex-pat"]').trigger('click')
    await flushPromises()

    expect(createOpenAICodexPATMock).toHaveBeenCalledTimes(1)
    expect(createOpenAICodexPATMock.mock.calls[0]?.[0]?.extra?.openai_long_context_billing_enabled).toBeUndefined()
  })

  it('sends explicit true for Codex session import after the toggle is enabled', async () => {
    const wrapper = await openCodexImportStep(1)
    await wrapper.get('[data-testid="import-codex-session"]').trigger('click')
    await flushPromises()

    expect(importCodexSessionMock.mock.calls[0]?.[0]?.extra?.openai_long_context_billing_enabled).toBe(true)
  })

  it('sends explicit false for Codex session import after the toggle is changed back', async () => {
    const wrapper = await openCodexImportStep(2)
    await wrapper.get('[data-testid="import-codex-session"]').trigger('click')
    await flushPromises()

    expect(importCodexSessionMock.mock.calls[0]?.[0]?.extra?.openai_long_context_billing_enabled).toBe(false)
  })

  it('sends explicit true for Codex PAT import after the toggle is enabled', async () => {
    const wrapper = await openCodexImportStep(1)
    await wrapper.get('[data-testid="import-codex-pat"]').trigger('click')
    await flushPromises()

    expect(createOpenAICodexPATMock.mock.calls[0]?.[0]?.extra?.openai_long_context_billing_enabled).toBe(true)
  })

  it('sends explicit false for Codex PAT import after the toggle is changed back', async () => {
    const wrapper = await openCodexImportStep(2)
    await wrapper.get('[data-testid="import-codex-pat"]').trigger('click')
    await flushPromises()

    expect(createOpenAICodexPATMock.mock.calls[0]?.[0]?.extra?.openai_long_context_billing_enabled).toBe(false)
  })
})

describe('CreateAccountModal gemini explicit cache upstream switch', () => {
  beforeEach(() => {
    authIsSimpleMode.value = true
    createAccountMock.mockReset().mockResolvedValue({ id: 43, platform: 'gemini', type: 'apikey' })
    probeUpstreamBillingMock.mockReset().mockResolvedValue({})
    syncUpstreamModelsMock.mockReset().mockResolvedValue({ models: [], metadata: {} })
  })

  it('saves account continuation rules for Gemini API keys', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Gemini')
    await selectControlByText(wrapper, 'admin.accounts.gemini.accountType.apiKeyTitle')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('gemini')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('test-key')
    await configureContinuationRule(wrapper)
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock.mock.calls[0]?.[0]?.extra?.anti_truncation?.rules[0]?.model).toBe('long-text')
  })

  it('only offers the switch for a custom base url and sends it on create', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Gemini')
    await selectControlByText(wrapper, 'admin.accounts.gemini.accountType.apiKeyTitle')
    expect(wrapper.find('[data-testid="explicit-cache-upstream-section"]').exists()).toBe(false)

    const baseUrlInput = wrapper
      .findAll('form#create-account-form input[type="text"]')
      .find((input) => (input.element as HTMLInputElement).value === 'https://generativelanguage.googleapis.com')
    expect(baseUrlInput).toBeDefined()
    await baseUrlInput!.setValue('https://upstream.example.com')
    expect(wrapper.find('[data-testid="explicit-cache-upstream-section"]').exists()).toBe(true)

    await wrapper.get('[data-testid="explicit-cache-upstream-toggle"]').trigger('click')
    await wrapper.get('[data-testid="explicit-cache-upstream-max-ttl"]').setValue('1800')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('gemini upstream gateway')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-upstream')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.credentials).toMatchObject({
      base_url: 'https://upstream.example.com',
      explicit_cache_upstream: true,
      explicit_cache_upstream_max_ttl_seconds: 1800
    })
  })

  it('only offers the AI Studio tier for the official base url', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Gemini')
    await selectControlByText(wrapper, 'admin.accounts.gemini.accountType.apiKeyTitle')
    expect(wrapper.find('[data-testid="gemini-oauth-tier"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="gemini-apikey-note"]').exists()).toBe(true)
    const tier = wrapper.get('[data-testid="gemini-apikey-tier"]')
    await tier.trigger('click')
    await wrapper.get('[role="option"][aria-selected="false"]').trigger('click')

    const baseUrlInput = wrapper
      .findAll('form#create-account-form input[type="text"]')
      .find((input) => (input.element as HTMLInputElement).value === 'https://generativelanguage.googleapis.com')
    expect(baseUrlInput).toBeDefined()
    await baseUrlInput!.setValue('https://upstream.example.com')
    expect(wrapper.find('[data-testid="gemini-apikey-tier"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="gemini-apikey-note"]').exists()).toBe(false)

    await wrapper.get('form#create-account-form input[type="text"]').setValue('gemini relay')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-upstream')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    const credentials = createAccountMock.mock.calls[0]?.[0]?.credentials
    expect(credentials).toMatchObject({ base_url: 'https://upstream.example.com' })
    expect(credentials).not.toHaveProperty('tier_id')
  })

  it('shows the OAuth tier fallback only on the OAuth form', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Gemini')
    await selectControlByText(wrapper, 'admin.accounts.gemini.accountType.oauthTitle')
    expect(wrapper.find('[data-testid="gemini-oauth-tier"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="gemini-apikey-note"]').exists()).toBe(false)
  })

  it('keeps the selected AI Studio tier for the official base url', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Gemini')
    await selectControlByText(wrapper, 'admin.accounts.gemini.accountType.apiKeyTitle')
    const tier = wrapper.get('[data-testid="gemini-apikey-tier"]')
    await tier.trigger('click')
    await wrapper.get('[role="option"][aria-selected="false"]').trigger('click')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('gemini official')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('AIza-official')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.credentials).toMatchObject({
      base_url: 'https://generativelanguage.googleapis.com',
      tier_id: 'aistudio_paid'
    })
  })
})

describe('CreateAccountModal Bedrock credential fields', () => {
  beforeEach(() => {
    authIsSimpleMode.value = true
    createAccountMock.mockReset().mockResolvedValue({ id: 45, platform: 'anthropic', type: 'bedrock' })
  })

  it('labels SigV4 fields and preserves grouped regions, raw drafts and the original create payload', async () => {
    const wrapper = mountModal()
    await selectControlByText(wrapper, 'admin.accounts.bedrockLabel')
    const fields = wrapper.get('[data-testid="bedrock-credentials"]')
    for (const input of fields.findAll('input:not([type="radio"]):not([type="checkbox"]), [role="combobox"]')) {
      expect(wrapper.find(`label[for="${input.attributes('id')}"]`).exists()).toBe(true)
    }
    expect(fields.get('[data-testid="bedrock-access-key-id"]').attributes('required')).toBeDefined()
    expect(fields.get('[data-testid="bedrock-secret-access-key"]').attributes('required')).toBeDefined()
    expect(fields.get('[data-testid="bedrock-session-token"]').attributes('required')).toBeUndefined()
    expect(fields.findAll('[role="group"]')).toHaveLength(5)
    await wrapper.get('form#create-account-form input[type="text"]').setValue('Bedrock fixture')
    await fields.get('[data-testid="bedrock-access-key-id"]').setValue('  fixture-access  ')
    await fields.get('[data-testid="bedrock-secret-access-key"]').setValue('  fixture-secret  ')
    await fields.get('[data-testid="bedrock-session-token"]').setValue('  fixture-session  ')
    await fields.get('[data-testid="bedrock-force-global"]').setValue(true)
    await fields.get('[data-testid="bedrock-auth-mode"] input[value="apikey"]').setValue(true)
    await fields.get('[data-testid="bedrock-auth-mode"] input[value="sigv4"]').setValue(true)
    expect(fields.get<HTMLInputElement>('[data-testid="bedrock-secret-access-key"]').element.value).toBe('  fixture-secret  ')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock.mock.calls[0]?.[0]?.credentials).toMatchObject({ auth_mode: 'sigv4', aws_access_key_id: 'fixture-access', aws_secret_access_key: 'fixture-secret', aws_session_token: 'fixture-session', aws_region: 'us-east-1', aws_force_global: 'true' })
    wrapper.unmount()
  })

  it('uses a required masked API key and omits inactive SigV4 drafts on creation', async () => {
    const wrapper = mountModal()
    await selectControlByText(wrapper, 'admin.accounts.bedrockLabel')
    const fields = wrapper.get('[data-testid="bedrock-credentials"]')
    await fields.get('[data-testid="bedrock-auth-mode"] input[value="apikey"]').setValue(true)
    const key = fields.get('[data-testid="bedrock-api-key"]')
    expect(key.attributes('type')).toBe('password')
    expect(key.attributes('required')).toBeDefined()
    expect(key.attributes('autocomplete')).toBe('new-password')
    expect(fields.find('[data-testid="bedrock-access-key-id"]').exists()).toBe(false)
    await key.setValue('  synthetic-key  ')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('Bedrock key fixture')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()
    const credentials = createAccountMock.mock.calls[0]?.[0]?.credentials
    expect(credentials).toMatchObject({ auth_mode: 'apikey', api_key: 'synthetic-key', aws_region: 'us-east-1' })
    expect(credentials).not.toHaveProperty('aws_access_key_id')
    expect(credentials).not.toHaveProperty('aws_force_global')
    wrapper.unmount()
  })
})

describe('CreateAccountModal Vertex API key auth', () => {
  beforeEach(() => {
    authIsSimpleMode.value = true
    createAccountMock.mockReset().mockResolvedValue({ id: 44, platform: 'gemini', type: 'service_account' })
    probeUpstreamBillingMock.mockReset().mockResolvedValue({})
    syncUpstreamModelsMock.mockReset().mockResolvedValue({ models: [], metadata: {} })
  })

  async function openGeminiVertexApiKeyForm() {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'Gemini')
    await selectControlByText(wrapper, 'admin.accounts.vertexLabel')
    await wrapper.get('[data-testid="vertex-auth-mode"] input[value="apikey"]').setValue(true)
    await wrapper.get('form#create-account-form input[type="text"]').setValue('vertex api key account')
    await wrapper.get('[data-testid="vertex-api-key-input"]').setValue(' vertex-key ')
    return wrapper
  }

  it('associates Vertex credentials with labels and a grouped neutral location picker', async () => {
    const wrapper = await openGeminiVertexApiKeyForm()
    const secret = wrapper.get('[data-testid="vertex-api-key-input"]')
    expect(wrapper.find(`label[for="${secret.attributes('id')}"]`).exists()).toBe(true)
    expect(secret.attributes('autocomplete')).toBe('new-password')
    expect(secret.attributes('required')).toBeDefined()
    const project = wrapper.get('[data-testid="vertex-api-key-project-id-input"]')
    expect(wrapper.find(`label[for="${project.attributes('id')}"]`).exists()).toBe(true)
    expect(wrapper.find('[data-testid="vertex-location"]').exists()).toBe(false)
    await project.setValue('  fixture-project  ')
    const location = wrapper.get('[data-testid="vertex-location"] [role="combobox"]')
    expect(location.attributes('aria-required')).toBe('true')
    expect(wrapper.get(`#${location.attributes('aria-describedby')}`).text()).toBe('admin.accounts.vertexLocationHint')
    expect(wrapper.findAll('[data-testid="vertex-location"] [role="group"]')).toHaveLength(4)
    wrapper.unmount()
  })

  it('links the JSON upload and hides private fields after parsing a synthetic service account', async () => {
    const wrapper = mountModal()
    await selectControlByText(wrapper, 'admin.accounts.vertexLabel')
    const input = wrapper.get<HTMLInputElement>('input[type="file"][accept="application/json,.json"]')
    expect(wrapper.find(`label[for="${input.attributes('id')}"]`).exists()).toBe(true)
    expect(input.attributes('aria-describedby')).toBeTruthy()
    const file = new File(['{}'], 'fixture.json', { type: 'application/json' })
    Object.defineProperty(file, 'text', { value: async () => JSON.stringify({ project_id: 'fixture-project', client_email: 'fixture@example.invalid', private_key: 'synthetic-private-key' }) })
    Object.defineProperty(input.element, 'files', { configurable: true, value: [file] })
    await input.trigger('change')
    await flushPromises()
    const summary = wrapper.get('[data-testid="vertex-upload-summary"]')
    expect(summary.text()).toContain('fixture-project')
    expect(summary.text()).toContain('fixture@example.invalid')
    expect(wrapper.text()).not.toContain('synthetic-private-key')
    expect(wrapper.get('[data-testid="vertex-project-id"] input').attributes('readonly')).toBeDefined()
    await wrapper.get('form#create-account-form input[type="text"]').setValue('Vertex fixture')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock.mock.calls[0]?.[0]?.credentials).toMatchObject({ project_id: 'fixture-project', client_email: 'fixture@example.invalid', location: 'global' })
    wrapper.unmount()
  })

  it('creates a Gemini Vertex account with API key auth and no project for the express endpoint', async () => {
    const wrapper = await openGeminiVertexApiKeyForm()
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    const payload = createAccountMock.mock.calls[0]?.[0]
    expect(payload?.platform).toBe('gemini')
    expect(payload?.type).toBe('service_account')
    expect(payload?.credentials).toEqual({
      auth_mode: 'apikey',
      api_key: 'vertex-key',
      location: 'global',
      tier_id: 'vertex'
    })
  })

  it('saves account continuation rules for Vertex service accounts', async () => {
    const wrapper = await openGeminiVertexApiKeyForm()
    await configureContinuationRule(wrapper)
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()
    expect(createAccountMock.mock.calls[0]?.[0]?.extra?.anti_truncation?.rules[0]?.model).toBe('long-text')
  })

  it('sends the project id when an API key account targets a project endpoint', async () => {
    const wrapper = await openGeminiVertexApiKeyForm()
    await wrapper.get('[data-testid="vertex-api-key-project-id-input"]').setValue(' my-project ')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock.mock.calls[0]?.[0]?.credentials).toMatchObject({
      auth_mode: 'apikey',
      api_key: 'vertex-key',
      project_id: 'my-project',
      location: 'global'
    })
  })

  it('keeps Anthropic Vertex accounts on Service Account JSON only', async () => {
    const wrapper = mountModal()
    await selectControlByText(wrapper, 'admin.accounts.vertexLabel')
    expect(wrapper.find('[data-testid="vertex-auth-mode"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="vertex-api-key-input"]').exists()).toBe(false)
  })
})

describe('CreateAccountModal Ollama Cloud protocol and quota mode', () => {
  beforeEach(() => {
    createAccountMock.mockReset().mockResolvedValue({ id: 42, platform: 'ollama_cloud', type: 'apikey' })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  async function selectOllamaCloudPlatform(wrapper: ReturnType<typeof mountModal>) {
    await selectPlatform(wrapper, 'Ollama')
  }

  it('shows the protocol selector with adaptive defaults when Ollama Cloud is selected', async () => {
    const wrapper = mountModal()
    await selectOllamaCloudPlatform(wrapper)

    // 协议选择器出现且默认 adaptive（adaptive 区渲染三个原生端点输入框）
    expect(wrapper.get('[data-tour="account-form-protocol"] input[value="adaptive"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="cn-adaptive-base-url-chat_completions"]').exists()).toBe(true)
    expect((wrapper.get('[data-testid="cn-adaptive-base-url-chat_completions"]').element as HTMLInputElement).value).toBe('https://ollama.com/v1')
    // anthropic 端点预设不带 /v1（/v1/v1 静默 404 坑）
    const anthropicUrl = (wrapper.get('[data-testid="cn-adaptive-base-url-anthropic"]').element as HTMLInputElement).value
    expect(anthropicUrl).toBe('https://ollama.com')
    expect(anthropicUrl.includes('/v1')).toBe(false)
    expect((wrapper.get('[data-testid="cn-adaptive-base-url-responses"]').element as HTMLInputElement).value).toBe('https://ollama.com/v1')
  })

  it('submits adaptive ollama_cloud credentials with api_protocol and api_base_urls', async () => {
    const wrapper = mountModal()
    await selectOllamaCloudPlatform(wrapper)
    await wrapper.get('form#create-account-form input[type="text"]').setValue('ollama cloud')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-ollama')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    const credentials = createAccountMock.mock.calls[0]?.[0]?.credentials
    expect(credentials).toMatchObject({
      account_mode: 'ollama_legacy',
      api_protocol: 'adaptive',
      base_url: 'https://ollama.com/v1',
      api_base_urls: {
        chat_completions: 'https://ollama.com/v1',
        anthropic: 'https://ollama.com',
        responses: 'https://ollama.com/v1'
      }
    })
    expect('monthly_credit_usd' in credentials).toBe(false)
    // 默认预填平台已定价模型白名单，对齐后端 validateOllamaCloudAccountModelPricingGate 门禁
    expect(credentials?.model_mapping).toBeDefined()
    expect(Object.keys(credentials?.model_mapping as Record<string, string>).length).toBeGreaterThan(0)
  })

  it('prefills the locked anthropic protocol endpoint without the /v1 suffix', async () => {
    const wrapper = mountModal()
    await selectOllamaCloudPlatform(wrapper)
    await selectControlByText(wrapper, 'admin.accounts.cnProviders.apiProtocol.anthropic')

    const baseUrlInput = wrapper
      .findAll('form#create-account-form input[type="text"]')
      .map((input) => input.element as HTMLInputElement)
      .find((input) => input.value.startsWith('https://ollama.com'))
    expect(baseUrlInput).toBeDefined()
    expect(baseUrlInput?.value).toBe('https://ollama.com')
    expect(baseUrlInput?.value.includes('/v1')).toBe(false)
  })

  it('submits ollama_credits mode with the monthly credit amount', async () => {
    const wrapper = mountModal()
    await selectOllamaCloudPlatform(wrapper)
    await selectControlByText(wrapper, 'admin.accounts.ollamaCloud.accountMode.credits')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('ollama credits')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-ollama')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    const credentials = createAccountMock.mock.calls[0]?.[0]?.credentials
    expect(credentials).toMatchObject({
      account_mode: 'ollama_credits',
      api_protocol: 'adaptive',
      monthly_credit_usd: 60
    })
  })

  it('rejects ollama_credits mode without a positive monthly credit', async () => {
    const wrapper = mountModal()
    await selectOllamaCloudPlatform(wrapper)
    await selectControlByText(wrapper, 'admin.accounts.ollamaCloud.accountMode.credits')
    await wrapper.get('[data-testid="ollama-monthly-credit-usd"]').setValue('0')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('ollama credits')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-ollama')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).not.toHaveBeenCalled()
  })

  it('applies the 300 USD quick preset to the monthly credit input', async () => {
    const wrapper = mountModal()
    await selectOllamaCloudPlatform(wrapper)
    await selectControlByText(wrapper, 'admin.accounts.ollamaCloud.accountMode.credits')
    await wrapper.get('[data-testid="ollama-credit-preset-300"]').trigger('click')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('ollama credits 300')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-ollama')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    const credentials = createAccountMock.mock.calls[0]?.[0]?.credentials
    expect(credentials).toMatchObject({
      account_mode: 'ollama_credits',
      monthly_credit_usd: 300
    })
  })

  it('submits a locked protocol with the legacy mode and no credit field', async () => {
    const wrapper = mountModal()
    await selectOllamaCloudPlatform(wrapper)
    await selectControlByText(wrapper, 'admin.accounts.cnProviders.apiProtocol.chatCompletions')
    await wrapper.get('form#create-account-form input[type="text"]').setValue('ollama cc')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-ollama')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    const credentials = createAccountMock.mock.calls[0]?.[0]?.credentials
    expect(credentials).toMatchObject({
      account_mode: 'ollama_legacy',
      api_protocol: 'chat_completions',
      base_url: 'https://ollama.com/v1'
    })
    expect('monthly_credit_usd' in credentials).toBe(false)
    expect('api_base_urls' in credentials).toBe(false)
  })
})

describe('CreateAccountModal OpenAI ignore default service_tier downgrade', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    createAccountMock.mockResolvedValue({ id: 1 })
  })

  it('defaults OpenAI API key default-tier downgrade override to off and omits it from extra', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')

    const toggle = wrapper.get('[data-testid="openai-ignore-default-service-tier-downgrade-toggle"]')
    expect(toggle.attributes('disabled')).toBeDefined()
    expect(toggle.attributes('aria-checked')).toBe('false')
    expect(
      wrapper.find('[data-testid="openai-ignore-default-service-tier-downgrade-custom-base-url-hint"]').exists()
    ).toBe(false)

    await wrapper.get('form#create-account-form input[type="text"]').setValue('Official OpenAI')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-official')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.extra).not.toHaveProperty(
      'openai_ignore_default_service_tier_downgrade'
    )
  })

  it('shows custom Base URL hint and submits openai_ignore_default_service_tier_downgrade when enabled', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')

    await wrapper.get('input[placeholder="https://api.openai.com"]').setValue('http://127.0.0.1:8080/v1')
    expect(
      wrapper.find('[data-testid="openai-ignore-default-service-tier-downgrade-custom-base-url-hint"]').exists()
    ).toBe(true)

    const toggle = wrapper.get('[data-testid="openai-ignore-default-service-tier-downgrade-toggle"]')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-checked')).toBe('true')
    expect(
      wrapper.find('[data-testid="openai-ignore-default-service-tier-downgrade-custom-base-url-hint"]').exists()
    ).toBe(false)

    await wrapper.get('form#create-account-form input[type="text"]').setValue('Codex Relay')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-relay')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(
      createAccountMock.mock.calls[0]?.[0]?.extra?.openai_ignore_default_service_tier_downgrade
    ).toBe(true)
  })

  it('hides default-tier downgrade override for OpenAI OAuth and non-OpenAI platforms and resets on platform switch', async () => {
    const anthropicWrapper = mountModal()
    expect(
      anthropicWrapper.find('[data-testid="openai-ignore-default-service-tier-downgrade-toggle"]').exists()
    ).toBe(false)
    anthropicWrapper.unmount()

    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    expect(
      wrapper.find('[data-testid="openai-ignore-default-service-tier-downgrade-toggle"]').exists()
    ).toBe(false)

    await selectControlByText(wrapper, 'API Key')
    await wrapper.get('input[placeholder="https://api.openai.com"]').setValue('https://relay.example/v1')
    await wrapper.get('[data-testid="openai-ignore-default-service-tier-downgrade-toggle"]').trigger('click')
    expect(
      wrapper.get('[data-testid="openai-ignore-default-service-tier-downgrade-toggle"]').attributes('aria-checked')
    ).toBe('true')

    await selectPlatform(wrapper, 'Kimi')
    expect(
      wrapper.find('[data-testid="openai-ignore-default-service-tier-downgrade-toggle"]').exists()
    ).toBe(false)

    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')
    expect(
      wrapper.get('[data-testid="openai-ignore-default-service-tier-downgrade-toggle"]').attributes('aria-checked')
    ).toBe('false')
  })

  it('resets and omits default-tier downgrade override when switching from OpenAI API Key to OAuth', async () => {
    const wrapper = mountModal()
    await selectPlatform(wrapper, 'OpenAI')
    await selectControlByText(wrapper, 'API Key')
    await wrapper.get('input[placeholder="https://api.openai.com"]').setValue('https://relay.example/v1')
    await wrapper.get('[data-testid="openai-ignore-default-service-tier-downgrade-toggle"]').trigger('click')
    expect(
      wrapper.get('[data-testid="openai-ignore-default-service-tier-downgrade-toggle"]').attributes('aria-checked')
    ).toBe('true')

    await selectControlByText(wrapper, 'OAuth')
    expect(
      wrapper.find('[data-testid="openai-ignore-default-service-tier-downgrade-toggle"]').exists()
    ).toBe(false)

    await selectControlByText(wrapper, 'API Key')
    expect(
      wrapper.get('[data-testid="openai-ignore-default-service-tier-downgrade-toggle"]').attributes('aria-checked')
    ).toBe('false')

    await wrapper.get('form#create-account-form input[type="text"]').setValue('Reset Check')
    await wrapper.get('form#create-account-form input[type="password"]').setValue('sk-reset')
    await wrapper.get('form#create-account-form').trigger('submit.prevent')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0]?.[0]?.extra).not.toHaveProperty(
      'openai_ignore_default_service_tier_downgrade'
    )
  })
})
