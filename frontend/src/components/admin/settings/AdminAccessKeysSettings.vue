<template>
  <PSettingsSection class="access-keys" layout="panel" :title="t('adminAccessKeys.title')" :description="t('adminAccessKeys.authorizationHint')">
    <template #aside>
      <div class="p-controls">
        <PIconButton icon="refresh" variant="secondary" :label="t('adminAccessKeys.refresh')" :disabled="busy || loading" @click="load" />
        <PButton data-test="create" variant="primary" :disabled="busy || loading || !loaded" @click="edit()">
          <template #leading><PIcon name="plus" size="small" /></template>{{ t('adminAccessKeys.create') }}
        </PButton>
      </div>
    </template>
    <PInlineAlert v-if="error && !draft" tone="danger" urgent>{{ error }}</PInlineAlert>
    <PInlineAlert v-if="notice" tone="success">{{ notice }}</PInlineAlert>
    <AdminKeySecret v-if="secret" :secret="secret" :warning="t('adminAccessKeys.secretWarning')"
      :copy-label="t('adminAccessKeys.copySecret')" @copy="copySecret" @dismiss="secret = ''" />
    <p class="key-caution"><PIcon name="exclamationTriangle" size="small" />{{ t('adminAccessKeys.sharedAccountWarning') }}</p>
    <PSpinner v-if="loading" :label="t('adminAccessKeys.loading')" announce />
    <p v-else-if="loaded && !items.length" class="p-help">{{ t('adminAccessKeys.empty') }}</p>
    <article v-for="item in items" :key="item.id" class="key-record p-form-divider">
      <header class="p-controls">
        <h3>{{ item.name }}</h3>
        <code>{{ item.key_prefix }}…</code>
        <PStatusBadge :label="status(item)" :tone="statusTone(item)" />
      </header>
      <p>{{ item.description || t('adminAccessKeys.noDescription') }}</p>
      <div class="key-meta">
        <span>{{ t('adminAccessKeys.expires', { value: item.expires_at || t('adminAccessKeys.never') }) }}</span>
        <span>{{ t('adminAccessKeys.lastUsed', { value: item.last_used_at || t('adminAccessKeys.neverUsed') }) }} {{ item.last_used_ip }}</span>
      </div>
      <section :aria-label="t('adminAccessKeys.summaryLabel')">
        <strong v-if="item.policy.full_access" class="p-danger">{{ t('adminAccessKeys.fullAccessLabel') }}</strong>
        <p>{{ t('adminAccessKeys.summary', { globals: item.policy.global_permissions.length, rules: item.policy.rules.length }) }}</p>
        <p v-for="(rule, index) in item.policy.rules" :key="index">{{ t('adminAccessKeys.ruleLine', { index: index + 1, summary: ruleSummary(rule) }) }}</p>
      </section>
      <div class="p-controls key-actions">
        <template v-if="!item.revoked_at">
          <PButton size="compact" :disabled="busy" @click="edit(item)">{{ t('adminAccessKeys.editPermissions') }}</PButton>
          <PButton size="compact" :disabled="busy" @click="toggle(item)">{{ item.enabled ? t('adminAccessKeys.disable') : t('adminAccessKeys.enable') }}</PButton>
          <PButton size="compact" :disabled="busy" @click="rotateKey(item)">{{ t('adminAccessKeys.rotate') }}</PButton>
          <PButton size="compact" class="p-danger" :disabled="busy" @click="revokeKey(item)">{{ t('adminAccessKeys.revoke') }}</PButton>
        </template>
        <PButton v-else size="compact" class="p-danger" :disabled="busy" @click="deleteRecord(item)">{{ t('adminAccessKeys.deleteRecord') }}</PButton>
      </div>
    </article>
  </PSettingsSection>

  <BaseDialog :show="!!draft" :title="t(editingID ? 'adminAccessKeys.editTitle' : 'adminAccessKeys.createTitle')"
    width="wide" :show-close-button="!busy" :close-on-escape="!busy && !fullAccessPrompt" @close="cancelEdit">
    <div v-if="draft" class="p-fields access-editor" data-test="access-editor">
      <div class="p-form-pair">
        <PFormField v-slot="{ controlId }" :label="t('adminAccessKeys.name')" required>
          <PInput :id="controlId" v-model="draft.name" data-test="name" maxlength="100" :disabled="busy" required />
        </PFormField>
        <PFormField v-slot="{ controlId }" :label="t('adminAccessKeys.expiration')">
          <PInput :id="controlId" v-model="expiration" type="datetime-local" :disabled="busy" />
        </PFormField>
      </div>
      <div class="p-form-pair">
        <PFormField v-slot="{ controlId }" :label="t('adminAccessKeys.description')">
          <PTextarea :id="controlId" v-model="draft.description" maxlength="1000" :rows="2" :disabled="busy" />
        </PFormField>
        <PFormField v-slot="{ controlId }" :label="t('adminAccessKeys.allowedIps')">
          <PTextarea :id="controlId" v-model="ips" placeholder="192.0.2.1&#10;2001:db8::/32" :rows="2" :disabled="busy" />
        </PFormField>
      </div>
      <div class="p-controls">
        <PCheckbox v-model="draft.enabled" :label="t('adminAccessKeys.enabled')" :disabled="busy" />
        <PCheckbox :model-value="!!draft.policy.full_access || fullAccessPrompt" :label="t('adminAccessKeys.fullAccessLabel')"
          data-test="full-access" :disabled="busy" @update:model-value="changeFullAccess" />
      </div>
      <PInlineAlert :tone="draft.policy.full_access ? 'danger' : 'warning'">
        {{ t('adminAccessKeys.fullAccessWarning') }}
        <strong v-if="draft.policy.full_access">{{ t('adminAccessKeys.rulesSuspended') }}</strong>
      </PInlineAlert>
      <fieldset :disabled="busy || !!draft.policy.full_access" class="p-fields">
        <section v-for="(rule, index) in draft.policy.rules" :key="ruleKey(rule)" class="p-fields p-form-divider">
          <header class="p-controls">
            <h3>{{ t('adminAccessKeys.ruleLegend', { index: index + 1 }) }}</h3>
            <PIconButton icon="trash" size="compact" :label="t('adminAccessKeys.removeRule')" @click="draft.policy.rules.splice(index, 1)" />
          </header>
          <div class="p-controls">
            <PCheckbox v-model="rule.all_groups" :data-test="`all-groups-${index}`" :label="t('adminAccessKeys.allGroups')" />
            <PCheckbox v-model="rule.include_ungrouped" :label="t('adminAccessKeys.includeUngrouped')" />
          </div>
          <AccessKeyChoices v-model="rule.group_ids" :data-test="`groups-${index}`" :label="t('adminAccessKeys.groups')"
            :options="groupOptions" :disabled="rule.all_groups" searchable />
          <AccessKeyChoices v-model="rule.account_types" :label="t('adminAccessKeys.accountTypes')" :options="typeOptions" />
          <AccessKeyChoices v-model="rule.platforms" :label="t('adminAccessKeys.platforms')" :options="CONCRETE_PLATFORM_OPTIONS" />
          <AccessKeyChoices v-model="rule.permissions" :label="t('adminAccessKeys.accountOperations')" :options="accountPermissions" />
          <AccessKeyChoices v-if="groupPermissions.length" v-model="rule.permissions"
            :label="t('adminAccessKeys.groupOperations')" :options="groupPermissions">
            <p class="key-caution"><PIcon name="exclamationTriangle" size="small" />{{ t('adminAccessKeys.modelAllowlistHint') }}</p>
          </AccessKeyChoices>
        </section>
        <div>
          <PButton data-test="add-rule" @click="draft.policy.rules.push(emptyRule())">
            <template #leading><PIcon name="plus" size="small" /></template>{{ t('adminAccessKeys.addRule') }}
          </PButton>
        </div>
        <section class="p-fields p-form-divider">
          <h3>{{ t('adminAccessKeys.globalPermissions') }}</h3>
          <AccessKeyChoices v-for="category in globalCategories" :key="category.name" v-model="draft.policy.global_permissions"
            :label="category.name" :options="category.permissions" />
        </section>
      </fieldset>
    </div>
    <template #footer>
      <PInlineAlert v-if="error && draft" class="key-error" tone="danger" urgent>{{ error }}</PInlineAlert>
      <PButton data-test="cancel-edit" :disabled="busy" @click="cancelEdit">{{ t('adminAccessKeys.cancel') }}</PButton>
      <PButton data-test="save" variant="primary" :loading="busy" :disabled="fullAccessPrompt" @click="save">
        {{ busy ? t('adminAccessKeys.processing') : t('adminAccessKeys.save') }}
      </PButton>
    </template>
  </BaseDialog>
  <BaseDialog :show="fullAccessPrompt" :title="t('adminAccessKeys.fullAccessConfirmTitle')" width="normal" :z-index="70" @close="cancelFullAccess">
    <div class="p-fields">
      <PInlineAlert tone="danger">{{ t('adminAccessKeys.fullAccessWarning') }}</PInlineAlert>
      <PFormField v-slot="{ controlId }" :label="t('adminAccessKeys.fullAccessPhraseHint', { phrase: t('adminAccessKeys.fullAccessPhrase') })">
        <PInput :id="controlId" v-model="fullAccessPhrase" data-test="full-access-phrase" autocomplete="off" />
      </PFormField>
    </div>
    <template #footer>
      <PButton data-test="full-access-cancel" @click="cancelFullAccess">{{ t('adminAccessKeys.cancel') }}</PButton>
      <PButton data-test="full-access-confirm" variant="danger" :disabled="fullAccessPhrase !== t('adminAccessKeys.fullAccessPhrase')" @click="confirmFullAccess">
        {{ t('adminAccessKeys.fullAccessConfirmTitle') }}
      </PButton>
    </template>
  </BaseDialog>
  <ActionConfirmation />
  <TotpStepUpDialog :controller="stepUp" />
