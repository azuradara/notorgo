<script setup lang="ts">
import { ref } from "vue";
import TimeChart from "@/components/charts/time-chart.vue";
import { useEventColors } from "@/composables/use-event-activity";
import type { EventActivity } from "@/lib/api";
import { formatNumber } from "@/lib/format";

const props = defineProps<{
  rows: EventActivity[];
  hours: number;
  height: number;
  name?: string;
}>();
const { top, color } = useEventColors();
const hovered = ref(-1);

const shown = (row: EventActivity) =>
  Object.entries(row.events)
    .filter(([name, count]) => count && (!props.name || name === props.name))
    .sort(([, a], [, b]) => b - a);

const total = (counts: [string, number][]) => counts.reduce((sum, [, count]) => sum + count, 0);

function bars(row: EventActivity) {
  const counts = shown(row);
  const others = counts.filter(([name]) => !top.value.includes(name));
  const topBars = top.value.map((topName) => ({
    color: color(topName),
    value: counts.find(([name]) => name === topName)?.[1] ?? 0,
  }));
  return [...topBars, { color: "bg-event-0", value: total(others) }].filter((bar) => bar.value);
}
</script>

<template>
  <TimeChart
    v-model:hovered="hovered"
    :label="name || 'Events'"
    :rows="rows"
    :bars="bars"
    :hours="hours"
    :height="height"
  >
    <template #default="{ row }">
      <dl class="grid grid-cols-[minmax(0,1fr)_auto] gap-x-4 gap-y-1 tabular-nums">
        <template v-for="[key, count] in shown(row).slice(0, 8)" :key="key">
          <dt class="flex min-w-0 items-center gap-2 text-muted-foreground">
            <span class="size-2 shrink-0 rounded-[2px]" :class="color(key)" /><span
              class="font-mono truncate"
              >{{ key }}</span
            >
          </dt>
          <dd class="text-right">{{ formatNumber(count) }}</dd>
        </template>
        <template v-if="shown(row).length > 8">
          <dt class="pl-4 text-muted-foreground">{{ shown(row).length - 8 }} more</dt>
          <dd class="text-right">{{ formatNumber(total(shown(row).slice(8))) }}</dd>
        </template>
        <template v-if="!name">
          <dt class="text-muted-foreground">Total</dt>
          <dd class="text-right font-medium">{{ formatNumber(total(shown(row))) }}</dd>
        </template>
      </dl>
    </template>
  </TimeChart>
</template>
