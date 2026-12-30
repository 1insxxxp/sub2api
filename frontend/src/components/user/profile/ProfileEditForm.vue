<template>
  <component :is="props.embedded ? 'div' : PSettingsSection" :title="props.embedded ? undefined : t('profile.editProfile')">
    <form class="profile-form" :class="{ 'profile-name-form': props.embedded }" @submit.prevent="handleUpdateProfile">
      <PFormField id="username" :label="t('profile.username')" v-slot="field">
        <PInput v-model="username" :id="field.controlId" :aria-describedby="field.describedBy" autocomplete="nickname"
          :placeholder="t('profile.enterUsername')" />
      </PFormField>
      <div class="profile-actions">
        <PButton type="submit" variant="primary" :loading="loading">{{ loading ? t('profile.updating') : t('profile.updateProfile') }}</PButton>
      </div>
    </form>
  </component>
</template>

<script setup lang="ts">
import { PButton, PFormField, PInput, PSettingsSection } from '@/components/passion'
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { userAPI } from '@/api'
import { extractApiErrorMessage } from '@/utils/apiError'

const props = withDefaults(defineProps<{
  initialUsername: string
  embedded?: boolean
}>(), {
  embedded: false,
})

const { t } = useI18n()
const authStore = useAuthStore()
const appStore = useAppStore()

const username = ref(props.initialUsername)
let savedUsername = props.initialUsername
const loading = ref(false)

watch(() => props.initialUsername, (val) => {
  if (username.value === savedUsername) username.value = val
  savedUsername = val
})

const handleUpdateProfile = async () => {
  if (!username.value.trim()) {
    appStore.showError(t('profile.usernameRequired'))
    return
  }

  loading.value = true
  const submittedUsername = username.value
  try {
    const updatedUser = await userAPI.updateProfile({
      username: submittedUsername
    })
    if (username.value === submittedUsername) username.value = updatedUser.username
    savedUsername = updatedUser.username
    authStore.user = updatedUser
    appStore.showSuccess(t('profile.updateSuccess'))
  } catch (error: unknown) {
    appStore.showError(extractApiErrorMessage(error, t('profile.updateFailed')))
  } finally {
    loading.value = false
  }
}
</script>
