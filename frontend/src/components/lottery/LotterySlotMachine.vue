<template>
  <section
    data-testid="lottery-slot-machine"
    class="lottery-slot-machine"
    :aria-label="label || 'Lottery slot machine'"
    :aria-busy="isBusy"
    :data-slot-state="slotState"
    :data-reduced-motion="useReducedMotion"
  >
    <div class="lottery-slot-heading">
      <span class="lottery-slot-kicker">{{ kicker || 'LUCKY DRAW' }}</span>
    </div>

    <div class="lottery-slot-frame">
      <div class="lottery-slot-reels">
        <div
          v-for="(prize, index) in visiblePrizes"
          :key="`${prize.id}-${index}`"
          data-testid="lottery-slot-reel"
          class="lottery-slot-reel"
          :class="{ 'is-spinning': slotState === 'spinning', 'is-settling': slotState === 'settling', 'is-settled': slotState === 'settled' }"
          :style="{ '--reel-delay': `${index * 90}ms` }"
        >
          <div class="lottery-slot-symbol" :class="prize.type === 'balance' ? 'is-balance' : 'is-product'">
            <span class="lottery-slot-icon" aria-hidden="true">
              <PIcon :name="prize.type === 'balance' ? 'creditCard' : 'gift'" size="large" />
            </span>
            <span class="lottery-slot-prize-name" :title="prize.name">{{ prize.name }}</span>
            <span class="lottery-slot-prize-type">{{ prize.type === 'balance' ? balanceLabel : productLabel }}</span>
          </div>
        </div>
      </div>
    </div>

    <p
      v-if="slotState === 'settled' && winnerPrize"
      data-testid="lottery-slot-center"
      class="lottery-slot-announcement"
      aria-live="polite"
    >
      {{ winnerAnnouncement || 'Winning reward' }}: {{ winnerPrize.name }}
    </p>
    <p v-else class="lottery-slot-announcement" aria-live="off">
      {{ isBusy ? (spinningLabel || 'Drawing…') : hint }}
    </p>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { PIcon } from '@/components/passion'
import type { LotteryPrize } from '@/api/lottery'

type SlotState = 'idle' | 'spinning' | 'settling' | 'settled'

interface Props {
  prizes: LotteryPrize[]
  isDrawing: boolean
  winnerId?: number | null
  reducedMotion?: boolean
  label?: string
  kicker?: string
  hint?: string
  spinningLabel?: string
  winnerAnnouncement?: string
  balanceLabel?: string
  productLabel?: string
}

const props = withDefaults(defineProps<Props>(), {
  winnerId: null,
  reducedMotion: undefined,
  label: '',
  kicker: '',
  hint: '',
  spinningLabel: '',
  winnerAnnouncement: '',
  balanceLabel: 'Balance',
  productLabel: 'Product',
})

const emit = defineEmits<{ settled: [] }>()

const slotState = ref<SlotState>('idle')
const spinRound = ref(0)
const prefersReducedMotion = ref(false)
let settleTimer: number | undefined
let motionMediaQuery: MediaQueryList | undefined

const availablePrizes = computed(() => {
  const enabled = props.prizes.filter(prize => prize.enabled && (prize.type === 'balance' || prize.available_item_count > 0))
  return enabled.length ? enabled : props.prizes
})

const previewPrizes = computed(() => availablePrizes.value.slice(0, 3))
const visiblePrizes = ref<LotteryPrize[]>([])
const winnerPrize = computed(() => props.prizes.find(prize => prize.id === props.winnerId) || null)
const isBusy = computed(() => props.isDrawing || slotState.value === 'spinning' || slotState.value === 'settling')
const useReducedMotion = computed(() => props.reducedMotion ?? prefersReducedMotion.value)

function setVisiblePrizes(prizes: LotteryPrize[]) {
  const source = prizes.length ? prizes : availablePrizes.value
  visiblePrizes.value = Array.from({ length: 3 }, (_, index) => source[index % source.length]).filter(Boolean)
}

function beginSpin() {
  clearSettleTimer()
  spinRound.value += 1
  const source = availablePrizes.value
  if (!source.length) return
  setVisiblePrizes(Array.from({ length: source.length }, (_, index) => source[(index + spinRound.value) % source.length]))
  slotState.value = 'spinning'
}

