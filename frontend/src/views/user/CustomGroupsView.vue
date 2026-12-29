<template>
  <AppLayout>
    <div v-bind="appearance" class="passion-ui user-workspace custom-groups-page">
      <PPageHeader :title="t('nav.customGroups')" :description="t('customGroups.description')" />
      <CustomGroupsManager class="min-w-0" />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import CustomGroupsManager from '@/components/custom-groups/CustomGroupsManager.vue'
import { PPageHeader } from '@/components/passion'

const { t } = useI18n()
const appearance = usePassionAppearance()
</script>

<style scoped>
.custom-groups-page { display: grid; gap: var(--p-space-16); min-width: 0; }
</style>
