<template>
  <AppLayout>
    <div class="plugins-page passion-ui" v-bind="appearance">
      <PPageHeader :title="t('admin.plugins.title')" :description="t('admin.plugins.description')">
        <template #actions>
          <input
            ref="fileInput"
            hidden
            type="file"
            accept=".s2plugin,application/zip"
            :aria-label="t('admin.plugins.upload')"
            @change="handleFileSelected"
          />
          <PButton
            data-test="plugin-upload"
            variant="primary"
            :loading="uploading"
            @click="fileInput?.click()"
          >
            <template #leading><PIcon name="upload" size="small" /></template>
            {{ uploading ? t("common.processing") : t("admin.plugins.upload") }}
          </PButton>
          <PIconButton
            data-test="plugin-refresh"
            icon="refresh"
            :label="t('common.refresh')"
            :loading="loading"
            @click="loadPlugins"
          />
        </template>
      </PPageHeader>

      <details class="plugin-notes">
        <summary>{{ t('admin.plugins.operatingNotes') }}</summary>
        <ul>
          <li>{{ t('admin.plugins.onlyOpenAI') }}</li>
          <li>{{ t('admin.plugins.noAccountCoupling') }}</li>
          <li>{{ t('admin.plugins.uploadHint') }}</li>
          <li>{{ t('admin.plugins.runtimeNotice') }}</li>
          <li>{{ t('admin.plugins.menuNotice') }}</li>
        </ul>
      </details>

      <PErrorState
        v-if="loadError"
        data-test="plugin-list-error"
        :title="t('admin.plugins.loadFailed')"
        :message="loadError"
        retryable
        :retry-label="t('common.retry')"
        :retrying="loading"
        @retry="loadPlugins"
      />
      <div v-if="loading && plugins.length === 0" class="plugin-loading" role="status" :aria-label="t('common.loading')">
        <PSkeleton v-for="row in 2" :key="row" height="200px" shape="rect" />
        <span class="sr-only">{{ t('common.loading') }}</span>
      </div>
      <PEmptyState
        v-else-if="!loadError && plugins.length === 0"
        icon="cube"
        :title="t('admin.plugins.empty')"
        :description="t('admin.plugins.emptyHint')"
      >
        <template #action><PButton :loading="uploading" @click="fileInput?.click()"><template #leading><PIcon name="upload" size="small" /></template>{{ t('admin.plugins.upload') }}</PButton></template>
      </PEmptyState>

      <div v-if="plugins.length" class="plugin-grid" :aria-busy="loading">
        <article
          v-for="plugin in plugins"
          :key="plugin.id"
          class="plugin-card"
          :aria-labelledby="`plugin-title-${plugin.id}`"
          :data-plugin-id="plugin.id"
        >
          <header class="plugin-card-header">
            <div class="plugin-identity">
              <div class="plugin-title-row">
                <h2 :id="`plugin-title-${plugin.id}`" dir="auto">{{ plugin.name }}</h2>
                <span class="plugin-version" dir="auto">v{{ plugin.version }}</span>
              </div>
              <p class="plugin-key" dir="auto">{{ plugin.plugin_key }}<span v-if="plugin.author"> · {{ plugin.author }}</span></p>
            </div>
            <PIconButton
              data-test="plugin-configure"
              icon="cog"
              :label="t('admin.plugins.configTitle', { name: plugin.name })"
              @click="openConfiguration(plugin)"
            />
          </header>
          <p v-if="plugin.description" class="plugin-description" dir="auto">{{ plugin.description }}</p>
          <div class="plugin-state"><PBadge :tone="stateTone(plugin.state)">{{ t(`admin.plugins.${plugin.state}`) }}</PBadge><PBadge :tone="plugin.signature_status === 'trusted' ? 'neutral' : 'warning'">{{ t('admin.plugins.signature') }} · {{ t(`admin.plugins.${plugin.signature_status}`) }}</PBadge></div>

          <div class="plugin-card-status">
            <section class="plugin-compatibility" :aria-labelledby="`plugin-compatibility-${plugin.id}`">
              <h3 :id="`plugin-compatibility-${plugin.id}`">{{ t('admin.plugins.compatibility') }}</h3>
              <PBadge :tone="compatibilityTone(plugin.compatibility.status)">{{ t(`admin.plugins.${plugin.compatibility.status}`) }}</PBadge>
              <p v-if="plugin.compatibility.message" class="plugin-message" dir="auto">{{ plugin.compatibility.message }}</p>
              <dl class="plugin-versions">
                <dt>{{ t('admin.plugins.currentVersion') }}</dt><dd dir="auto">{{ plugin.compatibility.current_sub2api_version }}</dd>
                <dt>{{ t('admin.plugins.requiredVersion') }}</dt><dd dir="auto">{{ plugin.compatibility.required_sub2api_version }}</dd>
                <dt>{{ t('admin.plugins.recommendedVersion') }}</dt><dd dir="auto">{{ plugin.compatibility.recommended_sub2api_version || '—' }}</dd>
              </dl>
            </section>

            <section class="plugin-runtime" :aria-labelledby="`plugin-runtime-${plugin.id}`">
              <h3 :id="`plugin-runtime-${plugin.id}`">{{ t('admin.plugins.runtime') }}</h3>
              <PBadge :tone="plugin.runtime_healthy ? 'success' : 'neutral'">{{ t(plugin.runtime_healthy ? 'admin.plugins.healthy' : 'admin.plugins.unhealthy') }}</PBadge>
              <p v-if="plugin.last_error" class="plugin-message p-danger" dir="auto">{{ plugin.last_error }}</p>
              <p v-else-if="plugin.runtime_message" class="plugin-message" dir="auto">{{ plugin.runtime_message }}</p>
            </section>
          </div>

          <div class="plugin-rollout">
            <div class="plugin-rollout-heading"><label :for="`plugin-rollout-${plugin.id}`">{{ t('admin.plugins.rollout') }}</label><output :for="`plugin-rollout-${plugin.id}`">{{ rolloutValues[plugin.id] ?? currentRollout(plugin) }}%</output></div>
            <input
              :id="`plugin-rollout-${plugin.id}`"
              :value="rolloutValues[plugin.id] ?? currentRollout(plugin)"
              type="range"
              min="1"
              max="100"
              step="1"
              :aria-valuetext="`${rolloutValues[plugin.id] ?? currentRollout(plugin)}%`"
              :disabled="hasEnabledBinding(plugin)"
              @input="setRollout(plugin.id, $event)"
            />
          </div>

          <footer class="plugin-actions">
            <PButton
              data-test="plugin-test"
              :disabled="busyID === plugin.id"
              @click="testPlugin(plugin)"
            >
              <template #leading><PIcon name="beaker" size="small" /></template>
              {{ t("admin.plugins.test") }}
            </PButton>
            <PButton
              v-if="hasEnabledBinding(plugin)"
              data-test="plugin-disable"
              :disabled="busyID === plugin.id"
              @click="disablePlugin(plugin)"
            >
              <template #leading><PIcon name="ban" size="small" /></template>
              {{ t("admin.plugins.disable") }}
            </PButton>
            <PButton
              v-else
              data-test="plugin-enable"
              variant="primary"
              :disabled="
                busyID === plugin.id ||
                plugin.state === 'starting' ||
                !plugin.compatibility.compatible
              "
              @click="enablePlugin(plugin)"
            >
              <template #leading><PIcon name="play" size="small" /></template>
              {{ t("admin.plugins.enable") }}
            </PButton>
            <PIconButton
              data-test="plugin-uninstall"
              icon="trash"
              variant="danger"
              :label="t('admin.plugins.uninstall')"
              :disabled="busyID === plugin.id || hasEnabledBinding(plugin)"
              @click="uninstallPlugin(plugin)"
            />
          </footer>
        </article>
      </div>

      <PDialog
        :open="configPlugin !== null"
        :title="
          t('admin.plugins.configTitle', { name: configPlugin?.name || '' })
        "
        :close-label="t('common.close')"
        width="full"
        @close="closeConfiguration"
      >
        <div
          class="plugin-ui-container"
          :style="{ height: `${iframeHeight}px` }"
          :aria-busy="uiLoading"
        >
          <div v-if="uiLoading" class="plugin-ui-status"><PSpinner :label="t('admin.plugins.loadingUI')" /><span>{{ t('admin.plugins.loadingUI') }}</span></div>
          <PErrorState v-if="uiError" class="plugin-ui-status" :title="t('admin.plugins.uiUnavailable')" :message="uiError" retryable :retry-label="t('common.retry')" @retry="configPlugin && openConfiguration(configPlugin)" />
          <iframe
            v-if="uiSession"
            ref="pluginFrame"
            :src="uiSession.url"
            sandbox="allow-scripts"
            referrerpolicy="no-referrer"
            class="plugin-ui-frame"
            :title="
              t('admin.plugins.configTitle', { name: configPlugin?.name || '' })
            "
            @load="handlePluginFrameLoad"
          />
        </div>
      </PDialog>

      <ActionConfirmation />
      <TotpStepUpDialog :controller="pluginStepUp" />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import {
  adminAPI,
  type PluginInstallation,
  type PluginUISession,
} from "@/api/admin";
import { useAppStore } from "@/stores";
import AppLayout from "@/components/layout/AppLayout.vue";
import {
  PBadge,
  PButton,
  PDialog,
  PEmptyState,
  PErrorState,
  PIcon,
  PIconButton,
  PPageHeader,
  PSkeleton,
  PSpinner,
  type Tone,
} from "@/components/passion";
import { usePassionAppearance } from "@/composables/usePassionAppearance";
import { useActionConfirmation } from "@/composables/useActionConfirmation";
import TotpStepUpDialog from "@/components/auth/TotpStepUpDialog.vue";
import {
  isStepUpBlocked,
  isStepUpCancelled,
  stepUpBlockReason,
  useStepUp,
} from "@/composables/useStepUp";

