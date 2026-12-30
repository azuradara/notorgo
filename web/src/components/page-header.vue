<script setup lang="ts">
import { usePageTitle } from "@/composables/use-page-title";

const props = defineProps<{
  title: string;
  back?: { to: string; label: string };
  handle?: boolean;
}>();
usePageTitle(() => props.title);
</script>

<template>
  <header class="mb-5">
    <RouterLink
      v-if="back"
      :to="back.to"
      class="mb-1 -ml-1 inline-flex items-center gap-0.5 rounded-sm text-[13px] text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
      ><span class="i-lucide-chevron-left size-4" aria-hidden="true" />{{ back.label }}</RouterLink
    >
    <div class="flex flex-wrap items-center gap-3 min-h-9">
      <h1 class="text-xl font-semibold tracking-tight break-words min-w-0">
        <span :class="{ 'font-mono': handle }">{{ title }}</span>
      </h1>
      <slot name="status" />
      <div class="ml-auto flex flex-wrap items-center gap-2"><slot /></div>
    </div>
  </header>
</template>
