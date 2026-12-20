<template>
  <article class="p-record">
    <header><slot name="selection" /><div><slot name="identity" /></div><slot name="status" /></header>
    <div class="p-record-summary"><slot name="summary" /></div>
    <div v-if="$slots.details || $slots.actions" class="p-record-footer">
      <slot name="details" /><slot name="actions" />
    </div>
  </article>
</template>
