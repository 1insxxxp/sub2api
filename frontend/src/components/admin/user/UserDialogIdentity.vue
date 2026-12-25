<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { AdminUser } from '@/types'
import DefaultUserAvatar from '@/components/common/DefaultUserAvatar.vue'
import { PAvatar, PStatusBadge } from '@/components/passion'

defineProps<{ user: AdminUser }>()
const { t } = useI18n()
</script>

<template>
  <header class="member-identity">
    <PAvatar v-if="user.avatar_url" :src="user.avatar_url" :name="user.email" />
    <DefaultUserAvatar v-else size="sm" />
    <div class="member-text">
      <div class="p-controls">
        <h3 class="p-record-title">{{ user.email }}</h3>
        <PStatusBadge v-if="user.deleted_at" tone="danger" :label="t('admin.usage.userDeletedBadge')" />
      </div>
      <p v-if="user.username" class="p-record-meta">{{ user.username }}</p>
      <slot />
    </div>
    <slot name="aside" />
  </header>
</template>

<style scoped>
.member-identity { display: flex; flex-wrap: wrap; align-items: center; gap: var(--p-space-12); overflow-wrap: anywhere; }
.member-text { flex: 1 1 172px; min-width: 0; }
</style>
