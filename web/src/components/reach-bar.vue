<script setup lang="ts">
import { computed } from "vue";
import type { Channel } from "@/lib/api";
import type { Step } from "@/lib/channels";
import { barsOf } from "@/lib/channels";
import { formatNumber, formatRate } from "@/lib/format";

const props = defineProps<{
  channel: Channel;
  total: number;
  stats?: Record<Step["key"], number>;
  slim?: boolean;
  running?: boolean;
}>();
const bars = computed(() =>
  barsOf(props.channel).map(({ key, label, color }) => {
    const value = props.stats?.[key] ?? 0;
    return { label, color, value, share: props.total ? value / props.total : 0 };
  }),
);
const done = computed(() => Math.max(...bars.value.map((bar) => bar.share)));
const text = computed(() => bars.value.map(describe).join(", "));

function describe({ label, value }: { label: string; value: number }) {
  const count = `${label} ${formatNumber(value)}`;
  return props.total ? `${count} (${formatRate(value, props.total)})` : count;
}
</script>

<template>
  <span
    role="img"
    :aria-label="text"
    :title="text"
    class="relative block w-full overflow-hidden rounded-full bg-track"
    :class="slim ? 'h-1.5' : 'h-2.5'"
  >
    <span
      v-for="bar in bars"
      :key="bar.label"
      class="absolute inset-0 origin-left transition-transform duration-700 ease-out"
      :class="bar.color"
      :style="{ transform: `scaleX(${bar.share})` }"
    />
    <span
      v-if="running && done < 1"
      class="absolute inset-y-0 right-0 overflow-hidden"
      :style="{ left: `${done * 100}%` }"
      ><span
        class="sweep absolute inset-0 bg-gradient-to-r from-transparent via-reach-1 to-transparent"
    /></span>
  </span>
</template>

<style scoped>
.sweep {
  transform: translateX(-100%);
  animation: sweep 2s ease-in-out infinite;
}
@keyframes sweep {
  to {
    transform: translateX(100%);
  }
}
</style>