interface PluginBridgeMessage {
  source?: string;
  bridge_token?: string;
  type?: string;
  request_id?: string;
  config?: unknown;
  height?: unknown;
  level?: unknown;
  message?: unknown;
}

const { t } = useI18n();
const appearance = usePassionAppearance();
const { ask, ActionConfirmation } = useActionConfirmation();
const appStore = useAppStore();
const pluginStepUp = useStepUp();
const plugins = ref<PluginInstallation[]>([]);
const loading = ref(false);
const loadError = ref("");
const uploading = ref(false);
const busyID = ref<number | null>(null);
const fileInput = ref<HTMLInputElement | null>(null);
const rolloutValues = ref<Record<number, number>>({});
const configPlugin = ref<PluginInstallation | null>(null);
const uiSession = ref<PluginUISession | null>(null);
const pluginFrame = ref<HTMLIFrameElement | null>(null);
const uiLoading = ref(false);
const uiError = ref("");
const iframeHeight = ref(640);
const pluginFrameLoaded = ref(false);
const pendingBridgeRequests = new Map<string, { timeout: number; request: PluginBridgeMessage }>();
let uiSessionVersion = 0;
let listRequestVersion = 0;

function errorMessage(error: unknown): string {
  if (typeof error === "object" && error !== null && "message" in error) {
    return String(
      (error as { message?: unknown }).message || t("common.unknownError"),
    );
  }
  return t("common.unknownError");
}

