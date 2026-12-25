<template>
  <PSettingsSection layout="panel" :title="t('profile.passkey.title')" :description="t('profile.passkey.description')">
    <p v-if="!enabled" class="profile-muted">{{ t('profile.passkey.featureDisabled') }}</p>
    <PInlineAlert v-else-if="!supported" tone="warning">{{ t('profile.passkey.unsupported') }}</PInlineAlert>
    <PButton v-if="enabled && supported && !showAddForm" class="profile-start-action" variant="primary" :disabled="busy" @click="showAddForm = true">
      <template #leading><PIcon name="plus" /></template>{{ t('profile.passkey.add') }}
    </PButton>
    <form v-if="enabled && supported && showAddForm" class="profile-form profile-inset" @submit.prevent="addPasskey">
      <PFormField id="passkey-name" :label="t('profile.passkey.name')" v-slot="field">
        <PInput v-model="newName" :id="field.controlId" maxlength="100" :placeholder="t('profile.passkey.namePlaceholder')" autofocus />
      </PFormField>
      <PFormField id="passkey-add-password" :label="t('profile.currentPassword')" v-slot="field">
        <PInput v-model="newPassword" :id="field.controlId" type="password" autocomplete="current-password" :placeholder="t('profile.passkey.passwordPlaceholder')" />
      </PFormField>
      <div class="profile-actions">
        <PButton :disabled="busy" @click="cancelAdd">{{ t('common.cancel') }}</PButton>
        <PButton type="submit" variant="primary" :loading="busy" :disabled="!newPassword.length">{{ t('profile.passkey.continue') }}</PButton>
      </div>
    </form>
    <PSpinner v-if="loading" :label="t('common.loading')" />
    <PErrorState v-else-if="loadFailed" :title="t('common.error')" :message="t('profile.passkey.loadFailed')"
      retryable :retry-label="t('common.retry')" @retry="loadCredentials" />
    <template v-else-if="enabled">
      <p v-if="!credentials.length" class="profile-muted">{{ t('profile.passkey.empty') }}</p>
      <div v-else class="profile-records">
        <div v-for="credential in credentials" :key="credential.id" class="profile-row profile-passkey-row">
          <div class="profile-record-copy">
            <div class="profile-inline"><PIcon name="key" /><strong>{{ credential.name }}</strong>
              <PStatusBadge v-if="credential.backup" tone="success" :label="t('profile.passkey.synced')" />
            </div>
            <p class="profile-muted">{{ t('profile.passkey.createdAt', { date: formatDate(credential.created_at) }) }}
              <template v-if="credential.last_used_at"> · {{ t('profile.passkey.lastUsed', { date: formatDate(credential.last_used_at) }) }}</template>
            </p>
          </div>
          <div class="profile-inline">
            <PIconButton icon="edit" :label="t('common.edit')" :disabled="busy" @click="renamePasskey(credential)" />
            <PIconButton icon="trash" :label="t('common.delete')" :disabled="busy" @click="deletePasskey(credential)" />
          </div>
        </div>
      </div>
    </template>
    <PDialog :open="!!renameTarget" :title="t('profile.passkey.renamePrompt')" :close-label="t('common.close')" :dismissible="!busy" width="narrow" @close="closeRenameDialog">
      <form class="profile-form" @submit.prevent="confirmRename">
        <PFormField id="passkey-rename-name" :label="t('profile.passkey.name')" v-slot="field">
          <PInput v-model="renameName" :id="field.controlId" maxlength="100" autofocus />
        </PFormField>
        <div class="profile-actions">
          <PButton :disabled="busy" @click="closeRenameDialog">{{ t('common.cancel') }}</PButton>
          <PButton type="submit" variant="primary" :loading="busy" :disabled="!renameName.trim()">{{ t('common.save') }}</PButton>
        </div>
      </form>
    </PDialog>
    <PDialog :open="!!deleteTarget" :title="t('profile.passkey.deleteTitle')" :close-label="t('common.close')" :dismissible="!busy" width="narrow" @close="closeDeleteDialog">
      <form class="profile-form" @submit.prevent="confirmDelete">
        <PInlineAlert tone="warning">{{ t('profile.passkey.deleteConfirm', { name: deleteTarget?.name || '' }) }}</PInlineAlert>
        <PFormField id="passkey-delete-password" :label="t('profile.currentPassword')" v-slot="field">
          <PInput v-model="deletePassword" :id="field.controlId" type="password" autocomplete="current-password" :placeholder="t('profile.passkey.passwordPlaceholder')" autofocus />
        </PFormField>
        <div class="profile-actions">
          <PButton :disabled="busy" @click="closeDeleteDialog">{{ t('common.cancel') }}</PButton>
          <PButton type="submit" variant="danger" :loading="busy" :disabled="!deletePassword.length">{{ t('common.delete') }}</PButton>
        </div>
      </form>
    </PDialog>
  </PSettingsSection>
