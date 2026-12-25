<template>
  <component :is="props.embedded ? 'div' : PSettingsSection" :layout="props.embedded ? undefined : 'panel'"
    :title="props.embedded ? undefined : t('profile.changePassword')">
    <form class="profile-form" @submit.prevent="handleChangePassword">
      <PFormField id="old_password" :label="t('profile.currentPassword')" v-slot="field">
        <PInput v-model="form.old_password" :id="field.controlId" type="password" required autocomplete="current-password" />
      </PFormField>
      <PFormField id="new_password" :label="t('profile.newPassword')" :help="t('profile.passwordHint')" v-slot="field">
        <PInput v-model="form.new_password" :id="field.controlId" :aria-describedby="field.describedBy" type="password" required autocomplete="new-password" />
      </PFormField>
      <PFormField id="confirm_password" :label="t('profile.confirmNewPassword')" v-slot="field">
        <PInput v-model="form.confirm_password" :id="field.controlId" type="password" required autocomplete="new-password" />
      </PFormField>
      <div class="profile-actions"><PButton type="submit" variant="primary" :loading="loading">
        {{ loading ? t('profile.changingPassword') : t('profile.changePasswordButton') }}
      </PButton></div>
    </form>
  </component>
</template>

<script setup lang="ts">
import { PButton, PFormField, PInput, PSettingsSection } from '@/components/passion'
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { userAPI } from '@/api'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()
const appStore = useAppStore()
const props = withDefaults(defineProps<{
  embedded?: boolean
}>(), {
  embedded: false,
})

const loading = ref(false)
const form = ref({
  old_password: '',
  new_password: '',
  confirm_password: ''
})

const handleChangePassword = async () => {
  if (form.value.new_password !== form.value.confirm_password) {
    appStore.showError(t('profile.passwordsNotMatch'))
    return
  }

  if (form.value.new_password.length < 8) {
    appStore.showError(t('profile.passwordTooShort'))
    return
  }

  loading.value = true
  try {
    await userAPI.changePassword(form.value.old_password, form.value.new_password)
    form.value = { old_password: '', new_password: '', confirm_password: '' }
    appStore.showSuccess(t('profile.passwordChangeSuccess'))
  } catch (error: unknown) {
    appStore.showError(extractApiErrorMessage(error, t('profile.passwordChangeFailed')))
  } finally {
    loading.value = false
  }
}
</script>
