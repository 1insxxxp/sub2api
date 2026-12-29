<template>
  <div class="passion-ui setup-page" v-bind="appearance">
    <header class="setup-header"><PublicLogo width="32" height="32" /><strong>PassionAPI</strong><PublicPreferences /></header>
    <main>
      <PPageHeader :title="t('setup.title')" :description="t('setup.description')" />
      <ol class="setup-steps" :aria-label="t('setup.title')">
        <li v-for="(step, index) in steps" :key="step.id" :aria-current="currentStep === index ? 'step' : undefined" :data-complete="index < currentStep">
          <span class="step-index" aria-hidden="true"><PIcon v-if="index < currentStep" name="check" size="small" /><template v-else>{{ index + 1 }}</template></span>
          <span>{{ step.title }}</span>
        </li>
      </ol>
      <form class="setup-form" @submit.prevent="currentStep < 3 ? nextStep() : performInstall()">
        <h2 ref="stepHeading" tabindex="-1">{{ steps[currentStep].title }}</h2>
        <p class="p-help">{{ t(`setup.${steps[currentStep].id}.description`) }}</p>
        <fieldset :disabled="installing || installSuccess">
          <template v-if="currentStep === 0">
            <PFormField id="database-host" v-slot="field" :label="t('setup.database.host')" required>
              <PInput :id="field.controlId" v-model="formData.database.host" placeholder="localhost" autocomplete="off" spellcheck="false" required />
            </PFormField>
            <PFormField id="database-port" v-slot="field" :label="t('setup.database.port')" required>
              <PNumberInput :id="field.controlId" :model-value="formData.database.port" :aria-invalid="field.invalid" :aria-describedby="field.describedBy"
                :min="1" :max="65535" :step="1" :precision="0" required @update:model-value="formData.database.port = $event ?? Number.NaN" />
            </PFormField>
            <PFormField id="database-user" v-slot="field" :label="t('setup.database.username')" required>
              <PInput :id="field.controlId" v-model="formData.database.user" autocomplete="off" spellcheck="false" required />
            </PFormField>
            <PFormField id="database-password" v-slot="field" :label="t('setup.database.password')">
              <PInput :id="field.controlId" v-model="formData.database.password" type="password" autocomplete="new-password" />
            </PFormField>
            <PFormField id="database-name" v-slot="field" :label="t('setup.database.databaseName')" required>
              <PInput :id="field.controlId" v-model="formData.database.dbname" autocomplete="off" spellcheck="false" required />
            </PFormField>
            <PFormField id="database-ssl" v-slot="field" :label="t('setup.database.sslMode')">
              <PSelect :id="field.controlId" v-model="formData.database.sslmode" :label="t('setup.database.sslMode')" :options="sslOptions" />
            </PFormField>
            <div class="connection-result">
              <PButton data-test="setup-test-db" :loading="testingDb" :disabled="!validDatabase" @click="testDatabaseConnection">
                <template #leading><PIcon :name="dbConnected ? 'check' : 'refresh'" size="small" /></template>
                {{ t(testingDb ? 'setup.status.testing' : 'setup.status.testConnection') }}
              </PButton>
              <PBadge v-if="dbConnected" tone="success" role="status">{{ t('setup.status.success') }}</PBadge>
            </div>
          </template>
          <template v-else-if="currentStep === 1">
            <PFormField id="redis-host" v-slot="field" :label="t('setup.redis.host')" required>
              <PInput :id="field.controlId" v-model="formData.redis.host" placeholder="localhost" autocomplete="off" spellcheck="false" required />
            </PFormField>
            <PFormField id="redis-port" v-slot="field" :label="t('setup.redis.port')" required>
              <PNumberInput :id="field.controlId" :model-value="formData.redis.port" :aria-invalid="field.invalid" :aria-describedby="field.describedBy"
                :min="1" :max="65535" :step="1" :precision="0" required @update:model-value="formData.redis.port = $event ?? Number.NaN" />
            </PFormField>
            <PFormField id="redis-user" v-slot="field" :label="t('setup.redis.username')">
              <PInput :id="field.controlId" v-model="formData.redis.username" autocomplete="off" spellcheck="false" :placeholder="t('setup.redis.usernamePlaceholder')" />
            </PFormField>
            <PFormField id="redis-password" v-slot="field" :label="t('setup.redis.password')">
              <PInput :id="field.controlId" v-model="formData.redis.password" type="password" autocomplete="new-password" />
            </PFormField>
            <PFormField id="redis-db" v-slot="field" :label="t('setup.redis.database')" required>
              <PNumberInput :id="field.controlId" :model-value="formData.redis.db" :aria-invalid="field.invalid" :aria-describedby="field.describedBy"
                :min="0" :step="1" :precision="0" required @update:model-value="formData.redis.db = $event ?? Number.NaN" />
            </PFormField>
            <div class="setup-tls">
              <PSwitch v-model="formData.redis.enable_tls" :label="t('setup.redis.enableTls')" aria-describedby="tls-help" />
              <p id="tls-help" class="p-help">{{ t('setup.redis.enableTlsHint') }}</p>
            </div>
            <div class="connection-result">
              <PButton data-test="setup-test-redis" :loading="testingRedis" :disabled="!validRedis" @click="testRedisConnection">
                <template #leading><PIcon :name="redisConnected ? 'check' : 'refresh'" size="small" /></template>
                {{ t(testingRedis ? 'setup.status.testing' : 'setup.status.testConnection') }}
              </PButton>
              <PBadge v-if="redisConnected" tone="success" role="status">{{ t('setup.status.success') }}</PBadge>
            </div>
          </template>
          <template v-else-if="currentStep === 2">
            <PFormField id="admin-email" v-slot="field" class="setup-full" :label="t('setup.admin.email')" required>
              <PInput :id="field.controlId" v-model="formData.admin.email" type="email" autocomplete="username" spellcheck="false" required />
            </PFormField>
            <PFormField id="admin-password" v-slot="field" :label="t('setup.admin.password')" :help="t('setup.admin.passwordPlaceholder')" required>
              <PInput :id="field.controlId" v-model="formData.admin.password" type="password" autocomplete="new-password" minlength="8" :aria-describedby="field.describedBy" required />
            </PFormField>
            <PFormField id="admin-confirm" v-slot="field" :label="t('setup.admin.confirmPassword')"
              :error="confirmPassword && confirmPassword !== formData.admin.password ? t('setup.admin.passwordMismatch') : ''" required>
              <PInput :id="field.controlId" v-model="confirmPassword" type="password" autocomplete="new-password" :aria-describedby="field.describedBy" :aria-invalid="field.invalid" required />
            </PFormField>
          </template>
          <dl v-else class="setup-review setup-full">
            <div><dt>{{ t('setup.ready.database') }}</dt><dd>{{ formData.database.user }}@{{ formData.database.host }}:{{ formData.database.port }}/{{ formData.database.dbname }}</dd></div>
            <div><dt>{{ t('setup.database.sslMode') }}</dt><dd>{{ sslOptions.find(option => option.value === formData.database.sslmode)?.label }}</dd></div>
            <div><dt>{{ t('setup.ready.redis') }}</dt><dd>{{ formData.redis.host }}:{{ formData.redis.port }} / {{ formData.redis.db }}</dd></div>
            <div><dt>{{ t('setup.redis.enableTls') }}</dt><dd>{{ t(formData.redis.enable_tls ? 'common.enabled' : 'common.disabled') }}</dd></div>
            <div><dt>{{ t('setup.ready.adminEmail') }}</dt><dd>{{ formData.admin.email }}</dd></div>
          </dl>
        </fieldset>
        <PInlineAlert v-if="errorMessage" tone="danger" urgent>{{ errorMessage }}</PInlineAlert>
        <PInlineAlert v-if="installSuccess" :tone="serviceReady ? 'success' : 'info'" :title="t('setup.status.completed')">
          <div class="setup-status"><PSpinner v-if="waiting" :label="t('setup.status.restarting')" />
            <span>{{ t(serviceReady ? 'setup.status.redirecting' : 'setup.status.restarting') }}</span>
          </div>
          <template v-if="!waiting && !serviceReady" #actions>
            <PButton data-test="setup-recheck" @click="waitForServiceRestart">{{ t('common.retry') }}</PButton>
          </template>
        </PInlineAlert>
        <footer v-if="!installSuccess" class="setup-actions">
          <PButton v-if="currentStep > 0" data-test="setup-back" :disabled="installing" @click="backStep">
            <template #leading><PIcon name="chevronLeft" size="small" /></template>{{ t('common.back') }}
          </PButton>
          <PButton v-if="currentStep < 3" data-test="setup-next" type="submit" variant="primary" :disabled="!canProceed">
            {{ t('common.next') }}<template #trailing><PIcon name="chevronRight" size="small" /></template>
          </PButton>
          <PButton v-else data-test="setup-install" type="submit" variant="primary" :disabled="!readyToInstall" :loading="installing">
            {{ t(installing ? 'setup.status.installing' : 'setup.status.completeInstallation') }}
          </PButton>
        </footer>
      </form>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, nextTick, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import { testDatabase, testRedis, install, type InstallRequest } from '@/api/setup'
