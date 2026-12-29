<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { PIconButton } from '@/components/passion'
import { availableLocales, setLocale } from '@/i18n'
import { useAppStore } from '@/stores'

const { t, locale } = useI18n()
const app = useAppStore()
const alternate = computed(() => availableLocales.find(item => item.code !== locale.value))
const switching = ref(false)

async function switchLocale(): Promise<void> {
  const nextLocale = alternate.value
  if (!nextLocale || switching.value) return

  switching.value = true
  try {
    await setLocale(nextLocale.code)
  } catch (error) {
    console.error('Failed to switch locale:', error)
  } finally {
    switching.value = false
  }
}

withDefaults(defineProps<{ showTheme?: boolean }>(), { showTheme: true })
</script>

<template>
  <div class="public-preferences">
    <PIconButton v-if="alternate" data-test="locale-switcher-trigger" icon="globe" :label="alternate.name"
      :disabled="switching" :loading="switching" @click="switchLocale" />
    <PIconButton v-if="showTheme" :icon="app.isDarkTheme ? 'sun' : 'moon'"
      :label="t(app.isDarkTheme ? 'home.switchToLight' : 'home.switchToDark')"
      @click="app.setTheme(!app.isDarkTheme)" />
  </div>
</template>

<style scoped>
.public-preferences { display: flex; color: var(--p-color-text-secondary); }
</style>
