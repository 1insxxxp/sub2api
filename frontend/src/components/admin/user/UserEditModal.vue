<template>
  <BaseDialog :show="show" :title="t('admin.users.editUser')" width="normal" @close="$emit('close')">
    <form v-if="user" id="edit-user-form" class="p-fields" @submit.prevent="handleUpdateUser">
      <PFormField v-slot="{ controlId }" :label="t('admin.users.email')">
        <PInput :id="controlId" v-model="form.email" type="email" />
      </PFormField>
      <PFormField v-slot="{ controlId }" :label="t('admin.users.password')">
        <div class="p-form-row">
          <PInput :id="controlId" v-model="form.password" type="text" autocomplete="new-password"
            :placeholder="t('admin.users.enterNewPassword')" @update:model-value="passwordCopied = false" />
          <PIconButton :icon="passwordCopied ? 'check' : 'copy'" variant="secondary" :disabled="!form.password"
            :label="t(passwordCopied ? 'admin.users.passwordCopied' : 'admin.users.copyPassword')" @click="copyPassword" />
          <PIconButton icon="refresh" variant="secondary" :label="t('admin.users.generatePassword')" @click="generatePassword" />
        </div>
      </PFormField>
      <div class="p-form-pair">
        <PFormField v-slot="{ controlId }" :label="t('admin.users.username')">
          <PInput :id="controlId" v-model="form.username" type="text" />
        </PFormField>
        <PFormField v-slot="{ controlId }" :label="t('admin.users.form.roleLabel')">
          <PSelect :id="controlId" v-model="form.role" :options="roleOptions" :label="t('admin.users.form.roleLabel')" />
        </PFormField>
      </div>
      <PFormField v-slot="{ controlId }" :label="t('admin.users.notes')">
        <PTextarea :id="controlId" v-model="form.notes" :rows="3" />
      </PFormField>
      <div class="p-form-pair">
        <PFormField v-slot="{ controlId, describedBy }" :label="t('admin.users.columns.concurrency')" :help="t('admin.users.form.concurrencyHint')">
          <div class="p-input">
            <input :id="controlId" v-model.number="form.concurrency" type="number" min="0" step="1" inputmode="numeric"
              :aria-describedby="describedBy" :placeholder="t('admin.users.form.concurrencyPlaceholder')" data-test="concurrency-input" />
          </div>
        </PFormField>
        <PFormField v-slot="{ controlId, describedBy }" :label="t('admin.users.form.rpmLimit')" :help="t('admin.users.form.rpmLimitHint')">
          <div class="p-input">
            <input :id="controlId" v-model.number="form.rpm_limit" type="number" min="0" step="1" inputmode="numeric"
              :aria-describedby="describedBy" :placeholder="t('admin.users.form.rpmLimitPlaceholder')" />
          </div>
        </PFormField>
      </div>
      <div class="p-form-divider">
        <PCheckbox v-model="form.balance_redeem_code_enabled" data-test="balance-redeem-code-toggle"
          :label="t('admin.users.form.balanceRedeemCodeEnabled')" aria-describedby="edit-user-redeem-help" />
        <p id="edit-user-redeem-help" class="p-help">{{ t('admin.users.form.balanceRedeemCodeEnabledHint') }}</p>
      </div>
      <UserSupportAccessControl v-if="show && user.role === 'sub_admin'" :key="user.id" :user-id="user.id" />
      <UserAttributeForm v-model="form.customAttributes" :user-id="user.id" />
    </form>
    <template #footer>
      <PButton @click="$emit('close')">{{ t('common.cancel') }}</PButton>
      <PButton type="submit" form="edit-user-form" variant="primary" :loading="submitting">
        {{ submitting ? t('admin.users.updating') : t('common.update') }}
      </PButton>
    </template>
  </BaseDialog>
  <TotpStepUpDialog :controller="stepUp" />
</template>

