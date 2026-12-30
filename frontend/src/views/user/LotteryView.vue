<template>
  <AppLayout>
    <div class="lottery-page passion-ui user-workspace" v-bind="appearance">
      <PPageHeader keep-mobile-intro :title="state?.activity.name || t('lottery.title')" :description="state?.activity.description || t('lottery.description')" />
      <div v-if="loading" class="lottery-loading"><PSpinner :label="t('lottery.loading')" /></div>
      <PErrorState v-else-if="loadError" :title="t('lottery.unavailable')" :message="loadError" retryable :retry-label="t('common.retry')" @retry="load" />
      <template v-else>
        <template v-if="state">
          <div ref="attemptsOverview" class="lottery-overview" tabindex="-1" :aria-label="t('lottery.attempts')">
            <PStat :label="t('lottery.attempts')" :value="state.attempts_remaining" />
            <div class="lottery-attempt-notes">
              <p data-test="lottery-attempt-breakdown">{{ t('lottery.attemptBreakdown', { reward: state.reward_attempts_remaining ?? state.attempts_remaining }) }}</p>
              <p>{{ t('lottery.attemptsUsed', { count: state.attempts_used }) }}</p>
            </div>
          </div>
          <section class="lottery-draw-panel" :aria-label="t('lottery.slotLabel')">
            <LotterySlotMachine :prizes="state.prizes" :is-drawing="drawing" :winner-id="winnerPrizeId"
              :label="t('lottery.slotLabel')" :kicker="t('lottery.slotKicker')" :hint="t('lottery.slotHint')"
              :spinning-label="t('lottery.slotDrawing')" :winner-announcement="t('lottery.slotWinner')"
              :balance-label="t('lottery.slotBalance')" :product-label="t('lottery.slotProduct')" @settled="handleSlotSettled" />
            <div class="lottery-draw-actions">
              <PButton class="lottery-draw-button" variant="primary" :loading="drawing"
                :disabled="state.attempts_remaining <= 0 || state.prizes.length === 0" @click="handleDraw">
                <template #leading><PIcon name="gift" size="small" /></template>{{ drawing ? t('lottery.drawing') : t('lottery.drawNow') }}
              </PButton>
            </div>
          </section>
          <section class="lottery-prize-section">
            <h2>{{ t('lottery.prizeDetails') }}</h2>
            <div v-if="state.prizes.length" class="lottery-prize-grid">
              <article v-for="prize in state.prizes" :key="prize.id" class="lottery-prize-card"
                :data-unavailable="!prize.enabled || (prize.type === 'product' && prize.available_item_count <= 0)">
                <header><PIcon :name="prize.type === 'balance' ? 'creditCard' : 'gift'" /><PBadge>{{ prize.type === 'balance' ? t('lottery.balancePrize') : t('lottery.productPrize') }}</PBadge></header>
                <h3>{{ prize.name }}</h3>
                <p v-if="prize.description">{{ prize.description }}</p>
                <strong v-if="prize.type === 'balance'" class="lottery-prize-value">+{{ formatAmount(prize.balance_amount) }}</strong>
                <span v-else class="p-help">{{ prize.available_item_count > 0 ? t('lottery.inventory', { count: prize.available_item_count }) : t('lottery.noInventory') }}</span>
              </article>
            </div>
            <PEmptyState v-else :title="t('lottery.noPrizes')" icon="gift" compact />
          </section>
        </template>
        <PEmptyState v-else :title="t('lottery.noActivity')" illustration="empty" />
        <section class="lottery-history-section">
          <div class="lottery-section-heading"><h2>{{ t('lottery.history') }}</h2><span class="p-help">{{ t('lottery.attemptsUsed', { count: history.total }) }}</span></div>
          <PErrorState v-if="historyError" :title="t('lottery.unavailable')" :message="historyError" retryable :retry-label="t('common.retry')" @retry="changeHistoryPage(historyPage)" />
          <ul v-else-if="history.items.length" class="lottery-history-list">
            <li v-for="item in history.items" :key="item.id">
              <div class="lottery-history-identity"><PIcon :name="item.prize_type === 'balance' ? 'creditCard' : 'gift'" /><div><strong>{{ item.prize_name }}</strong><time :datetime="item.created_at">{{ formatDate(item.created_at) }}</time></div></div>
              <div v-if="item.product_content" class="lottery-product-content"><code>{{ item.product_content }}</code><PIconButton icon="copy" :label="t('lottery.copy')" @click="copyProduct(item.product_content)" /></div>
              <PBadge :tone="item.prize_type === 'balance' ? 'success' : 'neutral'">{{ item.prize_type === 'balance' ? t('lottery.historyBalance', { amount: formatAmount(item.balance_amount) }) : t('lottery.historyProduct') }}</PBadge>
            </li>
          </ul>
          <PEmptyState v-else :title="t('lottery.historyEmpty')" icon="clock" compact />
          <PPagination v-if="history.pages > 1" :page="historyPage" :page-size="history.page_size" :total="history.total"
            :label="t('lottery.history')" :previous-label="t('lottery.previous')" :next-label="t('lottery.next')"
            :page-label="page => t('lottery.page', { page })" @update:page="changeHistoryPage" />
        </section>
      </template>
      <PDialog :open="!!result" :title="t('lottery.resultTitle')" :close-label="t('lottery.close')" close-on-backdrop @update:open="!$event && closeResult()">
        <template v-if="result">
          <div v-if="confettiVisible" class="lottery-confetti" aria-hidden="true"><span v-for="piece in confettiPieces" :key="piece.id" class="lottery-confetti-piece" :style="{
            '--confetti-x': piece.x + '%', '--confetti-drift': piece.drift + 'px', '--confetti-delay': piece.delay + 'ms',
            '--confetti-duration': piece.duration + 'ms', '--confetti-rotation': piece.rotation + 'deg', '--confetti-color': piece.color, '--confetti-size': piece.size + 'px'
          }" /></div>
          <div class="lottery-result-card"><PIllustration scene="complete" size="small" /><h3>{{ result.draw.prize_name }}</h3><p>{{ result.draw.prize_type === 'balance' ? t('lottery.resultBalance', { amount: formatAmount(result.draw.balance_amount) }) : t('lottery.resultProduct') }}</p></div>
          <div v-if="result.draw.product_content" class="lottery-result-content"><code>{{ result.draw.product_content }}</code><PButton @click="copyProduct(result.draw.product_content!)"><template #leading><PIcon name="copy" size="small" /></template>{{ copied ? t('lottery.copied') : t('lottery.copy') }}</PButton></div>
        </template>
        <template #footer><PButton variant="primary" @click="closeResult">{{ t('lottery.close') }}</PButton></template>
      </PDialog>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { nextTick, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { PBadge, PButton, PDialog, PEmptyState, PErrorState, PIcon, PIconButton, PIllustration, PPageHeader, PPagination, PSpinner, PStat } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import LotterySlotMachine from '@/components/lottery/LotterySlotMachine.vue'
import { lotteryAPI, type LotteryDrawResult, type LotteryPublicState } from '@/api/lottery'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

const { t, locale } = useI18n()
const appearance = usePassionAppearance()
const appStore = useAppStore()
const authStore = useAuthStore()
const loading = ref(true)
const drawing = ref(false)
const attemptsOverview = ref<HTMLElement>()
let drawTrigger: HTMLButtonElement | null = null
const loadError = ref('')
const state = ref<LotteryPublicState | null>(null)
const result = ref<LotteryDrawResult | null>(null)
const pendingResult = ref<LotteryDrawResult | null>(null)
const winnerPrizeId = ref<number | null>(null)
const confettiVisible = ref(false)
const copied = ref(false)
const historyError = ref('')
const historyPage = ref(1)
const history = ref({ items: [] as LotteryDrawResult['draw'][], total: 0, page: 1, page_size: 10, pages: 0 })

const confettiColors = ['var(--p-color-brand)', 'var(--p-color-success)', 'var(--p-color-warning)', 'var(--p-color-info)']
const confettiPieces = Array.from({ length: 42 }, (_, index) => ({
  id: index,
  x: (index * 47) % 101,
  drift: ((index * 29) % 120) - 60,
  delay: (index * 37) % 520,
  duration: 1800 + ((index * 83) % 900),
  rotation: (index * 71) % 360,
  color: confettiColors[index % confettiColors.length],
  size: 6 + (index % 4) * 2,
}))

const formatAmount = (value?: number | null) => `$${Number(value || 0).toFixed(2)}`
const formatDate = (value: string) => new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(value))
const newAttemptKey = () => `${Date.now()}-${typeof crypto !== 'undefined' && crypto.randomUUID ? crypto.randomUUID() : Math.random().toString(36).slice(2)}`
const lotteryErrorMessage = (error: any, fallback: string) => {
  if (error?.code === 'LOTTERY_ACTIVITY_NOT_FOUND') return t('lottery.noActivity')
  if (error?.code === 'LOTTERY_DISABLED') return t('lottery.disabled')
  return error?.message || fallback
}

