<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import {
  PAppShell, PBadge, PButton, PCheckbox, PCodeBlock, PCombobox, PConfirmDialog, PDataTable, PDescriptionList, PDialog, PEmptyState, PFormField, PIcon, PIconButton,
  PInlineAlert, PInput, PListToolbar, PNumberInput, PPagination, PPageHeader, PProgress, PRadioGroup, PRecordCard, PSegmentedControl, PTooltip,
  PSearchInput, PSelect, PSettingsSection, PMetricCard, PStat, PStatusBadge, PSwitch, PTextarea,
  PTabs, PThemePicker, themeColors, usePassionTheme, type Tone
} from '../src/components/passion'
import * as library from '../src/components/passion'
import { PDateRangePicker, type DateRange } from '../src/components/passion'
import tokens from '../../docs/design/tokens.json'
import catalog from '../../docs/design/catalog.json'
import contracts from '../../docs/design/components.md?raw'
import TrafficTrend from './TrafficTrend.vue'
import FeedbackGallery from './FeedbackGallery.vue'

const pages = [
  { title: '调用概览', icon: 'chart', group: '工作区样板' },
  { title: '渠道列表', icon: 'server', group: '工作区样板' },
  { title: '表单与反馈', icon: 'cog', group: '设计系统' },
  { title: '颜色与排版', icon: 'grid', group: '设计系统' },
  { title: '插画与动效', icon: 'sparkles', group: '设计系统' },
  { title: '组件目录', icon: 'cube', group: '设计系统' }
] as const
const index = ref(location.hash === '#motion' ? 4 : 0)
const page = computed(() => pages[index.value])
const { mode: theme, palette: selectedPalette } = usePassionTheme()
const paletteOptions = [{ value: 'blue', label: '蓝色' }, { value: 'teal', label: '青绿' }, { value: 'coral', label: '珊瑚' }, { value: 'graphite', label: '石墨' }] as const
const hours = ref(24)
const sampleRange = ref<DateRange | null>({ start: '2026-12-12', end: '2026-12-18' })
const tabExample = ref('general')
const codeCopyState = ref('')
const numberExample = ref<number | null>(1.2)
const numberError = ref('')
const cacheExample = ref<string | null>(null)
const cacheChoices = [
  { value: '', label: '沿用上游', description: '保留供应商默认时长' },
  { value: '5m', label: '5 分钟' },
  { value: '1h', label: '1 小时' },
  { value: 'disabled', label: '未启用的时长', disabled: true, description: '当前账号未提供' },
]
const numberErrors = { syntax: '请输入有效数值', range: '数值需在 0 到 10 之间', precision: '最多保留两位小数' }
const sampleCode = '{\n  "model": "demo-model",\n  "message": "Literal <script> text",\n  "output_tokens": 0\n}\n'
const tabItems = [{ value: 'general', label: '基本设置', count: 0 }, { value: 'notifications', label: '通知与偏好设置' }, { value: 'disabled', label: '已停用', disabled: true }, { value: 'access', label: '团队访问和权限设置' }]
const ranges = [{ value: 12, label: '近 12 小时' }, { value: 24, label: '近 24 小时' }]
const values = computed(() => [624, 597, 311, 358, 264, 333, 349, 625, 611, 862, 917, 743, 823, 1123, 925, 1072, 954, 1260, 1532, 1218, 1180, 1410, 1186, 1489].slice(-hours.value))
const labels = computed(() => values.value.map((_, i) => `${String(i + 24 - hours.value).padStart(2, '0')}:00`))
const total = computed(() => values.value.reduce((sum, n) => sum + n, 0))
const rows = [
  { name: 'Gemini · Atlas', model: 'gemini-3.1-pro-preview', status: '正常', tone: 'success', share: .42, balance: '$ 2,174.80', latency: '612 ms' },
  { name: 'Claude · Orbit', model: 'claude-sonnet-4-5', status: '正常', tone: 'success', share: .29, balance: '$ 968.24', latency: '883 ms' },
  { name: 'OpenAI · Nova', model: 'gpt-4.1-mini', status: '限流', tone: 'warning', share: .18, balance: '$ 73.16', latency: '1.42 s' },
  { name: 'Gemini · Relay', model: 'partner/gemini-3.1-flash-lite-preview-extended', status: '正常', tone: 'success', share: .11, balance: '-', latency: '541 ms' },
  { name: 'Claude · Quartz', model: 'claude-opus-4-5', status: '停用', tone: 'neutral', share: 0, balance: '$ 0.00', latency: '-' }
] as const
const search = ref('')
const modelQuery = ref('')
const modelId = ref<number | null>(null)
const modelOptions = rows.map((row, value) => ({ value, label: row.model, disabled: row.tone === 'neutral' }))
const filters = ref(false)
const status = ref<string | null>('全部状态')
const states = ['全部状态', '正常', '限流', '停用'].map(label => ({ label, value: label }))
const filtered = computed(() => rows.filter(row => (status.value === '全部状态' || status.value === row.status)
  && `${row.name} ${row.model}`.toLowerCase().includes(search.value.trim().toLowerCase())))
