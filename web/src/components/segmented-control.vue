<script setup lang="ts">
defineProps<{ label: string; options: Record<string, string> }>();
const model = defineModel<string>({ required: true });
</script>

<template>
  <div role="group" :aria-label="label" class="inline-flex rounded-lg bg-muted p-0.5">
    <button
      v-for="(text, value) in options"
      :key="value"
      type="button"
      :aria-pressed="model === String(value)"
      class="h-7 rounded-md px-2.5 text-[13px] whitespace-nowrap outline-none transition-colors focus-visible:ring-2 focus-visible:ring-ring"
      :class="
        model === String(value)
          ? 'bg-background font-medium shadow-xs dark:bg-foreground/12'
          : 'text-muted-foreground hover:text-foreground'
      "
      @click="model = String(value)"
    >
      {{ text }}
    </button>
  </div>
</template>