function reportSensitiveActionError(error: unknown): void {
  if (isStepUpCancelled(error)) return;
  if (isStepUpBlocked(error)) {
    appStore.showError(
      stepUpBlockReason(error) === "STEP_UP_ADMIN_API_KEY_FORBIDDEN"
        ? t("stepUp.adminApiKeyForbidden")
        : t("stepUp.notEnabled"),
    );
    return;
  }
  appStore.showError(errorMessage(error));
}

async function loadPlugins(): Promise<void> {
  const version = ++listRequestVersion;
  loading.value = true;
  loadError.value = "";
  try {
    const result = await adminAPI.plugins.list();
    if (version !== listRequestVersion) return;
    plugins.value = result;
    for (const plugin of plugins.value) {
      rolloutValues.value[plugin.id] = currentRollout(plugin);
    }
  } catch (error: unknown) {
    if (version === listRequestVersion) loadError.value = errorMessage(error);
  } finally {
    if (version === listRequestVersion) loading.value = false;
  }
}

async function handleFileSelected(event: Event): Promise<void> {
  const target = event.target as HTMLInputElement;
  const file = target.files?.[0];
  target.value = "";
  if (!file || !file.name.toLowerCase().endsWith(".s2plugin")) {
    appStore.showError(t("admin.plugins.fileRequired"));
    return;
  }
  uploading.value = true;
  try {
    await pluginStepUp.run(() => adminAPI.plugins.upload(file));
    appStore.showSuccess(t("admin.plugins.uploadSuccess"));
    await loadPlugins();
  } catch (error: unknown) {
    reportSensitiveActionError(error);
  } finally {
    uploading.value = false;
  }
}

function currentRollout(plugin: PluginInstallation): number {
  return (
    plugin.bindings.find(
      (binding) => binding.capability === "openai.oauth.outbound_transport.v1",
    )?.rollout_percent || 100
  );
}

function hasEnabledBinding(plugin: PluginInstallation): boolean {
  return plugin.bindings.some((binding) => binding.enabled);
}

