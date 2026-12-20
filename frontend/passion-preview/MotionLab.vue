<script setup lang="ts">
import { computed, ref } from 'vue'
import { PFlowPath, PMotionButton, POrbit, PTypewriter, useMotionState } from '../src/components/passion/motion'

const stage = ref<HTMLElement>()
const { paused, reduced, running } = useMotionState(stage)
const items = [
  { id: 'chat', label: '对话', short: '聊', detail: '处理日常问题与内容创作。' },
  { id: 'code', label: '编程', short: '码', detail: '辅助理解、编写和检查代码。' },
  { id: 'image', label: '图像', short: '图', detail: '探索图像理解和创作。' },
  { id: 'data', label: '分析', short: '析', detail: '整理信息，发现数据线索。' }
] as const
const selected = ref<(typeof items)[number]['id']>('chat')
const current = computed(() => items.find(item => item.id === selected.value) ?? items[0])
const confirmation = ref(false)
function select(id: string) {
  const item = items.find(entry => entry.id === id)
  if (item) selected.value = item.id
}
</script>

<template>
  <section ref="stage" class="motion-lab" aria-labelledby="motion-lab-title">
    <div class="motion-lab-head">
      <div><span class="motion-lab-kicker">PASSION MOTION / 01</span><h2 id="motion-lab-title">连接灵感与可能</h2><p>一组关于连接、探索与回应的交互练习。</p></div>
      <button type="button" class="motion-toggle" :aria-pressed="paused" :disabled="reduced" @click="paused = !paused">{{ reduced ? '已减少动态效果' : paused ? '播放动效' : '暂停动效' }}</button>
    </div>
    <div class="motion-lab-scene">
      <PFlowPath class="motion-flow" :running="running" />
      <POrbit :items="items" :selected="selected" :running="running" label="探索能力" @select="select" />
      <div class="motion-note" aria-live="polite">
        <span class="motion-note-label">探索 / {{ current.label }}</span>
        <strong>{{ current.label }}</strong>
        <PTypewriter :key="current.id" :text="current.detail" :running="running" />
      </div>
    </div>
    <div class="motion-lab-footer">
      <span>{{ reduced ? '根据系统设置展示静态画面' : '选择节点，看看不同的可能' }}</span>
      <PMotionButton @click="confirmation = !confirmation">{{ confirmation ? '已收到' : '试试点击' }}</PMotionButton>
    </div>
  </section>
</template>

<style scoped>
.motion-lab { margin-bottom: 28px; padding: 24px; border: 1px solid var(--p-color-border-control); border-radius: 8px; background: var(--p-color-surface-raised); color: var(--p-color-text); }
.motion-lab-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 16px; }
.motion-lab-kicker { color: var(--p-color-brand); font: 600 11px/1.4 var(--p-font-mono); }
.motion-lab-head h2 { margin: 8px 0 4px; font-size: 22px; line-height: 1.35; }
.motion-lab-head p { margin: 0; color: var(--p-color-text-secondary); font-size: 13px; }
.motion-toggle { flex: none; min-height: 44px; padding: 0 12px; border: 1px solid var(--p-color-border-control); border-radius: 6px; background: var(--p-color-surface-raised); color: var(--p-color-text); font: inherit; cursor: pointer; }
.motion-toggle:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 3px; }
.motion-toggle:disabled { cursor: default; color: var(--p-color-text-secondary); }
.motion-lab-scene { position: relative; display: grid; grid-template-columns: minmax(0, 1fr) minmax(180px, .65fr); align-items: center; gap: 16px; min-height: 300px; overflow: hidden; }
.motion-flow { position: absolute; inset: 50% auto auto 3%; width: 94%; transform: translateY(-50%); opacity: .75; pointer-events: none; }
.motion-note { position: relative; display: grid; gap: 8px; padding: 18px; border: 1px solid var(--p-color-border-control); border-radius: 8px; background: var(--p-color-surface-raised); box-shadow: 0 8px 24px rgb(20 50 100 / 7%); }
.motion-note::before { content: ''; position: absolute; top: 28px; left: -7px; width: 12px; height: 12px; border-left: 1px solid var(--p-color-border-control); border-bottom: 1px solid var(--p-color-border-control); background: var(--p-color-surface-raised); transform: rotate(45deg); }
.motion-note-label { color: var(--p-color-brand); font-size: 11px; font-weight: 600; }
.motion-note strong { font-size: 18px; }
.motion-note > :last-child { color: var(--p-color-text-secondary); font-size: 13px; line-height: 1.6; }
.motion-lab-footer { display: flex; align-items: center; justify-content: space-between; gap: 12px; border-top: 1px solid var(--p-color-border-control); padding-top: 16px; color: var(--p-color-text-secondary); font-size: 13px; }
@media (max-width: 600px) {
  .motion-lab { padding: 16px; }
  .motion-lab-head { flex-wrap: wrap; }
  .motion-lab-head h2 { font-size: 20px; }
  .motion-lab-scene { grid-template-columns: 1fr; gap: 0; padding: 12px 0 20px; }
  .motion-lab-scene :deep(.p-orbit) { width: min(100%, 300px); }
  .motion-flow { top: 40%; }
  .motion-note { padding: 12px 14px; }
  .motion-note::before { top: -7px; left: 28px; transform: rotate(135deg); }
  .motion-lab-footer { flex-wrap: wrap; }
}
</style>
