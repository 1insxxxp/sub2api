<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import TotpChallengeDialog from './TotpChallengeDialog.vue'

defineProps<{ tempToken: string; userEmailMasked?: string }>()
const emit = defineEmits<{ verify: [code: string]; cancel: [] }>()
const { t } = useI18n()
const appStore = useAppStore()
const verifying = ref(false)
const challenge = ref<InstanceType<typeof TotpChallengeDialog>>()

defineExpose({
  setVerifying(value: boolean) { verifying.value = value },
  setError(message: string) {
    if (message) appStore.showError(message)
    challenge.value?.clear()
  },
})
</script>

<template>
  <TotpChallengeDialog ref="challenge" :title="t('profile.totp.loginTitle')" :hint="t('profile.totp.loginHint')"
    :account="userEmailMasked" :verifying="verifying" @verify="emit('verify', $event)" @cancel="emit('cancel')" />
</template>
