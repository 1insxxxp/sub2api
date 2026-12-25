<template>
  <BaseDialog :show="show" :title="t('admin.proxies.dataImportTitle')" width="normal" close-on-click-outside @close="handleClose">
    <form :id="formId" class="data-import-form p-fields" @submit.prevent="handleImport">
      <p class="data-import-intro">{{ t('admin.proxies.dataImportHint') }}</p>
      <PInlineAlert tone="warning">{{ t('admin.proxies.dataImportWarning') }}</PInlineAlert>
      <DataImportFileField :files="selectedFiles" :label="t('admin.proxies.dataImportFile')"
        :choose-label="t('common.chooseFile')" :empty-label="t('admin.proxies.dataImportSelectFile')"
        accept="application/json,.json" help="JSON (.json)" :disabled="importing" @select="selectFiles" />
      <section v-if="result" class="data-import-result p-fields" :aria-labelledby="resultId">
        <h3 :id="resultId">{{ t('admin.proxies.dataImportResult') }}</h3>
        <p role="status">{{ t('admin.proxies.dataImportResultSummary', result) }}</p>
        <PCodeBlock v-if="errorItems.length" :code="errorText" :label="t('admin.proxies.dataImportErrors')" wrap :max-height="240" />
      </section>
    </form>
    <template #footer>
      <div class="data-import-actions">
        <PButton :disabled="importing" data-testid="data-import-close" @click="handleClose">{{ t('common.cancel') }}</PButton>
        <PButton variant="primary" type="submit" :form="formId" :loading="importing" :disabled="importing || !selectedFiles.length">
          {{ t('admin.proxies.dataImportButton') }}
        </PButton>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import DataImportFileField from '@/components/admin/DataImportFileField.vue'
import { PButton, PCodeBlock, PInlineAlert } from '@/components/passion'
import { adminAPI } from '@/api/admin'
import { useAppStore } from '@/stores/app'
import type { AdminDataImportResult } from '@/types'

interface Props {
  show: boolean
}

interface Emits {
  (e: 'close'): void
  (e: 'imported'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useI18n()
const appStore = useAppStore()

const importing = ref(false)
const id = useId()
const formId = `${id}-import`
const resultId = `${id}-result`
const hasImportedData = ref(false)
const file = ref<File | null>(null)
const result = ref<AdminDataImportResult | null>(null)

const selectedFiles = computed(() => file.value ? [file.value] : [])

const errorItems = computed(() => result.value?.errors || [])
const errorText = computed(() => errorItems.value.map(item => `${item.kind} ${item.name || item.proxy_key || '-'} - ${item.message}`).join('\n'))

watch(
  () => props.show,
  (open) => {
    if (open) {
      file.value = null
      hasImportedData.value = false
      result.value = null
    }
  }
)

const selectFiles = (files: File[]) => {
  if (importing.value) return
  file.value = files[0] || null
  result.value = null
}

const handleClose = () => {
  if (importing.value) return
  if (hasImportedData.value) {
    hasImportedData.value = false
    emit('imported')
  }
  emit('close')
}

const readFileAsText = async (sourceFile: File): Promise<string> => {
  if (typeof sourceFile.text === 'function') {
    return sourceFile.text()
  }

  if (typeof sourceFile.arrayBuffer === 'function') {
    const buffer = await sourceFile.arrayBuffer()
    return new TextDecoder().decode(buffer)
  }

  return await new Promise<string>((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result ?? ''))
    reader.onerror = () => reject(reader.error || new Error(t('common.fileReadFailed')))
    reader.readAsText(sourceFile)
  })
}

const handleImport = async () => {
  if (importing.value) return
  if (!file.value) {
    appStore.showError(t('admin.proxies.dataImportSelectFile'))
    return
  }

  importing.value = true
  try {
    const text = await readFileAsText(file.value)
    const dataPayload = JSON.parse(text)

    const res = await adminAPI.proxies.importData({ data: dataPayload })

    result.value = res

    const msgParams: Record<string, unknown> = {
      proxy_created: res.proxy_created,
      proxy_reused: res.proxy_reused,
      proxy_failed: res.proxy_failed
    }

    if (res.proxy_failed > 0) {
      hasImportedData.value ||= res.proxy_created > 0 || res.proxy_reused > 0
      appStore.showError(t('admin.proxies.dataImportCompletedWithErrors', msgParams))
    } else {
      hasImportedData.value = false
      appStore.showSuccess(t('admin.proxies.dataImportSuccess', msgParams))
      emit('imported')
    }
  } catch (error: any) {
    if (error instanceof SyntaxError) {
      appStore.showError(t('admin.proxies.dataImportParseFailed'))
    } else {
      appStore.showError(error?.message || t('admin.proxies.dataImportFailed'))
    }
  } finally {
    importing.value = false
  }
}
</script>

<style src="../data-import.css" scoped></style>
