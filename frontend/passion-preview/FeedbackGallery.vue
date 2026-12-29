<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import {
  PAvatar, PButton, PErrorState, PIcon, PIconButton, PIllustration, PSegmentedControl, PSkeleton, PSpinner,
  PToast, useToastQueue, type IllustrationScene
} from '../src/components/passion'
import MotionLab from './MotionLab.vue'

const scenes = [
  { scene: 'empty', name: '空列表', title: '还没有创建密钥', detail: '创建第一枚密钥后，即可调用模型。' },
  { scene: 'search', name: '无结果', title: '没有匹配的模型', detail: '试试其他关键词或清空筛选条件。' },
  { scene: 'offline', name: '连接中断', title: '无法连接到工作区', detail: '网络连接中断，请稍后重试。' },
  { scene: 'complete', name: '已完成', title: '工作区已就绪', detail: '成员信息和调用记录已同步。' },
  { scene: 'locked', name: '权限受限', title: '暂无访问权限', detail: '请联系工作区管理员开通权限。' },
  { scene: 'missing', name: '未找到', title: '找不到这个页面', detail: '链接可能已失效，或页面已被移除。' }
] as const satisfies readonly { scene: IllustrationScene; name: string; title: string; detail: string }[]
const active = ref<typeof scenes[number]>(scenes[0])
const mode = ref('states')
const modes = [{ value: 'states', label: '状态插画' }, { value: 'brand', label: '品牌插画' }]
const replay = ref(0)
const reduced = useMediaQuery('(prefers-reduced-motion: reduce)')
const retrying = ref(false)
const stage = ref<HTMLElement>()
const { visible, add, dismiss } = useToastQueue()
let timer: ReturnType<typeof setTimeout> | undefined
function choose(item: typeof scenes[number]) {
  clearTimeout(timer)
  retrying.value = false
  active.value = item
  replay.value++
}
function notify() {
  add({ id: 'export', tone: 'success', message: '调用记录已导出', dismissLabel: '关闭通知' })
}
function retry() {
  if (retrying.value) return
  retrying.value = true
  timer = setTimeout(() => {
    const restore = document.activeElement === document.body || stage.value?.contains(document.activeElement)
    choose(scenes[3])
    add({ id: 'connection', tone: 'success', message: '工作区连接已恢复', dismissLabel: '关闭通知' })
    if (restore) nextTick(() => stage.value?.focus({ preventScroll: true }))
  }, 800)
}
onBeforeUnmount(() => clearTimeout(timer))
</script>

<template>
  <MotionLab />
  <div class="art-tools">
    <PSegmentedControl v-model="mode" :options="modes" label="图库" :disabled="retrying" />
    <span class="version">{{ reduced ? '静态' : mode === 'states' ? '320 ms' : '640 ms' }}</span>
    <PIconButton label="重播动画" icon="refresh" :disabled="reduced || retrying" @click="replay++" />
  </div>
  <section ref="stage" class="art-stage" tabindex="-1" aria-label="场景预览">
    <PIllustration v-if="mode === 'brand'" :key="replay" size="large" scene="workspace" label="PassionAPI 网关连接两个服务端点" />
    <PErrorState v-else-if="active.scene === 'offline'" :key="replay" :title="active.title" :message="active.detail"
      illustration="offline" retryable retry-label="重新连接" :retrying="retrying" @retry="retry" />
    <div v-else class="art-result" role="status">
      <PIllustration :key="replay" size="large" :scene="active.scene" />
      <strong>{{ active.title }}</strong>
      <p>{{ active.detail }}</p>
    </div>
  </section>
  <div v-if="mode === 'states'" class="scene-list" role="group" aria-label="插画场景">
    <button v-for="item in scenes" :key="item.scene"
      type="button" :aria-pressed="active.scene === item.scene" @click="choose(item)">
      <PIllustration size="small" :scene="item.scene" />{{ item.name }}
    </button>
  </div>
  <section class="motion-samples">
    <div>
      <h2>加载中</h2>
      <div class="sample-row" aria-busy="true">
        <PSkeleton shape="circle" width="40px" animated />
        <PSkeleton :lines="2" width="52%" height="12px" animated />
        <span class="p-visually-hidden">正在读取成员信息</span>
        <PSpinner label="正在读取成员信息" />
      </div>
    </div>
    <div>
      <h2>成员信息</h2>
      <div class="sample-row">
        <PAvatar name="林舟" :size="20" fallback-style="pattern" />
        <PAvatar name="林舟" :size="40" />
        <div><strong>林舟</strong><p class="p-help">工作区管理员</p></div>
      </div>
    </div>
    <div>
      <h2>操作反馈</h2>
      <div class="sample-row">
        <PButton @click="notify"><template #leading><PIcon name="checkCircle" /></template>发送成功通知</PButton>
      </div>
    </div>
  </section>
  <div class="sample-toasts">
    <PToast v-for="toast in visible" :key="toast.id" v-bind="toast" @dismiss="dismiss" />
  </div>
</template>
