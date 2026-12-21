<template>
  <div class="support-panel">
    <form ref="lookupRoot" class="support-lookup" :aria-busy="busy || checking" @submit.prevent="submit">
      <PFormField v-slot="field" id="support-account" class="support-account-field" :label="t('userSupport.account')">
        <PInput :id="field.controlId" v-model="account" data-test="support-account" type="text"
          autocomplete="off" autocapitalize="off" spellcheck="false" maxlength="254"
          :placeholder="t('userSupport.accountPlaceholder')" :disabled="checking || denied"
          role="combobox" aria-autocomplete="list" :aria-controls="suggestionsOpen ? 'support-suggestions' : undefined"
          :aria-expanded="suggestionsOpen" :aria-activedescendant="activeSuggestion >= 0 && suggestionsOpen ? 'support-suggestion-' + activeSuggestion : undefined"
          aria-describedby="support-trial-notice" @keydown="onAccountKeydown" @focus="scheduleSearch" @blur="dismissSuggestions" />
        <div v-if="suggestionsOpen" class="support-suggestions p-options">
          <ul id="support-suggestions" role="listbox" :aria-label="t('userSupport.suggestions')">
            <li v-for="(item, index) in suggestions" :id="'support-suggestion-' + index" :key="item.id" role="option"
              :aria-selected="activeSuggestion === index" :data-active="activeSuggestion === index" @pointerdown.prevent @click="selectSuggestion(item)">
              <bdi>{{ item.email }}</bdi><span class="p-help">#{{ item.id }}</span>
            </li>
          </ul>
          <p v-if="!suggestions.length" role="status" class="p-option-message">{{ t(searching ? 'userSupport.searching' : 'userSupport.noMatches') }}</p>
        </div>
      </PFormField>
      <PButton type="submit" variant="primary" :loading="busy" :disabled="checking || denied || !account.trim()" @pointerdown.prevent>
        <template #leading><PIcon name="search" size="small" /></template>
        {{ t(busy ? 'userSupport.querying' : 'userSupport.submit') }}
      </PButton>
      <p id="support-trial-notice" class="p-help">{{ t('userSupport.trialNotice') }}</p>
      <p v-if="searchError" role="status" class="p-help">{{ t(searchError) }}</p>
    </form>
    <PInlineAlert v-if="errorKey" tone="danger" urgent>{{ t(errorKey) }}</PInlineAlert>
    <div v-if="checking || busy" role="status">
      <span class="p-visually-hidden">{{ t(checking ? 'userSupport.checkingAccess' : 'userSupport.querying') }}</span>
      <PSkeleton :lines="3" height="var(--p-space-40)" shape="rect" />
    </div>
    <div v-else-if="result" data-test="support-result" class="support-results">
      <section class="support-summary" :aria-label="t('userSupport.summary')">
        <div aria-live="polite">
          <p class="p-help">{{ t('userSupport.account') }} · #{{ result.user.id }}</p>
          <strong><bdi>{{ result.user.email }}</bdi></strong>
        </div>
        <PStat :label="t('userSupport.balance')" :value="formatAmount(result.user.balance)" />
        <div class="trial">
          <div>
            <p class="p-help">{{ t('userSupport.trial.label') }} · {{ formatCount(result.trial.amount) }}</p>
            <div class="support-trial-outcome" role="group" :aria-label="trialDescription" :title="trialDescription">
              <PStatusBadge :tone="result.trial.status === 'eligible' ? 'neutral' : 'success'" :label="trialLabel" />
              <span v-if="result.trial.legacy" class="p-help">{{ t('userSupport.trial.historicalShort') }}</span>
            </div>
          </div>
          <PButton v-if="result.trial.status === 'eligible'" data-test="support-grant" :loading="granting"
            :disabled="busy || checking || denied" aria-describedby="support-trial-notice" @click="sendTrial">
            {{ t(granting ? 'userSupport.trial.sending' : 'userSupport.trial.send') }}
          </PButton>
        </div>
      </section>
      <PFormField v-slot="field" id="support-model" class="model-filter" :label="t('userSupport.recentModels')">
        <PCombobox :id="field.controlId" v-model:query="modelQuery" :model-value="selectedModel" :options="modelOptions"
          :disabled="!modelNames?.length" :label="t('userSupport.recentModels')" :search-placeholder="t('userSupport.searchModels')"
          :loading-label="t('userSupport.loadingRecords')" :empty-label="t('userSupport.noMatchingModels')" @update:model-value="filterRecords" />
      </PFormField>
      <PInlineAlert v-if="!modelNames && recordsReady" tone="warning">
        {{ t('userSupport.modelsUnavailable') }}
        <template #actions>
          <PButton data-test="support-retry-models" :loading="reloadingModels" @click="filterRecords('', true)">{{ t('userSupport.retryRecords') }}</PButton>
        </template>
      </PInlineAlert>
      <div v-if="loadingRecords" role="status">
        <span class="p-visually-hidden">{{ t('userSupport.loadingRecords') }}</span>
        <PSkeleton :lines="3" shape="rect" height="var(--p-space-40)" />
      </div>
      <PInlineAlert v-else-if="filterFailed" urgent tone="danger">
        {{ t('userSupport.recordLoadFailed') }}
        <template #actions>
          <PButton data-test="support-retry-records" @click="filterRecords(selectedModel)">{{ t('userSupport.retryRecords') }}</PButton>
        </template>
      </PInlineAlert>
      <PTabs v-model="activeTab" :label="t('userSupport.records')" :items="recordTabs" activation="automatic" :lazy="false">
        <template #panel="{ value }">
          <section v-if="recordsReady" :data-test="'support-' + value">
            <div class="support-section-heading">
              <h2>{{ t(value === 'usage' ? 'userSupport.recentUsage' : 'userSupport.recentErrors') }}</h2>
              <span class="p-help">{{ t('userSupport.newestFirst') }}</span>
            </div>
            <PInlineAlert v-if="result[value].status !== 'ok'" tone="warning">{{ t('userSupport.recordsUnavailable') }}</PInlineAlert>
            <PEmptyState v-else-if="!result[value].items.length" compact :title="t(value === 'usage' ? 'userSupport.noUsage' : 'userSupport.noErrors')" />
            <div v-else-if="value === 'usage'" class="support-record-list">
              <PRecordCard v-for="item in usage" :key="item.id" data-test="support-usage-row" :aria-label="displayModel(item.model)">
                <template #identity>
                  <span class="p-visually-hidden">{{ t('userSupport.columns.model') }}</span>
                  <h3>{{ displayModel(item.model) }}</h3>
                </template>
                <template #status>
                  <PStatusBadge :tone="statusTone(item.status)" :label="t('userSupport.status.' + safeStatus(item.status))" />
                </template>
                <template #summary>
                  <div class="support-meta p-help">
                    <time :datetime="item.created_at">{{ formatTime(item.created_at, true) }}</time>
                    <span>{{ t('userSupport.columns.group') }}: {{ item.group_name || '—' }}</span>
                    <span>{{ t(item.stream ? 'userSupport.stream' : 'userSupport.sync') }}</span>
                  </div>
                  <dl class="support-token-line">
                    <div data-field="tokens"><dt>{{ t('userSupport.columns.tokens') }}</dt><dd><span>↓ {{ formatCount(item.input_tokens) }}</span><span>↑ {{ formatCount(item.output_tokens) }}</span></dd></div>
                    <div data-field="cache-read"><dt>{{ t('userSupport.cacheRead') }}</dt><dd>{{ formatCount(item.cache_read_tokens) }}</dd></div>
                    <div data-field="cache-write"><dt>{{ t('userSupport.cacheWrite') }}</dt><dd>{{ formatCount(item.cache_creation_tokens) }}</dd></div>
                  </dl>
                  <dl class="support-record-footer">
                    <div data-field="charge"><dt>{{ t('userSupport.columns.charge') }}</dt><dd>{{ formatAmount(item.charged_amount) }}</dd></div>
                    <div data-field="duration"><dt>{{ t('userSupport.columns.duration') }}</dt><dd>{{ formatDuration(item.duration_ms) }}</dd></div>
                    <div data-field="first-token"><dt>{{ t('userSupport.firstToken') }}</dt><dd>{{ formatDuration(item.first_token_ms) }}</dd></div>
                    <div data-field="output-tps" :title="t('userSupport.outputTpsHint')"><dt>{{ t('userSupport.outputTps') }}</dt><dd>{{ formatOutputTps(item.output_tps) }}</dd></div>
                  </dl>
                </template>
              </PRecordCard>
            </div>
            <div v-else class="support-record-list">
              <PRecordCard v-for="item in errors" :key="item.id" data-test="support-error-row" :aria-label="displayModel(item.model)">
                <template #identity>
                  <span class="p-visually-hidden">{{ t('userSupport.columns.model') }}</span>
                  <h3>{{ displayModel(item.model) }}</h3>
                </template>
                <template #summary>
                  <div class="support-meta p-help">
                    <time :datetime="item.created_at">{{ formatTime(item.created_at) }}</time>
                    <span>{{ t('userSupport.columns.group') }}: {{ item.group_name || '—' }}</span>
                    <span>{{ t('userSupport.errorKinds.' + safeErrorKind(item.error_kind)) }}</span>
                  </div>
                  <PStatusBadge data-test="support-error-status" tone="warning" :title="t('userSupport.httpStatusHint')" :label="errorStatus(item.status_code, item.category)" />
                  <p data-test="support-error-original" class="original"><span class="support-label">{{ t('userSupport.columns.originalError') }}：</span>{{ originalError(item.original_message) }}</p>
                  <p v-if="item.chineseExplanation" data-test="support-error-chinese" lang="zh-CN"><span class="support-label">{{ t('userSupport.columns.chineseExplanation') }}：</span>{{ item.chineseExplanation }}</p>
                </template>
              </PRecordCard>
            </div>
          </section>
        </template>
      </PTabs>
    </div>
    <PEmptyState v-else-if="!errorKey" icon="search" :title="t('userSupport.initial')" />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  PButton, PCombobox, PEmptyState, PFormField, PIcon, PInlineAlert, PInput, PRecordCard, PSkeleton,
  PStat, PStatusBadge, PTabs, type Tab, type Tone,
} from '@/components/passion'
import { translateSupportErrorToChinese } from './supportErrorTranslation'
import { useAuthStore } from '@/stores/auth'
import { useUserSupportAccess } from '@/composables/useUserSupportAccess'
import { grant, lookup, search, type SupportSearchItem, type UserSupportResult } from '@/api/admin/userSupport'