async function loadHistory(page = 1) {
  historyError.value = ''
  try {
    const data = await lotteryAPI.history({ page, page_size: 10 })
    history.value = data
    historyPage.value = page
  } catch (error: any) {
    historyError.value = lotteryErrorMessage(error, t('lottery.unavailable'))
    throw error
  }
}

async function load() {
  loading.value = true
  loadError.value = ''
  historyError.value = ''
  winnerPrizeId.value = null
  pendingResult.value = null
  confettiVisible.value = false
  try {
    state.value = await lotteryAPI.getState()
  } catch (error: any) {
    loadError.value = lotteryErrorMessage(error, t('lottery.unavailable'))
  }
  try { await loadHistory() } catch { /* historyError already contains the localized message */ }
  loading.value = false
}

function changeHistoryPage(page: number) {
  void loadHistory(page).catch(() => { /* The history section shows its retry action. */ })
}

function resolveWinnerPrizeId(draw: LotteryDrawResult['draw']) {
  if (draw.prize_id) return draw.prize_id
  return state.value?.prizes.find(prize => prize.name === draw.prize_name && prize.type === draw.prize_type)?.id ?? null
}

function handleSlotSettled() {
  if (!pendingResult.value) return
  result.value = pendingResult.value
  confettiVisible.value = true
  pendingResult.value = null
  drawing.value = false
}