import { buildGatewayUrl } from '@/api/client'
import { PBadge, PButton, PFormField, PIcon, PInlineAlert, PInput, PNumberInput, PPageHeader, PSelect, PSpinner, PSwitch } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import PublicLogo from '@/components/layout/PublicLogo.vue'
import PublicPreferences from '@/components/layout/PublicPreferences.vue'

const { t } = useI18n()
const appearance = usePassionAppearance()
const stepHeading = ref<HTMLElement>()
const sslOptions = computed(() => [
  { value: 'disable', label: t('setup.database.ssl.disable') },
  { value: 'require', label: t('setup.database.ssl.require') },
  { value: 'verify-ca', label: t('setup.database.ssl.verifyCa') },
  { value: 'verify-full', label: t('setup.database.ssl.verifyFull') }
])

const steps = computed(() => [
  { id: 'database', title: t('setup.database.title') },
  { id: 'redis', title: t('setup.redis.title') },
  { id: 'admin', title: t('setup.admin.title') },
  { id: 'ready', title: t('setup.ready.title') }
])

const currentStep = ref(0)
const errorMessage = ref('')
const installSuccess = ref(false)

// Connection test states
const testingDb = ref(false)
const testingRedis = ref(false)
const testedDatabase = ref('')
const testedRedis = ref('')
const installing = ref(false)
const confirmPassword = ref('')
const serviceReady = ref(false)
const waiting = ref(false)
const readyController = new AbortController()
let disposed = false
let timer: ReturnType<typeof setTimeout> | undefined
let resumeDelay: ((value: boolean) => void) | undefined