const { t } = useI18n()
const emit = defineEmits<{ 'access-denied': [] }>()
const auth = useAuthStore()
const access = useUserSupportAccess(auth)
const account = ref('')
const selectedAccount = ref<SupportSearchItem | null>(null)
const checking = ref(true)
const denied = ref(false)
const busy = ref(false)
const pendingGrants = ref(new Set<string>())
const settledGrants = new Map<string, number>()
let grantSequence = 0
const errorKey = ref('')
const result = ref<UserSupportResult | null>(null)
const selectedModel = ref('')
const modelQuery = ref('')
const modelNames = ref<string[]>()
const modelOptions = computed(() => [
  { label: t('userSupport.allModels'), value: '' },
  ...(modelNames.value ?? []).map(model => ({ label: model, value: model })),
])
const reloadingModels = ref(false)
const loadingRecords = ref(false)
const filterFailed = ref(false)
const recordsReady = computed(() => !loadingRecords.value && !filterFailed.value)
let filterVersion = 0

const trialDescription = computed(() => {
  const trial = result.value?.trial
  if (!trial) return ''
  const status = trial.status === 'eligible' ? 'eligible' : trial.status === 'granted' ? 'granted' : 'alreadyReceived'
  return `${t(`userSupport.trial.${status}`)} · ${t(trial.legacy ? 'userSupport.trial.historical' : 'userSupport.trial.once')}`
})
const usage = computed(() => result.value?.usage.items.slice(0, 10) ?? [])
const errors = computed(() => result.value?.errors.items.slice(0, 10).map(item => ({ ...item, chineseExplanation: chineseError(item.original_message) })) ?? [])
const lookupRoot = ref<HTMLElement | null>(null)
type RecordTab = 'usage' | 'errors'
const activeTab = ref<RecordTab>('usage')
const recordTabs = computed<Tab<RecordTab>[]>(() => [
  { value: 'usage', label: t('userSupport.usageTab'), count: recordsReady.value && result.value?.usage.status === 'ok' ? usage.value.length : undefined },
  { value: 'errors', label: t('userSupport.errorsTab'), count: recordsReady.value && result.value?.errors.status === 'ok' ? errors.value.length : undefined },
])
const trialLabel = computed(() => {
  const status = result.value?.trial.status
  return t(status === 'eligible' ? 'userSupport.trial.eligibleShort' : status === 'granted' ? 'userSupport.trial.grantedShort' : 'userSupport.trial.receivedShort')
})
const suggestions = ref<SupportSearchItem[]>([])
const suggestionsOpen = ref(false)
const activeSuggestion = ref(-1)
const searching = ref(false)
const searchError = ref('')
let version = 0
let accessVersion = 0
let searchVersion = 0
let searchTimer: ReturnType<typeof setTimeout> | undefined
const sessionIdentity = () => `${auth.user?.id}:${auth.user?.role}:${auth.token ?? ''}`
const granting = computed(() => result.value !== null && pendingGrants.value.has(`${sessionIdentity()}:${result.value.user.id}`))

