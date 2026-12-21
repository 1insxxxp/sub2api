<template>
  <section aria-labelledby="prompt-pool-title" class="audit-section">
    <div class="audit-heading">
      <div>
        <h2 id="prompt-pool-title">{{ t('admin.promptAudit.pool.title') }}</h2>
        <p>{{ t('admin.promptAudit.pool.description') }}</p>
      </div>
      <PButton data-test="add-endpoint" @click="openCreate"><PIcon name="plus" size="small" />{{ t('admin.promptAudit.pool.add') }}</PButton>
    </div>
    <PEmptyState v-if="!endpoints.length" compact :title="t('admin.promptAudit.pool.empty')" />
    <div v-else>
      <article v-for="endpoint in endpoints" :key="endpoint.id" :data-test="'endpoint-' + endpoint.id" class="endpoint">
        <div class="endpoint-name">
          <PSwitch :label="endpoint.name" :model-value="endpoint.enabled" :aria-label="t('admin.promptAudit.pool.toggleNode', { name: endpoint.name })"
            @update:model-value="toggleEndpoint(endpoint.id)" />
          <small>{{ endpoint.base_url }}</small>
        </div>
        <div><small>{{ t('admin.promptAudit.pool.model') }}</small>{{ endpoint.model }}</div>
        <div><small>{{ t('admin.promptAudit.pool.limits') }}</small>{{ endpoint.timeout_ms }} ms · {{ endpoint.input_limit }} chars</div>
        <div aria-live="polite">
          <PStatusBadge :tone="credentialInvalid(endpoint) ? 'danger' : hasCredential(endpoint) ? 'success' : 'neutral'"
            :label="t('admin.promptAudit.pool.' + (credentialInvalid(endpoint) ? 'invalid' : hasCredential(endpoint) ? 'configured' : 'missing'))" />
          <small v-if="probingIds.includes(endpoint.id)">{{ t('admin.promptAudit.pool.probeProgress') }}</small>
          <small v-else-if="probeResults[endpoint.id]" :class="{ 'p-danger': !probeResults[endpoint.id].ok }">
            {{ t('admin.promptAudit.pool.probeResult', { status: probeResults[endpoint.id].status, http: probeResults[endpoint.id].http_status || '—', latency: probeResults[endpoint.id].latency_ms }) }}
            · {{ probeResults[endpoint.id].message }}
          </small>
        </div>
        <div class="endpoint-actions">
          <PButton size="compact" :loading="probingIds.includes(endpoint.id)" @click="$emit('probe', endpoint)">
            {{ probingIds.includes(endpoint.id) ? t('admin.promptAudit.pool.probing') : t('admin.promptAudit.pool.probe') }}
          </PButton>
          <PIconButton icon="edit" :label="t('common.edit') + ' ' + endpoint.name" @click="openEdit(endpoint)" />
          <PIconButton icon="trash" :label="t('common.delete') + ' ' + endpoint.name" @click="pendingRemoval = endpoint" />
        </div>
      </article>
    </div>
    <PDialog :open="!!pendingRemoval" :title="t('common.delete')" :close-label="t('common.close')" @close="pendingRemoval = null">
      {{ t('admin.promptAudit.pool.deleteConfirm', { name: pendingRemoval?.name }) }}
      <template #footer>
        <PButton @click="pendingRemoval = null">{{ t('common.cancel') }}</PButton>
        <PButton variant="danger" @click="removeEndpoint">{{ t('common.delete') }}</PButton>
      </template>
    </PDialog>
    <PDialog :open="!!editing" :close-label="t('common.close')" :title="editingIndex < 0 ? t('admin.promptAudit.pool.add') : t('admin.promptAudit.pool.edit')" width="wide" @close="closeEditor">
      <form v-if="editing" :id="formId" class="endpoint-form" @submit.prevent="saveEditor">
        <PFormField v-slot="{ controlId }" :label="t('admin.promptAudit.pool.name')" required>
          <PInput :id="controlId" v-model="editing.name" required />
        </PFormField>
        <PFormField v-slot="{ controlId }" :label="t('admin.promptAudit.pool.id')" required>
          <PInput :id="controlId" v-model="editing.id" required :disabled="editingIndex >= 0" />
        </PFormField>
        <PFormField v-slot="{ controlId }" class="full" :label="t('admin.promptAudit.pool.baseUrl')" required>
          <PInput :id="controlId" v-model="editing.base_url" required inputmode="url" />
        </PFormField>
        <PFormField v-slot="{ controlId, describedBy }" class="full" :label="t('admin.promptAudit.pool.apiKey')" :help="t('admin.promptAudit.pool.secretHint')">
          <PInput :id="controlId" v-model="editing.token" :aria-describedby="describedBy" type="password" autocomplete="new-password"
            :aria-label="t('admin.promptAudit.pool.apiKey')" :placeholder="editing.has_token ? t(editing.token_status === 'invalid' ? 'admin.promptAudit.pool.reenterSecret' : 'admin.promptAudit.pool.keepSecret') : ''" />
        </PFormField>
        <div v-if="editing.has_token" class="full p-danger">
          <PCheckbox v-model="editing.clear_token" :label="t('admin.promptAudit.pool.clearSecret')" :aria-label="t('admin.promptAudit.pool.clearSecret')" />
        </div>
        <PFormField v-slot="{ controlId }" class="full" :label="t('admin.promptAudit.pool.model')">
          <PInput :id="controlId" v-model="editing.model" />
        </PFormField>
        <PFormField v-slot="{ controlId }" :label="t('admin.promptAudit.pool.timeout')" required>
          <PInput :id="controlId" :model-value="String(editing.timeout_ms)" type="number" min="100" max="30000" required @update:model-value="editing.timeout_ms = Number($event)" />
        </PFormField>
        <PFormField v-slot="{ controlId }" :label="t('admin.promptAudit.pool.inputLimit')" required>
          <PInput :id="controlId" :model-value="String(editing.input_limit)" type="number" min="128" max="100000" required @update:model-value="editing.input_limit = Number($event)" />
        </PFormField>
      </form>
      <template #footer>
        <PButton @click="closeEditor">{{ t('common.cancel') }}</PButton>
        <PButton type="submit" :form="formId" variant="primary" data-test="save-endpoint">{{ t('common.save') }}</PButton>
      </template>
    </PDialog>
  </section>
