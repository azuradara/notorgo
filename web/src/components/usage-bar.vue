<script setup lang="ts">
import { computed } from "vue";
import { formatNumber } from "@/lib/format";

const props = defineProps<{ label: string; value: number; limit?: number }>();
const used = computed(() => Math.min(1, props.value / (props.limit ?? Infinity)));
const count = computed(() => {
  const value = formatNumber(props.value);
  return props.limit ? `${value} of ${formatNumber(props.limit)}` : value;
});
const color = computed(() => {
  if (used.value === 1) {
    return "bg-bad";
  }

  return used.value >= 0.8 ? "bg-warn" : "bg-foreground/60";
});
</script>

<template>
  <div class="grid gap-1.5">
    <div class="flex justify-between gap-3 whitespace-nowrap">
      <span class="min-w-0 truncate">{{ label }}</span>
      <span class="tabular-nums">{{ count }}</span>
    </div>
    <span
      v-if="limit"
      class="relative block h-1 overflow-hidden rounded-full bg-track"
      aria-hidden="true"
    >
      <span
        class="absolute inset-0 origin-left rounded-full transition-transform duration-700 ease-out"
        :class="color"
        :style="{ transform: `scaleX(${used})` }"
      />
    </span>
  </div>
</template>
