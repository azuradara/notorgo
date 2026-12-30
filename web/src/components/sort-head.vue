<script setup lang="ts">
import { computed } from "vue";
import { TableHead } from "@/components/ui/table";
import type { Sort } from "@/composables/use-sort";

const props = defineProps<{ name: string; end?: boolean; newest?: boolean }>();
const sort = defineModel<Sort>();
const startsUp = computed(() => !props.end && !props.newest);
const active = computed(() => (sort.value?.key === props.name ? sort.value : undefined));
const order = computed(() => {
  if (!active.value) {
    return "none";
  }

  return active.value.up ? "ascending" : "descending";
});

function toggle() {
  if (!active.value) {
    sort.value = { key: props.name, up: startsUp.value };
  } else if (active.value.up === startsUp.value) {
    sort.value = { key: props.name, up: !startsUp.value };
  } else {
    sort.value = undefined;
  }
}
</script>

<template>
  <TableHead :aria-sort="order">
    <button
      type="button"
      class="group flex w-full items-center gap-1 rounded-sm outline-none transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
      :class="[end ? 'flex-row-reverse' : '', active ? 'text-foreground' : '']"
      @click="toggle()"
    >
      <slot />
      <span
        class="size-3"
        :class="[
          active?.up ? 'i-lucide-arrow-up' : 'i-lucide-arrow-down',
          active ? '' : 'opacity-0 group-hover:opacity-50 group-focus-visible:opacity-50',
        ]"
        aria-hidden="true"
      />
    </button>
  </TableHead>
</template>