</template>

<script setup lang="ts">
import { ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { PButton, PCheckbox, PDialog, PEmptyState, PFormField, PIcon, PIconButton, PInput, PStatusBadge, PSwitch } from '@/components/passion'
import type { PromptAuditEndpointDraft, PromptProbeResult } from '../types'
import { cloneData, createDefaultEndpoint } from '../viewModel'

const props = defineProps<{
  endpoints: PromptAuditEndpointDraft[]
  probeResults: Record<string, PromptProbeResult>
  probingIds: string[]
}>()
const emit = defineEmits<{
  (event: 'update:endpoints', value: PromptAuditEndpointDraft[]): void
  (event: 'probe', endpoint: PromptAuditEndpointDraft): void
}>()
const { t } = useI18n()
const formId = useId()
const pendingRemoval = ref<PromptAuditEndpointDraft | null>(null)
const editing = ref<PromptAuditEndpointDraft | null>(null)
const editingIndex = ref(-1)

function openCreate() {
  editingIndex.value = -1
  editing.value = createDefaultEndpoint(props.endpoints.length + 1)
}
function openEdit(endpoint: PromptAuditEndpointDraft) {
  editingIndex.value = props.endpoints.findIndex((item) => item.id === endpoint.id)
  editing.value = cloneData(endpoint)
}
function closeEditor() {
  editing.value = null
  editingIndex.value = -1
}
function saveEditor() {
  if (!editing.value?.id.trim() || !editing.value.name.trim() || !editing.value.base_url.trim()) return
  const next = props.endpoints.map((item) => cloneData(item))
  const value = cloneData(editing.value)
  if (value.token.trim()) value.clear_token = false
  if (editingIndex.value < 0) next.push(value)
  else next.splice(editingIndex.value, 1, value)
  emit('update:endpoints', next)
  closeEditor()
}
function toggleEndpoint(id: string) {
  emit('update:endpoints', props.endpoints.map((item) => item.id === id ? { ...item, enabled: !item.enabled } : cloneData(item)))
}
function removeEndpoint() {
  const endpoint = pendingRemoval.value
  if (!endpoint) return
  pendingRemoval.value = null
  emit('update:endpoints', props.endpoints.filter((item) => item.id !== endpoint.id).map((item) => cloneData(item)))
}
function hasCredential(endpoint: PromptAuditEndpointDraft): boolean {
  return Boolean(endpoint.token.trim() || (endpoint.has_token && !endpoint.clear_token))
}
function credentialInvalid(endpoint: PromptAuditEndpointDraft): boolean {
  return endpoint.token_status === 'invalid' && !endpoint.token.trim() && !endpoint.clear_token
}
</script>

<style scoped>
.endpoint { display: grid; align-items: center; grid-template-columns: minmax(0, 1.4fr) minmax(0, 1fr) minmax(0, 1fr) minmax(0, 1fr) auto; gap: var(--p-space-16); padding-block: var(--p-space-12); border-top: 1px solid var(--p-color-border-subtle); font: var(--p-type-label); }
.endpoint-name :deep(.p-switch) { text-align: start; font-weight: 600; }
.endpoint small { display: block; color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.endpoint small.p-danger { color: var(--p-color-danger); }
.endpoint-actions { display: flex; gap: var(--p-space-4); align-items: center; justify-content: end; }
.endpoint-form { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 15rem), 1fr)); gap: var(--p-space-16); }
.full { grid-column: 1 / -1; }
@container (max-width: 900px) {
  .endpoint { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-8); }
  .endpoint-name { grid-column: 1 / -1; }
}
@container (max-width: 420px) { .endpoint-actions { grid-column: 1 / -1; } }
</style>
