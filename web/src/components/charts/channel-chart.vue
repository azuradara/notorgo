<script setup lang="ts">
import { ref } from "vue";
import TimeChart from "@/components/charts/time-chart.vue";
import type { Channel } from "@/lib/api";
import { channelKeys, channels } from "@/lib/channels";
import { formatNumber } from "@/lib/format";

type Row = { at: string } & Record<Channel, number>;

defineProps<{ rows: Row[]; hours: number; height: number }>();
const hovered = ref(-1);

const bars = (row: Row) =>
  channelKeys.map((c) => ({ color: channels[c].bar, value: row[c] })).filter((b) => b.value);

const total = (row: Row) => channelKeys.reduce((sum, c) => sum + row[c], 0);
</script>

<template>
  <TimeChart
    v-bind="{ rows, hours, height, bars }"
    v-model:hovered="hovered"
    label="Sent messages by channel"
  >
    <template #default="{ row }">
      <dl class="grid grid-cols-[minmax(0,1fr)_auto] gap-x-4 gap-y-1 tabular-nums">
        <template v-for="c in channelKeys" :key="c">
          <dt class="flex items-center gap-2 text-muted-foreground">
            <span class="size-2 rounded-[2px]" :class="channels[c].bar" />{{ channels[c].label }}
          </dt>
          <dd class="text-right">{{ formatNumber(row[c]) }}</dd>
        </template>
        <dt class="text-muted-foreground">Sent</dt>
        <dd class="text-right font-medium">{{ formatNumber(total(row)) }}</dd>
      </dl>
    </template>
  </TimeChart>
</template>
