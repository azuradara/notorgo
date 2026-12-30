<script setup lang="ts">
import { computed } from "vue";
import { formatNumber } from "@/lib/format";

const props = defineProps<{ values: number[]; label: string; filled?: boolean }>();

const maxPoints = 30;
const baseline = 22;
const amplitude = 20;

const points = computed(() => {
  const size = Math.ceil(props.values.length / maxPoints);
  const sums: number[] = [];
  for (let end = props.values.length; end > 0; end -= size) {
    const group = props.values.slice(Math.max(0, end - size), end);
    sums.unshift(group.reduce((sum, value) => sum + value, 0));
  }

  return sums;
});
const top = computed(() => Math.max(0, ...points.value));
const line = computed(() => {
  const steps = Math.max(1, points.value.length - 1);
  const scale = top.value || 1;
  return points.value
    .map((value, i) => `${(i / steps) * 100},${baseline - (value / scale) * amplitude}`)
    .join(" ");
});
</script>

<template>
  <svg
    viewBox="0 0 100 24"
    preserveAspectRatio="none"
    role="img"
    :aria-label="`${label}, at most ${formatNumber(top)} at a time`"
    class="block w-full overflow-visible"
    :class="filled ? '' : 'h-6'"
  >
    <polygon v-if="filled" :points="`0,24 ${line} 100,24`" fill="currentColor" opacity="0.14" />
    <polyline
      :points="line"
      fill="none"
      stroke="currentColor"
      stroke-width="1.5"
      stroke-linejoin="round"
      stroke-linecap="round"
      vector-effect="non-scaling-stroke"
    />
  </svg>
</template>
