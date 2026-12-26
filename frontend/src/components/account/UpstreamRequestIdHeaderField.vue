<script setup lang="ts">
import { computed, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { PFormField, PIcon, PInput } from '@/components/passion'

const props = defineProps<{
  platform?: string
  type?: string
}>()
const model = defineModel<string>({ default: '' })
const { t } = useI18n()
const id = `upstream-request-id-${useId()}`

interface HeaderExample {
  label: string
  header: string
  note?: string
}

// 各平台官方 API 在响应头中声明请求标识的头名。
const OFFICIAL_REQUEST_ID_HEADERS: Record<string, { platform: string; header: string }> = {
  openai: { platform: 'OpenAI', header: 'x-request-id' },
  anthropic: { platform: 'Anthropic', header: 'request-id' },
  gemini: { platform: 'Gemini', header: 'x-goog-request-id' },
  antigravity: { platform: 'Antigravity', header: 'x-goog-request-id' },
  grok: { platform: 'Grok', header: 'xai-request-id' }
}

// 只有 API Key 接入可能指向第三方中继；OAuth / Bedrock / Service Account 都直连官方。
const examples = computed<HeaderExample[]>(() => {
  const items: HeaderExample[] = []
  if (props.type === 'apikey') {
    items.push({
      label: 'sub2api',
      header: 'X-Client-Request-ID',
      note: t('admin.accounts.upstreamRequestIdHeaderHelp.sub2apiNote')
    })
    items.push({ label: 'new-api / one-api', header: 'X-Oneapi-Request-Id' })
  }
  const official = props.platform ? OFFICIAL_REQUEST_ID_HEADERS[props.platform] : undefined
  if (official) {
    items.push({
      label: t('admin.accounts.upstreamRequestIdHeaderHelp.official', { platform: official.platform }),
      header: official.header
    })
  }
  return items
})
</script>

<template>
  <div class="request-id-field">
    <PFormField v-slot="field" :id="id" :label="t('admin.accounts.upstreamRequestIdHeader')"
      :help="t('admin.accounts.upstreamRequestIdHeaderHelp.intro')">
      <PInput :id="field.controlId" v-model="model" :aria-describedby="field.describedBy"
        data-testid="upstream-request-id-header" type="text"
        :placeholder="t('admin.accounts.upstreamRequestIdHeaderPlaceholder')" />
    </PFormField>
    <details v-if="examples.length" class="request-id-examples">
      <summary>{{ t('admin.accounts.upstreamRequestIdHeaderHelp.examplesTitle') }}<PIcon name="chevronDown" size="small" /></summary>
      <dl>
        <div v-for="item in examples" :key="item.label">
          <dt>{{ item.label }}</dt>
          <dd><code>{{ item.header }}</code><p v-if="item.note">{{ item.note }}</p></dd>
        </div>
      </dl>
    </details>
  </div>
</template>

<style scoped>
.request-id-field { min-width: 0; }
summary { display: flex; align-items: center; gap: var(--p-space-8); width: fit-content; max-width: 100%; min-height: var(--p-size-touch-target); list-style: none; cursor: pointer; font: var(--p-type-label); color: var(--p-color-text-secondary); }
summary::-webkit-details-marker { display: none; }
summary:hover { color: var(--p-color-text); }
summary:focus-visible { outline: 2px solid var(--p-color-input-focus); outline-offset: 2px; border-radius: var(--p-radius-small); }
summary .p-icon { flex: none; transition: transform var(--p-motion-feedback); }
details[open] summary .p-icon { transform: rotate(180deg); }
dl { display: grid; margin: 0; }
dl > div { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 2fr); gap: var(--p-space-12); padding-block: var(--p-space-12); border-block-start: 1px solid var(--p-color-border-subtle); font: var(--p-type-body); }
dt { color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
dd { min-width: 0; margin: 0; color: var(--p-color-text); }
code { font-family: var(--p-font-mono); overflow-wrap: anywhere; user-select: all; }
dd p { margin-block-start: var(--p-space-4); color: var(--p-color-text-secondary); }
@media (max-width: 639px) { dl > div { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-4); } }
@media (prefers-reduced-motion: reduce) { summary .p-icon { transition: none; } }
</style>
