<template>
  <AuthLayout :title="t('mcp.consentTitle')" :description="t('mcp.consentDescription')">
    <section :aria-label="t('mcp.consentTitle')" :aria-busy="loading || submitting" class="consent">
      <div v-if="loading" role="status" class="waiting"><PSpinner :label="t('mcp.consentLoading')" />{{ t('mcp.consentLoading') }}</div>
      <div v-else-if="previewError" class="entry-form">
        <PInlineAlert tone="danger" urgent>{{ previewError }}</PInlineAlert>
        <p>{{ t('mcp.consentRetryHint') }}</p>
        <RouterLink to="/settings/mcp" class="entry-link">{{ t('mcp.backToConnections') }}</RouterLink>
      </div>
      <form v-else-if="consent" class="entry-form" @submit.prevent="decide(true)">
        <dl>
          <div>
            <dt>{{ t('mcp.applicationName') }}</dt>
            <dd data-testid="client-name"><strong>{{ consent.client_name }}</strong></dd>
          </div>
          <div>
            <dt>{{ t('mcp.clientId') }}</dt>
            <dd><code>{{ consent.client_id }}</code></dd>
          </div>
          <div>
            <dt>{{ t('mcp.returnAddress') }}</dt>
            <dd data-testid="redirect-origin"><strong>{{ redirectOrigin }}</strong></dd>
            <dd data-testid="redirect-uri"><code>{{ consent.redirect_uri }}</code></dd>
          </div>
          <div>
            <dt>{{ t('mcp.requestedAccess') }}</dt>
            <dd>{{ t('mcp.requestedAccessDescription') }}</dd>
            <dd><code>{{ consent.resource }}</code></dd>
          </div>
        </dl>
        <PInlineAlert tone="warning">{{ t('mcp.untrustedApplicationHint') }}</PInlineAlert>
        <p v-if="authStore.user?.email">{{ t('mcp.signedInAs', { email: authStore.user.email }) }}</p>
        <PFormField id="mcp-consent-scope" v-slot="field" :label="t('mcp.scope')"
          :help="t(scope === 'admin' ? 'mcp.adminScopeHint' : 'mcp.userScopeHint')">
          <PSelect :id="field.controlId" :label="t('mcp.scope')" :model-value="scope" :options="scopeOptions"
            :disabled="submitting" :aria-describedby="field.describedBy" @update:model-value="setScope" />
        </PFormField>
        <PFormField id="mcp-consent-permissions" v-slot="field" :label="t('mcp.permissions')"
          :help="t(readOnly ? 'mcp.readOnlyHint' : 'mcp.readWriteHint')" :class="{ 'write-access': !readOnly }">
          <PSelect :id="field.controlId" :label="t('mcp.permissions')" :model-value="readOnly ? 'read' : 'write'"
            :options="permissionOptions" :disabled="submitting" :aria-describedby="field.describedBy"
            @update:model-value="setReadOnly" />
        </PFormField>
        <PInlineAlert v-if="scope === 'admin' && !readOnly" data-testid="admin-write-hint" tone="warning">{{ t('mcp.adminWriteHint') }}</PInlineAlert>
        <PInlineAlert v-if="submitError" tone="danger" urgent>{{ submitError }}</PInlineAlert>
        <div class="consent-actions">
          <PButton data-testid="deny" :disabled="submitting" @click="decide(false)">{{ t('mcp.deny') }}</PButton>
          <PButton data-testid="approve" type="submit" variant="primary" :disabled="submitting">{{ t(submitting ? 'common.processing' : 'mcp.approve') }}</PButton>
        </div>
      </form>
    </section>
    <TotpStepUpDialog :controller="stepUp" />
  </AuthLayout>
</template>

<script setup lang="ts">
import AuthLayout from '@/components/layout/AuthLayout.vue'
import { PButton, PFormField, PInlineAlert, PSelect, PSpinner } from '@/components/passion'
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { mcpAPI, type MCPAccessScope, type MCPAuthorization, type MCPConsent } from '@/api/mcp'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import { isStepUpBlocked, isStepUpCancelled, stepUpBlockReason, useStepUp } from '@/composables/useStepUp'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const route = useRoute()
const authStore = useAuthStore()
const stepUp = useStepUp()
const loading = ref(true)
const submitting = ref(false)
const previewError = ref('')
const submitError = ref('')
const consent = ref<MCPConsent | null>(null)
const scope = ref<MCPAccessScope>('user')
const readOnly = ref(true)
let authorization: MCPAuthorization | null = null
let generation = 0
const redirectOrigin = computed(() => consent.value ? new URL(consent.value.redirect_uri).origin : '')

const scopeOptions = computed(() => [
  { value: 'user', label: t('mcp.userScope') },
  ...(authStore.isAdmin ? [{ value: 'admin', label: t('mcp.adminScope') }] : [])
])

const permissionOptions = computed(() => [
  { value: 'read', label: t('mcp.readOnly') },
  { value: 'write', label: t('mcp.readWrite') }
])

function setScope(value: string | number | boolean | null): void {
  scope.value = value === 'admin' ? 'admin' : 'user'
}

