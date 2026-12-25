<template>
  <div
    data-testid="default-user-avatar"
    :class="['default-user-avatar', sizeClass]"
    aria-hidden="true"
  >
    <svg
      class="default-user-avatar__icon"
      viewBox="0 0 32 32"
      fill="none"
      aria-hidden="true"
    >
      <path
        class="default-user-avatar__accent"
        d="M16 5V3.5M14 3.5h4"
        stroke="currentColor"
        stroke-width="1.7"
        stroke-linecap="round"
      />
      <path
        d="M10 10h12a3 3 0 0 1 3 3v8a4 4 0 0 1-4 4H11a4 4 0 0 1-4-4v-8a3 3 0 0 1 3-3Z"
        stroke="currentColor"
        stroke-width="1.7"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
      <path
        class="default-user-avatar__accent"
        d="M12 16h.01M20 16h.01"
        stroke="currentColor"
        stroke-width="2.4"
        stroke-linecap="round"
      />
      <path
        d="M13 20h6"
        stroke="currentColor"
        stroke-width="1.7"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </svg>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  size?: 'sm' | 'md' | 'lg' | 'xl' | '2xl'
}>(), {
  size: 'md'
})

const sizeClass = computed(() => `default-user-avatar--${props.size}`)
</script>

<style scoped>
.default-user-avatar {
  position: relative;
  display: inline-flex;
  flex: none;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  border: 1px solid var(--p-color-border-subtle, #d9dde3);
  border-radius: var(--p-radius-control, 0.5rem);
  background: var(--p-color-surface-muted, #f3f4f6);
  color: var(--p-color-text-secondary, #4b5563);
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 70%);
}

.default-user-avatar__icon {
  position: relative;
  z-index: 1;
  width: 58%;
  height: 58%;
}

.default-user-avatar__accent {
  color: var(--p-color-brand, #2563eb);
}

.default-user-avatar--sm {
  width: 2rem;
  height: 2rem;
  border-radius: var(--p-radius-control, 0.5rem);
}

.default-user-avatar--md {
  width: 2.75rem;
  height: 2.75rem;
  border-radius: var(--p-radius-control, 0.5rem);
}

.default-user-avatar--lg {
  width: 4rem;
  height: 4rem;
  border-radius: var(--p-radius-control, 0.5rem);
}

.default-user-avatar--xl {
  width: 5rem;
  height: 5rem;
  border-radius: var(--p-radius-control, 0.5rem);
}

.default-user-avatar--2xl {
  width: 6rem;
  height: 6rem;
  border-radius: var(--p-radius-control, 0.5rem);
}
</style>