function clearResult() {
  modelQuery.value = ''
  version++; result.value = null; errorKey.value = ''; busy.value = false; activeTab.value = 'usage'
  selectedModel.value = ''; modelNames.value = undefined; reloadingModels.value = false; loadingRecords.value = false; filterFailed.value = false
}
function dismissSuggestions() {
  searchVersion++
  if (searchTimer !== undefined) clearTimeout(searchTimer)
  searchTimer = undefined
  suggestions.value = []; suggestionsOpen.value = false; activeSuggestion.value = -1; searching.value = false; searchError.value = ''
}
function revokeAccess(revoke = true) {
  clearResult(); dismissSuggestions()
  denied.value = true; checking.value = false; errorKey.value = 'userSupport.errors.forbidden'
  if (revoke) access.revoke()
  emit('access-denied')
}
async function checkAccess() {
  const requestVersion = ++accessVersion
  checking.value = true; denied.value = true; errorKey.value = ''
  const allowed = await access.refresh()
  if (requestVersion !== accessVersion) return
  checking.value = false; denied.value = !allowed
  if (!allowed) revokeAccess(false)
}
function forbidden(error: unknown) {
  const info = error as { status?: number; code?: string }
  return info?.status === 401 || info?.status === 403 || info?.code === 'FORBIDDEN'
}
function current(requestVersion: number, actor: string) {
  return requestVersion === version && actor === sessionIdentity() && !checking.value && !denied.value
}
function scheduleSearch() {
  dismissSuggestions()
  const query = account.value.trim()
  if (checking.value || denied.value || query.length > 254 || !(/^[0-9]+$/.test(query) || query.length >= 2)) return
  const requestVersion = searchVersion
  searchTimer = setTimeout(() => { searchTimer = undefined; void fetchSuggestions(query, requestVersion) }, 250)
}
async function fetchSuggestions(query: string, requestVersion: number) {
  const actor = sessionIdentity()
  searching.value = true; suggestionsOpen.value = true
  try {
    const response = await search(query)
    if (requestVersion !== searchVersion || actor !== sessionIdentity() || checking.value || denied.value) return
    suggestions.value = response.items.filter(item => Number.isSafeInteger(item.id) && item.id > 0 && typeof item.email === 'string').slice(0, 8)
  } catch (error) {
    if (requestVersion !== searchVersion || actor !== sessionIdentity()) return
    if (forbidden(error)) revokeAccess()
    else { suggestionsOpen.value = false; searchError.value = 'userSupport.errors.searchUnavailable' }
  } finally {
    if (requestVersion === searchVersion) searching.value = false
  }
}
function selectSuggestion(item: SupportSearchItem) {
  if (checking.value || denied.value) return
  clearResult()
  account.value = item.email
  // Set this after the synchronous input watcher clears the previous selection.
  selectedAccount.value = { id: item.id, email: item.email }
  dismissSuggestions()
  void submit()
}
function onAccountKeydown(event: KeyboardEvent) {
  if (event.isComposing) return
  if (event.key === 'Escape' || event.key === 'Tab') { dismissSuggestions(); return }
  if (event.key === 'Enter' && suggestionsOpen.value && activeSuggestion.value >= 0) {
    const item = suggestions.value[activeSuggestion.value]
    if (item) { event.preventDefault(); selectSuggestion(item) }
  } else if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
    event.preventDefault()
    if (!suggestions.value.length) { scheduleSearch(); return }
    suggestionsOpen.value = true
    activeSuggestion.value = activeSuggestion.value < 0
      ? event.key === 'ArrowDown' ? 0 : suggestions.value.length - 1
      : (activeSuggestion.value + (event.key === 'ArrowDown' ? 1 : -1) + suggestions.value.length) % suggestions.value.length
    void nextTick(() => {
      const option = lookupRoot.value?.querySelector<HTMLElement>(`#support-suggestion-${activeSuggestion.value}`)
      const scroller = lookupRoot.value?.querySelector<HTMLElement>('.support-suggestions')
      if (!option || !scroller) return
      if (option.offsetTop < scroller.scrollTop) scroller.scrollTop = option.offsetTop
      else if (option.offsetTop + option.offsetHeight > scroller.scrollTop + scroller.clientHeight) {
        scroller.scrollTop = option.offsetTop + option.offsetHeight - scroller.clientHeight
      }
    })
  }
}
function onOutside(event: Event) {
  if (event.target instanceof Node && !lookupRoot.value?.contains(event.target)) dismissSuggestions()
}
watch(account, () => { selectedAccount.value = null; clearResult(); scheduleSearch() }, { flush: 'sync' })
watch(sessionIdentity, () => { selectedAccount.value = null; clearResult(); dismissSuggestions(); settledGrants.clear(); void checkAccess() }, { flush: 'sync' })
watch(access.canAccess, enabled => {
  if (!enabled && !checking.value && !denied.value) revokeAccess(false)
}, { flush: 'sync' })
onMounted(() => { document.addEventListener('pointerdown', onOutside); void checkAccess() })
onBeforeUnmount(() => { version++; accessVersion++; denied.value = true; dismissSuggestions(); document.removeEventListener('pointerdown', onOutside) })

