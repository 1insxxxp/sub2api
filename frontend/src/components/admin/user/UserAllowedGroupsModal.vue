<template>
  <BaseDialog :show="show" :title="t('admin.users.groupConfig')" width="wide" :show-close-button="!submitting"
    :close-on-escape="!submitting" @close="emit('close')">
    <div v-if="user" class="p-fields group-config">
      <UserDialogIdentity :user="user" />
      <p class="p-help">{{ t('admin.users.groupConfigHint') }}</p>
      <PSpinner v-if="loading" :label="t('common.loading')" announce />
      <PInlineAlert v-else-if="!loaded" tone="danger" urgent>
        {{ t('admin.users.failedToLoadGroups') }}
        <template #actions><PButton size="compact" @click="load">{{ t('common.retry') }}</PButton></template>
      </PInlineAlert>
      <p v-else-if="!groupConfigs.length" class="p-help">{{ t('common.noGroupsAvailable') }}</p>
      <template v-else>
        <section v-for="section in sections" :key="section.kind" class="p-record-list">
          <header class="p-controls">
            <h3 class="p-record-title">{{ section.title }}</h3>
            <span class="p-record-meta">{{ section.rows.filter(row => row.isSelected).length }} / {{ section.rows.length }}</span>
            <PCheckbox v-if="section.kind === 'public'" :model-value="restrictPublicGroups" data-test="restrict-public"
              :label="t('admin.users.restrictPublicGroups')" :disabled="submitting" @update:model-value="setRestriction" />
          </header>
          <p v-if="section.kind === 'public'" class="p-record-meta">{{ t('admin.users.restrictPublicGroupsHint') }}</p>
          <div v-for="config in section.rows" :key="config.groupId" class="p-record-row" data-stack>
            <div>
              <PCheckbox v-if="config.isExclusive || restrictPublicGroups" v-model="config.isSelected" :disabled="submitting"
                :label="config.groupName" :aria-label="config.groupName" />
              <div v-else class="p-controls"><PIcon name="check" /><span>{{ config.groupName }}</span></div>
              <div class="p-controls p-record-meta group-platform">
                <PlatformIcon :platform="config.platform" size="xs" />{{ config.platform }}
                <span>{{ t('admin.users.defaultRate') }}: {{ config.defaultRate }}x</span>
              </div>
            </div>
            <div class="group-rate">
              <label :for="`group-custom-rate-${config.groupId}`">{{ t('admin.users.customRate') }}</label>
              <PNumberInput :id="`group-custom-rate-${config.groupId}`" v-model="config.customRate" :step="0.001" :min="0.001"
                :disabled="submitting" :placeholder="String(config.defaultRate)" :aria-label="`${config.groupName} · ${t('admin.users.customRate')}`"
                :error="config.invalid ? t('admin.users.invalidCustomRate') : ''" @validity-change="config.invalid = !$event.valid" />
            </div>
          </div>
        </section>
      </template>
    </div>
    <template #footer>
      <PButton :disabled="submitting" @click="emit('close')">{{ t('common.cancel') }}</PButton>
      <PButton variant="primary" :loading="submitting" :disabled="!ready" @click="handleSave">{{ t('common.save') }}</PButton>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import { extractApiErrorMessage } from '@/utils/apiError'
import type { AdminUser, GroupPlatform } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { PButton, PCheckbox, PIcon, PInlineAlert, PNumberInput, PSpinner } from '@/components/passion'
import UserDialogIdentity from './UserDialogIdentity.vue'

interface GroupRateConfig {
  groupId: number
  groupName: string
  platform: GroupPlatform
  isExclusive: boolean
  defaultRate: number
  customRate: number | null
  isSelected: boolean
  invalid: boolean
}

const props = defineProps<{ show: boolean; user: AdminUser | null }>()
const emit = defineEmits(['close', 'success'])
const { t } = useI18n()
const appStore = useAppStore()
const groupConfigs = ref<GroupRateConfig[]>([])
const originalGroupRates = ref<Record<number, number>>({})
const loading = ref(false)
const loaded = ref(false)
const submitting = ref(false)
const restrictPublicGroups = ref(false)
let version = 0
const ready = computed(() => props.show && !!props.user && loaded.value && !submitting.value &&
  groupConfigs.value.length > 0 && !groupConfigs.value.some(row => row.invalid))
