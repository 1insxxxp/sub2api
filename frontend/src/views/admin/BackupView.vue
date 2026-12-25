<template>
    <div class="passion-ui backup-admin-page space-y-6">
      <PPageHeader
        embedded
        :title="t('admin.backup.title')"
        :description="t('admin.backup.description')"
        class="backup-overview-panel"
        data-test="backup-overview-surface"
      >
        <template #actions>
          <div class="backup-overview-metrics">
            <span class="admin-page-meta-chip">
              <span>S3</span>
              <strong>{{ s3SecretConfigured ? t('common.enabled') : t('common.disabled') }}</strong>
            </span>
            <span class="admin-page-meta-chip">
              <span>{{ t('admin.backup.schedule.title') }}</span>
              <strong>{{ scheduleForm.enabled ? t('common.enabled') : t('common.disabled') }}</strong>
            </span>
            <span class="admin-page-meta-chip">
              <span>{{ t('common.total') }}</span>
              <strong>{{ backups.length }}</strong>
            </span>
          </div>
        </template>
      </PPageHeader>

      <!-- S3 Storage Config -->
      <section data-test="backup-s3-surface" class="admin-surface overflow-hidden">
        <div class="admin-panel-header">
          <div class="flex min-w-0 items-start gap-3">
            <div class="backup-icon-shell bg-cyan-100 text-cyan-600 dark:bg-cyan-500/15 dark:text-cyan-300">
              <Icon name="cloud" size="sm" />
            </div>
            <div class="min-w-0">
              <h3 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('admin.backup.s3.title') }}
              </h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
                {{ t('admin.backup.s3.descriptionPrefix') }}
                <button type="button" class="font-medium text-primary-600 underline decoration-primary-300 underline-offset-4 transition-colors hover:text-primary-700 dark:text-primary-300 dark:decoration-primary-500/50 dark:hover:text-primary-200" @click="showR2Guide = true">Cloudflare R2</button>
                {{ t('admin.backup.s3.descriptionSuffix') }}
              </p>
            </div>
          </div>
        </div>
        <div class="grid grid-cols-1 gap-4 p-5 md:grid-cols-2">
          <div>
            <label class="input-label">{{ t('admin.backup.s3.endpoint') }}</label>
            <input v-model="s3Form.endpoint" class="input w-full" placeholder="https://<account_id>.r2.cloudflarestorage.com" />
          </div>
          <div>
            <label class="input-label">{{ t('admin.backup.s3.region') }}</label>
            <input v-model="s3Form.region" class="input w-full" placeholder="auto" />
          </div>
          <div>
            <label class="input-label">{{ t('admin.backup.s3.bucket') }}</label>
            <input v-model="s3Form.bucket" class="input w-full" />
          </div>
          <div>
            <label class="input-label">{{ t('admin.backup.s3.prefix') }}</label>
            <input v-model="s3Form.prefix" class="input w-full" placeholder="backups/" />
          </div>
          <div>
            <label class="input-label">{{ t('admin.backup.s3.accessKeyId') }}</label>
            <input v-model="s3Form.access_key_id" class="input w-full" />
          </div>
          <div>
            <label class="input-label">{{ t('admin.backup.s3.secretAccessKey') }}</label>
            <input v-model="s3Form.secret_access_key" type="password" class="input w-full" :placeholder="s3SecretConfigured ? t('admin.backup.s3.secretConfigured') : ''" />
          </div>
          <label class="backup-check-row md:col-span-2">
            <input v-model="s3Form.force_path_style" type="checkbox" />
            <span>{{ t('admin.backup.s3.forcePathStyle') }}</span>
          </label>
          <div class="admin-toolbar-surface md:col-span-2">
            <div class="admin-toolbar">
              <div class="admin-toolbar-group justify-end">
                <button type="button" class="btn btn-secondary btn-sm" :disabled="testingS3" @click="testS3">
                  {{ testingS3 ? t('common.loading') : t('admin.backup.s3.testConnection') }}
                </button>
                <button type="button" class="btn btn-primary btn-sm" :disabled="savingS3" @click="saveS3Config">
                  {{ savingS3 ? t('common.loading') : t('common.save') }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Async image object storage -->
      <div class="admin-surface p-6">
        <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
          <div>
            <h3 class="text-base font-semibold text-gray-900 dark:text-white">
              {{ t('admin.backup.imageStorage.title') }}
            </h3>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
              {{ t('admin.backup.imageStorage.description') }}
            </p>
          </div>
          <label class="inline-flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
            <input v-model="imageStorageForm.enabled" type="checkbox" />
            <span>{{ t('admin.backup.imageStorage.enabled') }}</span>
          </label>
        </div>

        <label class="inline-flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
          <input v-model="imageStorageForm.reuse_backup_s3" type="checkbox" />
          <span>{{ t('admin.backup.imageStorage.reuseBackupS3') }}</span>
        </label>

        <div class="mt-3 grid grid-cols-1 gap-3 md:grid-cols-2">
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-400">{{ t('admin.backup.imageStorage.bucket') }}</label>
            <input v-model="imageStorageForm.bucket" class="input w-full" :placeholder="imageStorageForm.reuse_backup_s3 ? t('admin.backup.imageStorage.bucketInherited') : ''" />
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-400">{{ t('admin.backup.imageStorage.prefix') }}</label>
            <input v-model="imageStorageForm.prefix" class="input w-full" placeholder="images/" />
          </div>

          <template v-if="!imageStorageForm.reuse_backup_s3">
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-400">{{ t('admin.backup.s3.endpoint') }}</label>
              <input v-model="imageStorageForm.endpoint" class="input w-full" placeholder="https://<account_id>.r2.cloudflarestorage.com" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-400">{{ t('admin.backup.s3.region') }}</label>
              <input v-model="imageStorageForm.region" class="input w-full" placeholder="auto" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-400">{{ t('admin.backup.s3.accessKeyId') }}</label>
              <input v-model="imageStorageForm.access_key_id" class="input w-full" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-400">{{ t('admin.backup.s3.secretAccessKey') }}</label>
              <input v-model="imageStorageForm.secret_access_key" type="password" class="input w-full" :placeholder="imageStorageSecretConfigured ? t('admin.backup.s3.secretConfigured') : ''" />
            </div>
            <label class="inline-flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300 md:col-span-2">
              <input v-model="imageStorageForm.force_path_style" type="checkbox" />
              <span>{{ t('admin.backup.s3.forcePathStyle') }}</span>
            </label>
          </template>

          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-400">{{ t('admin.backup.imageStorage.publicBaseUrl') }}</label>
            <input v-model="imageStorageForm.public_base_url" class="input w-full" :placeholder="t('admin.backup.imageStorage.publicBaseUrlPlaceholder')" />
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-400">{{ t('admin.backup.imageStorage.presignExpiryHours') }}</label>
            <input v-model.number="imageStorageForm.presign_expiry_hours" type="number" min="1" class="input w-full" />
          </div>
        </div>

        <div class="mt-4 flex flex-wrap gap-2">
          <button type="button" class="btn btn-secondary btn-sm" :disabled="testingImageStorage" @click="testImageStorage">
            {{ testingImageStorage ? t('common.loading') : t('admin.backup.s3.testConnection') }}
          </button>
          <button type="button" class="btn btn-primary btn-sm" :disabled="savingImageStorage" @click="saveImageStorageConfig">
            {{ savingImageStorage ? t('common.loading') : t('common.save') }}
          </button>
        </div>
      </div>

      <!-- Schedule Config -->
      <section data-test="backup-schedule-surface" data-testid="backup-schedule" class="admin-surface overflow-hidden">
        <div class="admin-panel-header">
          <div class="flex min-w-0 items-start gap-3">
            <div class="backup-icon-shell bg-blue-100 text-blue-600 dark:bg-blue-500/15 dark:text-blue-300">
              <Icon name="clock" size="sm" />
            </div>
            <div>
              <h3 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('admin.backup.schedule.title') }}
              </h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
                {{ t('admin.backup.schedule.description') }}
              </p>
            </div>
          </div>
          <span class="admin-page-meta-chip w-fit text-xs">
            {{ scheduleForm.enabled ? t('common.enabled') : t('common.disabled') }}
          </span>
        </div>
        <div class="grid grid-cols-1 gap-4 p-5 md:grid-cols-2">
          <label class="backup-check-row md:col-span-2">
            <input v-model="scheduleForm.enabled" type="checkbox" />
            <span>{{ t('admin.backup.schedule.enabled') }}</span>
          </label>
          <div>
            <label class="input-label">{{ t('admin.backup.schedule.cronExpr') }}</label>
            <input v-model="scheduleForm.cron_expr" class="input w-full" placeholder="0 2 * * *" />
            <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.backup.schedule.cronHint') }}</p>
          </div>
          <h4 class="mt-2 text-sm font-medium text-gray-900 dark:text-white md:col-span-2">{{ t('admin.backup.schedule.ordinaryRetention') }}</h4>
          <div>
            <label class="input-label">{{ t('admin.backup.schedule.retainDays') }}</label>
            <input v-model.number="scheduleForm.retain_days" data-testid="backup-retain-days" type="number" min="0" step="1" class="input w-full" />
            <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.backup.schedule.retainDaysHint') }}</p>
          </div>
          <div>
            <label class="input-label">{{ t('admin.backup.schedule.retainCount') }}</label>
            <input v-model.number="scheduleForm.retain_count" data-testid="backup-retain-count" type="number" min="0" step="1" class="input w-full" />
            <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.backup.schedule.retainCountHint') }}</p>
          </div>
          <div class="space-y-4 md:col-span-2">
            <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.backup.schedule.ordinaryHint') }}</p>
            <BackupArchiveSettings v-model="archiveForm" />
            <p v-if="scheduleValidationError" class="text-sm text-red-600 dark:text-red-400" role="alert">{{ scheduleValidationError }}</p>
            <div class="text-sm text-gray-700 dark:text-gray-300" aria-live="polite">
              <p class="font-medium">{{ t('admin.backup.schedule.preview') }}</p>
              <p>{{ retentionPreview }}</p>
            </div>
          </div>
          <div class="admin-toolbar-surface md:col-span-2">
            <div class="admin-toolbar">
              <div class="admin-toolbar-group justify-end">
                <button type="button" class="btn btn-primary btn-sm" :disabled="savingSchedule || !!scheduleValidationError" @click="saveSchedule">
                  {{ savingSchedule ? t('common.loading') : t('common.save') }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Backup Operations -->
      <section data-test="backup-operations-surface" class="admin-surface overflow-hidden">
        <div class="admin-panel-header">
          <div class="flex min-w-0 items-start gap-3">
            <div class="backup-icon-shell bg-emerald-100 text-emerald-600 dark:bg-emerald-500/15 dark:text-emerald-300">
              <Icon name="server" size="sm" />
            </div>
            <div>
              <h3 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('admin.backup.operations.title') }}
              </h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
                {{ t('admin.backup.operations.description') }}
              </p>
            </div>
          </div>
        </div>
        <div class="border-b border-blue-100/50 p-4 dark:border-blue-500/10">
          <div class="admin-toolbar-surface" data-test="backup-operations-toolbar">
            <div class="admin-toolbar">
              <div class="admin-toolbar-group flex-1">
                <label class="text-xs font-medium text-gray-600 dark:text-gray-400">{{ t('admin.backup.operations.expireDays') }}</label>
                <input v-model.number="manualExpireDays" type="number" min="0" class="input w-24 text-xs" />
              </div>
              <div class="admin-toolbar-group justify-end">
                <button type="button" class="btn btn-primary btn-sm" :disabled="creatingBackup" @click="createBackup">
                  {{ creatingBackup ? t('admin.backup.operations.backing') : t('admin.backup.operations.createBackup') }}
                </button>
                <button type="button" class="btn btn-secondary btn-sm" :disabled="loadingBackups" @click="loadBackups">
                  <Icon name="refresh" size="sm" :class="loadingBackups ? 'animate-spin' : ''" />
                  {{ loadingBackups ? t('common.loading') : t('common.refresh') }}
                </button>
              </div>
            </div>
          </div>
        </div>

        <div class="overflow-x-auto">
          <table class="backup-records-table w-full text-sm">
            <thead>
              <tr class="text-left text-xs uppercase text-gray-500 dark:text-gray-400">
                <th class="py-2 pr-4">ID</th>
                <th class="py-2 pr-4">{{ t('admin.backup.columns.status') }}</th>
                <th class="py-2 pr-4">{{ t('admin.backup.columns.fileName') }}</th>
                <th class="py-2 pr-4">{{ t('admin.backup.columns.size') }}</th>
                <th class="py-2 pr-4">{{ t('admin.backup.columns.parts') }}</th>
                <th class="py-2 pr-4">{{ t('admin.backup.columns.expiresAt') }}</th>
                <th class="py-2 pr-4">{{ t('admin.backup.columns.triggeredBy') }}</th>
                <th class="py-2 pr-4">{{ t('admin.backup.columns.startedAt') }}</th>
                <th class="py-2">{{ t('admin.backup.columns.actions') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-blue-100/50 dark:divide-blue-500/10">
              <tr v-for="record in backups" :key="record.id" class="backup-record">
                <td class="py-3 pr-4 font-mono text-xs" data-label="ID">{{ record.id }}</td>
                <td class="py-3 pr-4" :data-label="t('admin.backup.columns.status')">
                  <span
                    class="rounded px-2 py-0.5 text-xs"
                    :class="statusClass(record.status)"
                  >
                    {{ record.status === 'running' && record.progress
                      ? t(`admin.backup.progress.${record.progress}`)
                      : t(`admin.backup.status.${record.status}`) }}
                  </span>
                </td>
                <td class="py-3 pr-4 text-xs" :data-label="t('admin.backup.columns.fileName')">
                  {{ record.file_name }}
                  <span v-if="record.monthly_archive" class="ml-1 inline-block rounded bg-primary-50 px-1.5 py-0.5 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300">{{ t('admin.backup.archive.badge') }}</span>
                  <div v-if="record.monthly_archive" class="mt-1 text-gray-500 dark:text-gray-400">{{ record.monthly_archive.dates.join(' / ') }}</div>
                </td>
                <td class="py-3 pr-4 text-xs" :data-label="t('admin.backup.columns.size')">{{ formatSize(record.size_bytes) }}</td>
                <td class="py-3 pr-4 text-xs" :data-label="t('admin.backup.columns.parts')">{{ record.parts?.length || (record.status === 'running' ? '-' : 1) }}</td>
                <td class="py-3 pr-4 text-xs" :data-label="t('admin.backup.columns.expiresAt')">
                  {{ record.monthly_archive
                    ? record.monthly_archive.retain_count === 0 ? t('admin.backup.archive.forever') : t('admin.backup.archive.retainLatest', { count: record.monthly_archive.retain_count })
                    : record.expires_at ? formatDate(record.expires_at) : t('admin.backup.neverExpire') }}
                </td>
                <td class="py-3 pr-4 text-xs" :data-label="t('admin.backup.columns.triggeredBy')">
                  {{ record.triggered_by === 'scheduled' ? t('admin.backup.trigger.scheduled') : t('admin.backup.trigger.manual') }}
                </td>
                <td class="py-3 pr-4 text-xs" :data-label="t('admin.backup.columns.startedAt')">{{ formatDate(record.started_at) }}</td>
                <td class="py-3 text-xs" :data-label="t('admin.backup.columns.actions')">
                  <div class="backup-record-actions">
                    <PButton
                      v-if="record.status === 'completed'"
                      type="button"
                      size="compact"
                      data-test="backup-download" @click="downloadBackup(record.id)"
                    >
                      {{ t('admin.backup.actions.download') }}
                    </PButton>
                    <PButton
                      v-if="record.status === 'completed'"
                      type="button"
                      size="compact"
                      :disabled="restoringId === record.id"
                      data-test="backup-restore" @click="requestAction(record, 'restore')"
                    >
                      {{ restoringId === record.id ? t('common.loading') : t('admin.backup.actions.restore') }}
                    </PButton>
                    <PButton
                      v-if="record.status !== 'running'"
                      type="button"
                      size="compact" variant="danger"
                      data-test="backup-delete" @click="requestAction(record, 'delete')"
                    >
                      {{ t('common.delete') }}
                    </PButton>
                  </div>
                </td>
              </tr>
              <tr v-if="backups.length === 0">
                <td colspan="9" class="px-4 py-8">
                  <div class="admin-empty-state">
                    {{ t('admin.backup.empty') }}
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </div>

    <Teleport to="body">
      <div v-if="showR2Guide || downloadPartsModalOpen || pendingAction" class="passion-ui" v-bind="appearance">
        <PDialog v-if="showR2Guide" open width="wide" close-on-backdrop data-test="backup-guide"
          :title="t('admin.backup.r2Guide.title')" :description="t('admin.backup.r2Guide.intro')"
          :close-label="t('common.close')" @close="showR2Guide = false">
          <div class="backup-guide">
            <section v-for="step in [1, 2, 3, 4]" :key="step">
              <h3><span>{{ step }}</span>{{ t(`admin.backup.r2Guide.step${step}.title`) }}</h3>
              <ol v-if="step <= 2">
                <li v-for="line in (step === 1 ? 3 : 4)" :key="line">{{ t(`admin.backup.r2Guide.step${step}.line${line}`) }}</li>
              </ol>
              <p v-if="step === 2" class="backup-guide-note">{{ t('admin.backup.r2Guide.step2.warning') }}</p>
              <template v-if="step === 3">
                <p>{{ t('admin.backup.r2Guide.step3.desc') }}</p>
                <code>https://&lt;{{ t('admin.backup.r2Guide.step3.accountId') }}&gt;.r2.cloudflarestorage.com</code>
              </template>
              <dl v-if="step === 4">
                <div v-for="row in r2ConfigRows" :key="row.field">
                  <dt>{{ row.field }}</dt><dd><code>{{ row.value }}</code></dd>
                </div>
              </dl>
            </section>
            <p class="backup-guide-note">{{ t('admin.backup.r2Guide.freeTier') }}</p>
          </div>
          <template #footer><PButton @click="showR2Guide = false">{{ t('common.close') }}</PButton></template>
        </PDialog>
        <PDialog v-if="downloadPartsModalOpen" open close-on-backdrop data-test="backup-parts"
          :title="t('admin.backup.actions.downloadParts')" :description="t('admin.backup.actions.downloadPartsHint')"
          :close-label="t('common.close')" @close="closeDownloadParts">
          <ul class="backup-parts">
            <li v-for="part in downloadParts" :key="part.index">
              <span>{{ t('admin.backup.actions.partLabel', { index: part.index }) }} <small>{{ formatSize(part.size_bytes) }}</small></span>
              <a :href="part.url" rel="noopener" :aria-label="t('admin.backup.actions.download') + ' ' + t('admin.backup.actions.partLabel', { index: part.index })">
                {{ t('admin.backup.actions.download') }}
              </a>
            </li>
          </ul>
          <template #footer><PButton @click="closeDownloadParts">{{ t('common.close') }}</PButton></template>
        </PDialog>
        <template v-if="pendingAction">
          <PConfirmDialog v-if="pendingAction.kind !== 'password'" open tone="danger" data-test="backup-confirm"
            :title="pendingAction.kind === 'restore' ? t('admin.backup.actions.restore') : t('common.delete')"
            :message="pendingAction.kind === 'restore' ? t('admin.backup.actions.restoreConfirm')
              : t(pendingAction.archived ? 'admin.backup.archive.deleteConfirm' : 'admin.backup.actions.deleteConfirm')"
            :confirm-label="pendingAction.kind === 'restore' ? t('common.next') : t('common.delete')"
            :cancel-label="t('common.cancel')" :close-label="t('common.close')"
            :loading="deleting" :dismissible="!deleting" @close="closeAction" @confirm="confirmAction">
            <template #details>
              <code class="backup-target">{{ pendingAction.name }}</code>
              <p v-if="deleteError" class="p-danger" role="alert">{{ deleteError }}</p>
            </template>
          </PConfirmDialog>
          <PDialog v-else open width="narrow" data-test="backup-password" :title="t('admin.backup.actions.restore')"
            :description="t('admin.backup.actions.restoreConfirm')" :close-label="t('common.close')" @close="closeAction">
            <form :id="restoreFormId" class="backup-password-form" @submit.prevent.stop="restoreBackup">
              <code class="backup-target">{{ pendingAction.name }}</code>
              <PFormField v-slot="field" :label="t('admin.backup.actions.restorePasswordPrompt')" required>
                <PInput :id="field.controlId" v-model="restorePassword" type="password" required autofocus autocomplete="current-password" />
              </PFormField>
            </form>
            <template #footer>
              <PButton @click="closeAction">{{ t('common.cancel') }}</PButton>
              <PButton :form="restoreFormId" type="submit" variant="danger" :disabled="!restorePassword">{{ t('admin.backup.actions.restore') }}</PButton>
            </template>
          </PDialog>
        </template>
      </div>
    </Teleport>
    <TotpStepUpDialog :controller="backupStepUp" />
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api'
import { useAppStore } from '@/stores'
import Icon from '@/components/icons/Icon.vue'
import { PButton, PConfirmDialog, PDialog, PFormField, PInput, PPageHeader } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import type {
  BackupS3Config,
  BackupScheduleConfig,
  BackupMonthlyArchiveConfig,
  BackupRecord,
  BackupDownloadPart,
  ImageStorageConfig,
} from '@/api/admin/backup'
import { useStepUp, isStepUpBlocked, isStepUpCancelled, stepUpBlockReason } from '@/composables/useStepUp'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import BackupArchiveSettings from '@/components/admin/BackupArchiveSettings.vue'

const { t } = useI18n()
const appStore = useAppStore()
const backupStepUp = useStepUp()
const appearance = usePassionAppearance()

// 敏感操作被 2FA 门控拦截时的统一提示。
function reportStepUpBlocked(error: unknown): boolean {
  if (!isStepUpBlocked(error)) return false
  appStore.showError(
    stepUpBlockReason(error) === 'STEP_UP_ADMIN_API_KEY_FORBIDDEN'
      ? t('stepUp.adminApiKeyForbidden')
      : t('stepUp.notEnabled')
  )
  return true
}

// S3 config
const s3Form = ref<BackupS3Config>({
  endpoint: '',
  region: 'auto',
  bucket: '',
  access_key_id: '',
  secret_access_key: '',
  prefix: 'backups/',
  force_path_style: false,
})
const s3SecretConfigured = ref(false)
const savingS3 = ref(false)
const testingS3 = ref(false)

// Async image object storage. Shares the S3 client with backups, so the default is
// to reuse the credentials configured above and only differ by prefix.
const imageStorageForm = ref<ImageStorageConfig>({
  enabled: false,
  reuse_backup_s3: true,
  bucket: '',
  prefix: 'images/',
  public_base_url: '',
  presign_expiry_hours: 24,
  max_download_bytes: 33554432,
  endpoint: '',
  region: 'auto',
  access_key_id: '',
  secret_access_key: '',
  force_path_style: false,
})
const imageStorageSecretConfigured = ref(false)
const savingImageStorage = ref(false)
const testingImageStorage = ref(false)

// Schedule config
const scheduleForm = ref<BackupScheduleConfig>({
  enabled: false,
  cron_expr: '0 2 * * *',
  retain_days: 14,
  retain_count: 10,
})
const savingSchedule = ref(false)
const archiveForm = ref<BackupMonthlyArchiveConfig>({ enabled: false, days: [1], include_month_end: false, retain_count: 0 })
// Disabling hides the archive parameters, so a save while disabled keeps the
// persisted parameters and only turns the rule off.
const savedArchive = ref<BackupMonthlyArchiveConfig>(cloneArchive(archiveForm.value))
const archivePayload = computed<BackupMonthlyArchiveConfig>(() =>
  archiveForm.value.enabled ? cloneArchive(archiveForm.value) : { ...cloneArchive(savedArchive.value), enabled: false },
)
function cloneArchive(config: BackupMonthlyArchiveConfig): BackupMonthlyArchiveConfig {
  return { ...config, days: [...config.days] }
}
const scheduleValidationError = computed(() => {
  const counts = [scheduleForm.value.retain_days, scheduleForm.value.retain_count]
  if (archiveForm.value.enabled) counts.push(archiveForm.value.retain_count)
  if (!counts.every(value => Number.isSafeInteger(value) && value >= 0)) {
    return t('admin.backup.archive.invalidRetention')
  }
  if (archiveForm.value.enabled && !archiveForm.value.days.length && !archiveForm.value.include_month_end) {
    return t('admin.backup.archive.selectDates')
  }
  return ''
})
const retentionPreview = computed(() => {
  if (scheduleValidationError.value) return scheduleValidationError.value
  const { retain_days: days, retain_count: count } = scheduleForm.value
  const ordinary = days > 0 && count > 0
    ? t('admin.backup.schedule.previewBoth', { days, count })
    : days > 0 ? t('admin.backup.schedule.previewDays', { days })
      : count > 0 ? t('admin.backup.schedule.previewCount', { count }) : t('admin.backup.schedule.previewUnlimited')
  if (!archiveForm.value.enabled) return ordinary
  const dates = [
    ...[...archiveForm.value.days].sort((a, b) => a - b).map(day => t('admin.backup.archive.day', { day })),
    ...(archiveForm.value.include_month_end ? [t('admin.backup.archive.monthEnd')] : []),
  ].join(', ')
  const retention = archiveForm.value.retain_count === 0 ? t('admin.backup.archive.forever') : t('admin.backup.archive.retainLatest', { count: archiveForm.value.retain_count })
  return `${ordinary} ${t('admin.backup.archive.preview', { dates, retention })}`
})

// Backups
const backups = ref<BackupRecord[]>([])
const loadingBackups = ref(false)
const creatingBackup = ref(false)
const restoringId = ref('')
const manualExpireDays = ref(14)
const downloadParts = ref<BackupDownloadPart[]>([])
const downloadPartsModalOpen = ref(false)

// Polling
const pollingTimer = ref<ReturnType<typeof setInterval> | null>(null)
const restoringPollingTimer = ref<ReturnType<typeof setInterval> | null>(null)
const MAX_POLL_COUNT = 900
let disposed = false

function updateRecordInList(updated: BackupRecord) {
  const idx = backups.value.findIndex(r => r.id === updated.id)
  if (idx >= 0) {
    backups.value[idx] = updated
  }
}

function startPolling(backupId: string) {
  if (disposed) return
  stopPolling()
  let count = 0
  pollingTimer.value = setInterval(async () => {
    if (count++ >= MAX_POLL_COUNT) {
      stopPolling()
      creatingBackup.value = false
      appStore.showWarning(t('admin.backup.operations.backupRunning'))
      return
    }
    try {
      const record = await adminAPI.backup.getBackup(backupId)
      updateRecordInList(record)
      if (record.status === 'completed' || record.status === 'failed') {
        stopPolling()
        creatingBackup.value = false
        if (record.status === 'completed') {
          appStore.showSuccess(t('admin.backup.operations.backupCreated'))
        } else {
          appStore.showError(record.error_message || t('admin.backup.operations.backupFailed'))
        }
        await loadBackups()
      }
    } catch {
      // 轮询失败时不中断
    }
  }, 2000)
}

function stopPolling() {
  if (pollingTimer.value) {
    clearInterval(pollingTimer.value)
    pollingTimer.value = null
  }
}

function startRestorePolling(backupId: string) {
  if (disposed) return
  stopRestorePolling()
  let count = 0
  restoringPollingTimer.value = setInterval(async () => {
    if (count++ >= MAX_POLL_COUNT) {
      stopRestorePolling()
      restoringId.value = ''
      appStore.showWarning(t('admin.backup.operations.restoreRunning'))
      return
    }
    try {
      const record = await adminAPI.backup.getBackup(backupId)
      updateRecordInList(record)
      if (record.restore_status === 'completed' || record.restore_status === 'failed') {
        stopRestorePolling()
        restoringId.value = ''
        if (record.restore_status === 'completed') {
          appStore.showSuccess(t('admin.backup.actions.restoreSuccess'))
        } else {
          appStore.showError(record.restore_error || t('admin.backup.operations.restoreFailed'))
        }
        await loadBackups()
      }
    } catch {
      // 轮询失败时不中断
    }
  }, 2000)
}

function stopRestorePolling() {
  if (restoringPollingTimer.value) {
    clearInterval(restoringPollingTimer.value)
    restoringPollingTimer.value = null
  }
}

function handleVisibilityChange() {
  if (document.hidden) {
    stopPolling()
    stopRestorePolling()
  } else {
    // 标签页恢复时刷新列表，检查是否仍有活跃操作
    loadBackups().then(() => {
      const running = backups.value.find(r => r.status === 'running')
      if (running) {
        creatingBackup.value = true
        startPolling(running.id)
      }
      const restoring = backups.value.find(r => r.restore_status === 'running')
      if (restoring) {
        restoringId.value = restoring.id
        startRestorePolling(restoring.id)
      }
    })
  }
}

// R2 guide
const showR2Guide = ref(false)
const r2ConfigRows = computed(() => [
  { field: t('admin.backup.s3.endpoint'), value: 'https://<account_id>.r2.cloudflarestorage.com' },
  { field: t('admin.backup.s3.region'), value: 'auto' },
  { field: t('admin.backup.s3.bucket'), value: t('admin.backup.r2Guide.step4.bucketValue') },
  { field: t('admin.backup.s3.prefix'), value: 'backups/' },
  { field: 'Access Key ID', value: t('admin.backup.r2Guide.step4.fromStep2') },
  { field: 'Secret Access Key', value: t('admin.backup.r2Guide.step4.fromStep2') },
  { field: t('admin.backup.s3.forcePathStyle'), value: t('admin.backup.r2Guide.step4.unchecked') },
])

async function loadS3Config() {
  try {
    const cfg = await adminAPI.backup.getS3Config()
    s3Form.value = {
      endpoint: cfg.endpoint || '',
      region: cfg.region || 'auto',
      bucket: cfg.bucket || '',
      access_key_id: cfg.access_key_id || '',
      secret_access_key: '',
      prefix: cfg.prefix || 'backups/',
      force_path_style: cfg.force_path_style,
    }
    s3SecretConfigured.value = Boolean(cfg.access_key_id)
  } catch (error) {
    appStore.showError((error as { message?: string })?.message || t('errors.networkError'))
  }
}

async function saveS3Config() {
  savingS3.value = true
  try {
    await backupStepUp.run(() => adminAPI.backup.updateS3Config(s3Form.value))
    appStore.showSuccess(t('admin.backup.s3.saved'))
    await loadS3Config()
  } catch (error) {
    if (isStepUpCancelled(error)) {
      savingS3.value = false
      return
    }
    appStore.showError((error as { message?: string })?.message || t('errors.networkError'))
  } finally {
    savingS3.value = false
  }
}

async function loadImageStorageConfig() {
  try {
    const { config, secret_configured } = await adminAPI.backup.getImageStorageConfig()
    imageStorageForm.value = {
      ...config,
      prefix: config.prefix || 'images/',
      region: config.region || 'auto',
      secret_access_key: '',
    }
    imageStorageSecretConfigured.value = secret_configured
  } catch (error) {
    appStore.showError((error as { message?: string })?.message || t('errors.networkError'))
  }
}

async function saveImageStorageConfig() {
  savingImageStorage.value = true
  try {
    await backupStepUp.run(() => adminAPI.backup.updateImageStorageConfig(imageStorageForm.value))
    appStore.showSuccess(t('admin.backup.imageStorage.saved'))
    await loadImageStorageConfig()
  } catch (error) {
    if (isStepUpCancelled(error)) {
      savingImageStorage.value = false
      return
    }
    appStore.showError((error as { message?: string })?.message || t('errors.networkError'))
  } finally {
    savingImageStorage.value = false
  }
}

async function testImageStorage() {
  testingImageStorage.value = true
  try {
    const result = await adminAPI.backup.testImageStorageConnection(imageStorageForm.value)
    if (result.ok) {
      appStore.showSuccess(result.message || t('admin.backup.s3.testSuccess'))
    } else {
      appStore.showError(result.message || t('admin.backup.s3.testFailed'))
    }
  } catch (error) {
    appStore.showError((error as { message?: string })?.message || t('errors.networkError'))
  } finally {
    testingImageStorage.value = false
  }
}

async function testS3() {
  testingS3.value = true
  try {
    const result = await adminAPI.backup.testS3Connection(s3Form.value)
    if (result.ok) {
      appStore.showSuccess(result.message || t('admin.backup.s3.testSuccess'))
    } else {
      appStore.showError(result.message || t('admin.backup.s3.testFailed'))
    }
  } catch (error) {
    appStore.showError((error as { message?: string })?.message || t('errors.networkError'))
  } finally {
    testingS3.value = false
  }
}

async function loadSchedule() {
  try {
    const cfg = await adminAPI.backup.getSchedule()
    scheduleForm.value = {
      enabled: cfg.enabled,
      cron_expr: cfg.cron_expr || '0 2 * * *',
      retain_days: cfg.retain_days ?? 14,
      retain_count: cfg.retain_count ?? 10,
    }
    archiveForm.value = {
      enabled: cfg.monthly_archive?.enabled ?? false,
      days: cfg.monthly_archive?.days ?? [1],
      include_month_end: cfg.monthly_archive?.include_month_end ?? false,
      retain_count: cfg.monthly_archive?.retain_count ?? 0,
    }
    savedArchive.value = cloneArchive(archiveForm.value)
  } catch (error) {
    appStore.showError((error as { message?: string })?.message || t('errors.networkError'))
  }
}

async function saveSchedule() {
  if (scheduleValidationError.value) return
  savingSchedule.value = true
  try {
    const archive = archivePayload.value
    await adminAPI.backup.updateSchedule({ ...scheduleForm.value, monthly_archive: archive })
    savedArchive.value = cloneArchive(archive)
    appStore.showSuccess(t('admin.backup.schedule.saved'))
  } catch (error) {
    appStore.showError((error as { message?: string })?.message || t('errors.networkError'))
  } finally {
    savingSchedule.value = false
  }
}

async function loadBackups() {
  loadingBackups.value = true
  try {
    const result = await adminAPI.backup.listBackups()
    backups.value = result.items || []
  } catch (error) {
    appStore.showError((error as { message?: string })?.message || t('errors.networkError'))
  } finally {
    loadingBackups.value = false
  }
}

async function createBackup() {
  creatingBackup.value = true
  try {
    const record = await backupStepUp.run(() => adminAPI.backup.createBackup({ expire_days: manualExpireDays.value }))
    // 插入到列表顶部
    backups.value.unshift(record)
    startPolling(record.id)
  } catch (error: any) {
    if (isStepUpCancelled(error)) {
      creatingBackup.value = false
      return
    }
    if (reportStepUpBlocked(error)) {
      creatingBackup.value = false
      return
    }
    if (error?.response?.status === 409) {
      appStore.showWarning(t('admin.backup.operations.alreadyInProgress'))
    } else {
      appStore.showError(error?.message || t('errors.networkError'))
    }
    creatingBackup.value = false
  }
}

async function downloadBackup(id: string) {
  try {
    const result = await backupStepUp.run(() => adminAPI.backup.getDownloadURL(id))
    if (result.parts && result.parts.length > 0) {
      downloadParts.value = result.parts
      downloadPartsModalOpen.value = true
      return
    }
    if (!result.url) {
      throw new Error(t('admin.backup.actions.downloadFailed'))
    }
    // 预签名 URL 带 attachment disposition，同页 anchor 导航直接触发下载；
    // 不用 window.open：step-up 弹窗 await 会耗尽瞬态用户激活，新标签页会被浏览器拦截。
    const link = document.createElement('a')
    link.href = result.url
    link.rel = 'noopener'
    link.click()
  } catch (error) {
    if (isStepUpCancelled(error)) return
    if (reportStepUpBlocked(error)) return
    appStore.showError((error as { message?: string })?.message || t('errors.networkError'))
  }
}

function closeDownloadParts() {
  downloadPartsModalOpen.value = false
  downloadParts.value = []
}

interface BackupAction {
  id: string
  name: string
  archived: boolean
  kind: 'delete' | 'restore' | 'password'
}
const pendingAction = ref<BackupAction | null>(null)
const deleting = ref(false)
const deleteError = ref('')
const restoreFormId = useId()
const restorePassword = ref('')

function requestAction(record: BackupRecord, kind: 'delete' | 'restore') {
  if (pendingAction.value || disposed) return
  pendingAction.value = { id: record.id, name: record.file_name || record.id, archived: !!record.monthly_archive, kind }
}

function closeAction() {
  restorePassword.value = ''
  deleteError.value = ''
  pendingAction.value = null
}

async function restoreBackup() {
  const action = pendingAction.value
  if (action?.kind !== 'password' || !restorePassword.value || disposed) return
  const { id } = action
  const password = restorePassword.value
  closeAction()
  // Close the native top layer before the step-up flow can request a code.
  await nextTick()
  if (disposed) return
  restoringId.value = id
  try {
    const record = await backupStepUp.run(() => adminAPI.backup.restoreBackup(id, password))
    if (disposed) return
    updateRecordInList(record)
    startRestorePolling(id)
  } catch (error: any) {
    restoringId.value = ''
    if (isStepUpCancelled(error)) return
    if (reportStepUpBlocked(error)) return
    // apiClient 拦截器把 HTTP 错误归一化为顶层 { status } 平面对象（无 response 字段）
    if (error?.status === 409 || error?.response?.status === 409) {
      appStore.showWarning(t('admin.backup.operations.restoreRunning'))
    } else {
      appStore.showError(error?.message || t('errors.networkError'))
    }
  }
}

async function confirmAction() {
  const action = pendingAction.value
  if (!action || deleting.value || disposed) return
  if (action.kind === 'restore') {
    action.kind = 'password'
    return
  }
  if (action.kind !== 'delete') return
  deleting.value = true
  deleteError.value = ''
  try {
    await adminAPI.backup.deleteBackup(action.id, action.archived)
    if (disposed) return
    closeAction()
    appStore.showSuccess(t('admin.backup.actions.deleted'))
    await loadBackups()
  } catch (error) {
    deleteError.value = (error as { message?: string })?.message || t('errors.networkError')
  } finally {
    deleting.value = false
  }
}

function statusClass(status: string): string {
  switch (status) {
    case 'completed':
      return 'backup-status backup-status-success'
    case 'running':
      return 'backup-status backup-status-running'
    case 'failed':
      return 'backup-status backup-status-danger'
    default:
      return 'backup-status backup-status-neutral'
  }
}

function formatSize(bytes: number): string {
  if (!bytes || bytes <= 0) return '-'
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

function formatDate(value?: string): string {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString()
}

onMounted(async () => {
  document.addEventListener('visibilitychange', handleVisibilityChange)
  await Promise.all([loadS3Config(), loadImageStorageConfig(), loadSchedule(), loadBackups()])

  // 如果有正在 running 的备份，恢复轮询
  const runningBackup = backups.value.find(r => r.status === 'running')
  if (runningBackup) {
    creatingBackup.value = true
    startPolling(runningBackup.id)
  }
  const restoringBackup = backups.value.find(r => r.restore_status === 'running')
  if (restoringBackup) {
    restoringId.value = restoringBackup.id
    startRestorePolling(restoringBackup.id)
  }
})

onBeforeUnmount(() => {
  disposed = true
  closeAction()
  stopPolling()
  stopRestorePolling()
  document.removeEventListener('visibilitychange', handleVisibilityChange)
})
</script>

<style scoped>
.backup-overview-panel {
  position: relative;
  overflow: hidden;
}

.backup-admin-page {
  min-width: 0;
  color: var(--p-color-text);
  font: var(--p-type-body);
}

.backup-overview-metrics {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 0.5rem;
}

.backup-overview-panel::after {
  display: none;
}

.backup-icon-shell {
  display: inline-flex;
  width: 2.5rem;
  height: 2.5rem;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-control);
  background: var(--p-color-surface-muted) !important;
  color: var(--p-color-text-secondary) !important;
  box-shadow: none;
}

.backup-check-row {
  display: inline-flex;
  align-items: center;
  gap: var(--p-space-8);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-control);
  background: var(--p-color-surface-muted) !important;
  color: var(--p-color-text) !important;
  padding: var(--p-space-8) var(--p-space-12);
  font: var(--p-type-label);
}

.backup-check-row input {
  width: 1rem;
  height: 1rem;
  accent-color: var(--p-color-brand);
}

.backup-records-table thead {
  background: var(--p-color-surface-muted) !important;
}

.backup-records-table th {
  border-bottom: 1px solid var(--p-color-border-subtle) !important;
  padding: var(--p-space-12) var(--p-space-16);
  color: var(--p-color-text-secondary);
  font: var(--p-type-label);
  font-weight: 600;
}

.backup-records-table td {
  border-bottom: 1px solid var(--p-color-border-subtle);
  padding: var(--p-space-12) var(--p-space-16);
  color: var(--p-color-text);
}

.backup-records-table tbody tr:hover {
  background: var(--p-color-hover) !important;
}

.backup-status {
  display: inline-flex;
  align-items: center;
  min-height: 1.5rem;
  padding-inline: var(--p-space-8);
  border: 1px solid transparent;
  border-radius: 999px;
  font: var(--p-type-caption);
  font-weight: 600;
}

.backup-status-success {
  border-color: color-mix(in srgb, var(--p-color-success) 28%, var(--p-color-border-subtle));
  background: var(--p-color-success-soft);
  color: var(--p-color-success);
}

.backup-status-running {
  border-color: color-mix(in srgb, var(--p-color-brand) 28%, var(--p-color-border-subtle));
  background: var(--p-color-brand-soft);
  color: var(--p-color-brand);
}

.backup-status-danger {
  border-color: color-mix(in srgb, var(--p-color-danger) 28%, var(--p-color-border-subtle));
  background: var(--p-color-danger-soft);
  color: var(--p-color-danger);
}

.backup-status-neutral {
  border-color: var(--p-color-border-subtle);
  background: var(--p-color-surface-muted);
  color: var(--p-color-text-secondary);
}

.modal-enter-active,
.modal-leave-active {
  transition: opacity 0.2s ease;
}
.modal-enter-from,
.modal-leave-to {
  opacity: 0;
}

@media (max-width: 640px) {
  .backup-overview-metrics {
    justify-content: flex-start;
    width: 100%;
  }
}
.backup-record-actions, .backup-parts li, .backup-guide h3 {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--p-space-8);
}
.backup-records-table { min-width: 800px; }
.backup-record td { overflow-wrap: anywhere; }
.backup-guide, .backup-guide section, .backup-password-form {
  display: grid;
  min-width: 0;
  gap: var(--p-space-16);
  color: var(--p-color-text);
  font: var(--p-type-body);
  overflow-wrap: anywhere;
}
.backup-guide section { gap: var(--p-space-8); }
.backup-guide h3 { font-weight: 600; }
.backup-guide h3 span { color: var(--p-color-text-secondary); font-variant-numeric: tabular-nums; }
.backup-guide ol { list-style: decimal; padding-inline-start: var(--p-space-20); }
.backup-guide-note, .backup-guide section > code, .backup-target {
  display: block;
  padding: var(--p-space-12);
  border-radius: var(--p-radius-control);
  background: var(--p-color-surface-muted);
  color: var(--p-color-text);
  overflow-wrap: anywhere;
  font-size: 13px;
}
.backup-guide dl > div, .backup-parts li {
  padding-block: var(--p-space-8);
  border-bottom: 1px solid var(--p-color-border-subtle);
  justify-content: space-between;
}
.backup-guide dl > div { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 2fr); gap: var(--p-space-12); }
.backup-guide dt, .backup-parts small { color: var(--p-color-text-secondary); }
.backup-parts a { display: inline-flex; align-items: center; min-height: max(36px, var(--p-target)); color: var(--p-color-text); text-decoration: underline; }
@media (max-width: 1023px) {
  .backup-records-table, .backup-records-table tbody, .backup-records-table tr { display: block; min-width: 0; }
  .backup-records-table thead { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
  .backup-records-table tbody .backup-record { display: grid; padding-block: var(--p-space-12); gap: var(--p-space-8); }
  .backup-records-table tbody .backup-record td {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 2fr);
    gap: 0 var(--p-space-12);
    padding: 0;
    min-width: 0;
    border: 0;
    font: var(--p-type-caption);
  }
  .backup-record td::before { content: attr(data-label); color: var(--p-color-text-secondary); grid-row: 1 / span 3; }
  .backup-record td > * { grid-column: 2; justify-self: start; }
  .backup-records-table tbody .backup-record td:last-child { display: block; }
  .backup-record td:last-child::before { display: none; }
  .backup-record-actions > * { flex: 1 1 auto; min-height: 44px; }
  .backup-parts a { min-height: 44px; }
}
</style>
