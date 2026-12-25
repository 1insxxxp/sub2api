<template>
  <Teleport to="body">
    <div v-if="show && anchorRect">
      <div
        ref="menuRef"
        popover="manual"
        class="action-menu-content p-options p-menu overflow-y-auto overscroll-contain"
        role="menu" :aria-label="t('common.more')" :data-keyboard="keyboard"
        @keydown="navigate" @pointerdown="keyboard = false" @click.capture="returnFocus"
        :style="menuStyle"
        @click.stop
      >
        <div role="none">
          <template v-if="account">
            <button @click="$emit('test', account); $emit('close')" role="menuitem" tabindex="-1">
              <PIcon name="play" size="small" />
              {{ t('admin.accounts.testConnection') }}
            </button>
            <button v-if="canViewClientModels" data-testid="client-models" @click="$emit('client-models', account); $emit('close')" role="menuitem" tabindex="-1">
              <PIcon name="eye" size="small" />
              {{ t('admin.accounts.clientModels.title') }}
            </button>
            <button v-if="canAccept" data-testid="account-acceptance" @click="$emit('acceptance', account); $emit('close')" role="menuitem" tabindex="-1">
              <PIcon name="shield" size="small" />
              {{ t('admin.accounts.acceptance.title') }}
            </button>
            <button v-if="canFillWalletToken && supportsWalletTokenFill" data-testid="wallet-token-fill" @click="$emit('wallet-token-fill', account); $emit('close')" role="menuitem" tabindex="-1">
              <PIcon name="key" size="small" />
              {{ t('admin.accounts.walletTokenFill.title') }}
            </button>
            <button @click="$emit('stats', account); $emit('close')" role="menuitem" tabindex="-1">
              <PIcon name="chart" size="small" />
              {{ t('admin.accounts.viewStats') }}
            </button>
            <button @click="$emit('schedule', account); $emit('close')" role="menuitem" tabindex="-1">
              <PIcon name="clock" size="small" />
              {{ t('admin.scheduledTests.schedule') }}
            </button>
            <button v-if="canDuplicate" @click="$emit('duplicate', account); $emit('close')" role="menuitem" tabindex="-1">
              <PIcon name="copy" size="small" />
              {{ t('admin.accounts.duplicateAccount') }}
            </button>
            <!-- 影子账号不持凭据:重授权/刷新 token 对其无效(后端拒绝),故隐藏(外审 G4)。 -->
            <template v-if="(account.type === 'oauth' || account.type === 'setup-token') && !isShadow">
              <button @click="$emit('reauth', account); $emit('close')" role="menuitem" tabindex="-1">
                <PIcon name="link" size="small" />
                {{ t('admin.accounts.reAuthorize') }}
              </button>
              <button @click="$emit('refresh-token', account); $emit('close')" :title="t('admin.accounts.refreshTokenHint')" role="menuitem" tabindex="-1">
                <PIcon name="refresh" size="small" />
                {{ t('admin.accounts.refreshToken') }}
              </button>
            </template>
            <button v-if="isOpenAIOAuthParent" @click="$emit('create-spark-shadow', account); $emit('close')" role="menuitem" tabindex="-1">
              <PIcon name="sparkles" size="small" />
              {{ t('admin.accounts.createSparkShadow') }}
            </button>
            <button v-if="supportsPrivacy" @click="$emit('set-privacy', account); $emit('close')" role="menuitem" tabindex="-1">
              <PIcon name="shield" size="small" />
              {{ t('admin.accounts.setPrivacy') }}
            </button>
            <div v-if="hasRecoverableState" role="separator"></div>
            <button v-if="hasRecoverableState" @click="$emit('recover-state', account); $emit('close')" role="menuitem" tabindex="-1">
              <PIcon name="sync" size="small" />
              {{ t('admin.accounts.recoverState') }}
            </button>
            <button v-if="hasQuotaLimit" @click="$emit('reset-quota', account); $emit('close')" role="menuitem" tabindex="-1">
              <PIcon name="refresh" size="small" />
              {{ t('admin.accounts.resetQuota') }}
            </button>
          </template>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch, onUnmounted } from 'vue'
import { useResizeObserver } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { PIcon, useMenuNavigation } from '@/components/passion'
import { useVisibleViewport } from '@/composables/useVisibleViewport'
import type { Account } from '@/types'
import { supportsAccountQuota } from '@/utils/accountQuota'

const props = defineProps<{ show: boolean; opener?: HTMLElement | null; initialFocus?: 'first' | 'last' | 'pointer'; account: Account | null; anchorRect: DOMRect | null; canAccept?: boolean; canFillWalletToken?: boolean; canViewClientModels?: boolean }>()
const emit = defineEmits(['close', 'acceptance', 'wallet-token-fill', 'client-models', 'test', 'stats', 'schedule', 'duplicate', 'reauth', 'refresh-token', 'recover-state', 'reset-quota', 'set-privacy', 'create-spark-shadow'])
const { t } = useI18n()
const menuRef = ref<HTMLElement | null>(null)
const viewport = useVisibleViewport()
const viewportWidth = computed(() => viewport.value.width)
const viewportHeight = computed(() => viewport.value.height)
const viewportPadding = 8
const menuPosition = ref({ top: viewportPadding, left: viewportPadding })
const menuStyle = computed(() => ({
  top: `${menuPosition.value.top}px`,
  left: `${menuPosition.value.left}px`,
  maxWidth: `${Math.max(0, viewportWidth.value - viewportPadding * 2)}px`,
  maxHeight: `${Math.max(0, viewportHeight.value - viewportPadding * 2)}px`
}))

