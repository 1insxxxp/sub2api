<template>
  <BaseDialog
    :show="show"
    :title="t('admin.users.createUser')"
    width="normal"
    @close="$emit('close')"
  >
    <form id="create-user-form" class="p-fields" @submit.prevent="submit">
      <PFormField v-slot="{ controlId }" :label="t('admin.users.email')" required>
        <PInput :id="controlId" v-model="form.email" type="email" required :placeholder="t('admin.users.enterEmail')" />
      </PFormField>
      <PFormField v-slot="{ controlId }" :label="t('admin.users.password')" required>
        <div class="user-create-password">
          <PInput :id="controlId" v-model="form.password" type="text" required :placeholder="t('admin.users.enterPassword')" />
          <PIconButton icon="refresh" variant="secondary" :label="t('admin.users.generatePassword')" @click="generateRandomPassword" />
        </div>
      </PFormField>
      <PFormField v-slot="{ controlId }" :label="t('admin.users.username')">
        <PInput :id="controlId" v-model="form.username" type="text" :placeholder="t('admin.users.enterUsername')" />
      </PFormField>
      <PFormField v-slot="{ controlId }" :label="t('admin.users.form.roleLabel')">
        <PSelect :id="controlId" v-model="form.role" :options="roleOptions" :label="t('admin.users.form.roleLabel')" />
      </PFormField>
      <div class="user-create-limits">
        <PFormField v-slot="{ controlId }" :label="t('admin.users.columns.balance')">
          <div class="p-input"><input :id="controlId" v-model="form.balance" type="number" step="any" inputmode="decimal" /></div>
        </PFormField>
        <PFormField v-slot="{ controlId }" :label="t('admin.users.columns.concurrency')">
          <div class="p-input"><input :id="controlId" v-model.number="form.concurrency" type="number" inputmode="numeric" /></div>
        </PFormField>
      </div>
      <PFormField v-slot="{ controlId, describedBy }" :label="t('admin.users.form.rpmLimit')" :help="t('admin.users.form.rpmLimitHint')">
        <div class="p-input">
          <input :id="controlId" v-model.number="form.rpm_limit" type="number" min="0" step="1" inputmode="numeric"
            :aria-describedby="describedBy" :placeholder="t('admin.users.form.rpmLimitPlaceholder')" />
        </div>
      </PFormField>
      <div class="user-create-redeem">
        <PCheckbox v-model="form.balance_redeem_code_enabled" data-test="balance-redeem-code-toggle"
          :label="t('admin.users.form.balanceRedeemCodeEnabled')" aria-describedby="create-user-redeem-help" />
        <p id="create-user-redeem-help" class="p-help">{{ t('admin.users.form.balanceRedeemCodeEnabledHint') }}</p>
      </div>
    </form>
    <template #footer>
      <PButton @click="$emit('close')">{{ t('common.cancel') }}</PButton>
      <PButton type="submit" form="create-user-form" variant="primary" :loading="loading">
        {{ loading ? t('admin.users.creating') : t('common.create') }}
      </PButton>
    </template>
  </BaseDialog>

  <!-- 创建管理员账号时后端要求 step-up 2FA，弹出 TOTP 验证后自动重试 -->
  <TotpStepUpDialog :controller="stepUp" />
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { useAppStore } from '@/stores/app'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { PButton, PCheckbox, PFormField, PIconButton, PInput, PSelect } from '@/components/passion'
import { useStepUp, isStepUpBlocked, isStepUpCancelled, stepUpBlockReason } from '@/composables/useStepUp'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import type { UserRole } from '@/types'

const props = defineProps<{ show: boolean }>()
const emit = defineEmits(['close', 'success']); const { t } = useI18n()
const appStore = useAppStore()
const roleOptions = computed(() => [
  { value: 'user', label: t('admin.users.roles.user') },
  { value: 'sub_admin', label: t('admin.users.roles.sub_admin') },
  { value: 'admin', label: t('admin.users.roles.admin') }
] as const)

const form = reactive({ email: '', password: '', username: '', notes: '', role: 'user' as UserRole, balance: '', concurrency: 1, rpm_limit: 0, balance_redeem_code_enabled: false })

const stepUp = useStepUp()
const loading = ref(false)

const submit = async () => {
  if (loading.value) return
  loading.value = true
  try {
    const { balance: rawBalance, ...rest } = { ...form }
    const balance = String(rawBalance).trim()
    const payload: typeof rest & { balance?: number } = { ...rest }
    if (balance !== '') {
      payload.balance = Number(balance)
    }
    // 创建管理员属敏感操作：后端返回 STEP_UP_REQUIRED 时弹 TOTP 验证并重试
    await stepUp.run(() => adminAPI.users.create(payload))
    appStore.showSuccess(t('admin.users.userCreated'))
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
      appStore.showError(e?.message || t('admin.users.failedToCreate'))
    }
  } finally { loading.value = false }
}

watch(() => props.show, (v) => { if(v) Object.assign(form, { email: '', password: '', username: '', notes: '', role: 'user', balance: '', concurrency: 1, rpm_limit: 0, balance_redeem_code_enabled: false }) })

const generateRandomPassword = () => {
  const chars = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghjkmnpqrstuvwxyz23456789!@#$%^&*'
  let p = ''; for (let i = 0; i < 16; i++) p += chars.charAt(Math.floor(Math.random() * chars.length))
  form.password = p
}
</script>

<style scoped>
.user-create-password { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: var(--p-space-8); }
.user-create-limits { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-16); }
.user-create-redeem { border-top: 1px solid var(--p-color-border-subtle); padding-top: var(--p-space-12); }
.user-create-redeem .p-help { font: var(--p-type-caption); }
@media (max-width: 359px) { .user-create-limits { grid-template-columns: minmax(0, 1fr); } }
</style>