</template>

<script setup lang="ts">
import { useActionConfirmation } from '@/composables/useActionConfirmation'
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import * as api from '@/api/admin/adminAccessKeys'
import type { AccessRule, AdminKey, AdminKeyInput, Permission } from '@/api/admin/adminAccessKeys'
import { getAllIncludingInactive } from '@/api/admin/groups'
import { CONCRETE_PLATFORM_OPTIONS } from '@/constants/platforms'
import BaseDialog from '@/components/common/BaseDialog.vue'
import {
  PButton, PCheckbox, PFormField, PIcon, PIconButton, PInlineAlert, PInput,
  PSettingsSection, PSpinner, PStatusBadge, PTextarea
} from '@/components/passion'
import AccessKeyChoices from './AccessKeyChoices.vue'
import AdminKeySecret from './AdminKeySecret.vue'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import { useAdminAccessKeyPermissions } from '@/composables/useAdminAccessKeyPermissions'
import { isStepUpCancelled, useStepUp } from '@/composables/useStepUp'

const { t, locale } = useI18n()
const { ask, ActionConfirmation } = useActionConfirmation(locale)
const { permissionLabel, permissionCategory } = useAdminAccessKeyPermissions()
const stepUp = useStepUp()
const items = ref<AdminKey[]>([])
const permissions = ref<Permission[]>([])
const groups = ref<{ id: number; name: string }[]>([])
const loading = ref(false)
const loaded = ref(false)
const busy = ref(false)
const error = ref('')
const notice = ref('')
const secret = ref('')
const draft = ref<AdminKeyInput | null>(null)
// Keep each search box with its rule after deletion, without adding UI fields to the policy.
const ruleKeys = new WeakMap<AccessRule, symbol>()
function ruleKey(rule: AccessRule) {
  const key = ruleKeys.get(rule) ?? Symbol()
  ruleKeys.set(rule, key)
  return key
}
const editingID = ref('')
const expiration = ref('')
const initialExpiration = ref('')
const ips = ref('')
const fullAccessPrompt = ref(false)
const fullAccessPhrase = ref('')
const fullAccessConfirmed = ref(false)
// 切换语言后重新阅读当前语言的风险说明，不能复用尚未保存的扩权确认。
watch(locale, () => {
  if (fullAccessConfirmed.value && draft.value) draft.value.policy.full_access = false
  fullAccessConfirmed.value = false
  cancelFullAccess()
})
const typeOptions = ['oauth', 'setup-token', 'apikey', 'upstream', 'bedrock', 'service_account'].map(value => ({ value, label: value }))
const groupOptions = computed(() => groups.value.map(group => ({ value: group.id, label: group.name })))
const permissionOption = (p: Permission) => ({ value: p.id, label: permissionLabel(p), description: p.id })
const accountPermissions = computed(() => permissions.value.filter(p => p.scope === 'account').map(permissionOption))
const groupPermissions = computed(() => permissions.value.filter(p => p.scope === 'group').map(permissionOption))
const globalCategories = computed(() => {
  const categories = new Map<string, Permission[]>()
  for (const permission of permissions.value.filter(p => p.scope === 'global')) {
    const name = permissionCategory(permission)
    categories.set(name, [...(categories.get(name) || []), permission])
  }
  return Array.from(categories, ([name, permissions]) => ({ name, permissions: permissions.map(permissionOption) }))
})
// Go 的空切片可能序列化为 null；统一为空数组且不增加任何授权。
function normalizeItem(item: AdminKey): AdminKey {
  return { ...item, allowed_ips: item.allowed_ips ?? [], policy: {
    full_access: item.policy?.full_access ?? false,
    global_permissions: item.policy?.global_permissions ?? [],
    rules: (item.policy?.rules ?? []).map(rule => ({ ...rule,
      permissions: rule.permissions ?? [], group_ids: rule.group_ids ?? [],
      account_types: rule.account_types ?? [], platforms: rule.platforms ?? []
    }))
  } }
}
function ruleSummary(rule: AccessRule): string {
  const selectedGroups = rule.all_groups ? t('adminAccessKeys.allGroupsSummary') : rule.group_ids.map(id => groups.value.find(group => group.id === id)?.name || t('adminAccessKeys.groupFallback', { id })).join(t('adminAccessKeys.listSeparator')) || t('adminAccessKeys.noGroups')
  const groupLabel = selectedGroups + (rule.include_ungrouped ? t('adminAccessKeys.ungroupedSummary') : '')
  const types = rule.account_types.join(t('adminAccessKeys.listSeparator')) || t('adminAccessKeys.noAccountTypes')
  const platforms = rule.platforms.join(t('adminAccessKeys.listSeparator')) || t('adminAccessKeys.anyPlatform')
  return t('adminAccessKeys.ruleSummary', { groups: groupLabel, types, platforms, count: rule.permissions.length })
}
function emptyRule(): AccessRule { return { permissions: [], group_ids: [], all_groups: false, include_ungrouped: false, account_types: [], platforms: [] } }
function report(e: unknown) { if (!isStepUpCancelled(e)) error.value = (e as { message?: string })?.message || t('adminAccessKeys.operationFailed') }
async function load() {
  loading.value = true
  error.value = ''
  try {
    const [result, allGroups] = await Promise.all([api.list(), getAllIncludingInactive()])
    items.value = (result.items ?? []).map(normalizeItem)
    permissions.value = result.permissions ?? []
    groups.value = allGroups ?? []
    loaded.value = true
  } catch (e) { report(e) } finally { loading.value = false }
}
function edit(item?: AdminKey) {
  error.value = ''; notice.value = ''; secret.value = ''
  cancelFullAccess()
  fullAccessConfirmed.value = false
  editingID.value = item?.id || ''
  draft.value = item ? JSON.parse(JSON.stringify({ name: item.name, description: item.description, enabled: item.enabled, expires_at: item.expires_at, allowed_ips: item.allowed_ips, policy: item.policy })) : { name: '', description: '', enabled: true, expires_at: null, allowed_ips: [], policy: { rules: [emptyRule()], global_permissions: [] } }
  const date = item?.expires_at ? new Date(item.expires_at) : null
  expiration.value = date ? new Date(date.getTime() - date.getTimezoneOffset() * 60000).toISOString().slice(0, 16) : ''
  initialExpiration.value = expiration.value
  ips.value = item?.allowed_ips.join('\n') || ''
}
function cancelEdit() {
  if (busy.value || fullAccessPrompt.value) return
  draft.value = null
  error.value = ''
  fullAccessConfirmed.value = false
}
function changeFullAccess(checked: boolean) {
  if (!draft.value || busy.value) return
  if (checked) {
    fullAccessPhrase.value = ''
    fullAccessPrompt.value = true
  } else {
    draft.value.policy.full_access = false
    fullAccessConfirmed.value = false
  }
}
function cancelFullAccess() {
  fullAccessPrompt.value = false
  fullAccessPhrase.value = ''
}
function confirmFullAccess() {
  if (!draft.value || fullAccessPhrase.value !== t('adminAccessKeys.fullAccessPhrase')) return
  draft.value.policy.full_access = true
  fullAccessConfirmed.value = true
  cancelFullAccess()
}
async function mutate(action: () => Promise<void>) {
  busy.value = true; error.value = ''; notice.value = ''; secret.value = ''
  try { await stepUp.run(action) } catch (e) { report(e) } finally { busy.value = false }
}
function replace(item: AdminKey) { items.value = [normalizeItem(item), ...items.value.filter(key => key.id !== item.id)] }
async function save() {
  if (!draft.value || busy.value || fullAccessPrompt.value) return
  if (!draft.value.name.trim()) { error.value = t('adminAccessKeys.nameRequired'); return }
  const date = expiration.value ? new Date(expiration.value) : null
  if (date && !Number.isFinite(date.getTime())) { error.value = t('adminAccessKeys.expirationInvalid'); return }
  const input: AdminKeyInput = JSON.parse(JSON.stringify(draft.value))
  input.confirm_full_access = !!input.policy.full_access && fullAccessConfirmed.value
  input.name = input.name.trim()
  // 未修改日期时保留服务端原值，避免丢失秒数、微秒或时区精度。
  if (expiration.value !== initialExpiration.value) input.expires_at = date?.toISOString() || null
  input.allowed_ips = ips.value.split(/[\n,]/).map(ip => ip.trim()).filter(Boolean)
  await mutate(async () => {
    if (editingID.value) replace(await api.update(editingID.value, input))
    else { const result = await api.create(input); replace(result.item); secret.value = result.key }
    draft.value = null
    notice.value = t('adminAccessKeys.saved')
  })
}
async function toggle(item: AdminKey) { await mutate(async () => { replace(await api.update(item.id, { name: item.name, description: item.description, enabled: !item.enabled, expires_at: item.expires_at, allowed_ips: item.allowed_ips, policy: item.policy })); notice.value = t('adminAccessKeys.statusUpdated') }) }
async function rotateKey(item: AdminKey) {
  if (!await ask({ action: t('adminAccessKeys.rotate'), message: t('adminAccessKeys.rotateConfirm', { name: item.name }) })) return
  await mutate(async () => { const result = await api.rotate(item.id); replace(result.item); secret.value = result.key; notice.value = t('adminAccessKeys.rotated') })
}
async function revokeKey(item: AdminKey) {
  if (!await ask({ action: t('adminAccessKeys.revoke'), message: t('adminAccessKeys.revokeConfirm', { name: item.name }) })) return
  await mutate(async () => { await api.revoke(item.id); replace({ ...item, enabled: false, revoked_at: new Date().toISOString() }); if (editingID.value === item.id) draft.value = null; notice.value = t('adminAccessKeys.revoked') })
}
async function deleteRecord(item: AdminKey) {
  if (busy.value || !item.revoked_at) return
  if (!await ask({ action: t('adminAccessKeys.deleteRecord'), message: t('adminAccessKeys.deleteConfirm', { name: item.name }) })) return
  await mutate(async () => {
    await api.deleteRecord(item.id)
    items.value = items.value.filter(key => key.id !== item.id)
    if (editingID.value === item.id) draft.value = null
    notice.value = t('adminAccessKeys.removed')
  })
}
async function copySecret() { try { await navigator.clipboard.writeText(secret.value); notice.value = t('adminAccessKeys.copied') } catch { error.value = t('adminAccessKeys.copyFailed') } }
function statusTone(item: AdminKey) {
  if (item.revoked_at) return 'danger'
  if (!item.enabled) return 'neutral'
  if (item.expires_at && new Date(item.expires_at).getTime() <= Date.now()) return 'warning'
  return 'success'
}
function status(item: AdminKey) {
  const label = { danger: 'statusRevoked', neutral: 'statusDisabled', warning: 'statusExpired', success: 'statusEnabled' }
  return t(`adminAccessKeys.${label[statusTone(item)]}`)
}
onMounted(load)
</script>

