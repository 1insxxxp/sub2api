<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { PButton, PDialog } from '@/components/passion'

const { t } = useI18n()
const open = ref(false)
</script>

<template>
  <PButton variant="ghost" class="support" @click="open = true">{{ t('home.entry.support') }}</PButton>
  <PDialog v-model:open="open" width="narrow" :title="t('home.entry.support')" :close-label="t('common.close')" close-on-backdrop>
    <figure>
      <img src="/wechat-qr.jpg" :alt="t('home.entry.scan')" width="264" height="264" />
      <figcaption>{{ t('home.entry.scan') }}<p>{{ t('home.entry.hours') }}</p></figcaption>
    </figure>
  </PDialog>
</template>

<style scoped>
.support.p-button { font-size: inherit; margin-inline: -12px; color: inherit; }
figure { display: grid; justify-items: center; gap: var(--p-space-16); text-align: center; }
img { height: auto; }
p { color: var(--p-color-text-secondary); margin-top: var(--p-space-4); }
@media (max-width: 1023px) {
  .support.p-button { margin: 0; justify-content: start; }
}
</style>
