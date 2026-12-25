<template>
  <section ref="root" class="account-protocol-rules" :aria-labelledby="`${editorId}-title`" :aria-describedby="`${editorId}-hint`">
    <header class="account-protocol-heading">
      <h3 :id="`${editorId}-title`">{{ t('admin.accounts.opencodeGo.protocolRules.title') }}</h3>
      <PButton variant="ghost" data-testid="opencode-go-protocol-restore" @click="restoreDefaults">
        {{ t('admin.accounts.opencodeGo.protocolRules.restoreDefaults') }}
      </PButton>
    </header>
    <p :id="`${editorId}-hint`" class="p-help account-protocol-hint">{{ t('admin.accounts.opencodeGo.protocolRules.hint') }}</p>
    <div v-if="rows.length > 0" class="account-protocol-list">
      <fieldset v-for="(row, index) in rows" :key="getRowKey(row)" class="account-protocol-row" :data-testid="`opencode-go-protocol-rule-${index}`">
        <legend>{{ t('admin.accounts.opencodeGo.protocolRules.rule', { number: index + 1 }) }}</legend>
        <div class="account-protocol-fields">
          <PFormField :label="t('admin.accounts.opencodeGo.protocolRules.pattern')" v-slot="field">
            <PInput v-model="row.pattern" :id="field.controlId" type="text" class="account-protocol-pattern"
              :placeholder="t('admin.accounts.opencodeGo.protocolRules.patternPlaceholder')"
              data-protocol-pattern :data-testid="`opencode-go-protocol-pattern-${index}`" />
          </PFormField>
          <PFormField :label="t('admin.accounts.opencodeGo.protocolRules.primaryProtocol')" v-slot="field">
            <PSelect :id="field.controlId" :model-value="row.protocol" :options="protocolChoices"
              :label="t('admin.accounts.opencodeGo.protocolRules.primaryProtocol')"
              :data-testid="`opencode-go-protocol-select-${index}`"
              @update:model-value="value => value && setPrimaryProtocol(row, value)" />
          </PFormField>
          <PIconButton icon="trash" :label="`${t('admin.accounts.opencodeGo.protocolRules.remove')} ${index + 1}`"
            class="account-protocol-remove" :data-testid="`opencode-go-protocol-remove-${index}`" @click="removeRow(index)" />
        </div>
        <fieldset v-if="protocolOptions.length > 1" class="account-protocol-extras" :aria-describedby="`${editorId}-${getRowKey(row)}-help`">
          <legend>{{ t('admin.accounts.opencodeGo.protocolRules.alsoSupports') }}</legend>
          <div class="account-protocol-checks">
            <PCheckbox
              v-for="option in protocolOptions.filter(item => item.value !== row.protocol)"
              :key="option.value" :model-value="hasExtraProtocol(row, option.value)"
              :label="t(`admin.accounts.cnProviders.apiProtocol.${option.labelKey}`)"
              :data-testid="`opencode-go-protocol-extra-${index}-${option.value}`"
              @update:model-value="toggleExtraProtocol(row, option.value)" />
          </div>
          <p :id="`${editorId}-${getRowKey(row)}-help`" class="p-help">{{ t('admin.accounts.opencodeGo.protocolRules.alsoSupportsHint') }}</p>
        </fieldset>
      </fieldset>
    </div>
    <div class="account-protocol-fallback" data-testid="opencode-go-protocol-fallback">
      <code>*</code>
      <span>{{ t(`admin.accounts.opencodeGo.protocolRules.${hasModelCatalog ? 'catalogFallback' : 'fallback'}`) }}</span>
    </div>
    <PButton data-testid="opencode-go-protocol-add-rule" @click="addRow">
      <PIcon name="plus" />
      {{ t('admin.accounts.opencodeGo.protocolRules.add') }}
    </PButton>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { PButton, PCheckbox, PFormField, PIcon, PIconButton, PInput, PSelect } from '@/components/passion'
import { createStableObjectKeyResolver } from '@/utils/stableObjectKey'
import {
  cloneOpenCodeGoProtocolRules,
  defaultProviderProtocolRules,
  providerHasModelCatalog,
  providerNativeProtocols,
  type CnNativeApiProtocol,
  type OpenCodeGoProtocolRule
} from '@/components/account/credentialsBuilder'

// 按模型分流的供应商（OpenCode 与后端新登记的聚合平台）的分流规则编辑器；
// 默认规则与可选协议来自平台清单中该供应商 / 接入模式的 profile。
const props = withDefaults(defineProps<{
  rows: OpenCodeGoProtocolRule[]
  platform?: string
  plan?: string
}>(), {
  platform: 'opencode_go',
  plan: 'go'
})

const emit = defineEmits<{
  (e: 'update:rows', rows: OpenCodeGoProtocolRule[]): void
}>()

const { t } = useI18n()
const root = ref<HTMLElement>()
const editorId = useId()
const getRowKey = createStableObjectKeyResolver<OpenCodeGoProtocolRule>('opencode-go-protocol-rule')

const focusPattern = (index: number) => {
  const pattern = root.value?.querySelectorAll<HTMLInputElement>('[data-protocol-pattern]')[index]
  const add = root.value?.querySelector<HTMLButtonElement>('[data-testid="opencode-go-protocol-add-rule"]')
  const target = pattern ?? add
  target?.focus()
}

