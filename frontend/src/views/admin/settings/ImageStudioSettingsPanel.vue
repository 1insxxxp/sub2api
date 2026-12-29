<template>
  <section class="image-studio-settings space-y-6" data-test="image-studio-settings-panel">
    <div class="admin-toolbar-surface">
      <div class="admin-toolbar">
        <div class="admin-toolbar-group flex-1">
          <span
            class="image-studio-status"
          >
            <PStatusBadge
              :label="form.enabled ? t('admin.settings.imageStudio.enabledStatus') : t('admin.settings.imageStudio.disabledStatus')"
              :tone="form.enabled ? 'success' : 'neutral'"
            />
          </span>
          <span class="admin-page-meta-chip">
            <span>{{ t('admin.settings.imageStudio.storage') }}</span>
            <strong>{{ form.storage_driver.toUpperCase() }}</strong>
          </span>
        </div>

        <div class="admin-toolbar-group w-full justify-end lg:w-auto lg:flex-none">
          <PButton
            variant="secondary"
            :disabled="loading || testingStorage || saving"
            data-test="image-studio-test-storage"
            @click="handleTestStorage"
          >
            <template #leading><Icon name="cloud" size="sm" /></template>
            {{ testingStorage ? t('admin.settings.imageStudio.testingStorage') : t('admin.settings.imageStudio.testStorage') }}
          </PButton>
          <PButton
            variant="primary"
            :disabled="loading || saving"
            data-test="image-studio-save"
            @click="handleSave"
          >
            <template #leading><Icon name="check" size="sm" /></template>
            {{ saving ? t('common.saving') : t('common.save') }}
          </PButton>
        </div>
      </div>
    </div>

    <div v-if="loading" class="admin-surface flex items-center justify-center p-10">
      <div class="h-8 w-8 animate-spin rounded-full border-b-2 border-primary-600"></div>
    </div>

    <template v-else>
      <section class="grid gap-6 xl:grid-cols-[minmax(280px,360px),1fr]">
        <div class="admin-surface overflow-hidden">
          <div class="admin-panel-header">
            <div class="flex items-center gap-3">
              <div class="image-studio-icon image-studio-icon--brand">
                <Icon name="sparkles" size="sm" />
              </div>
              <div>
                <h3 class="text-base font-semibold text-gray-900 dark:text-white">
                  {{ t('admin.settings.imageStudio.basicTitle') }}
                </h3>
                <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                  {{ t('admin.settings.imageStudio.basicHint') }}
                </p>
              </div>
            </div>
          </div>

          <div class="space-y-5 p-5">
            <div class="admin-form-section image-studio-toggle-row">
              <span class="image-studio-toggle-copy">
                <span class="block text-sm font-semibold text-gray-900 dark:text-white">
                  {{ t('admin.settings.imageStudio.enabled') }}
                </span>
                <span class="mt-1 block text-xs text-gray-500 dark:text-dark-400">
                  {{ t('admin.settings.imageStudio.enabledHint') }}
                </span>
              </span>
              <PSwitch
                v-model="form.enabled"
                :label="t('admin.settings.imageStudio.enabled')"
                hide-label
                data-test="image-studio-enabled"
              />
            </div>

          </div>
        </div>

        <div class="admin-surface overflow-hidden">
          <div class="admin-panel-header">
            <div class="flex items-center gap-3">
              <div class="image-studio-icon image-studio-icon--muted">
                <Icon name="dollar" size="sm" />
              </div>
              <div>
                <h3 class="text-base font-semibold text-gray-900 dark:text-white">
                  {{ t('admin.settings.imageStudio.billingTitle') }}
                </h3>
                <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                  {{ t('admin.settings.imageStudio.billingHint') }}
                </p>
              </div>
            </div>
          </div>

          <div class="grid gap-4 p-5 md:grid-cols-3">
            <PFormField v-slot="field" :label="t('admin.settings.imageStudio.retentionDays')">
              <PNumberInput
                :id="field.controlId"
                v-model="form.retention_days"
                :aria-describedby="field.describedBy"
                :min="1"
                :precision="0"
                data-test="image-studio-retention-days"
              />
            </PFormField>
            <PFormField v-slot="field" :label="t('admin.settings.imageStudio.maxImagesPerUser')">
              <PNumberInput
                :id="field.controlId"
                v-model="form.max_images_per_user"
                :aria-describedby="field.describedBy"
                :min="1"
                :precision="0"
                data-test="image-studio-max-images-per-user"
              />
            </PFormField>
            <PFormField v-slot="field" :label="t('admin.settings.imageStudio.maxReferenceImageMB')">
              <PNumberInput
                :id="field.controlId"
                v-model="form.max_reference_image_mb"
                :aria-describedby="field.describedBy"
                :min="1"
                :precision="0"
                data-test="image-studio-max-reference-image-mb"
              />
            </PFormField>
          </div>

          <div class="px-5 pb-5">
            <div class="image-studio-ratio-table">
              <div class="image-studio-ratio-heading">
                <span>{{ t('admin.settings.imageStudio.ratio') }}</span>
                <span v-for="tier in renderQualityTiers" :key="tier">{{ tier }}</span>
              </div>
              <div
                v-for="row in renderSizeRows"
                :key="row.ratio"
                class="image-studio-ratio-row"
              >
                <strong class="text-gray-900 dark:text-white">{{ row.ratio }}</strong>
                <span
                  v-for="tier in renderQualityTiers"
                  :key="tier"
                  class="font-mono text-gray-600 dark:text-dark-300"
                >
                  <span v-for="(dimension, index) in row.sizes[tier].split('x')" :key="index" class="image-studio-dimension">{{ index ? 'x' : '' }}{{ dimension }}</span>
                </span>
              </div>
            </div>
            <p class="mt-2 text-xs text-gray-500 dark:text-dark-400">
              {{ t('admin.settings.imageStudio.renderSizeMatrixHint') }}
            </p>
          </div>
        </div>
      </section>

      <section class="admin-surface overflow-hidden">
        <div class="admin-panel-header">
          <div class="flex items-center gap-3">
            <div class="image-studio-icon image-studio-icon--muted">
              <Icon name="cloud" size="sm" />
            </div>
            <div>
              <h3 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('admin.settings.imageStudio.storageTitle') }}
              </h3>
              <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                {{ t('admin.settings.imageStudio.storageHint') }}
              </p>
            </div>
          </div>
          <PStatusBadge :label="storageStatusLabel" :tone="storageStatusTone" />
        </div>

        <div class="grid gap-5 p-5 lg:grid-cols-2">
          <PFormField v-slot="field" :label="t('admin.settings.imageStudio.storageDriver')">
            <PSelect
              v-model="form.storage_driver"
              :id="field.controlId"
              :aria-describedby="field.describedBy"
              :options="storageDriverOptions"
              :label="t('admin.settings.imageStudio.storageDriver')"
              data-test="image-studio-storage-driver"
            />
          </PFormField>

          <PFormField
            v-if="form.storage_driver === 'local'"
            v-slot="field"
            :label="t('admin.settings.imageStudio.localPublicBaseURL')"
          >
            <PInput
              :id="field.controlId"
              v-model="localPublicBaseUrl"
              :aria-describedby="field.describedBy"
              type="url"
              inputmode="url"
              placeholder="https://your-domain.com/assets/images"
            />
          </PFormField>

          <PFormField
            v-if="form.storage_driver === 'local'"
            v-slot="field"
            class="lg:col-span-2"
            :label="t('admin.settings.imageStudio.localRootDir')"
            :help="t('admin.settings.imageStudio.localRootDirHint')"
          >
            <PInput
              :id="field.controlId"
              v-model="localRootDir"
              :aria-describedby="field.describedBy"
              type="text"
              class="font-mono"
              placeholder="/var/lib/sub2api/images"
            />
          </PFormField>

          <PFormField
            v-if="form.storage_driver === 'r2'"
            v-slot="field"
            class="lg:col-span-2"
            :label="t('admin.settings.imageStudio.r2PublicBaseURL')"
            :help="t('admin.settings.imageStudio.r2PublicBaseURLHint')"
          >
            <PInput
              :id="field.controlId"
              v-model="r2PublicBaseUrl"
              :aria-describedby="field.describedBy"
              data-test="image-studio-r2-public-base-url"
              type="url"
              inputmode="url"
              placeholder="https://images.example.com"
            />
          </PFormField>

          <div class="admin-form-section !space-y-2 lg:col-span-2">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <div>
                <h4 class="text-sm font-semibold text-gray-900 dark:text-white">
                  {{ t('admin.settings.imageStudio.storageStatusTitle') }}
                </h4>
                <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                  {{ storageStatus?.message || t('admin.settings.imageStudio.storageStatusHint') }}
                </p>
              </div>
              <span class="font-mono text-xs text-gray-500 dark:text-dark-400">
                {{ storageStatus?.driver || form.storage_driver }}
              </span>
            </div>
          </div>
        </div>
      </section>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import { adminAPI } from '@/api'