async function filterRecords(value: unknown, modelsOnly = false) {
  const userID = result.value?.user.id
  if (!userID || checking.value || denied.value || typeof value !== 'string') return
  const accountVersion = version
  const request = ++filterVersion
  const actor = sessionIdentity()
  selectedModel.value = value
  reloadingModels.value = modelsOnly
  loadingRecords.value = !modelsOnly
  filterFailed.value = false
  try {
    const response = await readRecords(String(userID), value)
    if (!current(accountVersion, actor) || request !== filterVersion || !result.value) return
    if (response.user.id !== userID) throw new Error('Mismatched support lookup')
    result.value = { ...result.value, usage: response.usage, errors: response.errors }
    if (!value) modelNames.value = response.models
  } catch (error) {
    if (!current(accountVersion, actor)) return
    if (forbidden(error)) revokeAccess()
    else if (!modelsOnly && request === filterVersion) filterFailed.value = true
  } finally {
    if (accountVersion === version && request === filterVersion) {
      loadingRecords.value = false
      reloadingModels.value = false
    }
  }
}

function readRecords(account: string, model: string) {
  return model ? lookup(account, model) : lookup(account)
}

async function submit() {
  if (busy.value || checking.value || denied.value) return
  const currentUserID = result.value?.user.id
  const model = selectedModel.value
  const models = modelNames.value
  const tab = activeTab.value
  clearResult(); dismissSuggestions()
  const label = account.value.trim()
  const userID = currentUserID ?? selectedAccount.value?.id
  const value = userID ? String(userID) : label
  if (!value || value.length > 254) { errorKey.value = 'userSupport.errors.invalidAccount'; return }
  const requestVersion = version; const actor = sessionIdentity()
  const startedGrantSequence = grantSequence
  busy.value = true
  try {
    let response = await readRecords(value, model)
    if (!current(requestVersion, actor)) return
    if (userID && response.user.id !== userID) throw new Error('Mismatched support lookup')
    // A lookup started before a successful grant may carry a pre-grant
    // snapshot. Fetch again after the receipt instead of reviving eligibility.
    if ((settledGrants.get(`${actor}:${response.user.id}`) ?? 0) > startedGrantSequence) {
      const userID = response.user.id
      response = await readRecords(String(userID), model)
      if (response.user.id !== userID) throw new Error('Mismatched support lookup')
    }
    if (current(requestVersion, actor)) {
      result.value = response
      selectedModel.value = model
      modelNames.value = model ? models : response.models
      activeTab.value = tab
    }
  } catch (error: unknown) {
    if (!current(requestVersion, actor)) return
    const info = error as { status?: number; code?: string }
    if (forbidden(error)) revokeAccess()
    else if (info?.status === 404 || info?.code === 'USER_NOT_FOUND') errorKey.value = 'userSupport.errors.userNotFound'
    else if (info?.status === 400 || info?.code === 'INVALID_ACCOUNT') errorKey.value = 'userSupport.errors.invalidAccount'
    else errorKey.value = 'userSupport.errors.unavailable'
  } finally { if (version === requestVersion) busy.value = false }
}
async function sendTrial() {
  const customer = result.value
  if (!customer || customer.trial.status !== 'eligible' || granting.value || busy.value || checking.value || denied.value) return
  const requestVersion = version; const actor = sessionIdentity(); const userID = customer.user.id
  const pendingKey = `${actor}:${userID}`
  pendingGrants.value.add(pendingKey); errorKey.value = ''
  try {
    const response = await grant(userID)
    if (actor !== sessionIdentity() || checking.value || denied.value) return
    if (response.user.id !== userID) {
      if (current(requestVersion, actor)) errorKey.value = 'userSupport.errors.grantUnavailable'
      return
    }
    settledGrants.set(pendingKey, ++grantSequence)
    if (result.value?.user.id !== userID) return
    const refreshVersion = version
    result.value = { ...result.value, user: response.user, trial: response.trial }
    if (refreshVersion !== requestVersion) {
      try {
        const snapshot = await readRecords(String(userID), selectedModel.value)
        if (!current(refreshVersion, actor) || result.value?.user.id !== userID) return
        if (snapshot.user.id !== userID) throw new Error('Mismatched support lookup')
        result.value = { ...result.value, user: snapshot.user, trial: snapshot.trial }
      } catch (error) {
        if (!current(refreshVersion, actor)) return
        if (forbidden(error)) revokeAccess()
        else errorKey.value = 'userSupport.errors.refreshAfterGrant'
      }
    }
  } catch (error) {
    if (!current(requestVersion, actor)) return
    if (forbidden(error)) revokeAccess()
    else errorKey.value = 'userSupport.errors.grantUnavailable'
  } finally { pendingGrants.value.delete(pendingKey) }
}
function formatTime(value: string, seconds = false) {
  const date = new Date(value)
  if (!Number.isFinite(date.getTime())) return '—'
  const parts = Object.fromEntries(new Intl.DateTimeFormat('en-GB', { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: seconds ? '2-digit' : undefined, hourCycle: 'h23' }).formatToParts(date).map(part => [part.type, part.value]))
  return `${parts.year}-${parts.month}-${parts.day} ${parts.hour}:${parts.minute}${seconds ? `:${parts.second}` : ''}`
}
function formatCount(value: number | null) { return typeof value === 'number' && Number.isFinite(value) ? value.toLocaleString() : '—' }
function formatAmount(value: number) { return typeof value === 'number' && Number.isFinite(value) ? value.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 6 }) : '—' }
function formatDuration(value: number | null) { return typeof value === 'number' && Number.isFinite(value) ? `${(value / 1000).toFixed(2)}s` : '—' }
function formatOutputTps(value: number | null) { return typeof value === 'number' && Number.isFinite(value) && value > 0 ? `${value.toFixed(1)} tok/s` : '—' }
function displayModel(model: string) { return model && model !== 'unknown' ? model : t('userSupport.unknownModel') }
function errorStatus(value: unknown, category: string) {
  const http = typeof value === 'number' && Number.isInteger(value) && value >= 100 && value <= 599 ? `HTTP ${value}｜` : ''
  return http + t(`userSupport.categories.${safeCategory(category)}`)
}
function originalError(value: unknown) { return typeof value === 'string' && value.trim() ? value : t('userSupport.noOriginalError') }
function chineseError(value: unknown) {
  if (typeof value !== 'string' || !/[a-z]{2}/i.test(value) || /[\u3400-\u9fff]/.test(value)) return ''
  return translateSupportErrorToChinese(value) ?? t('userSupport.noChineseTranslation')
}
const statuses = new Set(['completed', 'interrupted', 'failed', 'empty', 'unknown'])
const categories = new Set(['auth', 'quota', 'rate_limit', 'invalid_request', 'timeout', 'service_unavailable', 'other'])
const errorKinds = new Set(['request', 'auth', 'account_auth', 'routing', 'upstream', 'network', 'internal', 'unknown'])
function safeStatus(value: string) { return statuses.has(value) ? value : 'unknown' }
function safeCategory(value: string) { return categories.has(value) ? value : 'other' }
function safeErrorKind(value: unknown) { return typeof value === 'string' && errorKinds.has(value) ? value : 'unknown' }
function statusTone(value: string): Tone {
  if (value === 'completed') return 'success'
  if (value === 'failed') return 'danger'
  return value === 'interrupted' ? 'warning' : 'neutral'
}
</script>