// Default server port
const getCurrentPort = (): number => {
  const port = window.location.port
  if (port) {
    return parseInt(port, 10)
  }

  return window.location.protocol === 'https:' ? 443 : 80
}

const formData = reactive<InstallRequest>({
  database: {
    host: 'localhost',
    port: 5432,
    user: 'postgres',
    password: '',
    dbname: 'sub2api',
    sslmode: 'disable'
  },
  redis: {
    host: 'localhost',
    port: 6379,
    username: '',
    password: '',
    db: 0,
    enable_tls: false
  },
  admin: {
    email: '',
    password: ''
  },
  server: {
    host: '0.0.0.0',
    port: getCurrentPort(), // Use current port from browser
    mode: 'release'
  }
})

const databaseFingerprint = computed(() => JSON.stringify(formData.database))
const redisFingerprint = computed(() => JSON.stringify(formData.redis))
const validPort = (port: number) => Number.isInteger(port) && port >= 1 && port <= 65535
const validDatabase = computed(() => !!formData.database.host.trim() && !!formData.database.user.trim() && !!formData.database.dbname.trim() && validPort(formData.database.port))
const validRedis = computed(() => !!formData.redis.host.trim() && validPort(formData.redis.port) && Number.isInteger(formData.redis.db) && formData.redis.db >= 0)
const dbConnected = computed(() => validDatabase.value && testedDatabase.value === databaseFingerprint.value)
const redisConnected = computed(() => validRedis.value && testedRedis.value === redisFingerprint.value)
const validAdmin = computed(() => !!formData.admin.email.trim() && formData.admin.password.length >= 8 && formData.admin.password === confirmPassword.value)
const readyToInstall = computed(() => dbConnected.value && redisConnected.value && validAdmin.value)

