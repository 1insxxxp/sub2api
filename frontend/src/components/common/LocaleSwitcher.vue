<template>
  <div class="locale-switcher relative" ref="dropdownRef">
    <PIconButton
      data-test="locale-switcher-trigger"
      icon="globe"
      :label="alternateLocale?.name ?? currentLocale?.name ?? t('common.locale')"
      :disabled="switching"
      aria-haspopup="menu"
      :aria-expanded="isOpen"
      @click="toggleDropdown"
    />

    <transition name="dropdown">
      <div
        v-if="isOpen"
        class="locale-menu-panel absolute right-0 z-50 mt-2 w-48 max-w-[calc(100vw-1rem)] overflow-hidden rounded-xl border border-slate-200 bg-white shadow-lg shadow-slate-950/10 ring-1 ring-slate-950/5 dark:border-white/10 dark:bg-slate-950 dark:shadow-black/30 dark:ring-white/10"
        role="menu"
      >
        <div class="locale-menu-header flex items-center justify-between border-b border-slate-100 px-3 py-2 dark:border-white/10">
          <p class="text-[11px] font-medium text-slate-500 dark:text-slate-400">{{ t('common.locale') }}</p>
          <p class="text-xs font-semibold text-slate-700 dark:text-slate-200">{{ currentLocale?.name }}</p>
        </div>
        <div class="space-y-0.5 p-1.5">
          <button
            v-for="locale in availableLocales"
            :key="locale.code"
            :disabled="switching"
            @click="selectLocale(locale.code)"
            class="locale-menu-item flex min-h-10 w-full items-center gap-2 rounded-lg px-2.5 py-2 text-sm font-medium text-slate-700 transition-colors duration-150 hover:bg-slate-50 hover:text-slate-950 dark:text-slate-200 dark:hover:bg-white/[0.06] dark:hover:text-white"
            :class="{
              'bg-blue-50 text-blue-700 dark:bg-blue-500/10 dark:text-blue-200':
                locale.code === currentLocaleCode
            }"
            role="menuitemradio"
            :aria-checked="locale.code === currentLocaleCode"
          >
            <span class="flex h-6 w-6 items-center justify-center rounded-md bg-slate-100 text-[13px] text-slate-600 dark:bg-white/[0.06] dark:text-slate-200">{{ locale.flag }}</span>
            <span class="min-w-0 flex-1">
              <span class="block truncate">{{ locale.name }}</span>
              <span class="block text-[10px] font-medium uppercase tracking-[0.08em] text-slate-400 dark:text-slate-500">{{ locale.code }}</span>
            </span>
            <span
              class="flex h-5 w-5 items-center justify-center rounded-md transition-colors duration-150"
              :class="locale.code === currentLocaleCode
                ? 'text-blue-600 dark:text-blue-200'
                : 'text-transparent'"
            >
              <Icon v-if="locale.code === currentLocaleCode" name="check" size="sm" />
            </span>
          </button>
        </div>
      </div>
    </transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import { PIconButton } from '@/components/passion'
import Icon from '@/components/icons/Icon.vue'
import { setLocale, availableLocales } from '@/i18n'

const { locale, t } = useI18n()

const isOpen = ref(false)
const dropdownRef = ref<HTMLElement | null>(null)
const switching = ref(false)

const currentLocaleCode = computed(() => locale.value)
const currentLocale = computed(() => availableLocales.find((l) => l.code === locale.value))
const alternateLocale = computed(() => availableLocales.find((l) => l.code !== locale.value))

function toggleDropdown() {
  isOpen.value = !isOpen.value
}

async function selectLocale(code: string) {
  if (switching.value || code === currentLocaleCode.value) {
    isOpen.value = false
    return
  }
  switching.value = true
  try {
    await setLocale(code)
    isOpen.value = false
    // 分组名称等内容由后端按请求语言返回，整页刷新让已加载的数据换成新语言
    window.location.reload()
  } finally {
    switching.value = false
  }
}

function handleClickOutside(event: MouseEvent) {
  if (dropdownRef.value && !dropdownRef.value.contains(event.target as Node)) {
    isOpen.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.locale-switcher {
  color: var(--p-color-text-secondary);
}

.dropdown-enter-active,
.dropdown-leave-active {
  transition:
    opacity 140ms ease,
    transform 140ms ease;
}

.dropdown-enter-from,
.dropdown-leave-to {
  opacity: 0;
  transform: scale(0.98) translateY(-4px);
}
</style>
