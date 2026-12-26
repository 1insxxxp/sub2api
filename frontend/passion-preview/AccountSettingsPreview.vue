<script setup lang="ts">
import { computed, provide, ref } from 'vue'
import CreateAccountModal from '../src/components/account/CreateAccountModal.vue'
import EditAccountModal from '../src/components/account/EditAccountModal.vue'
import { PButton, PSelect } from '../src/components/passion'
import type { Account } from '../src/types'
import { adminAppearanceKey } from '../src/composables/useAdminAppearance'
import { useWorkspaceDesignScope } from '../src/composables/useWorkspaceDesignScope'

const admin = ref(true)
provide(adminAppearanceKey, admin)
useWorkspaceDesignScope(admin)
type AccountScenario = Account['platform'] | 'antigravity-upstream' | 'vertex-gemini' | 'vertex-apikey' | 'vertex-anthropic' | 'bedrock-sigv4' | 'bedrock-apikey'
const options: Array<{ value: AccountScenario; label: string }> = [{ value: 'gemini', label: 'Gemini API Key' }, { value: 'anthropic', label: 'Anthropic OAuth' }, { value: 'openai', label: 'OpenAI API Key' }, { value: 'ollama_cloud', label: 'Ollama Credits' }, { value: 'zhipu', label: 'Zhipu Coding' }, { value: 'antigravity', label: 'Antigravity OAuth' }, { value: 'antigravity-upstream', label: 'Antigravity Upstream' }, { value: 'vertex-gemini', label: 'Vertex Gemini JSON' }, { value: 'vertex-apikey', label: 'Vertex Gemini API Key' }, { value: 'vertex-anthropic', label: 'Vertex Anthropic JSON' }, { value: 'bedrock-sigv4', label: 'Bedrock SigV4' }, { value: 'bedrock-apikey', label: 'Bedrock API Key' }]
const initialScenario = new URLSearchParams(location.search).get('scenario')
const mode = ref<AccountScenario | null>(options.find(option => option.value === initialScenario)?.value ?? 'gemini')
const showCreate = ref(false)
const showEdit = ref(false)
const theme = new URLSearchParams(location.search).get('theme') === 'dark' ? 'dark' : 'light'
const isVertex = computed(() => mode.value?.startsWith('vertex-'))
const isBedrock = computed(() => mode.value?.startsWith('bedrock-'))
const account = computed<Account>(() => ({
  id: 101, name: 'Account fixture', notes: '', platform: isBedrock.value || mode.value === 'vertex-anthropic' ? 'anthropic' : mode.value === 'vertex-gemini' || mode.value === 'vertex-apikey' ? 'gemini' : mode.value === 'antigravity-upstream' ? 'antigravity' : mode.value ?? 'gemini',
  type: isBedrock.value ? 'bedrock' : isVertex.value ? 'service_account' : mode.value === 'antigravity-upstream' ? 'upstream' : mode.value === 'anthropic' || mode.value === 'antigravity' ? 'oauth' : 'apikey',
  credentials: mode.value === 'anthropic' ? { access_token: 'synthetic-token' } : {
    api_key: 'synthetic-key', base_url: 'https://relay.invalid/v1', pool_mode: true, pool_mode_retry_count: 3,
    pool_mode_retry_status_codes: [401, 403, 429], explicit_cache_upstream: true, explicit_cache_upstream_max_ttl_seconds: 1800,
    custom_error_codes_enabled: true, custom_error_codes: [401, 503],
    ...(mode.value === 'ollama_cloud' ? { account_mode: 'ollama_credits', monthly_credit_usd: 60, api_protocol: 'chat_completions' } : {}),
    ...(mode.value === 'zhipu' ? { account_mode: 'coding', api_protocol: 'chat_completions', zhipu_organization: 'fixture-org', zhipu_project: 'fixture-project' } : {}),
    ...(mode.value === 'antigravity' ? { antigravity_project_id: 'synthetic-project-with-a-long-name-for-responsive-checking' } : {}),
    ...(isVertex.value ? { auth_mode: mode.value === 'vertex-apikey' ? 'apikey' : 'service_account', project_id: 'synthetic-project-with-a-long-name-for-responsive-checking', client_email: 'synthetic-service-account@example.invalid', location: 'asia-southeast1', tier_id: 'vertex' } : {}),
    ...(isBedrock.value ? { auth_mode: mode.value === 'bedrock-apikey' ? 'apikey' : 'sigv4', aws_region: 'ap-southeast-2', aws_access_key_id: 'fixture-access', aws_force_global: 'true' } : {}),
  },
  ...(isVertex.value ? { credentials_status: { has_api_key: true, has_service_account_json: true } } : {}),
  ...(mode.value === 'anthropic' ? {
    window_cost_limit: 25, window_cost_sticky_reserve: 2, max_sessions: 4, session_idle_timeout_minutes: 5,
    base_rpm: 60, rpm_strategy: 'tiered', rpm_sticky_buffer: 10, user_msg_queue_mode: 'serialize',
    enable_tls_fingerprint: true, session_id_masking_enabled: true, cache_ttl_override_enabled: true,
    cache_ttl_override_target: '5m', custom_base_url_enabled: true, custom_base_url: 'https://relay.invalid/v1',
  } : {}),
  extra: {
    quota_limit: 300, quota_daily_limit: 10, quota_weekly_limit: 60,
    quota_daily_reset_mode: 'fixed', quota_daily_reset_hour: 0,
    quota_weekly_reset_mode: 'fixed', quota_weekly_reset_day: 1, quota_weekly_reset_hour: 0,
    quota_reset_timezone: 'UTC', quota_notify_daily_enabled: true,
    quota_notify_daily_threshold: 20, quota_notify_daily_threshold_type: 'percentage',
  },
  proxy_id: null, concurrency: 1, priority: 1, rate_multiplier: 1, status: 'active', group_ids: [], groups: [],
  model_system_prompts: { 'fixture-model-with-a-long-name-for-responsive-checking': 'Answer using the provided context.\nKeep the response concise.', 'fixture-second-model': 'Use plain language.' },
  auto_pause_on_expired: false, expires_at: null,
  error_message: null, last_used_at: null, created_at: '2026-12-01T00:00:00Z', updated_at: '2026-12-01T00:00:00Z',
  schedulable: true, rate_limited_at: null, rate_limit_reset_at: null, overload_until: null,
  temp_unschedulable_until: null, temp_unschedulable_reason: null,
  session_window_start: null, session_window_end: null, session_window_status: null,
}))
</script>

<template>
  <main class="account-preview" :data-theme="theme">
    <PSelect v-model="mode" :options="options" label="Account type" />
    <PButton data-testid="preview-create" @click="showCreate = true">新增账号</PButton>
    <PButton data-testid="preview-edit" @click="showEdit = true">编辑账号</PButton>
    <pre data-testid="preview-saved-payload" />
    <CreateAccountModal :show="showCreate" :proxies="[]" :groups="[]" @close="showCreate = false" />
    <EditAccountModal :show="showEdit" :account="account" :proxies="[]" :groups="[]" @close="showEdit = false" />
  </main>
</template>

<style scoped>
.account-preview { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; min-height: 100vh; padding: 24px; background: var(--p-color-canvas); }
.account-preview > pre { width: 100%; white-space: pre-wrap; overflow-wrap: anywhere; }
</style>
