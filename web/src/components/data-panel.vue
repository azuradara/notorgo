<script setup lang="ts">
defineProps<{ title?: string; flush?: boolean }>();
</script>

<template>
  <section class="flex min-w-0 flex-col overflow-clip rounded-lg border bg-background">
    <div
      v-if="title"
      class="flex min-h-12 flex-wrap items-center gap-x-4 gap-y-2 border-b px-4 py-1.5"
    >
      <h2 class="min-w-0 truncate font-semibold">{{ title }}</h2>
      <slot name="status" />
      <div class="ml-auto flex flex-wrap items-center gap-2"><slot name="actions" /></div>
    </div>
    <div class="min-h-0 flex-1" :class="flush ? '' : 'p-4'"><slot /></div>
    <slot name="footer" />
  </section>
</template>
