<template>
  <BaseDialog :show="show" :title="t('admin.users.replaceGroupTitle')" width="narrow"
    :close-on-escape="!submitting" :show-close-button="!submitting" @close="emit('close')">
    <div v-if="oldGroup" class="p-fields replacement">
      <p>{{ t('admin.users.replaceGroupHint', { old: oldGroup.name }) }}</p>
      <PFormField v-if="availableGroups.length" v-slot="{ controlId }" :label="t('admin.users.selectNewGroup')">
        <PSelect :id="controlId" v-model="selectedGroupId" :label="t('admin.users.selectNewGroup')" :disabled="submitting" :options="options" />
      </PFormField>
      <p v-else class="p-help">{{ t('admin.users.noOtherGroups') }}</p>
      <div v-if="target" class="p-form-divider replacement-preview">
        <span>{{ oldGroup.name }}</span><PIcon name="arrowRight" /><strong>{{ target.name }}</strong>
      </div>
    </div>
    <template #footer>
      <PButton :disabled="submitting" @click="emit('close')">{{ t('common.cancel') }}</PButton>
      <PButton variant="primary" :disabled="!target || !user" :loading="submitting" @click="handleReplace">
        {{ t('admin.users.replaceGroupConfirm') }}
      </PButton>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import { extractApiErrorMessage } from '@/utils/apiError'
import type { AdminUser, AdminGroup } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { PButton, PFormField, PIcon, PSelect } from '@/components/passion'

interface Props {
  show: boolean
  user: AdminUser | null
  oldGroup: { id: number; name: string } | null
  allGroups: AdminGroup[]
}

const props = defineProps<Props>()
const emit = defineEmits(['close', 'success'])
const { t } = useI18n()
const appStore = useAppStore()

const selectedGroupId = ref<number | null>(null)
const submitting = ref(false)

// 可选的专属标准分组（排除当前 oldGroup）
const availableGroups = computed(() => {
  if (!props.oldGroup) return []
  return props.allGroups.filter(
    g => g.status === 'active' && g.is_exclusive && g.subscription_type === 'standard' && g.id !== props.oldGroup!.id
  )
})

const options = computed(() => availableGroups.value.map(g => ({ value: g.id, label: [g.name, g.platform].filter(Boolean).join(' · ') })))
const target = computed(() => availableGroups.value.find(g => g.id === selectedGroupId.value))
let version = 0
watch([() => props.show, () => props.user?.id, () => props.oldGroup?.id], (_, __, cleanup) => {
  cleanup(() => { version++ })
  selectedGroupId.value = null
  submitting.value = false
}, { immediate: true })

const handleReplace = async () => {
  if (!props.show || !props.user || !props.oldGroup || !target.value || submitting.value) return
  const request = version
  submitting.value = true

  try {
    const result = await adminAPI.users.replaceGroup(props.user.id, props.oldGroup.id, target.value.id)
    if (request !== version) return
    appStore.showSuccess(t('admin.users.replaceGroupSuccess', { count: result.migrated_keys }))
    emit('success')
    emit('close')
  } catch (error) {
    if (request !== version) return
    appStore.showError(extractApiErrorMessage(error, t('common.error')))
    console.error('Failed to replace group:', error)
  } finally {
    if (request === version) submitting.value = false
  }
}
</script>

<style scoped>
.replacement { overflow-wrap: anywhere; }
.replacement-preview { display: grid; grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr); gap: var(--p-space-12); align-items: center; }
.replacement-preview strong { text-align: end; font-weight: 500; }
.replacement-preview .p-icon { color: var(--p-color-text-secondary); }
@media (max-width: 639px) {
  .replacement-preview { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-6); }
  .replacement-preview .p-icon { transform: rotate(90deg); }
  .replacement-preview strong { text-align: start; }
}
</style>
