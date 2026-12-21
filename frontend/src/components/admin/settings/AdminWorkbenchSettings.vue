<template>
  <section
    v-if="auth.user?.role === 'admin'"
    data-test="workbench-settings"
    class="management-actions"
  >
      <SubAdminCommissionManagement :key="identity" class="commission-actions" />
      <PButton
        data-test="trial-settings"
        aria-haspopup="dialog"
        :aria-expanded="showTrialConfig"
        @click="showTrialConfig = true"
      >
        <template #leading><PIcon name="gift" size="small" /></template>
        {{ t('onsiteSupport.admin.settings') }}
        <template #trailing><PIcon name="chevronRight" size="small" /></template>
      </PButton>
      <PButton
        data-test="probe-configure"
        aria-haspopup="dialog"
        :aria-expanded="showProbeConfig"
        @click="showProbeConfig = true"
      >
        <template #leading><PIcon name="server" size="small" /></template>
        {{ t('admin.settings.management.modelProbes') }}
        <template #trailing><PIcon name="chevronRight" size="small" /></template>
      </PButton>
    <TrialConfigDialog
      v-if="showTrialConfig"
      @close="showTrialConfig = false"
      @saved="showTrialConfig = false"
    />
    <ModelProbeConfigDialog
      v-if="showProbeConfig"
      @close="showProbeConfig = false"
      @saved="showProbeConfig = false"
    />
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { PButton, PIcon } from '@/components/passion'
import SubAdminCommissionManagement from '@/components/admin/workbench/SubAdminCommissionManagement.vue'
import TrialConfigDialog from '@/components/admin/workbench/TrialConfigDialog.vue'
import ModelProbeConfigDialog from '@/components/admin/workbench/ModelProbeConfigDialog.vue'

const { t } = useI18n()
const auth = useAuthStore()
const showTrialConfig = ref(false)
const showProbeConfig = ref(false)
const identity = computed(() => `${auth.user?.id}:${auth.user?.role}:${auth.token}`)

watch(identity, () => {
  showTrialConfig.value = false
  showProbeConfig.value = false
})
</script>

<style scoped>
.management-actions {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  max-width: var(--p-layout-form-max);
  margin-block: var(--p-space-16);
}
.management-actions .commission-actions { display: contents; }
.management-actions > .p-button, .management-actions :deep(.commission-actions > .p-button) {
  min-height: var(--p-size-touch-target);
  background: transparent;
  border: 0;
  border-block-end: 1px solid var(--p-color-border-subtle);
  border-radius: 0;
}
.management-actions :deep(.p-button-content) { width: 100%; gap: var(--p-space-12); }
.management-actions :deep(.p-button-content .p-icon:last-child) { margin-inline-start: auto; color: var(--p-color-text-secondary); }
</style>