function setReadOnly(value: string | null): void {
  readOnly.value = value !== 'write'
}

function errorMessage(error: unknown, fallback: string): string {
  const message = (error as { message?: unknown } | null)?.message
  return typeof message === 'string' && message ? message : fallback
}

function parseAuthorization(): MCPAuthorization {
  const required = ['response_type', 'client_id', 'redirect_uri', 'code_challenge', 'code_challenge_method', 'resource'] as const
  const allowed = [...required, 'scope', 'state']
  const values: Record<string, string> = {}
  for (const [key, value] of Object.entries(route.query)) {
    if (!allowed.includes(key) || typeof value !== 'string' || value.length > 4096) {
      throw new Error(t('mcp.invalidRequest'))
    }
    values[key] = value
  }
  if (required.some(key => !values[key]) || values.response_type !== 'code' ||
    values.code_challenge_method !== 'S256' || !/^[A-Za-z0-9_-]{43}$/.test(values.code_challenge) ||
    (values.scope !== undefined && values.scope !== '' && values.scope !== 'mcp')) {
    throw new Error(t('mcp.invalidRequest'))
  }
  return values as unknown as MCPAuthorization
}

function validatePreview(result: MCPConsent, request: MCPAuthorization): void {
  if (result.client_id !== request.client_id || result.redirect_uri !== request.redirect_uri ||
    result.resource !== request.resource || result.scope !== 'mcp' || typeof result.client_name !== 'string') {
    throw new Error(t('mcp.invalidRequest'))
  }
  const redirect = new URL(result.redirect_uri)
  if (!['https:', 'http:'].includes(redirect.protocol) || redirect.username || redirect.password || redirect.hash) {
    throw new Error(t('mcp.invalidRequest'))
  }
}

async function loadConsent(): Promise<void> {
  const current = ++generation
  stepUp.onCancel()
  loading.value = true
  submitting.value = false
  previewError.value = ''
  submitError.value = ''
  consent.value = null
  authorization = null
  scope.value = 'user'
  readOnly.value = true
  try {
    const request = parseAuthorization()
    const result = await mcpAPI.previewAuthorization({ ...request })
    if (current !== generation) return
    validatePreview(result, request)
    authorization = Object.freeze({ ...request })
    consent.value = result
  } catch (error) {
    if (current === generation) previewError.value = errorMessage(error, t('mcp.consentLoadFailed'))
  } finally {
    if (current === generation) loading.value = false
  }
}

async function decide(approved: boolean): Promise<void> {
  if (loading.value || submitting.value || !consent.value || !authorization) return
  const current = generation
  const expectedRedirect = new URL(consent.value.redirect_uri)
  const input = {
    authorization: { ...authorization },
    approved,
    scope: approved && authStore.isAdmin ? scope.value : 'user' as const,
    read_only: approved ? readOnly.value : true
  }
  submitting.value = true
  submitError.value = ''
  try {
    const action = async () => {
      // A changed route or unmounted page must not retry a previous consent.
      if (current !== generation) throw new Error(t('mcp.invalidRequest'))
      try {
        return await mcpAPI.authorize(input)
      } catch (error) {
        // Do not open a step-up prompt for a request that is no longer shown.
        if (current !== generation) throw new Error(t('mcp.invalidRequest'))
        throw error
      }
    }
    const result = approved && input.scope === 'admin' ? await stepUp.run(action) : await action()
    if (current !== generation) return
    const destination = new URL(result.redirect_url)
    if (destination.origin !== expectedRedirect.origin || destination.pathname !== expectedRedirect.pathname ||
      destination.username || destination.password || destination.hash) {
      throw new Error(t('mcp.invalidRedirect'))
    }
    window.location.assign(result.redirect_url)
  } catch (error) {
    if (current !== generation) return
    if (!isStepUpCancelled(error)) {
      submitError.value = isStepUpBlocked(error)
        ? stepUpBlockReason(error) === 'STEP_UP_ADMIN_API_KEY_FORBIDDEN' ? t('stepUp.adminApiKeyForbidden') : t('stepUp.notEnabled')
        : errorMessage(error, t('mcp.consentSubmitFailed'))
    }
    submitting.value = false
  }
}

watch(() => route.fullPath, loadConsent, { immediate: true })
onBeforeUnmount(() => {
  generation++
  authorization = null
  stepUp.onCancel()
})
</script>

<style scoped>
.consent { overflow-wrap: anywhere; }
dl { display: grid; gap: var(--p-space-12); }
dt, p { font: var(--p-type-caption); color: var(--p-color-text-secondary); }
dd { margin-top: var(--p-space-4); }
code { font: var(--p-type-code); color: var(--p-color-text-secondary); white-space: normal; }
.write-access :deep(.p-help) { color: var(--p-color-warning); }
.consent-actions { display: grid; gap: var(--p-space-12); grid-template-columns: repeat(2, minmax(0, 1fr)); }
.consent-actions .p-button, .consent :deep(.p-select-trigger) { min-height: var(--p-size-touch-target); }
</style>
