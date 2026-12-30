<script setup lang="ts">
defineProps<{ title: string; text?: string }>();
</script>

<template>
  <section class="grid gap-4 lg:grid-cols-[14rem_minmax(0,1fr)] lg:gap-12">
    <div class="grid content-start justify-items-start gap-1">
      <h2 class="font-semibold">{{ title }}</h2>
      <p v-if="text" class="text-pretty text-muted-foreground">{{ text }}</p>
      <slot name="action" />
    </div>
    <div class="grid min-w-0 content-start gap-4"><slot /></div>
  </section>
</template>