function settle() {
  const prize = winnerPrize.value || availablePrizes.value[0]
  if (!prize) return
  setVisiblePrizes([prize, prize, prize])
  slotState.value = 'settling'
  clearSettleTimer()
  settleTimer = window.setTimeout(() => {
    slotState.value = 'settled'
    emit('settled')
  }, useReducedMotion.value ? 40 : 920)
}

function clearSettleTimer() {
  if (settleTimer !== undefined) {
    window.clearTimeout(settleTimer)
    settleTimer = undefined
  }
}

function handleMotionChange(event: MediaQueryListEvent) {
  prefersReducedMotion.value = event.matches
}

watch(() => props.isDrawing, drawing => {
  if (drawing) {
    beginSpin()
  } else if (!props.winnerId && slotState.value !== 'settled') {
    clearSettleTimer()
    slotState.value = 'idle'
    setVisiblePrizes(previewPrizes.value)
  }
})

watch(() => props.winnerId, winnerId => {
  if (winnerId !== null && winnerId !== undefined && props.isDrawing) settle()
})

watch(previewPrizes, prizes => {
  if (!props.isDrawing && slotState.value !== 'settled') setVisiblePrizes(prizes)
}, { immediate: true })

onMounted(() => {
  motionMediaQuery = window.matchMedia('(prefers-reduced-motion: reduce)')
  prefersReducedMotion.value = motionMediaQuery.matches
  motionMediaQuery.addEventListener?.('change', handleMotionChange)
})

onUnmounted(() => {
  clearSettleTimer()
  motionMediaQuery?.removeEventListener?.('change', handleMotionChange)
})
</script>

<style scoped>
.lottery-slot-machine { min-width: 0; padding: 20px; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); }
.lottery-slot-heading { display: flex; align-items: center; justify-content: center; min-height: 24px; margin-bottom: 16px; }
.lottery-slot-kicker { font: var(--p-type-label); font-weight: 600; color: var(--p-color-text-secondary); }
.lottery-slot-reels { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; }
.lottery-slot-reel { display: grid; min-width: 0; height: 168px; place-items: center; overflow: hidden; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); background: var(--p-color-surface-muted); }
.lottery-slot-symbol { display: grid; width: 100%; min-width: 0; place-items: center; gap: 12px; padding: 16px 8px; text-align: center; color: var(--p-color-text); }
.lottery-slot-icon { display: grid; width: 44px; height: 44px; place-items: center; color: var(--p-color-brand); }
.lottery-slot-prize-name { display: -webkit-box; width: 100%; height: 40px; overflow: hidden; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow-wrap: anywhere; font: var(--p-type-label); font-weight: 600; }
.lottery-slot-prize-type { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.is-spinning .lottery-slot-symbol { animation: lottery-slot-spin 280ms ease-in-out infinite; animation-delay: var(--reel-delay); }
.is-settling .lottery-slot-symbol { animation: lottery-slot-settle 680ms var(--p-motion-easing) both; animation-delay: var(--reel-delay); }
.is-settled { border-color: var(--p-color-brand); background: var(--p-color-brand-soft); }
.lottery-slot-announcement { display: grid; place-items: center; margin-top: 16px; min-height: 40px; font: var(--p-type-caption); color: var(--p-color-text-secondary); text-align: center; }
[data-slot-state=settled] .lottery-slot-announcement { color: var(--p-color-brand); }
@keyframes lottery-slot-spin { 0%, 100% { transform: translateY(-8px); opacity: .6; } 50% { transform: translateY(8px); opacity: 1; } }
@keyframes lottery-slot-settle { 0% { transform: translateY(-12px); opacity: .5; } 70% { transform: translateY(3px); } 100% { transform: translateY(0); opacity: 1; } }
@media (max-width: 540px) {
  .lottery-slot-machine { padding: 16px 12px; }
  .lottery-slot-reels { gap: 6px; }
  .lottery-slot-reel { height: 156px; }
  .lottery-slot-symbol { padding-inline: 4px; gap: 8px; }
  .lottery-slot-prize-name { font: var(--p-type-caption); height: 36px; }
}
[data-reduced-motion=true] .lottery-slot-symbol { animation: none; }
@media (prefers-reduced-motion: reduce) { .lottery-slot-symbol { animation: none; } }
</style>