const addRow = async () => {
  const index = props.rows.length
  emit('update:rows', [...props.rows, { pattern: '', protocol: 'chat_completions' }])
  await nextTick()
  focusPattern(index)
}

const removeRow = async (index: number) => {
  const rows = props.rows.filter((_, i) => i !== index)
  emit('update:rows', rows)
  await nextTick()
  focusPattern(Math.min(index, rows.length - 1))
}

const PROTOCOL_ORDER: Array<{ value: CnNativeApiProtocol; labelKey: string }> = [
  { value: 'chat_completions', labelKey: 'chatCompletions' },
  { value: 'responses', labelKey: 'responses' },
  { value: 'anthropic', labelKey: 'anthropic' }
]

// 仅列出该接入模式提供原生端点的协议；已有规则使用的协议保留，避免编辑时丢值。
const protocolOptions = computed(() => {
  const supported = new Set<CnNativeApiProtocol>(providerNativeProtocols(props.platform, props.plan))
  for (const row of props.rows) {
    supported.add(row.protocol)
    for (const protocol of row.extraProtocols ?? []) supported.add(protocol)
  }
  const options = PROTOCOL_ORDER.filter(option => supported.has(option.value))
  return options.length > 0 ? options : PROTOCOL_ORDER
})
const protocolChoices = computed(() => protocolOptions.value.map(option => ({
  value: option.value, label: t(`admin.accounts.cnProviders.apiProtocol.${option.labelKey}`)
})))

const hasModelCatalog = computed(() => providerHasModelCatalog(props.platform))

// 规则的协议集合：首选协议 + 也支持的协议；入站协议在集合中时同协议直通。
const hasExtraProtocol = (row: OpenCodeGoProtocolRule, protocol: CnNativeApiProtocol) =>
  row.extraProtocols?.includes(protocol) ?? false

const setExtraProtocols = (row: OpenCodeGoProtocolRule, extra: CnNativeApiProtocol[]) => {
  if (extra.length > 0) row.extraProtocols = extra
  else delete row.extraProtocols
}

const toggleExtraProtocol = (row: OpenCodeGoProtocolRule, protocol: CnNativeApiProtocol) => {
  const extra = row.extraProtocols ?? []
  setExtraProtocols(
    row,
    extra.includes(protocol)
      ? extra.filter(item => item !== protocol)
      : PROTOCOL_ORDER.map(option => option.value).filter(value => value === protocol || extra.includes(value))
  )
}

// 切换首选协议：新协议原本就在“也支持”中时只调换顺序（原首选转入“也支持”），
// 否则替换原首选协议。
const setPrimaryProtocol = (row: OpenCodeGoProtocolRule, protocol: CnNativeApiProtocol) => {
  const previous = row.protocol
  if (protocol === previous) return
  const extra = row.extraProtocols ?? []
  row.protocol = protocol
  if (!extra.includes(protocol)) return
  const set = new Set<CnNativeApiProtocol>([...extra.filter(item => item !== protocol), previous])
  setExtraProtocols(row, PROTOCOL_ORDER.map(option => option.value).filter(value => set.has(value)))
}

const restoreDefaults = () => {
  emit('update:rows', cloneOpenCodeGoProtocolRules(defaultProviderProtocolRules(props.platform, props.plan)))
}
</script>

<style scoped>
.account-protocol-rules { min-width: 0; }
.account-protocol-heading { display: flex; align-items: center; justify-content: space-between; gap: var(--p-space-8); }
.account-protocol-heading h3 { min-width: 0; color: var(--p-color-text); font: var(--p-type-label); font-weight: 600; overflow-wrap: anywhere; }
.account-protocol-heading :deep(.p-button) { flex: none; }
.account-protocol-hint { margin-block: var(--p-space-8) var(--p-space-16); }
.account-protocol-list { display: grid; gap: var(--p-space-16); }
.account-protocol-row, .account-protocol-extras { min-width: 0; margin: 0; padding: 0; border: 0; }
.account-protocol-row { padding-block-end: var(--p-space-16); border-block-end: 1px solid var(--p-color-border-subtle); }
.account-protocol-row > legend, .account-protocol-extras > legend { max-width: 100%; margin-block-end: var(--p-space-8); padding: 0; color: var(--p-color-text-secondary); font: var(--p-type-caption); overflow-wrap: anywhere; }
.account-protocol-fields { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 196px) 44px; align-items: end; gap: var(--p-space-8); }
.account-protocol-fields > * { min-width: 0; }
.account-protocol-fields :deep(input.account-protocol-pattern) { font-family: var(--p-font-mono); }
.account-protocol-remove { width: 44px; height: 44px; }
.account-protocol-extras { margin-block-start: var(--p-space-12); }
.account-protocol-extras > legend { margin-block-end: 0; }
.account-protocol-checks { display: flex; flex-wrap: wrap; gap: 0 var(--p-space-16); }
.account-protocol-checks :deep(.p-check) { min-height: 44px; }
.account-protocol-fallback { display: flex; align-items: baseline; gap: var(--p-space-12); margin-block: var(--p-space-16); color: var(--p-color-text-secondary); font: var(--p-type-caption); overflow-wrap: anywhere; }
.account-protocol-fallback code { flex: none; font-family: var(--p-font-mono); }
@media (max-width: 639px) {
  .account-protocol-fields { grid-template-columns: minmax(0, 1fr) 44px; }
  .account-protocol-fields > .p-field:first-child { grid-column: 1 / -1; }
}
</style>
