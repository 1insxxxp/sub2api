<template>
  <fieldset class="p-form-divider access-control" data-test="support-access-control">
    <legend>{{ t('userSupport.permission.title') }}</legend>
    <p class="p-help">{{ t('userSupport.permission.description') }}</p>
    <div class="p-controls">
      <PCheckbox v-for="item in permissionOptions" :key="item.key" v-model="permissions[item.key]"
        :label="t(item.label)" :data-test="`workbench-access-${item.key}`" :disabled="loading || saving || !loaded" />
    </div>
    <PInlineAlert v-if="message" :urgent="failed" :tone="failed ? 'danger' : 'success'">{{ t(message) }}</PInlineAlert>
    <PButton v-if="!loaded && !loading" size="compact" @click="load">{{ t('userSupport.permission.retry') }}</PButton>
    <PButton v-if="loaded" data-test="support-access-save" size="compact" :loading="saving" :disabled="loading || !changed" @click="save">
      {{ t(saving ? 'userSupport.permission.saving' : 'userSupport.permission.save') }}
    </PButton>
  </fieldset>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { PButton, PCheckbox, PInlineAlert } from '@/components/passion'
import { getUserWorkbenchAccess, setUserWorkbenchAccess, type WorkbenchPermissions } from '@/api/admin/userSupport'

const props = defineProps<{ userId: number }>()
const { t } = useI18n()
const emptyPermissions = (): WorkbenchPermissions => ({ commission: false, affiliate_leaderboard: false, user_support: false })
const permissions = ref(emptyPermissions())
const saved = ref(emptyPermissions())
const permissionOptions = [
  { key: 'commission', label: 'userSupport.permission.commission' },
  { key: 'affiliate_leaderboard', label: 'userSupport.permission.affiliateLeaderboard' },
  { key: 'user_support', label: 'userSupport.permission.userSupport' },
] as const
const changed = computed(() => permissionOptions.some(item => permissions.value[item.key] !== saved.value[item.key]))
function safePermissions(value: WorkbenchPermissions): WorkbenchPermissions {
  return { commission: value.commission === true, affiliate_leaderboard: value.affiliate_leaderboard === true, user_support: value.user_support === true }
}
const loaded = ref(false)
const loading = ref(false)
const saving = ref(false)
const message = ref('')
const failed = ref(false)
let version = 0

async function load() {
  const request = ++version
  loaded.value = false; permissions.value = emptyPermissions(); message.value = ''; loading.value = true
  try {
    const result = await getUserWorkbenchAccess(props.userId)
    if (request !== version) return
    permissions.value = safePermissions(result); saved.value = { ...permissions.value }
    loaded.value = true
  } catch {
    if (request !== version) return
    failed.value = true; message.value = 'userSupport.permission.loadFailed'
  } finally { if (request === version) loading.value = false }
}
async function save() {
  if (!loaded.value || saving.value || loading.value) return
  const request = version
  const userID = props.userId
  saving.value = true; message.value = ''
  try {
    const result = await setUserWorkbenchAccess(userID, { ...permissions.value })
    if (request !== version) return
    permissions.value = safePermissions(result); saved.value = { ...permissions.value }
    failed.value = false; message.value = 'userSupport.permission.saved'
  } catch {
    if (request !== version) return
    failed.value = true; message.value = 'userSupport.permission.saveFailed'
  } finally { if (request === version) saving.value = false }
}
watch(() => props.userId, () => { saving.value = false; void load() }, { immediate: true })
onBeforeUnmount(() => { version++ })
</script>

<style scoped>
.access-control { display: grid; grid-template-columns: minmax(0, 1fr); justify-items: start; gap: var(--p-space-8); }
.access-control legend { float: left; font: var(--p-type-label); }
.access-control .p-controls { flex-wrap: wrap; column-gap: var(--p-space-16); }
</style>