function setRollout(id: number, event: Event): void {
  const value = Number((event.target as HTMLInputElement).value);
  rolloutValues.value[id] = Math.min(100, Math.max(1, value));
}

async function enablePlugin(plugin: PluginInstallation): Promise<void> {
  let acceptUntested = false;
  if (!plugin.compatibility.tested) {
    acceptUntested = await ask({ action: t("admin.plugins.enable"), subject: plugin.name, message: t("admin.plugins.confirmUntested") });
    if (!acceptUntested) return;
  }
  busyID.value = plugin.id;
  try {
    await pluginStepUp.run(() =>
      adminAPI.plugins.enable(
        plugin.id,
        rolloutValues.value[plugin.id] || 100,
        acceptUntested,
      ),
    );
    appStore.showSuccess(t("admin.plugins.enableSuccess"));
    await loadPlugins();
  } catch (error: unknown) {
    reportSensitiveActionError(error);
  } finally {
    busyID.value = null;
  }
}

async function disablePlugin(plugin: PluginInstallation): Promise<void> {
  if (!await ask({ action: t("admin.plugins.disable"), subject: plugin.name, message: t("admin.plugins.confirmDisable") })) return;
  busyID.value = plugin.id;
  try {
    await pluginStepUp.run(() => adminAPI.plugins.disable(plugin.id));
    appStore.showSuccess(t("admin.plugins.disableSuccess"));
    await loadPlugins();
  } catch (error: unknown) {
    reportSensitiveActionError(error);
  } finally {
    busyID.value = null;
  }
}

async function uninstallPlugin(plugin: PluginInstallation): Promise<void> {
  if (!await ask({ action: t("admin.plugins.uninstall"), subject: plugin.name, message: t("admin.plugins.confirmUninstall") })) return;
  busyID.value = plugin.id;
  try {
    await pluginStepUp.run(() => adminAPI.plugins.remove(plugin.id));
    appStore.showSuccess(t("admin.plugins.uninstallSuccess"));
    await loadPlugins();
  } catch (error: unknown) {
    reportSensitiveActionError(error);
  } finally {
    busyID.value = null;
  }
}

async function testPlugin(plugin: PluginInstallation): Promise<void> {
  busyID.value = plugin.id;
  try {
    const result = await pluginStepUp.run(() =>
      adminAPI.plugins.test(plugin.id),
    );
    if (result.success)
      appStore.showSuccess(result.message || t("admin.plugins.testSuccess"));
    else appStore.showError(result.message || t("common.error"));
  } catch (error: unknown) {
    reportSensitiveActionError(error);
  } finally {
    busyID.value = null;
  }
}

async function openConfiguration(plugin: PluginInstallation): Promise<void> {
  const version = ++uiSessionVersion;
  configPlugin.value = plugin;
  uiSession.value = null;
  pluginFrameLoaded.value = false;
  clearPendingBridgeRequests();
  uiLoading.value = true;
  uiError.value = "";
  iframeHeight.value = 640;
  try {
    const session = await adminAPI.plugins.createUISession(plugin.id);
    if (version !== uiSessionVersion) return;
    uiSession.value = session;
  } catch (error: unknown) {
    if (version !== uiSessionVersion) return;
    uiLoading.value = false;
    uiError.value = errorMessage(error);
  }
}

function closeConfiguration(): void {
  uiSessionVersion++;
  clearPendingBridgeRequests();
  pluginFrameLoaded.value = false;
  configPlugin.value = null;
  uiSession.value = null;
  uiLoading.value = false;
  uiError.value = "";
}

function clearPendingBridgeRequests(): void {
  for (const pending of pendingBridgeRequests.values()) window.clearTimeout(pending.timeout);
  pendingBridgeRequests.clear();
}

function handlePluginFrameLoad(): void {
  // A load can also be caused by a plugin navigating its iframe. Drop all
  // outstanding responses so a late config response is never sent to the new document.
  if (pluginFrameLoaded.value) clearPendingBridgeRequests();
  pluginFrameLoaded.value = true;
  uiLoading.value = false;
}

function registerBridgeRequest(requestID: string, request: PluginBridgeMessage): void {
  const timeout = window.setTimeout(() => {
    pendingBridgeRequests.delete(requestID);
  }, 30_000);
  pendingBridgeRequests.set(requestID, { timeout, request });
}