import type {
  ImageStudioAspectRatio,
  ImageStudioSettings,
  ImageStudioStorageStatus,
} from '@/api/admin/settings'
import Icon from '@/components/icons/Icon.vue'
import {
  PButton,
  PFormField,
  PInput,
  PNumberInput,
  PSelect,
  PStatusBadge,
  PSwitch,
  type Option,
} from '@/components/passion'
import { useAppStore } from '@/stores'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()
const appStore = useAppStore()

const defaultAspectRatios: ImageStudioAspectRatio[] = [
  { ratio: '1:1', size: '1024x1024', billing_tier: '1k' },
  { ratio: '16:9', size: '1536x864', billing_tier: '2k' },
  { ratio: '9:16', size: '864x1536', billing_tier: '2k' },
  { ratio: '4:3', size: '1024x768', billing_tier: '1k' },
  { ratio: '3:4', size: '768x1024', billing_tier: '1k' },
]

const renderQualityTiers = ['1K', '2K', '4K'] as const
type RenderQualityTier = typeof renderQualityTiers[number]

const renderSizeByRatioAndTier: Record<string, Record<RenderQualityTier, string>> = {
  '1:1': { '1K': '1024x1024', '2K': '2048x2048', '4K': '4096x4096' },
  '16:9': { '1K': '1024x576', '2K': '2048x1152', '4K': '3840x2160' },
  '9:16': { '1K': '576x1024', '2K': '1152x2048', '4K': '2160x3840' },
  '4:3': { '1K': '1024x768', '2K': '2048x1536', '4K': '4096x3072' },
  '3:4': { '1K': '768x1024', '2K': '1536x2048', '4K': '3072x4096' },
}

