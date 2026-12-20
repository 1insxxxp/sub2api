<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useClipboard } from '@/composables/useClipboard'
import { PIconButton, PSegmentedControl } from '@/components/passion'

const props = defineProps<{ endpoint: string }>()
const { t } = useI18n()
const { copyToClipboard } = useClipboard()
const languages = ['cURL', 'Python'].map(value => ({ value, label: value }))
const language = ref('cURL')
const example = computed(() => {
  const body = JSON.stringify({ model: 'MODEL_ID', messages: [{ role: 'user', content: 'Hello' }] }, null, 2)
  const url = props.endpoint.replace(/'/g, '%27')
  if (language.value === 'Python') return `from openai import OpenAI

client = OpenAI(base_url=${JSON.stringify(url)})
response = client.chat.completions.create(
    model="MODEL_ID",
    messages=[{"role": "user", "content": "Hello"}],
)
print(response.choices[0].message.content)`
  return `curl '${url}/chat/completions' \\
  -H "Authorization: Bearer $OPENAI_API_KEY" \\
  -H 'Content-Type: application/json' \\
  -d '${body}'`
})
</script>

<template>
  <section id="examples" aria-labelledby="examples-heading">
    <div>
      <h2 id="examples-heading">{{ t('home.entry.integrate') }}</h2>
      <p>{{ t('home.entry.directions') }}</p>
      <div class="address">
        <code>{{ endpoint }}</code>
        <PIconButton icon="copy" :label="t('home.entry.copyUrl')" @click="copyToClipboard(endpoint)" />
      </div>
    </div>
    <div class="example">
      <div class="tools">
        <PSegmentedControl v-model="language" :options="languages" :label="t('home.entry.language')" />
        <PIconButton icon="copy" :label="t('home.entry.copyCode')" @click="copyToClipboard(example)" />
      </div>
      <pre><code>{{ example }}</code></pre>
    </div>
  </section>
</template>

<style scoped>
section { display: grid; grid-template-columns: minmax(0, 2fr) minmax(0, 3fr); gap: var(--p-space-64); padding-block: 104px; align-items: center; }
h2 { font-size: 2rem; line-height: 1.35; text-wrap: balance; }
p { margin-block: var(--p-space-16) var(--p-space-24); color: var(--p-color-text-secondary); font: var(--p-type-body-large); }
.tools, .address { display: flex; align-items: center; justify-content: space-between; gap: var(--p-space-8); }
.address { width: fit-content; max-width: 100%; color: var(--p-color-brand); }
.example { border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); }
.tools { padding: var(--p-space-8) var(--p-space-12); border-bottom: 1px solid var(--p-color-border-subtle); }
pre, code { font: var(--p-type-code); white-space: pre-wrap; overflow-wrap: anywhere; }
pre { padding: var(--p-space-20); min-height: 280px; }
@media (max-width: 860px) {
  section { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-20); padding-block: var(--p-space-64); }
  h2 { font-size: 1.625rem; }
  pre { padding: var(--p-space-12); }
}
</style>
