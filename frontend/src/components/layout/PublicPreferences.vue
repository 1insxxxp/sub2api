<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PIconButton } from '@/components/passion'
import { availableLocales, setLocale } from '@/i18n'
import { useAppStore } from '@/stores'

const { t, locale } = useI18n()
const app = useAppStore()
const alternate = computed(() => availableLocales.find(item => item.code !== locale.value))
</script>

<template>
  <div class="public-preferences">
    <PIconButton v-if="alternate" icon="globe" :label="alternate.name" @click="setLocale(alternate.code)" />
    <PIconButton :icon="app.isDarkTheme ? 'sun' : 'moon'"
      :label="t(app.isDarkTheme ? 'home.switchToLight' : 'home.switchToDark')"
      @click="app.setTheme(!app.isDarkTheme)" />
  </div>
</template>

<style scoped>
.public-preferences { display: flex; color: var(--p-color-text-secondary); }
</style>
