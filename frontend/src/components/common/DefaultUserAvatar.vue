<template>
  <span data-testid="default-user-avatar" :class="['default-user-avatar', `default-user-avatar--${size}`]" aria-hidden="true">
    <PublicLogo class="default-user-avatar__icon" />
  </span>
</template>

<script setup lang="ts">
import PublicLogo from '@/components/layout/PublicLogo.vue'

withDefaults(defineProps<{ size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl' | '2xl' }>(), { size: 'md' })
</script>

<style scoped>
.default-user-avatar {
  display: inline-grid;
  place-items: center;
  flex: none;
  overflow: hidden;
  border: 1px solid var(--p-color-border-subtle, #d9dde3);
  border-radius: var(--p-radius-control, 0.5rem);
  background: var(--p-color-surface, #fff);
  color: var(--p-color-text-secondary, #64748b);
  box-shadow: none;
}

.default-user-avatar__icon {
  width: 80%;
  height: 80%;
  object-fit: contain;
}

.default-user-avatar--xs { width: 1.25rem; height: 1.25rem; }
.default-user-avatar--sm { width: 2rem; height: 2rem; }
.default-user-avatar--md { width: 2.75rem; height: 2.75rem; }
.default-user-avatar--lg { width: 4rem; height: 4rem; }
.default-user-avatar--xl { width: 5rem; height: 5rem; }
.default-user-avatar--2xl { width: 6rem; height: 6rem; }
</style>