</template>

<script setup lang="ts">
import { PButton, PDialog, PErrorState, PFormField, PIcon, PIconButton, PInlineAlert, PInput, PSettingsSection, PSpinner, PStatusBadge } from '@/components/passion'
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { passkeyAPI, type PasskeyCredentialSummary } from '@/api'
import { useAppStore } from '@/stores/app'

const props = defineProps<{ enabled: boolean }>()

const { t } = useI18n()
const appStore = useAppStore()
const supported = passkeyAPI.isSupported()
const loading = ref(false)
const loadFailed = ref(false)
const renameTarget = ref<PasskeyCredentialSummary | null>(null)
const renameName = ref('')
const busy = ref(false)
const showAddForm = ref(false)
const newName = ref('')
const newPassword = ref('')
const deleteTarget = ref<PasskeyCredentialSummary | null>(null)
const deletePassword = ref('')
const credentials = ref<PasskeyCredentialSummary[]>([])

// apiClient 拦截器把错误规范化为 { code, reason, message }；
// 透出后端消息（如密码错误），否则回退到通用文案。
function extractErrorMessage(error: unknown, fallback: string): string {
  const message = (error as { message?: string }).message
  return typeof message === 'string' && message.length > 0 ? message : fallback
}

async function loadCredentials(): Promise<void> {
  if (!props.enabled) {
    credentials.value = []
    return
  }
  loading.value = true
  loadFailed.value = false
  try {
    credentials.value = await passkeyAPI.list()
  } catch (error) {
    // 字符串错误码在 reason 字段（code 是数字状态码）；
    // 设置变更竞态下后端仍可能返回 PASSKEY_DISABLED，静默处理
    const reason = (error as { reason?: string }).reason
    if (reason !== 'PASSKEY_DISABLED') {
      loadFailed.value = true
      appStore.showError(t('profile.passkey.loadFailed'))
    }
  } finally {
    loading.value = false
  }
}

async function addPasskey(): Promise<void> {
  if (newPassword.value.length === 0) return
  busy.value = true
  try {
    await passkeyAPI.register(newName.value.trim(), newPassword.value)
    appStore.showSuccess(t('profile.passkey.added'))
    cancelAdd()
    await loadCredentials()
  } catch (error) {
    if (!(error instanceof DOMException && error.name === 'NotAllowedError')) {
      appStore.showError(extractErrorMessage(error, t('profile.passkey.addFailed')))
    }
  } finally {
    busy.value = false
  }
}

function cancelAdd(): void {
  showAddForm.value = false
  newName.value = ''
  newPassword.value = ''
}

function renamePasskey(credential: PasskeyCredentialSummary): void {
  renameTarget.value = credential
  renameName.value = credential.name
}

function closeRenameDialog(): void {
  if (busy.value) return
  renameTarget.value = null
  renameName.value = ''
}

async function confirmRename(): Promise<void> {
  const credential = renameTarget.value
  const name = renameName.value.trim()
  if (!credential || !name) return
  if (name === credential.name) {
    closeRenameDialog()
    return
  }
  busy.value = true
  try {
    await passkeyAPI.rename(credential.id, name)
    credential.name = name
    renameTarget.value = null
    renameName.value = ''
    appStore.showSuccess(t('profile.passkey.renamed'))
  } catch {
    appStore.showError(t('profile.passkey.renameFailed'))
  } finally {
    busy.value = false
  }
}

function deletePasskey(credential: PasskeyCredentialSummary): void {
  deleteTarget.value = credential
  deletePassword.value = ''
}

function closeDeleteDialog(): void {
  deleteTarget.value = null
  deletePassword.value = ''
}

async function confirmDelete(): Promise<void> {
  const credential = deleteTarget.value
  if (!credential || deletePassword.value.length === 0) return
  busy.value = true
  try {
    await passkeyAPI.remove(credential.id, deletePassword.value)
    credentials.value = credentials.value.filter((item) => item.id !== credential.id)
    appStore.showSuccess(t('profile.passkey.deleted'))
    closeDeleteDialog()
  } catch (error) {
    // 密码错误等失败保持对话框打开，允许重试
    appStore.showError(extractErrorMessage(error, t('profile.passkey.deleteFailed')))
  } finally {
    busy.value = false
  }
}

function formatDate(value: string): string {
  return new Intl.DateTimeFormat(undefined, {
    year: 'numeric',
    month: 'short',
    day: 'numeric'
  }).format(new Date(value))
}

watch(
  () => props.enabled,
  () => {
    void loadCredentials()
  },
  { immediate: true }
)
</script>
