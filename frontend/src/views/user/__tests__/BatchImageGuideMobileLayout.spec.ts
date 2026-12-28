import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const source = readFileSync(resolve(dirname(fileURLToPath(import.meta.url)), '../BatchImageGuideView.vue'), 'utf8')
const style = source.match(/<style scoped>([\s\S]*?)<\/style>/)?.[1] ?? ''

describe('BatchImageGuideView mobile controls', () => {
  it('uses responsive Select controls in the create dialog', () => {
    expect(source).toContain(':options="createApiKeyOptions"')
    expect(source).toContain(':options="createModelOptions"')
    expect(source).toContain(':options="responseMimeTypeOptions"')
    expect(source).toContain(':options="outputCountSelectOptions"')
    expect(source).not.toContain('<select v-model.number="form.apiKeyId"')
    expect(source).not.toContain('<select v-model="form.model"')
  })

  it('protects the desktop table and gives narrow screens dedicated action rows', () => {
    expect(style).toContain('.jobs-table :deep(table) { min-width: 980px; table-layout: fixed; }')
    expect(style).toContain('.batch-workspace :deep(.p-actions) { display: flex; justify-content: flex-end; width: 100%;')
    expect(style).toContain('.selection-bar { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr));')
    expect(style).toContain('.page-controls { display: grid; grid-template-columns: minmax(0, 1fr) auto;')
  })
})