const form = reactive<ImageStudioSettings>({
  enabled: false,
  storage_driver: 'local',
  local_root_dir: '',
  local_public_base_url: '',
  r2_public_base_url: '',
  retention_days: 30,
  max_images_per_user: 100,
  max_reference_image_mb: 20,
  aspect_ratios: defaultAspectRatios,
})

const localPublicBaseUrl = computed({
  get: () => form.local_public_base_url ?? '',
  set: (value: string) => { form.local_public_base_url = value },
})

const localRootDir = computed({
  get: () => form.local_root_dir ?? '',
  set: (value: string) => { form.local_root_dir = value },
})

const r2PublicBaseUrl = computed({
  get: () => form.r2_public_base_url ?? '',
  set: (value: string) => { form.r2_public_base_url = value },
})

const loading = ref(true)
const saving = ref(false)
const testingStorage = ref(false)
const storageStatus = ref<ImageStudioStorageStatus | undefined>()

const storageStatusLabel = computed(() => {
  const status = storageStatus.value?.status || 'untested'
  return t(`admin.settings.imageStudio.storageStatus.${status}`)
})

const storageStatusTone = computed(() => {
  const status = storageStatus.value?.status
  if (status === 'ok') return 'success' as const
  if (status === 'failed' || status === 'misconfigured') return 'danger' as const
  return 'warning' as const
})

const storageDriverOptions = computed<readonly Option<'local' | 'r2'>[]>(() => [
  { value: 'local', label: t('admin.settings.imageStudio.storageDrivers.local') },
  { value: 'r2', label: t('admin.settings.imageStudio.storageDrivers.r2') },
])