<style scoped>
.access-keys, .access-editor, .access-editor fieldset { min-width: 0; overflow-wrap: anywhere; }
.key-record { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-8); }
.key-caution { color: var(--p-color-warning); display: flex; gap: var(--p-space-8); align-items: flex-start; font: var(--p-type-body); }
.key-caution .p-icon { margin-top: var(--p-space-2); }
.key-record h3, .access-editor h3 { font: var(--p-type-body); font-weight: 600; }
.key-meta { display: flex; flex-wrap: wrap; gap: var(--p-space-4) var(--p-space-16); }
.key-meta, .key-record code, .key-record section > p { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.key-record code { font-family: var(--p-font-mono); }
.key-record .p-status { margin-inline-start: auto; }
.key-record .p-danger { color: var(--p-color-danger); }
.key-actions { padding-top: var(--p-space-4); }
.key-error { width: 100%; max-height: 20dvh; overflow-y: auto; }
.access-editor .p-form-pair { grid-template-columns: repeat(auto-fit, minmax(min(100%, 280px), 1fr)); }
.access-editor .p-controls { column-gap: var(--p-space-16); }
.access-editor header { justify-content: space-between; }
.access-editor fieldset:disabled > div > button { opacity: .55; }
@media (max-width: 639px) {
  .key-actions { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .key-actions .p-button:only-child { grid-column: 1 / -1; justify-self: start; }
  .key-record .p-status { margin-inline-start: 0; }
}
</style>