const canProceed = computed(() => {
  switch (currentStep.value) {
    case 0:
      return dbConnected.value && !testingDb.value
    case 1:
      return redisConnected.value && !testingRedis.value
    case 2:
      return validAdmin.value
    default:
      return true
  }
})

async function testDatabaseConnection() {
  if (testingDb.value || !validDatabase.value) return
  testingDb.value = true
  errorMessage.value = ''
  testedDatabase.value = ''
  const snapshot = { ...formData.database }

  try {
    await testDatabase(snapshot)
    if (!disposed) testedDatabase.value = JSON.stringify(snapshot)
  } catch (error: unknown) {
    const err = error as { response?: { data?: { detail?: string; message?: string } }; message?: string }
    errorMessage.value =
      err.response?.data?.detail || err.response?.data?.message || err.message || 'Connection failed'
  } finally {
    testingDb.value = false
  }
}

async function testRedisConnection() {
  if (testingRedis.value || !validRedis.value) return
  testingRedis.value = true
  errorMessage.value = ''
  testedRedis.value = ''
  const snapshot = { ...formData.redis }

  try {
    await testRedis(snapshot)
    if (!disposed) testedRedis.value = JSON.stringify(snapshot)
  } catch (error: unknown) {
    const err = error as { response?: { data?: { detail?: string; message?: string } }; message?: string }
    errorMessage.value =
      err.response?.data?.detail || err.response?.data?.message || err.message || 'Connection failed'
  } finally {
    testingRedis.value = false
  }
}

function nextStep() {
  if (canProceed.value && currentStep.value < 3) {
    errorMessage.value = ''
    currentStep.value++
    focusStep()
  }
}

function focusStep() { void nextTick(() => stepHeading.value?.focus()) }
function backStep() {
  if (installing.value || installSuccess.value) return
  currentStep.value = Math.max(0, currentStep.value - 1)
  errorMessage.value = ''
  focusStep()
}

async function performInstall() {
  if (installing.value || installSuccess.value || !readyToInstall.value || currentStep.value !== 3) return
  installing.value = true
  errorMessage.value = ''

  try {
    await install({ database: { ...formData.database }, redis: { ...formData.redis }, admin: { ...formData.admin }, server: { ...formData.server } })
    if (disposed) return
    installSuccess.value = true
    // Start polling for service restart
    void waitForServiceRestart()
  } catch (error: unknown) {
    const err = error as { response?: { data?: { detail?: string; message?: string } }; message?: string }
    errorMessage.value =
      err.response?.data?.detail || err.response?.data?.message || err.message || 'Installation failed'
  } finally {
    installing.value = false
  }
}