const renderSizeRows = computed(() =>
  form.aspect_ratios.map((item) => ({
    ratio: item.ratio,
    sizes: renderSizeByRatioAndTier[item.ratio] ?? {
      '1K': item.size,
      '2K': item.size,
      '4K': item.size,
    },
  })),
)

function positiveInteger(value: unknown, fallback: number): number {
  const normalized = Math.floor(Number(value))
  return Number.isFinite(normalized) && normalized > 0 ? normalized : fallback
}

function applySettings(settings: ImageStudioSettings): void {
  Object.assign(form, {
    ...settings,
    aspect_ratios: settings.aspect_ratios?.length ? [...settings.aspect_ratios] : defaultAspectRatios,
    storage_driver: settings.storage_driver || 'local',
  })
  storageStatus.value = settings.storage_status
}

function buildPayload(): ImageStudioSettings {
  return {
    enabled: Boolean(form.enabled),
    storage_driver: form.storage_driver === 'r2' ? 'r2' : 'local',
    local_root_dir: form.local_root_dir?.trim() || '',
    local_public_base_url: form.local_public_base_url?.trim().replace(/\/+$/, '') || '',
    r2_public_base_url: form.r2_public_base_url?.trim().replace(/\/+$/, '') || '',
    retention_days: positiveInteger(form.retention_days, 30),
    max_images_per_user: positiveInteger(form.max_images_per_user, 100),
    max_reference_image_mb: positiveInteger(form.max_reference_image_mb, 20),
    aspect_ratios: form.aspect_ratios?.length ? form.aspect_ratios : defaultAspectRatios,
  }
}

async function loadSettings(): Promise<void> {
  loading.value = true
  try {
    const settings = await adminAPI.settings.getImageStudioSettings()
    applySettings(settings)
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.settings.imageStudio.loadFailed')))
  } finally {
    loading.value = false
  }
}

async function handleSave(): Promise<void> {
  saving.value = true
  try {
    const updated = await adminAPI.settings.updateImageStudioSettings(buildPayload())
    applySettings(updated)
    await appStore.fetchPublicSettings(true)
    appStore.showSuccess(t('admin.settings.imageStudio.saveSuccess'))
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.settings.imageStudio.saveFailed')))
  } finally {
    saving.value = false
  }
}

async function handleTestStorage(): Promise<void> {
  testingStorage.value = true
  try {
    storageStatus.value = await adminAPI.settings.testImageStudioStorage()
    appStore.showSuccess(t('admin.settings.imageStudio.storageTestSuccess'))
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.settings.imageStudio.storageTestFailed')))
  } finally {
    testingStorage.value = false
  }
}

onMounted(loadSettings)
</script>

<style scoped>
.image-studio-status { display: inline-flex; align-items: center; }

.image-studio-icon {
  display: inline-flex;
  width: 40px;
  height: 40px;
  flex: 0 0 40px;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-control);
  background: var(--p-color-surface-muted);
  color: var(--p-color-text-secondary);
}

.image-studio-icon--brand {
  background: var(--p-color-brand-soft);
  color: var(--p-color-brand);
}

.image-studio-toggle-row {
  display: flex;
  min-width: 0;
  align-items: center;
  justify-content: space-between;
  gap: var(--p-space-16);
  padding: var(--p-space-12) var(--p-space-16);
}

.image-studio-toggle-copy { min-width: 0; }

.image-studio-ratio-table {
  min-width: 0;
  overflow: hidden;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-control);
  background: var(--p-color-surface);
}

.image-studio-ratio-heading,
.image-studio-ratio-row {
  display: grid;
  grid-template-columns: minmax(0, 0.8fr) repeat(3, minmax(0, 1fr));
  gap: var(--p-space-8);
  padding: var(--p-space-12);
  overflow-wrap: anywhere;
}

.image-studio-ratio-heading {
  color: var(--p-color-text-secondary);
  background: var(--p-color-surface-muted);
  font: var(--p-type-caption);
  font-weight: 600;
}

.image-studio-ratio-row {
  border-top: 1px solid var(--p-color-border-subtle);
  font: var(--p-type-caption);
}

.image-studio-dimension { display: inline-block; white-space: nowrap; }
</style>