<style scoped>
.support-panel { container: support / inline-size; }
.support-panel, .support-results { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-16); min-width: 0; }
.support-lookup { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: end; gap: var(--p-space-8); max-width: 42rem; }
.support-lookup > p { grid-column: 1 / -1; }
.support-account-field { position: relative; }
.support-suggestions { position: absolute; inset-inline: 0; top: calc(100% + var(--p-space-4)); max-height: min(300px, 50dvh); }
.support-suggestions .p-help { flex: none; }
.support-summary { display: flex; align-items: center; flex-wrap: wrap; gap: var(--p-space-16); padding-block: var(--p-space-16); border-block: 1px solid var(--p-color-border-subtle); }
.support-summary > div:first-child { flex: 1 1 16rem; min-width: 0; }
.trial, .support-trial-outcome, .support-section-heading, .support-meta { display: flex; gap: var(--p-space-8) var(--p-space-12); flex-wrap: wrap; align-items: center; }
.trial { margin-inline-start: auto; }
.model-filter { max-width: var(--p-layout-search-max); }
.support-section-heading { justify-content: space-between; margin-bottom: var(--p-space-12); }
.support-record-list { display: grid; gap: var(--p-space-12); grid-template-columns: repeat(auto-fit, minmax(min(100%, 29rem), 1fr)); }
.support-record-list .p-record { min-width: 0; align-content: start; background: var(--p-color-surface); container: record / inline-size; }
.support-record-list :deep(.p-record-summary) { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-8); font: var(--p-type-label); }
.support-record-list h3 { font: var(--p-type-body); font-weight: 600; }
.support-record-list :deep(header .p-status) { max-width: 45%; }
.support-label, .support-record-list dt { color: var(--p-color-text-secondary); }
.support-token-line, .support-record-footer { display: grid; gap: var(--p-space-8); grid-template-columns: repeat(4, minmax(0, 1fr)); }
.support-token-line [data-field="tokens"] { grid-column: span 2; }
.support-token-line [data-field="tokens"] dd { display: flex; flex-wrap: wrap; gap: var(--p-space-8); }
.support-record-footer, .original { border-top: 1px solid var(--p-color-border-subtle); padding-top: var(--p-space-8); }
.original { white-space: pre-wrap; }
@container record (max-width: 395px) {
  .support-token-line, .support-record-footer { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@container support (max-width: 760px) {
  .trial { flex-basis: 100%; justify-content: space-between; }
  .model-filter { max-width: none; }
}
@container support (max-width: 440px) {
  .support-lookup { grid-template-columns: minmax(0, 1fr); }
}
</style>