const currentPage = ref(1)
const pageSize = ref(3)
watch([search, status, pageSize], () => { currentPage.value = 1 })
const records = computed(() => index.value === 0 ? rows.slice(0, 3)
  : filtered.value.slice((currentPage.value - 1) * pageSize.value, currentPage.value * pageSize.value))
const recordColumns = [
  { key: 'name', label: '渠道 / 模型', mobileRole: 'identity' },
  { key: 'status', label: '状态', mobileRole: 'status' },
  { key: 'requests', label: '请求次数', mobileRole: 'summary', formatter: (row: typeof rows[number]) => Math.round(total.value * row.share).toLocaleString() },
  { key: 'balance', label: '上游余额', mobileRole: 'summary' },
  { key: 'model', label: '模型', mobileRole: 'detail' },
  { key: 'latency', label: '首字延迟', mobileRole: 'detail' },
  { key: 'actions', label: '操作', mobileRole: 'actions' }
] as const
const current = ref<typeof rows[number]>()
const confirmOpen = ref(false)
const form = ref({ name: '研发工作区', notes: '', group: '标准', notify: true, reports: false })
const saved = ref({ ...form.value })
const invalid = ref(false)
const submitted = ref(false)
const dirty = computed(() => JSON.stringify(saved.value) !== JSON.stringify(form.value))
const colors = computed(() => themeColors(selectedPalette.value, theme.value))
const palette = ['primary', 'brand', 'surface', 'canvas', 'text', 'textSecondary', 'success', 'warning', 'danger', 'info', 'borderControl', 'focus'] as const
const tones: Tone[] = ['neutral', 'brand', 'success', 'warning', 'danger', 'info']
const entries = catalog.components.map(item => item.name).filter(name => name in library)
const query = ref('')
const sections: Record<string, string> = { controls: '控件', feedback: '反馈', layout: '布局', data: '数据', overlays: '浮层' }
const descriptions = new Map(contracts.split('\n').flatMap(line => {
  const match = line.match(/^\| `(P\w+)` \| (.+?) \| (.+?) \|$/)
  return match ? [[match[1], { api: match[2].replace(/`/g, ''), purpose: match[3].replace(/`/g, '') }] as const] : []
}))
const matches = computed(() => catalog.components.filter(c =>
  [c.name, sections[c.layer], descriptions.get(c.name)?.purpose].some(item => item?.toLowerCase().includes(query.value.trim().toLowerCase()))))
function navigate(value: number, close?: () => void) {
  close?.()
  index.value = value
  nextTick(() => {
    window.scrollTo(0, 0)
    const heading = document.querySelector('h1')
    if (heading) { heading.tabIndex = -1; heading.focus({ preventScroll: true }) }
  })
}
function save() {
  invalid.value = !form.value.name.trim()
  if (invalid.value) return document.getElementById('workspace-name')?.focus()
  saved.value = { ...form.value }
  submitted.value = true
}
function confirmDemo() {
  form.value.notes = ''
  submitted.value = true
  confirmOpen.value = false
}
</script>

