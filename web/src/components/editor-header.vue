<script setup lang="ts">
import { Button } from "@/components/ui/button";
import { usePageTitle } from "@/composables/use-page-title";

const props = defineProps<{
  title: string;
  back: { to: string; label: string };
  handle?: boolean;
}>();
usePageTitle(() => props.title);
</script>

<template>
  <header class="flex shrink-0 flex-wrap items-center gap-x-3 gap-y-2 border-b px-4 py-2">
    <Button as-child variant="ghost" size="icon-sm" class="-ml-2">
      <RouterLink :to="back.to" :aria-label="back.label"
        ><span class="i-lucide-chevron-left size-4" aria-hidden="true"
      /></RouterLink>
    </Button>
    <slot
      ><h1 class="min-w-0 font-semibold break-words">
        <span :class="{ 'font-mono': handle }">{{ title }}</span>
      </h1></slot
    >
    <div class="ml-auto flex items-center gap-2"><slot name="actions" /></div>
  </header>
</template>
