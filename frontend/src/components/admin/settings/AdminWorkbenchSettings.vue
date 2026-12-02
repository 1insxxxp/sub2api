<template>
  <section
    v-if="auth.user?.role === 'admin'"
    data-test="workbench-settings"
    class="min-w-0"
  >
    <div class="flex min-w-0 flex-wrap items-center gap-2">
      <SubAdminCommissionManagement :key="identity" />
      <button
        type="button"
        data-test="trial-settings"
        class="btn btn-secondary min-h-11 justify-center gap-2 px-3"
        aria-haspopup="dialog"
        :aria-expanded="showTrialConfig"
        @click="showTrialConfig = true"
      >
        <Icon name="cog" size="sm" />
        {{ t('onsiteSupport.admin.settings') }}
      </button>
      <button
        type="button"
        data-test="probe-configure"
        class="btn btn-secondary min-h-11 justify-center gap-2 px-3"
        aria-haspopup="dialog"
        :aria-expanded="showProbeConfig"
        @click="showProbeConfig = true"
      >
        <Icon name="cog" size="sm" />
        {{ t('admin.settings.management.modelProbes') }}
      </button>
    </div>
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
import Icon from '@/components/icons/Icon.vue'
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
