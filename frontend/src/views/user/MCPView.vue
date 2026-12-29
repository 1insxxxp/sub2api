<template>
  <AppLayout>
    <div v-bind="appearance" class="passion-ui user-workspace mcp-page">
      <PPageHeader :title="t('mcp.title')" :description="t('mcp.description')" />

      <section class="mcp-connection" aria-labelledby="mcp-connection-title" :aria-busy="connectionLoading">
        <header class="mcp-section-heading">
          <PIcon name="mcp" />
          <div>
            <h2 id="mcp-connection-title">{{ t('mcp.connectionTitle') }}</h2>
            <p>{{ t('mcp.connectionDescription') }}</p>
          </div>
        </header>
        <PFormField id="mcp-endpoint" :label="t('mcp.endpoint')">
          <div class="mcp-endpoint">
            <PInput id="mcp-endpoint" v-model="endpoint" readonly
              :placeholder="connectionLoading ? t('mcp.connectionLoading') : ''" />
            <PIconButton data-testid="copy-endpoint" icon="copy" variant="secondary" :label="t('mcp.copyEndpoint')"
              :disabled="!endpoint || connectionLoading" @click="copyToClipboard(endpoint)" />
          </div>
        </PFormField>
        <div v-if="connectionError" class="mcp-connection-error">
          <p role="alert">{{ connectionError }}</p>
          <PIconButton data-testid="retry-connection" icon="refresh" :label="t('common.refresh')"
            :loading="connectionLoading" @click="loadConnection" />
        </div>
        <ol class="mcp-steps">
          <li>{{ t('mcp.connectStep1') }}</li>
          <li>{{ t('mcp.connectStep2') }}</li>
          <li>{{ t('mcp.connectStep3') }}</li>
        </ol>
        <p class="mcp-capabilities">{{ t('mcp.capabilities') }}</p>
      </section>

      <section class="mcp-grants" aria-labelledby="mcp-grants-title">
        <header class="mcp-grants-heading">
          <div>
            <h2 id="mcp-grants-title">{{ t('mcp.grantsTitle') }}</h2>
            <p>{{ t('mcp.grantsDescription') }}</p>
          </div>
          <PIconButton data-testid="refresh-grants" icon="refresh" :label="t('common.refresh')"
            :loading="loading" :disabled="revoking" @click="loadGrants" />
        </header>
        <div :aria-busy="loading">
          <PErrorState v-if="loadError" :title="t('mcp.grantsTitle')" role="alert" :message="loadError" />
          <div v-else-if="loading" class="mcp-loading" role="status" :aria-label="t('mcp.loading')">
            <PSkeleton v-for="row in 3" :key="row" :lines="3" />
          </div>
          <PEmptyState v-else-if="grants.length === 0" :title="t('mcp.grantsTitle')" :description="t('mcp.empty')" icon="mcp" />
          <ul v-else class="mcp-grant-list">
            <li v-for="grant in grants" :key="grant.id" class="mcp-grant" :data-grant-id="grant.id">
              <div class="mcp-grant-details">
                <div class="mcp-grant-name">
                  <h3>{{ grant.client_name }}</h3>
                  <PStatusBadge :label="grantStatus(grant)" :tone="isActive(grant) ? 'success' : 'neutral'" />
                </div>
                <div class="mcp-permissions">
                  <PBadge>{{ grant.scope === 'admin' ? t('mcp.adminScope') : t('mcp.userScope') }}</PBadge>
                  <PBadge :tone="grant.read_only ? 'neutral' : 'warning'">{{ grant.read_only ? t('mcp.readOnly') : t('mcp.readWrite') }}</PBadge>
                </div>
                <PDescriptionList class="mcp-grant-details-list" :items="grantDetails(grant)" :columns="2" />
              </div>
              <PButton v-if="!grant.revoked_at" variant="ghost" class="mcp-revoke"
                :aria-label="`${t('mcp.revoke')} ${grant.client_name}`" @click="revokeTarget = grant">
                <template #leading><PIcon name="x" size="small" /></template>{{ t('mcp.revoke') }}
              </PButton>
            </li>
          </ul>
        </div>
      </section>

      <PDialog :open="!!revokeTarget" :title="t('mcp.revokeTitle')" :close-label="t('common.close')" width="narrow"
        :dismissible="!revoking" @close="closeRevoke">
        <p class="mcp-confirm-message">{{ t('mcp.revokeConfirm', { name: revokeTarget?.client_name || '' }) }}</p>
        <PInlineAlert v-if="revokeError" tone="danger" urgent>{{ revokeError }}</PInlineAlert>
        <template #footer>
          <PButton :disabled="revoking" @click="closeRevoke">{{ t('common.cancel') }}</PButton>
          <PButton data-testid="confirm-revoke" variant="danger" :loading="revoking" :disabled="loading" @click="revokeGrant">
            {{ revoking ? t('common.processing') : t('mcp.revoke') }}
          </PButton>
        </template>
      </PDialog>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { mcpAPI, type MCPGrant } from '@/api/mcp'
