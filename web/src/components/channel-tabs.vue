<script setup lang="ts">
import type { RouteLocationRaw } from "vue-router";

defineProps<{
  options: Record<string, string>;
  current: string;
  to: (key: string) => RouteLocationRaw;
}>();
</script>

<template>
  <nav class="mb-6 flex gap-5 overflow-x-auto border-b" aria-label="Channel">
    <RouterLink
      v-for="(label, key) in options"
      :key="key"
      v-slot="{ href, navigate }"
      custom
      :to="to(String(key))"
      ><a
        :href="href"
        :aria-current="key === current ? 'page' : undefined"
        class="-mb-px h-9 whitespace-nowrap border-b-2 border-transparent pt-1 text-muted-foreground outline-none transition-colors hover:text-foreground focus-visible:text-foreground aria-[current=page]:border-foreground aria-[current=page]:font-medium aria-[current=page]:text-foreground"
        @click="navigate"
        >{{ label }}</a
      ></RouterLink
    >
  </nav>
</template>
