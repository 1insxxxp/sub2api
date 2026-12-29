<script setup lang="ts">
type DescriptionItem = {
  key: string
  label: string
  value: string | number | null
  span?: 1 | 2
}

withDefaults(defineProps<{
  items?: DescriptionItem[]
  columns?: 1 | 2
  labelWidth?: 'auto' | 'fixed'
}>(), {
  columns: 1,
  labelWidth: 'auto'
})
</script>

<template>
  <dl class="p-description-list" :data-columns="columns" :data-label-width="labelWidth">
    <template v-if="items">
      <div
        v-for="item in items"
        :key="item.key"
        class="p-description-list__item"
        :class="{ 'p-description-list__item--wide': item.span === 2 }"
      >
        <dt>{{ item.label }}</dt>
        <dd>
          <slot name="value" :item="item">{{ item.value ?? '-' }}</slot>
        </dd>
      </div>
    </template>
    <slot v-else />
  </dl>
</template>

<style scoped>
.p-description-list {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: var(--p-space-12) var(--p-space-24);
  min-width: 0;
  margin: 0;
}

.p-description-list[data-columns='2'] {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.p-description-list__item {
  display: grid;
  grid-template-columns: minmax(0, auto) minmax(0, 1fr);
  align-items: start;
  gap: var(--p-space-8);
  min-width: 0;
}

.p-description-list[data-label-width='fixed'] .p-description-list__item {
  grid-template-columns: minmax(0, 120px) minmax(0, 1fr);
}

.p-description-list__item--wide {
  grid-column: 1 / -1;
}

.p-description-list dt {
  min-width: 0;
  color: var(--p-color-text-secondary);
  font: var(--p-type-label);
  overflow-wrap: anywhere;
}

.p-description-list dd {
  min-width: 0;
  margin: 0;
  color: var(--p-color-text);
  font: var(--p-type-body);
  overflow-wrap: anywhere;
}

@media (max-width: 639px) {
  .p-description-list,
  .p-description-list[data-columns='2'] {
    grid-template-columns: minmax(0, 1fr);
  }

  .p-description-list__item,
  .p-description-list[data-label-width='fixed'] .p-description-list__item {
    grid-template-columns: minmax(0, 1fr);
    gap: var(--p-space-4);
  }
}
</style>