function closeResult() {
  result.value = null
  confettiVisible.value = false
  void nextTick(() => {
    if (drawTrigger?.isConnected && !drawTrigger.disabled) drawTrigger.focus({ preventScroll: true })
    else attemptsOverview.value?.focus({ preventScroll: true })
  })
}

async function handleDraw(event?: MouseEvent) {
  if (!state.value || state.value.attempts_remaining <= 0 || drawing.value) return
  drawTrigger = event?.currentTarget as HTMLButtonElement | null
  drawing.value = true
  winnerPrizeId.value = null
  pendingResult.value = null
  confettiVisible.value = false
  result.value = null
  try {
    const drawResult = await lotteryAPI.draw(newAttemptKey())
    try {
      await authStore.refreshUser()
    } catch (error) {
      // The draw has already committed; a stale local balance must not hide the result.
      console.error('Failed to refresh user after lottery draw:', error)
    }
    pendingResult.value = drawResult
    state.value.attempts_remaining = drawResult.attempts_remaining
    state.value.attempts_used = drawResult.attempts_used
    state.value.activity_attempts_remaining = drawResult.activity_attempts_remaining ?? 0
    state.value.reward_attempts_remaining = drawResult.reward_attempts_remaining ?? 0
    winnerPrizeId.value = resolveWinnerPrizeId(drawResult.draw)
    try { await loadHistory(1) } catch { /* historyError already contains the localized message */ }
    if (winnerPrizeId.value === null) {
      result.value = pendingResult.value
      confettiVisible.value = true
      pendingResult.value = null
      drawing.value = false
    }
  } catch (error: any) {
    pendingResult.value = null
    winnerPrizeId.value = null
    drawing.value = false
    appStore.showError(lotteryErrorMessage(error, t('lottery.unavailable')))
  }
}

async function copyProduct(value: string) {
  try {
    await navigator.clipboard.writeText(value)
    copied.value = true
    window.setTimeout(() => { copied.value = false }, 1800)
  } catch {
    appStore.showError(t('lottery.unavailable'))
  }
}

onMounted(load)
</script>

