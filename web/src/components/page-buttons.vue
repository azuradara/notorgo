<script setup lang="ts">
import { Button } from "@/components/ui/button";
import type { Pager } from "@/composables/use-pages";

defineProps<{ pager: Pager }>();
</script>

<template>
  <nav
    v-if="pager.more || pager.page > 1"
    aria-label="Pages"
    class="flex items-center gap-2 border-t px-4 py-2"
  >
    <span class="mr-auto text-[13px] tabular-nums text-muted-foreground"
      >Page {{ pager.page }}</span
    >
    <Button variant="outline" size="sm" :disabled="pager.page === 1" @click="pager.previous()"
      >Previous</Button
    >
    <Button variant="outline" size="sm" :disabled="!pager.more" @click="pager.next()">Next</Button>
  </nav>
</template>
