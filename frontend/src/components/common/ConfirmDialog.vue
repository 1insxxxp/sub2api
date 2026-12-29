<template>
  <PConfirmDialog
    class="passion-ui"
    v-bind="appearance"
    :open="show"
    :title="title"
    :message="message"
    :confirm-label="confirmText"
    :cancel-label="cancelText"
    :close-label="t('common.close')"
    :tone="danger ? 'danger' : 'neutral'"
    close-on-backdrop
    @confirm="emit('confirm')"
    @close="handleCancel"
  >
    <template v-if="$slots.default" #details><slot /></template>
  </PConfirmDialog>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PConfirmDialog } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'

const { t } = useI18n()
const appearance = usePassionAppearance()

interface Props {
  show: boolean
  title: string
  message: string
  confirmText?: string
  cancelText?: string
  danger?: boolean
}

interface Emits {
  (e: 'confirm'): void
  (e: 'cancel'): void
}

const props = withDefaults(defineProps<Props>(), {
  danger: false
})

const confirmText = computed(() => props.confirmText || t('common.confirm'))
const cancelText = computed(() => props.cancelText || t('common.cancel'))

const emit = defineEmits<Emits>()
const handleCancel = () => {
  emit('cancel')
}
</script>