<template>
  <div class="passion-ui" :data-theme="theme" :data-palette="selectedPalette">
    <PAppShell navigation-label="导航" close-label="关闭导航">
      <template #navigation="{ close }">
        <div class="wordmark"><span aria-hidden="true">P</span>PassionAPI</div>
        <template v-for="(item, position) in pages" :key="item.title">
          <div v-if="pages[position - 1]?.group !== item.group" class="nav-title">{{ item.group }}</div>
          <button type="button" class="nav-item" :aria-current="index === position ? 'page' : undefined" @click="navigate(position, close)">
            <PIcon :name="item.icon" />{{ item.title }}
          </button>
        </template>
        <div class="nav-appearance"><PThemePicker v-model="selectedPalette" :mode="theme" label="主题色" :options="paletteOptions" /></div>
      </template>
      <template #header>
        <strong>Passion UI</strong><span class="version">v{{ tokens.specVersion }}</span>
        <PBadge v-if="index < 3">示例数据</PBadge>
        <PTooltip :content="theme === 'light' ? '切换深色' : '切换浅色'" placement="bottom-end">
          <template #trigger><PIconButton class="theme-action" :icon="theme === 'light' ? 'moon' : 'sun'" :label="theme === 'light' ? '切换深色' : '切换浅色'" :tooltip="false" @click="theme = theme === 'light' ? 'dark' : 'light'" /></template>
        </PTooltip>
      </template>
      <PPageHeader :title="page.title">
        <template v-if="index < 2" #actions><PSegmentedControl v-model="hours" :options="ranges" label="统计范围" /></template>
      </PPageHeader>
      <template v-if="index === 0">
        <section class="metrics">
          <PMetricCard icon="chartBar"><PStat label="请求总量" :value="total.toLocaleString()" /></PMetricCard>
          <PMetricCard icon="checkCircle"><PStat label="成功率" :value="hours === 24 ? '99.86' : '99.93'" unit="%" /></PMetricCard>
          <PMetricCard icon="clock"><PStat label="首字延迟 P50" :value="hours === 24 ? 638 : 591" unit="ms" /></PMetricCard>
          <PMetricCard icon="coins"><PStat label="余额消耗" :value="hours === 24 ? 184.52 : 123.06" animated :format-value="n => '$ ' + n.toFixed(2)" /></PMetricCard>
        </section>
        <TrafficTrend :theme="theme" :palette="selectedPalette" :values="values" :labels="labels" />
        <div class="section-title">
          <h2>请求量前三渠道</h2>
          <PButton variant="ghost" @click="navigate(1)">全部渠道<PIcon name="arrowRight" size="small" /></PButton>
        </div>
      </template>
      <PListToolbar v-if="index === 1" v-model:filters-open="filters" filter-label="筛选" :active-filters="Number(status !== '全部状态')">
        <template #search><PSearchInput v-model="search" label="搜索渠道" clear-label="清空搜索" placeholder="搜索渠道或模型" /></template>
        <template #actions><PButton v-if="search || status !== '全部状态'" variant="ghost" @click="search = ''; status = '全部状态'">清空条件</PButton></template>
        <template #filters><PSelect v-model="status" label="运行状态" :options="states" /></template>
      </PListToolbar>
      <template v-if="index < 2">
        <PEmptyState v-if="!records.length" illustration="search" title="没有符合条件的渠道" />
        <PDataTable :rows="records" :columns="recordColumns" row-key="name" caption="渠道调用统计" :desktop-from="1024" empty-label="没有符合条件的渠道">
          <template #cell-name="{ row }"><strong>{{ row.name }}</strong></template>
          <template #cell-status="{ row }"><PStatusBadge :tone="row.tone" :label="row.status" /></template>
          <template #row-actions="{ row }"><PIconButton :label="`查看 ${row.name}`" icon="chevronRight" @click="current = row" /></template>
          <template #mobile-row="{ row }">
            <PRecordCard>
              <template #identity><strong>{{ row.name }}</strong></template>
              <template #status><PStatusBadge :tone="row.tone" :label="row.status" /></template>
              <template #summary>
                <div><div class="p-help">请求次数</div>{{ Math.round(total * row.share).toLocaleString() }}</div>
                <div><div class="p-help">上游余额</div>{{ row.balance }}</div>
              </template>
              <template #actions><span class="model-id">{{ row.model }}</span><PIconButton :label="`查看 ${row.name}`" icon="chevronRight" @click="current = row" /></template>
            </PRecordCard>
          </template>
        </PDataTable>
        <PPagination v-if="index === 1 && filtered.length" v-model:page="currentPage" v-model:page-size="pageSize"
          :total="filtered.length" :page-size-options="[3, 5]" label="渠道分页" previous-label="上一页" next-label="下一页" size-label="每页" />
      </template>
      <form v-else-if="index === 2" novalidate @submit.prevent="save">
        <PSettingsSection layout="panel" title="工作区" description="仅在本次预览中保留。" :dirty="dirty">
          <PFormField id="workspace-name" v-slot="field" label="名称" required :error="invalid ? '请输入工作区名称' : ''">
            <PInput :id="field.controlId" v-model="form.name" required :aria-invalid="field.invalid" :aria-describedby="field.describedBy" @input="invalid = false" />
          </PFormField>
          <PFormField v-slot="field" label="分组">
            <PSelect :id="field.controlId" v-model="form.group" label="分组" :options="[{value:'标准', label:'标准'}, {value:'按次', label:'按次'}, {value:'内部', label:'内部', disabled:true}]" />
          </PFormField>
          <PFormField v-slot="field" label="备注"><PTextarea :id="field.controlId" v-model="form.notes" placeholder="项目说明" /></PFormField>
          <div class="p-actions"><PSwitch v-model="form.notify" label="用量提醒" /><PCheckbox v-model="form.reports" label="订阅周报" /></div>
          <div class="p-actions">用量提醒<PSwitch v-model="form.notify" hide-label label="用量提醒（紧凑）" /></div>
          <PInlineAlert v-if="submitted && !dirty" tone="success">示例设置已保存</PInlineAlert>
          <template #actions><PButton type="submit" variant="primary">保存设置</PButton><PButton :disabled="!dirty" @click="form = { ...saved }; invalid = false; submitted = false">还原</PButton></template>
        </PSettingsSection>
        <PSettingsSection title="状态">
          <div class="p-actions"><PBadge v-for="tone in tones" :key="tone" :tone="tone">{{ tone }}</PBadge></div>
          <div class="p-actions"><PButton loading>保存中</PButton><PButton disabled>不可用</PButton><PButton variant="danger" @click="confirmOpen = true">清空备注</PButton></div>
          <PProgress label="任务完成度" :value="68" />
        </PSettingsSection>
        <PSettingsSection title="缓存时长" data-test="radio-settings">
          <PRadioGroup v-model="cacheExample" label="默认缓存时长" :options="cacheChoices" orientation="horizontal" help="客户明确传入的时长优先" />
          <PRadioGroup :model-value="'5m'" label="已保存时长" :options="cacheChoices" readonly />
          <PRadioGroup :model-value="'1h'" label="禁用时长" :options="cacheChoices" disabled />
        </PSettingsSection>
        <PSettingsSection title="模型目录">
          <PFormField v-slot="field" label="查找模型">
            <PCombobox :id="field.controlId" v-model="modelId" v-model:query="modelQuery" label="查找模型"
              :options="modelOptions" placeholder="搜索模型名称" empty-label="没有匹配模型" loading-label="正在查询" />
          </PFormField>
        </PSettingsSection>
        <PSettingsSection title="日期范围">
          <PDateRangePicker v-model="sampleRange" label="记录时间" locale="zh-CN" timezone="Asia/Shanghai"
            :presets="[{ key: 'week', label: '样例周', value: { start: '2026-12-12', end: '2026-12-18' } }]"
            start-label="开始日期" end-label="结束日期" previous-label="上个月" next-label="下个月" calendar-label="日历"
            invalid-label="请检查日期范围" apply-label="应用" cancel-label="取消" clear-label="清空" />
        </PSettingsSection>
        <PSettingsSection title="数值设置" data-test="number-settings">
          <PNumberInput v-model="numberExample" label="数值倍率" :min="0" :max="10" :step="0.1" :precision="2"
            controls increment-label="增加倍率" decrement-label="减少倍率" :error="numberError"
            @update:model-value="numberError = ''" @change="numberError = ''" @invalid="numberError = numberErrors[$event.reason]">
            <template #suffix><span aria-hidden="true">×</span></template>
          </PNumberInput>
          <p data-test="number-value">当前数值 {{ numberExample === null ? '未设置' : numberExample }}</p>
          <PNumberInput :model-value="0" label="只读数值" readonly />
          <PNumberInput :model-value="2.5" label="禁用数值" disabled />
        </PSettingsSection>
        <PSettingsSection title="操作提示">
          <div class="tooltip-examples" data-test="tooltip-examples">
            <library.PMenu label="更多操作" :items="[{ key: 'delete', label: '清空备注', tone: 'danger', icon: 'trash' }]" @select="confirmOpen = true">
              <template #trigger="menu"><PIconButton v-bind="menu.triggerProps" icon="more" label="更多操作" /></template>
            </library.PMenu>
            <PTooltip content="刷新保留当前筛选条件">
              <template #trigger><PIconButton icon="refresh" label="刷新预览" :tooltip="false" /></template>
            </PTooltip>
            <PTooltip content="查看当前所选记录的完整信息，保留原有查询与筛选条件。" placement="right-start">
              <template #trigger><PIconButton icon="infoCircle" label="查看说明" :tooltip="false" /></template>
            </PTooltip>
          </div>
        </PSettingsSection>
        <PSettingsSection title="页签与草稿">
          <PTabs v-model="tabExample" :items="tabItems" label="设置分类" data-test="tabs-preview">
            <template #panel="tab">
              <label class="p-field">{{ tab.value }}<span class="p-input"><input :aria-label="`${tab.value}备注`" /></span></label>
            </template>
          </PTabs>
        </PSettingsSection>
        <PSettingsSection title="代码与响应">
          <PCodeBlock :code="sampleCode" label="合成响应" language="json" copy-label="复制响应" line-numbers :max-height="240"
            @copied="codeCopyState = '已复制'" @error="codeCopyState = '复制失败'" />
          <p v-if="codeCopyState" role="status">{{ codeCopyState }}</p>
        </PSettingsSection>
      </form>
      <template v-else-if="index === 3">
        <PSettingsSection title="语义色"><div class="swatches"><div v-for="key in palette" :key="key"><div :style="{background: colors[key]}" />{{ key }}<code>{{ colors[key] }}</code></div></div></PSettingsSection>
        <PSettingsSection title="文字层级"><template v-for="(item, key) in tokens.type" :key="key"><div v-if="typeof item === 'object'" :style="{font: `var(--p-type-${key === 'bodyLarge' ? 'body-large' : key})`}">{{ key }} · 请求量 {{ item.fontSize }}/{{ item.lineHeight }}</div></template></PSettingsSection>
      </template>
      <FeedbackGallery v-else-if="index === 4" />
      <template v-else>
        <PSearchInput v-model="query" label="搜索组件" clear-label="清空搜索" placeholder="搜索组件" />
        <div class="section-title"><h2>公共组件</h2><span>{{ entries.length }} / {{ catalog.components.length }} 已实现预览</span></div>
        <details v-for="entry in matches" :key="entry.name" class="catalog-row">
          <summary>
            <PIcon name="chevronRight" size="small" /><code>{{ entry.name }}</code><span>{{ sections[entry.layer] }}</span>
            <PStatusBadge :label="entries.includes(entry.name) ? '预览' : '规划'" :tone="entries.includes(entry.name) ? 'brand' : 'neutral'" />
          </summary>
          <dl class="detail">
            <dt>用途</dt><dd>{{ descriptions.get(entry.name)?.purpose }}</dd>
            <dt>目标接口</dt><dd>{{ descriptions.get(entry.name)?.api }}</dd>
            <template v-if="entries.includes(entry.name)"><dt>预览源码</dt><dd><code>components/passion/{{ entry.layer }}/{{ entry.name }}.vue</code></dd></template>
          </dl>
          <PDescriptionList
            v-if="entry.name === 'PDescriptionList'"
            class="catalog-description-example"
            :columns="2"
            :items="[
              { key: 'workspace', label: '工作区', value: 'PassionAPI' },
              { key: 'requests', label: '本期请求', value: 0 },
              { key: 'client-id', label: '客户端 ID', value: 'demo-client-a19f', span: 2 },
              { key: 'last-used', label: '上次使用', value: null }
            ]"
          />
        </details>
        <PEmptyState v-if="!matches.length" title="未找到组件" illustration="search" />
      </template>
      <template #overlays>
        <PDialog :open="!!current" :title="current?.name ?? ''" close-label="关闭" @update:open="current = undefined">
          <dl v-if="current" class="detail">
            <dt>模型</dt><dd class="model-id">{{ current.model }}</dd>
            <dt>状态</dt><dd><PStatusBadge :tone="current.tone" :label="current.status" /></dd>
            <dt>首字延迟</dt><dd>{{ current.latency }}</dd><dt>上游余额</dt><dd>{{ current.balance }}</dd>
          </dl>
          <template #footer><PButton variant="primary" @click="current = undefined">完成</PButton></template>
        </PDialog>
        <PConfirmDialog :open="confirmOpen" title="清空备注" message="这会清除当前工作区的示例备注。" confirm-label="清空备注" cancel-label="取消" close-label="关闭确认" tone="danger"
          @update:open="confirmOpen = $event" @confirm="confirmDemo" @cancel="confirmOpen = false">
          <template #details><p>工作区：研发工作区</p></template>
        </PConfirmDialog>
      </template>
    </PAppShell>
  </div>
</template>
