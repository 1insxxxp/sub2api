<script setup lang="ts">
import PublicLogo from '@/components/layout/PublicLogo.vue'

withDefaults(defineProps<{ size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl' | '2xl' }>(), { size: 'md' })
</script>

<template>
  <span data-testid="default-user-avatar" :class="['default-user-avatar', `default-user-avatar--${size}`]" aria-hidden="true">
    <PublicLogo class="default-user-avatar__icon" />
  </span>
</template>

<style scoped>
.default-user-avatar {
  display: inline-grid;
  place-items: center;
  flex: none;
  width: var(--avatar-size);
  height: var(--avatar-size);
  color: var(--p-color-text-secondary, #666);
}
.default-user-avatar__icon { width: 80%; height: 80%; object-fit: contain; }
.default-user-avatar--xs { --avatar-size: 20px; }
.default-user-avatar--sm { --avatar-size: 32px; }
.default-user-avatar--md { --avatar-size: 44px; }
.default-user-avatar--lg { --avatar-size: 64px; }
.default-user-avatar--xl { --avatar-size: 80px; }
.default-user-avatar--2xl { --avatar-size: 96px; }
</style>