<script setup lang="ts">
import { computed, ref, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useClipboard } from '@/composables/useClipboard'
import { adminAPI } from '@/api/admin'
import type { AdminUser, UserAttributeValuesMap } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { PButton, PCheckbox, PFormField, PIconButton, PInput, PSelect, PTextarea } from '@/components/passion'
import UserAttributeForm from '@/components/user/UserAttributeForm.vue'
import UserSupportAccessControl from './UserSupportAccessControl.vue'
import { useStepUp, isStepUpBlocked, isStepUpCancelled, stepUpBlockReason } from '@/composables/useStepUp'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'

const props = defineProps<{ show: boolean, user: AdminUser | null }>()
const emit = defineEmits(['close', 'success'])
const { t } = useI18n(); const appStore = useAppStore(); const { copyToClipboard } = useClipboard()

const submitting = ref(false); const passwordCopied = ref(false)
const roleOptions = computed(() => [
  { value: 'user', label: t('admin.users.roles.user') },
  { value: 'sub_admin', label: t('admin.users.roles.sub_admin') },
  { value: 'admin', label: t('admin.users.roles.admin') }
] as const)
const form = reactive({
  email: '',
  password: '',
  username: '',
  notes: '',
  role: 'user' as AdminUser['role'],
  concurrency: 1,
  rpm_limit: 0,
  balance_redeem_code_enabled: false,
  customAttributes: {} as UserAttributeValuesMap
})

watch(() => props.user, (u) => {
  if (u) {
    Object.assign(form, { email: u.email, password: '', username: u.username || '', notes: u.notes || '', role: u.role || 'user', concurrency: u.concurrency, rpm_limit: u.rpm_limit ?? 0, balance_redeem_code_enabled: u.balance_redeem_code_enabled === true, customAttributes: {} })
    passwordCopied.value = false
  }
}, { immediate: true })

const generatePassword = () => {
  passwordCopied.value = false
  const chars = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghjkmnpqrstuvwxyz23456789!@#$%^&*'
  let p = ''; for (let i = 0; i < 16; i++) p += chars.charAt(Math.floor(Math.random() * chars.length))
  form.password = p
}
const copyPassword = async () => {
  if (form.password && await copyToClipboard(form.password, t('admin.users.passwordCopied'))) {
    passwordCopied.value = true; setTimeout(() => passwordCopied.value = false, 2000)
  }
}
const stepUp = useStepUp()

const handleUpdateUser = async () => {
  if (!props.user) return
  if (!form.email.trim()) {
    appStore.showError(t('admin.users.emailRequired'))
    return
  }
  // 0 = 不限制，与网关 (AcquireUserSlot: maxConcurrency <= 0) 和批量改限额一致
  if (!Number.isInteger(form.concurrency) || form.concurrency < 0) {
    appStore.showError(t('admin.users.concurrencyNonNegative'))
    return
  }
  const userId = props.user.id
  submitting.value = true
  try {
    const data: any = { email: form.email, username: form.username, notes: form.notes, role: form.role, concurrency: form.concurrency, rpm_limit: form.rpm_limit, balance_redeem_code_enabled: form.balance_redeem_code_enabled }
    if (form.password.trim()) data.password = form.password.trim()
    // 提升为管理员属敏感操作：后端返回 STEP_UP_REQUIRED 时弹 TOTP 验证并重试
    await stepUp.run(() => adminAPI.users.update(userId, data))
    if (Object.keys(form.customAttributes).length > 0) await adminAPI.userAttributes.updateUserAttributeValues(userId, form.customAttributes)
    appStore.showSuccess(t('admin.users.userUpdated'))
    emit('success'); emit('close')
  } catch (e: any) {
    if (isStepUpCancelled(e)) {
      // 用户主动取消二次验证：静默返回，表单保持打开。
    } else if (isStepUpBlocked(e)) {
      appStore.showError(
        stepUpBlockReason(e) === 'STEP_UP_ADMIN_API_KEY_FORBIDDEN'
          ? t('stepUp.adminApiKeyForbidden')
          : t('stepUp.notEnabled')
      )
    } else {
      appStore.showError(e?.message || t('admin.users.failedToUpdate'))
    }
  } finally { submitting.value = false }
}
</script>
