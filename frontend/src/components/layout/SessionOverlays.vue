<script setup lang="ts">
import { defineAsyncComponent } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useAnnouncementStore } from '@/stores/announcements'

defineProps<{ standalone?: boolean; hideSupport?: boolean }>()

const authStore = useAuthStore()
const announcementStore = useAnnouncementStore()
const FloatingSupport = defineAsyncComponent(() => import('@/components/support/FloatingSupport.vue'))
const AnnouncementPopup = defineAsyncComponent(() => import('@/components/common/AnnouncementPopup.vue'))
const AdminComplianceDialog = defineAsyncComponent(() => import('@/components/admin/AdminComplianceDialog.vue'))
</script>

<template>
  <template v-if="authStore.isAuthenticated && !standalone">
    <FloatingSupport
      v-if="!hideSupport && !authStore.supportBubbleDismissed"
      :onboarding-blocked="!!announcementStore.currentPopup || announcementStore.manualPanelOpen"
    />
    <AnnouncementPopup />
    <AdminComplianceDialog v-if="authStore.isAdmin" />
  </template>
</template>
