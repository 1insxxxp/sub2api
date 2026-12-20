<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { totpAPI } from '@/api'
import type { StepUpController } from '@/composables/useStepUp'
import TotpChallengeDialog from './TotpChallengeDialog.vue'

const props = defineProps<{ controller: StepUpController }>()
const { t } = useI18n()
const appStore = useAppStore()
const verifying = ref(false)
const challenge = ref<InstanceType<typeof TotpChallengeDialog>>()

async function submit(code: string) {
  const prompt = challenge.value
  if (verifying.value || !prompt) return
  verifying.value = true
  try {
    await totpAPI.stepUp(code)
    // Navigation may have replaced the pending authorization while verifying.
    if (prompt === challenge.value) props.controller.onVerified()
  } catch (error) {
    if (prompt !== challenge.value) return
    appStore.showError((error as { message?: string })?.message || t('stepUp.verifyFailed'))
    prompt.clear()
  } finally {
    verifying.value = false
  }
}
</script>

<template>
  <TotpChallengeDialog v-if="controller.visible.value" ref="challenge" :title="t('stepUp.title')" :hint="t('stepUp.hint')"
    :verifying="verifying" close-on-backdrop @verify="submit" @cancel="controller.onCancel()" />
</template>