import { PBadge, PButton, PDescriptionList, PDialog, PEmptyState, PErrorState, PFormField, PIcon, PIconButton, PInlineAlert, PInput, PPageHeader, PSkeleton, PStatusBadge } from '@/components/passion'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useClipboard } from '@/composables/useClipboard'
import { useAppStore } from '@/stores/app'
import { formatDate } from '@/utils/format'

const { t } = useI18n()
const appearance = usePassionAppearance()
const appStore = useAppStore()
const { copyToClipboard } = useClipboard()
const endpoint = ref('')
const connectionLoading = ref(false)
const connectionError = ref('')
const grants = ref<MCPGrant[]>([])
const loading = ref(false)
const loadError = ref('')
const revokeTarget = ref<MCPGrant | null>(null)
const revoking = ref(false)
const revokeError = ref('')
let unmounted = false

function errorMessage(error: unknown, fallback: string): string {
  const message = (error as { message?: unknown } | null)?.message
  return typeof message === 'string' && message ? message : fallback
}

async function loadConnection(): Promise<void> {
  if (connectionLoading.value) return
  connectionLoading.value = true
  connectionError.value = ''
  endpoint.value = ''
  try {
    const result = await mcpAPI.getConnectionConfig()
    if (!unmounted) endpoint.value = result.resource
  } catch (error) {
    if (!unmounted) connectionError.value = errorMessage(error, t('mcp.connectionLoadFailed'))
  } finally {
    connectionLoading.value = false
  }
}

function isActive(grant: MCPGrant): boolean {
  return !grant.revoked_at && !grant.invalidated && new Date(grant.expires_at).getTime() > Date.now()
}

function grantStatus(grant: MCPGrant): string {
  if (grant.revoked_at) return t('mcp.revoked')
  if (grant.invalidated) return t('mcp.invalidated')
  return isActive(grant) ? t('mcp.active') : t('mcp.expired')
}

function grantDetails(grant: MCPGrant) {
  return [
    { key: 'client-id', label: t('mcp.clientIdLabel'), value: grant.client_id, span: 2 as const },
    { key: 'created-at', label: t('mcp.createdAtLabel'), value: formatDate(grant.created_at) },
    { key: 'expires-at', label: t('mcp.expiresAtLabel'), value: formatDate(grant.expires_at) },
    { key: 'last-used-at', label: t('mcp.lastUsedAtLabel'), value: grant.last_used_at ? formatDate(grant.last_used_at) : t('mcp.neverUsed') }
  ]
}

async function loadGrants(): Promise<void> {
  if (loading.value || revoking.value) return
  loading.value = true
  loadError.value = ''
  try {
    const result = await mcpAPI.listGrants()
    if (!unmounted) grants.value = result
  } catch (error) {
    if (!unmounted) loadError.value = errorMessage(error, t('mcp.loadFailed'))
  } finally {
    loading.value = false
  }
}

function closeRevoke(): void {
  if (revoking.value) return
  revokeTarget.value = null
  revokeError.value = ''
}

