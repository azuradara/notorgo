<script setup lang="ts">
defineProps<{ icon: string; title: string; text?: string }>();
</script>

<template>
  <article class="grid grid-cols-1 gap-4 rounded-lg border bg-background p-4">
    <div class="flex items-center gap-3">
      <span class="grid size-10 shrink-0 place-items-center rounded-lg border bg-canvas">
        <span class="size-5" :class="icon" aria-hidden="true" />
      </span>
      <div class="min-w-0 flex-1">
        <h3 class="truncate text-[15px] font-semibold tracking-tight">{{ title }}</h3>
        <p v-if="text" class="truncate text-[13px] text-muted-foreground tabular-nums">
          {{ text }}
        </p>
      </div>
      <slot name="actions" />
    </div>
    <slot />
  </article>
</template>
