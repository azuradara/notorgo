<script setup lang="ts">
import { computed, ref } from "vue";
import TimeChart from "@/components/charts/time-chart.vue";
import type { Activity, Channel } from "@/lib/api";
import { barsOf, channels } from "@/lib/channels";
import { formatNumber, formatRate } from "@/lib/format";

const props = defineProps<{
  rows: Activity[];
  hours: number;
  label: string;
  height: number;
  channel: Channel;
}>();
const problems = [
  { key: "complained", label: "Spam", color: "bg-complained" },
  { key: "bounced", label: "Bounced", color: "bg-bad" },
  { key: "failed", label: "Failed", color: "bg-failed" },
  { key: "suppressed", label: "Suppressed", color: "" },
] as const;

const hovered = ref(-1);
const steps = computed(() => barsOf(props.channel));

function bars(row: Activity) {
  const most = Math.max(0, row[steps.value[0]!.key] - row.complained);
  let covered = 0;
  const stepBars = steps.value.toReversed().map(({ key, color }) => {
    const reached = Math.min(Math.max(row[key], covered), most);
    const bar = { color, value: reached - covered };
    covered = reached;
    return bar;
  });
  const problemBars = problems
    .filter(({ color }) => color)
    .map(({ key, color }) => ({ color, value: row[key] }));
  return [...stepBars, ...problemBars].filter((bar) => bar.value);
}
</script>

<template>
  <TimeChart v-bind="{ rows, hours, label, height }" v-model:hovered="hovered" :bars="bars">
    <template #default="{ row: shown }">
      <dl class="grid grid-cols-[minmax(0,1fr)_auto_2.75rem] gap-x-2 gap-y-0.5 tabular-nums">
        <dt class="pl-4 text-muted-foreground">Sent</dt>
        <dd class="col-span-2 pr-13 text-right">{{ formatNumber(shown.sent) }}</dd>
        <template v-for="s in channels[channel].steps.slice(1)" :key="s.key">
          <dt class="flex items-center gap-2 text-muted-foreground">
            <span class="size-2 rounded-[2px]" :class="s.color" />{{ s.label }}
          </dt>
          <dd class="text-right">{{ formatNumber(shown[s.key]) }}</dd>
          <dd class="text-right text-muted-foreground">
            {{ formatRate(shown[s.key], shown[s.of!]) }}
          </dd>
        </template>
        <template v-for="p in problems" :key="p.key">
          <template v-if="shown[p.key]">
            <dt class="flex items-center gap-2 text-muted-foreground">
              <span class="size-2 rounded-[2px]" :class="p.color" />{{ p.label }}
            </dt>
            <dd class="col-span-2 pr-13 text-right">{{ formatNumber(shown[p.key]) }}</dd>
          </template>
        </template>
      </dl>
    </template>
  </TimeChart>
</template>