async function revokeGrant(): Promise<void> {
  if (!revokeTarget.value || revoking.value || loading.value) return
  revoking.value = true
  revokeError.value = ''
  const id = revokeTarget.value.id
  try {
    await mcpAPI.revokeGrant(id)
    if (unmounted) return
    grants.value = grants.value.map(grant => grant.id === id ? { ...grant, revoked_at: new Date().toISOString() } : grant)
    revokeTarget.value = null
    appStore.showSuccess(t('mcp.revokeSuccess'))
  } catch (error) {
    if (!unmounted) revokeError.value = errorMessage(error, t('mcp.revokeFailed'))
  } finally {
    revoking.value = false
  }
}

onMounted(() => {
  void loadConnection()
  void loadGrants()
})
onBeforeUnmount(() => { unmounted = true })
</script>

<style scoped>
.mcp-page { display: grid; gap: var(--p-space-24); max-width: var(--p-layout-dialog-extra-wide); margin-inline: auto; min-width: 0; }
.mcp-page :deep(.p-page-header) { margin-block-end: var(--p-space-4); }
.mcp-connection { max-width: var(--p-layout-form-max); padding-block-end: var(--p-space-32); }
.mcp-section-heading { display: flex; align-items: start; gap: var(--p-space-12); margin-block-end: var(--p-space-24); }
.mcp-section-heading > .p-icon { color: var(--p-color-brand); margin-block-start: var(--p-space-2); flex: none; }
.mcp-section-heading p, .mcp-grants-heading p { color: var(--p-color-text-secondary); margin-block-start: var(--p-space-4); }
.mcp-endpoint { display: flex; align-items: center; gap: var(--p-space-8); }
.mcp-endpoint .p-input { flex: 1; min-width: 0; --p-input-font: var(--p-type-code); }
.mcp-page .p-icon-button { flex-shrink: 0; min-width: var(--p-size-touch-target); min-height: var(--p-size-touch-target); }
.mcp-connection-error { display: flex; align-items: center; gap: var(--p-space-8); margin-block-start: var(--p-space-8); color: var(--p-color-danger); }
.mcp-connection-error p { overflow-wrap: anywhere; }
.mcp-steps { display: grid; gap: var(--p-space-8); margin-block: var(--p-space-24); padding-inline-start: var(--p-space-20); list-style: decimal; }
.mcp-steps li { padding-inline-start: var(--p-space-4); }
.mcp-steps li::marker { color: var(--p-color-brand); font: var(--p-type-label); }
.mcp-capabilities { color: var(--p-color-text-secondary); font: var(--p-type-label); }
.mcp-grants { border-block-start: 1px solid var(--p-color-border-subtle); padding-block-start: var(--p-space-24); }
.mcp-grants-heading { display: flex; align-items: start; justify-content: space-between; gap: var(--p-space-16); margin-block-end: var(--p-space-16); }
.mcp-grants-heading > div { max-width: var(--p-layout-form-max); }
.mcp-loading { display: grid; gap: var(--p-space-24); padding-block: var(--p-space-16); }
.mcp-grant { display: flex; align-items: start; gap: var(--p-space-16); justify-content: space-between; padding-block: var(--p-space-20); }
.mcp-grant + .mcp-grant { border-block-start: 1px solid var(--p-color-border-subtle); }
.mcp-grant-details { display: grid; gap: var(--p-space-8); min-width: 0; flex: 1; }
.mcp-grant-name { display: flex; align-items: center; gap: var(--p-space-12); flex-wrap: wrap; }
.mcp-grant-name h3 { font: var(--p-type-section); overflow-wrap: anywhere; }
.mcp-grant-name .p-status { overflow-wrap: anywhere; }
.mcp-permissions { display: flex; flex-wrap: wrap; gap: var(--p-space-6); }
.mcp-grant-details-list { margin-block-start: var(--p-space-4); }
.mcp-grant-details-list :deep(.p-description-list__item--wide dd) { font: var(--p-type-code); }
.mcp-revoke { flex-shrink: 0; color: var(--p-color-danger); min-height: var(--p-size-touch-target); }
.mcp-confirm-message { overflow-wrap: anywhere; }
.mcp-page :deep(.p-dialog-body) { display: grid; gap: var(--p-space-16); }
@media (max-width: 639px) {
  .mcp-grant { flex-wrap: wrap; gap: var(--p-space-8); }
  .mcp-grant-details { flex-basis: 100%; }
  .mcp-revoke { margin-inline-start: auto; }
}
</style>