const updatePosition = () => {
  if (!menuRef.value || !props.anchorRect) return

  const { width, height } = menuRef.value.getBoundingClientRect()
  const anchor = props.anchorRect
  const gap = 4
  const maxTop = viewport.value.top + viewportHeight.value - height - viewportPadding
  const top = anchor.bottom + gap <= maxTop
    ? anchor.bottom + gap
    : anchor.top - height - gap
  const left = viewportWidth.value < 768
    ? anchor.left + anchor.width / 2 - width / 2
    : anchor.right - width

  menuPosition.value.top = Math.max(viewport.value.top + viewportPadding, Math.min(top, maxTop))
  menuPosition.value.left = Math.max(viewport.value.left + viewportPadding, Math.min(left, viewport.value.left + viewportWidth.value - width - viewportPadding))
}

// Measure after rendering; menu items and translated labels can change its size.
watch([menuRef, () => props.anchorRect, viewport], updatePosition, { flush: 'post' })
useResizeObserver(menuRef, updatePosition)

const canDuplicate = computed(() => {
  if (!props.account || props.account.parent_account_id != null) return false
  return ['apikey', 'upstream', 'bedrock', 'service_account'].includes(props.account.type)
})
const supportsWalletTokenFill = computed(() => ['apikey', 'upstream'].includes(props.account?.type ?? ''))
const isRateLimited = computed(() => {
  if (props.account?.rate_limit_reset_at && new Date(props.account.rate_limit_reset_at) > new Date()) {
    return true
  }
  const modelLimits = (props.account?.extra as Record<string, unknown> | undefined)?.model_rate_limits as
    | Record<string, { rate_limit_reset_at: string }>
    | undefined
  if (modelLimits) {
    const now = new Date()
    return Object.values(modelLimits).some(info => new Date(info.rate_limit_reset_at) > now)
  }
  return false
})
const isOverloaded = computed(() => props.account?.overload_until && new Date(props.account.overload_until) > new Date())
const isTempUnschedulable = computed(() => props.account?.temp_unschedulable_until && new Date(props.account.temp_unschedulable_until) > new Date())
const hasRecoverableState = computed(() => {
  return props.account?.status === 'error' || Boolean(isRateLimited.value) || Boolean(isOverloaded.value) || Boolean(isTempUnschedulable.value)
})
const isAntigravityOAuth = computed(() => props.account?.platform === 'antigravity' && props.account?.type === 'oauth')
const isOpenAIOAuth = computed(() => props.account?.platform === 'openai' && props.account?.type === 'oauth')
// 影子账号(链接型,持 parent_account_id)不持凭据、type 不可变,凭据/隐私类操作对其无效。
const isShadow = computed(() => props.account?.parent_account_id != null)
// A "parent" OpenAI OAuth account is one that is NOT itself a shadow (parent_account_id == null)
const isOpenAIOAuthParent = computed(() => isOpenAIOAuth.value && !isShadow.value)
const supportsPrivacy = computed(() => (isAntigravityOAuth.value || isOpenAIOAuth.value) && !isShadow.value)
const hasQuotaLimit = computed(() => {
  return supportsAccountQuota(props.account?.type) && (
    (props.account?.quota_limit ?? 0) > 0 ||
    (props.account?.quota_daily_limit ?? 0) > 0 ||
    (props.account?.quota_weekly_limit ?? 0) > 0
  )
})

let previous: HTMLElement | null = null
const { keyboard, focusAt, navigate, resetSearch } = useMenuNavigation(menuRef, dismiss)

function returnFocus(event?: MouseEvent) {
  if (event && !(event.target instanceof Element && event.target.closest('[role=menuitem]'))) return
  if (previous?.isConnected) previous.focus({ preventScroll: true })
}
function dismiss() {
  returnFocus()
  emit('close')
}
function onOutside(event: Event) {
  const node = event.target
  if (node instanceof Node && !menuRef.value?.contains(node) && !previous?.contains(node)) emit('close')
}
function removeListeners() {
  window.removeEventListener('keydown', handleKeydown)
  document.removeEventListener('pointerdown', onOutside, true)
}
function handleKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && !event.defaultPrevented) dismiss()
}
watch([() => props.show, () => props.account?.id, () => props.opener, () => props.initialFocus], async ([visible], _, onCleanup) => {
  let current = true
  onCleanup(() => { current = false })
  removeListeners()
  if (!visible) {
    previous = null
    return
  }
  previous = props.opener ?? (document.activeElement instanceof HTMLElement && document.activeElement !== document.body ? document.activeElement : null)
  window.addEventListener('keydown', handleKeydown)
  document.addEventListener('pointerdown', onOutside, true)
  keyboard.value = props.initialFocus !== 'pointer'
  resetSearch()
  await nextTick()
  if (current && props.show) {
    menuRef.value?.showPopover?.()
    updatePosition()
    focusAt(props.initialFocus === 'last' ? -1 : 0)
  }
}, { immediate: true })

onUnmounted(removeListeners)
</script>