const sections = computed(() => [
  { kind: 'exclusive', title: t('admin.users.exclusiveGroups'), rows: groupConfigs.value.filter(row => row.isExclusive) },
  { kind: 'public', title: t(restrictPublicGroups.value ? 'admin.users.publicGroupsRestricted' : 'admin.users.publicGroups'),
    rows: groupConfigs.value.filter(row => !row.isExclusive) },
].filter(section => section.rows.length))

watch([() => props.show, () => props.user?.id], ([shown, userID], _, cleanup) => {
  cleanup(() => { version++ })
  submitting.value = false
  loaded.value = false
  groupConfigs.value = []
  if (shown && userID) void load()
}, { immediate: true })

async function load() {
  const user = props.user
  if (!user || !props.show) return
  const request = ++version
  loading.value = true
  loaded.value = false
  try {
    const { items } = await adminAPI.groups.list(1, 1000)
    if (request !== version) return
    const allowed = new Set(user.allowed_groups ?? [])
    restrictPublicGroups.value = user.restrict_public_groups ?? false
    originalGroupRates.value = { ...user.group_rates }
    groupConfigs.value = items.filter(g => g.subscription_type === 'standard' && g.status === 'active').map(g => ({
      groupId: g.id,
      groupName: g.name,
      platform: g.platform,
      isExclusive: g.is_exclusive,
      defaultRate: g.rate_multiplier,
      customRate: originalGroupRates.value[g.id] ?? null,
      isSelected: g.is_exclusive || restrictPublicGroups.value ? allowed.has(g.id) : true,
      invalid: false,
    }))
    loaded.value = true
  } catch (error) {
    if (request === version) console.error('Failed to load groups:', error)
  } finally {
    if (request === version) loading.value = false
  }
}

function setRestriction(enabled: boolean) {
  restrictPublicGroups.value = enabled
  if (!enabled) {
    for (const row of groupConfigs.value) if (!row.isExclusive) row.isSelected = true
  }
}

async function handleSave() {
  if (!props.user || !ready.value) return
  const request = version
  submitting.value = true
  try {
    const allowedGroups = groupConfigs.value
      .filter(row => row.isSelected && (row.isExclusive || restrictPublicGroups.value))
      .map(row => row.groupId)
    // Omit untouched defaults. Clearing an existing override requires an explicit null.
    const groupRates: Record<number, number | null> = {}
    for (const row of groupConfigs.value) {
      if (row.customRate !== null || originalGroupRates.value[row.groupId] !== undefined) {
        groupRates[row.groupId] = row.customRate
      }
    }
    await adminAPI.users.update(props.user.id, {
      allowed_groups: allowedGroups,
      restrict_public_groups: restrictPublicGroups.value,
      group_rates: Object.keys(groupRates).length ? groupRates : undefined,
    })
    if (request !== version) return
    appStore.showSuccess(t('admin.users.groupConfigUpdated'))
    emit('success')
    emit('close')
  } catch (error) {
    if (request === version) appStore.showError(extractApiErrorMessage(error, t('admin.users.failedToUpdateAllowedGroups')))
  } finally {
    if (request === version) submitting.value = false
  }
}
</script>

<style scoped>
.group-config { overflow-wrap: anywhere; }
.group-config header { margin-bottom: var(--p-space-8); }
.group-config header .p-check { margin-inline-start: auto; }
.group-config section > p { margin-bottom: var(--p-space-12); }
.group-config .p-check { max-width: 100%; min-height: var(--p-target); }
.group-platform { padding-inline-start: var(--p-space-24); }
.group-rate { display: grid; align-items: center; grid-template-columns: auto minmax(0, 128px); gap: var(--p-space-12); }
.group-rate label { font: var(--p-type-caption); color: var(--p-color-text-secondary); }
@media (max-width: 639px) {
  .group-config header .p-check { flex-basis: 100%; }
  .group-rate { padding-inline-start: var(--p-space-24); justify-content: space-between; }
}
</style>