// Wait for service to restart and become available
async function waitForServiceRestart() {
  if (waiting.value || disposed || !installSuccess.value) return
  waiting.value = true
  errorMessage.value = ''
  const maxAttempts = 60 // Increase to 60 attempts, ~60 seconds max
  const interval = 1000 // 1 second between attempts

  // Wait a moment for the service to start restarting
  if (!await delay(3000)) return

  for (let attempt = 0; attempt < maxAttempts; attempt++) {
    try {
      // Use setup status endpoint as it tells us the real mode
      // Service might return 404 or connection refused while restarting
      const response = await fetch(buildGatewayUrl('/setup/status'), {
        method: 'GET',
        cache: 'no-store',
        signal: readyController.signal
      })

      if (response.ok) {
        const data = await response.json()
        // If needs_setup is false, service has restarted in normal mode
        if (data.data?.needs_setup === false && !disposed) {
          serviceReady.value = true
          waiting.value = false
          if (await delay(1500)) window.location.href = '/login'
          return
        }
      }
    } catch {
      // Service not ready or network error during restart, continue polling
    }

    if (!await delay(interval)) return
  }

  // If we reach here, service didn't restart in time
  // Show a message to refresh manually
  errorMessage.value = t('setup.status.timeout')
  waiting.value = false
}

function delay(milliseconds: number): Promise<boolean> {
  if (disposed) return Promise.resolve(false)
  return new Promise(resolve => {
    resumeDelay = resolve
    timer = setTimeout(() => { resumeDelay = undefined; resolve(!disposed) }, milliseconds)
  })
}

onBeforeUnmount(() => {
  disposed = true
  readyController.abort()
  clearTimeout(timer)
  resumeDelay?.(false)
})
</script>

<style scoped>
.setup-page { min-height: 100svh; padding-inline: var(--p-gutter); }
.setup-header, .setup-steps li, .connection-result, .setup-actions, .setup-status { display: flex; align-items: center; gap: var(--p-space-8); }
.setup-header { max-width: var(--p-layout-content-max); min-height: var(--p-size-header); margin-inline: auto; }
.setup-header .public-preferences { margin-inline-start: auto; }
main { max-width: var(--p-layout-form-max); margin-inline: auto; padding-block: var(--p-space-40); }
.setup-steps { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); list-style: none; padding: 0; margin: var(--p-space-24) 0; }
.setup-steps li { padding-block: var(--p-space-12); border-block-end: 2px solid var(--p-color-border-subtle); color: var(--p-color-text-secondary); font: var(--p-type-label); }
.setup-steps li[aria-current] { border-color: var(--p-color-text); color: var(--p-color-text); font-weight: 600; }
.setup-steps li[data-complete=true] { border-color: var(--p-color-success); }
.step-index { width: var(--p-space-24); height: var(--p-space-24); display: grid; place-items: center; flex: none; }
.setup-form { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-12); }
.setup-form fieldset { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-20) var(--p-space-16); min-width: 0; margin: var(--p-space-12) 0 0; padding: 0; border: 0; }
.setup-full, .connection-result { grid-column: 1 / -1; }
.setup-tls { display: grid; align-content: center; gap: var(--p-space-4); }
.setup-review { margin: 0; }
.setup-review > div { display: flex; justify-content: space-between; align-items: baseline; gap: var(--p-space-24); padding-block: var(--p-space-12); border-block-end: 1px solid var(--p-color-border-subtle); }
.setup-review dt { color: var(--p-color-text-secondary); }
.setup-review dd { font: var(--p-type-code); text-align: end; }
.setup-actions { padding-block: var(--p-space-16); border-block-start: 1px solid var(--p-color-border-subtle); }
.setup-actions > :last-child { margin-inline-start: auto; }
.setup-form :deep(.p-message .p-button) { margin-block-start: var(--p-space-12); }
@media (max-width: 639px) {
  main { padding-block: var(--p-space-24); }
  .setup-steps li { flex-direction: column; align-items: start; padding-inline-end: var(--p-space-4); gap: var(--p-space-4); }
  .setup-form fieldset { grid-template-columns: minmax(0, 1fr); }
  .setup-review > div { display: grid; gap: var(--p-space-4); }
  .setup-review dd { text-align: start; }
}
</style>