<style scoped>
.lottery-page { display: grid; gap: 24px; max-width: 1120px; margin: 0 auto; padding-bottom: 32px; color: var(--p-color-text); }
.lottery-overview { display: flex; align-items: center; gap: 32px; padding-block: 20px; border-block: 1px solid var(--p-color-border-subtle); }
.lottery-overview :deep(.p-stat) { border: 0; padding: 0; min-width: 128px; }
.lottery-attempt-notes { display: grid; gap: 6px; font: var(--p-type-label); color: var(--p-color-text-secondary); }
.lottery-loading { display: grid; min-height: 260px; place-items: center; }
.lottery-draw-panel { display: grid; grid-template-columns: minmax(0, 1fr) minmax(208px, 248px); align-items: center; gap: 24px; padding-block: 8px 24px; }
.lottery-draw-panel > :first-child { width: 100%; min-width: 0; }
.lottery-draw-actions { display: grid; place-items: center; gap: 12px; min-height: 100%; padding: 16px; border-inline-start: 1px solid var(--p-color-border-subtle); }
.lottery-draw-button { width: 100%; min-width: 0; }
.lottery-prize-section, .lottery-history-section { min-width: 0; display: grid; gap: 16px; padding-block: 24px; border-top: 1px solid var(--p-color-border-subtle); }
.lottery-page h2 { font: var(--p-type-section); }
.lottery-page h3 { font: var(--p-type-label); font-weight: 600; overflow-wrap: anywhere; }
.lottery-prize-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; }
.lottery-prize-card { min-width: 0; display: flex; flex-direction: column; align-items: flex-start; gap: 12px; padding: 20px; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); }
.lottery-prize-card header { display: flex; align-items: center; justify-content: space-between; gap: 12px; width: 100%; }
.lottery-prize-card header > :first-child { color: var(--p-color-brand); }
.lottery-prize-card p { font: var(--p-type-body); color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.lottery-prize-card[data-unavailable=true] { color: var(--p-color-text-secondary); }
.lottery-prize-card > :last-child { margin-top: auto; }
.lottery-prize-value { font: var(--p-type-section); font-variant-numeric: tabular-nums; }
.lottery-section-heading { display: flex; align-items: baseline; justify-content: space-between; flex-wrap: wrap; gap: 12px; }
.lottery-history-list { list-style: none; padding: 0; }
.lottery-history-list > li { display: flex; align-items: center; gap: 16px; padding-block: 16px; border-bottom: 1px solid var(--p-color-border-subtle); }
.lottery-history-identity { display: flex; align-items: center; gap: 12px; min-width: 0; flex: 1; }
.lottery-history-identity > .p-icon { flex-shrink: 0; color: var(--p-color-text-secondary); }
.lottery-history-identity strong { display: block; font: var(--p-type-label); font-weight: 600; overflow-wrap: anywhere; }
.lottery-history-identity time { display: block; margin-top: 4px; font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.lottery-product-content { display: flex; align-items: center; gap: 8px; min-width: 0; max-width: 44%; }
.lottery-product-content code { overflow-wrap: anywhere; font: var(--p-type-code); }
.lottery-product-content > :last-child { flex-shrink: 0; }
.lottery-result-card { display: grid; justify-items: center; gap: 12px; text-align: center; }
.lottery-result-card p { font: var(--p-type-body); color: var(--p-color-text-secondary); }
.lottery-result-content { display: grid; gap: 16px; margin-top: 20px; }
.lottery-result-content code { max-height: 200px; overflow: auto; white-space: pre-wrap; overflow-wrap: anywhere; padding: 16px; background: var(--p-color-surface-muted); border-radius: var(--p-radius-control); font: var(--p-type-code); }
.lottery-confetti { position: absolute; inset: 0; overflow: hidden; pointer-events: none; }
.lottery-confetti-piece { position: absolute; top: 0; left: var(--confetti-x); width: var(--confetti-size); height: var(--confetti-size); border-radius: 2px; background: var(--confetti-color); opacity: 0; animation: lottery-confetti-fall var(--confetti-duration) ease-out var(--confetti-delay) forwards; }
@keyframes lottery-confetti-fall { 0% { opacity: 0; transform: translateY(-20px); } 12% { opacity: .9; } 100% { opacity: 0; transform: translate(var(--confetti-drift), 420px) rotate(var(--confetti-rotation)); } }
@media (max-width: 800px) { .lottery-prize-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media (max-width: 540px) {
  .lottery-page { gap: 20px; }
  .lottery-overview { gap: 20px; align-items: flex-start; }
  .lottery-overview :deep(.p-stat) { min-width: 96px; }
  .lottery-draw-panel { grid-template-columns: minmax(0, 1fr); gap: 16px; }
  .lottery-draw-actions { border-block-start: 1px solid var(--p-color-border-subtle); border-inline-start: 0; padding: 16px 0 0; }
  .lottery-prize-grid { grid-template-columns: minmax(0, 1fr); }
  .lottery-draw-button { width: 100%; }
  .lottery-history-list > li { align-items: flex-start; flex-wrap: wrap; gap: 12px; }
  .lottery-history-identity { flex-basis: 60%; }
  .lottery-product-content { order: 3; width: 100%; max-width: none; justify-content: space-between; }
}
@media (prefers-reduced-motion: reduce) { .lottery-confetti { display: none; } }
</style>
