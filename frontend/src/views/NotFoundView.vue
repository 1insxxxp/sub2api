<template>
  <AuthLayout :title="t('errors.pageNotFound')" :description="t('errors.pageNotFoundHint')">
    <div class="missing-page">
      <PIllustration scene="missing" size="large" />
      <span class="missing-code">404</span>
      <div class="missing-actions">
        <PButton @click="goBack"><template #leading><PIcon name="arrowLeft" /></template>{{ t('common.back') }}</PButton>
        <RouterLink to="/dashboard" class="entry-link"><PIcon name="home" />{{ t('nav.dashboard') }}</RouterLink>
      </div>
    </div>
    <template #footer><WechatServiceButton /></template>
  </AuthLayout>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import AuthLayout from '@/components/layout/AuthLayout.vue'
import WechatServiceButton from '@/components/common/WechatServiceButton.vue'
import { PButton, PIcon, PIllustration } from '@/components/passion'

const { t } = useI18n()
const router = useRouter()
function goBack() { router.back() }
</script>

<style scoped>
.missing-page { display: grid; justify-items: center; gap: var(--p-space-16); }
.missing-code { font: var(--p-type-label); color: var(--p-color-text-secondary); }
.missing-actions { display: flex; flex-wrap: wrap; gap: var(--p-space-16); justify-content: center; }
.missing-actions .p-button { min-height: var(--p-size-touch-target); }
</style>