function postBridgeResult(
  request: PluginBridgeMessage,
  payload: Record<string, unknown>,
): void {
  if (!pluginFrame.value?.contentWindow || !uiSession.value) return;
  const requestID = typeof request.request_id === "string" ? request.request_id.trim() : "";
  const pending = pendingBridgeRequests.get(requestID);
  // A new frame session may reuse the same id while an older request is resolving.
  if (!requestID || pending?.request !== request) return;
  window.clearTimeout(pending.timeout);
  pendingBridgeRequests.delete(requestID);
  pluginFrame.value.contentWindow.postMessage(
    {
      source: "sub2api-plugin-host",
      bridge_token: uiSession.value.bridge_token,
      type: `${request.type}.result`,
      request_id: requestID,
      ...payload,
    },
    // The sandboxed iframe has an opaque origin, so no fixed target origin exists.
    // Pending request tracking plus load invalidation prevents cross-navigation leaks.
    "*",
  );
}

async function handleBridgeMessage(event: MessageEvent): Promise<void> {
  if (
    !uiSession.value ||
    !configPlugin.value ||
    event.source !== pluginFrame.value?.contentWindow ||
    event.origin !== "null"
  )
    return;
  const message = event.data as PluginBridgeMessage;
  if (
    !message ||
    message.source !== "sub2api-plugin-ui" ||
    message.bridge_token !== uiSession.value.bridge_token
  )
    return;

  const pluginID = configPlugin.value.id;
  const requestID = typeof message.request_id === "string" ? message.request_id.trim() : "";
  const expectsResponse =
    message.type === "config.load" ||
    message.type === "config.save" ||
    message.type === "config.test" ||
    message.type === "plugin.status";
  if (expectsResponse) {
    if (!requestID || pendingBridgeRequests.has(requestID)) return;
    registerBridgeRequest(requestID, message);
  }

  try {
    switch (message.type) {
      case "sub2api.plugin.ready":
        uiLoading.value = false;
        break;
      case "config.load": {
        const config = await adminAPI.plugins.getConfig(pluginID);
        postBridgeResult(message, { ok: true, config });
        break;
      }
      case "config.save": {
        if (
          !message.config ||
          typeof message.config !== "object" ||
          Array.isArray(message.config)
        ) {
          throw new Error(t("admin.plugins.bridgeRejected"));
        }
        const config = await pluginStepUp.run(() =>
          adminAPI.plugins.saveConfig(
            pluginID,
            message.config as Record<string, unknown>,
          ),
        );
        postBridgeResult(message, { ok: true, config });
        appStore.showSuccess(t("common.saved"));
        break;
      }
      case "config.test": {
        const result = await pluginStepUp.run(() =>
          adminAPI.plugins.test(pluginID),
        );
        postBridgeResult(message, { ok: result.success, result });
        // A successful result is delivered back to the plugin UI, which owns how it
        // presents it (inline status, or an explicit ui.notify). Only force a host
        // toast on failure so genuine errors are never silently dropped — plugins
        // may call config.test for lightweight status polling, not just as an
        // explicit "test" action, and those must not spam a success toast.
        if (!result.success)
          appStore.showError(result.message || t("common.error"));
        break;
      }
      case "plugin.status": {
        // Read-only runtime status (the plugin's Health snapshot). It has no side
        // effects, so it is intentionally NOT step-up gated and never raises a host
        // toast — the plugin UI renders it however it likes. This is the generic
        // channel for any plugin to surface live state without abusing config.test.
        const result = await adminAPI.plugins.status(pluginID);
        postBridgeResult(message, { ok: true, result });
        break;
      }
      case "ui.resize": {
        const height = Number(message.height);
        if (Number.isFinite(height))
          iframeHeight.value = Math.min(960, Math.max(520, Math.round(height)));
        break;
      }
      case "ui.notify": {
        const text =
          typeof message.message === "string"
            ? message.message.slice(0, 500)
            : "";
        if (!text) break;
        if (message.level === "error") appStore.showError(text);
        else if (message.level === "success") appStore.showSuccess(text);
        else appStore.showInfo(text);
        break;
      }
    }
  } catch (error: unknown) {
    if (isStepUpBlocked(error)) reportSensitiveActionError(error);
    postBridgeResult(message, {
      ok: false,
      error: isStepUpCancelled(error) ? t("common.cancel") : errorMessage(error),
    });
  }
}

function stateTone(state: PluginInstallation["state"]): Tone {
  if (state === "enabled") return "success";
  if (state === "error" || state === "incompatible") return "danger";
  if (state === "starting") return "warning";
  return "neutral";
}

function compatibilityTone(
  status: PluginInstallation["compatibility"]["status"],
): Tone {
  if (status === "compatible") return "success";
  if (status === "untested") return "warning";
  return "danger";
}

onMounted(() => {
  window.addEventListener("message", handleBridgeMessage);
  void loadPlugins();
});

onBeforeUnmount(() => {
  listRequestVersion++;
  window.removeEventListener("message", handleBridgeMessage);
  closeConfiguration();
});
</script>

<style scoped>
.plugins-page { min-width: 0; color: var(--p-color-text); }
@media (min-width: 1024px) {
  .plugins-page { padding-inline-end: var(--p-space-40); }
}
.plugin-notes { margin-block-end: var(--p-space-24); padding-block-end: var(--p-space-16); border-block-end: 1px solid var(--p-color-border-subtle); color: var(--p-color-text-secondary); font: var(--p-type-label); }
.plugin-notes summary { width: fit-content; min-height: var(--p-size-touch-target); padding-block: var(--p-space-8); cursor: pointer; color: var(--p-color-text); }
.plugin-notes summary:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; border-radius: var(--p-radius-small); }
.plugin-notes ul { display: grid; gap: var(--p-space-8); padding-inline-start: var(--p-space-20); margin-block-start: var(--p-space-8); list-style: disc; max-width: 96ch; }
.plugin-grid, .plugin-loading { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 460px), 1fr)); gap: var(--p-space-16); }
.plugin-card { display: flex; flex-direction: column; min-width: 0; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); padding: var(--p-space-20); }
.plugin-card-header, .plugin-title-row, .plugin-state, .plugin-actions, .plugin-rollout-heading { display: flex; align-items: center; gap: var(--p-space-8); }
.plugin-card-header { align-items: flex-start; justify-content: space-between; }
.plugin-identity { min-width: 0; }
.plugin-title-row, .plugin-state { flex-wrap: wrap; }
.plugin-title-row h2 { font: var(--p-type-section); overflow-wrap: anywhere; }
.plugin-version { font: var(--p-type-code); color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.plugin-key { margin-block-start: var(--p-space-4); font: var(--p-type-code); color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.plugin-card-header > .p-icon-button { flex: none; }
.plugin-description { margin-block-start: var(--p-space-12); font: var(--p-type-body); color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.plugin-state { margin-block-start: var(--p-space-16); }
.plugin-card-status { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-20); margin-block: var(--p-space-20); padding-block: var(--p-space-16); border-block: 1px solid var(--p-color-border-subtle); }
.plugin-card-status section { min-width: 0; }
.plugin-card-status h3 { margin-block-end: var(--p-space-8); color: var(--p-color-text-secondary); font: var(--p-type-label); font-weight: 500; }
.plugin-message { margin-block-start: var(--p-space-12); font: var(--p-type-label); color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.plugin-message.p-danger { color: var(--p-color-danger); }
.plugin-versions { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: var(--p-space-8); margin-block-start: var(--p-space-12); font: var(--p-type-label); }
.plugin-versions dt { color: var(--p-color-text-secondary); }
.plugin-versions dd { font: var(--p-type-code); overflow-wrap: anywhere; }
.plugin-rollout { margin-block-start: auto; }
.plugin-rollout-heading { justify-content: space-between; font: var(--p-type-label); }
.plugin-rollout-heading output { min-width: 4ch; text-align: end; font: var(--p-type-code); }
.plugin-rollout input { display: block; width: 100%; min-height: var(--p-size-touch-target); margin: 0; accent-color: var(--p-color-primary); }
.plugin-rollout input:disabled { cursor: not-allowed; }
.plugin-rollout input:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; }
.plugin-actions { justify-content: flex-end; flex-wrap: wrap; margin-block-start: var(--p-space-16); padding-block-start: var(--p-space-16); border-block-start: 1px solid var(--p-color-border-subtle); }
.plugin-ui-container { position: relative; min-height: 520px; background: var(--p-color-surface-muted); }
.plugin-ui-status { position: absolute; inset: 0; z-index: 1; display: flex; align-items: center; justify-content: center; gap: var(--p-space-12); padding: var(--p-space-20); color: var(--p-color-text-secondary); font: var(--p-type-body); background: var(--p-color-surface); }
.plugin-ui-status.p-error-state { flex-direction: column; }
.plugin-ui-frame { display: block; width: 100%; height: 100%; border: 0; background: var(--p-color-surface); }
@media (max-width: 600px) {
  .plugin-card { padding: var(--p-space-16); }
  .plugin-card-status { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-16); }
}
</style>
