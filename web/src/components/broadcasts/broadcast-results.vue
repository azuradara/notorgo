<script setup lang="ts">
import NumberFlow from "@number-flow/vue";
import { computed } from "vue";
import DataPanel from "@/components/data-panel.vue";
import ReachBar from "@/components/reach-bar.vue";
import type { BroadcastReport } from "@/lib/api";
import { channels } from "@/lib/channels";
import { formatNumber, formatRate } from "@/lib/format";

const props = defineProps<{ broadcast: BroadcastReport }>();
const funnel = computed(() => {
  const { channel, recipients, stats } = props.broadcast;
  return channels[channel].steps.map((step) => ({
    ...step,
    value: stats[step.key],
    rate: formatRate(stats[step.key], step.of ? stats[step.of] : (recipients ?? 0)),
  }));
});
</script>

<template>
  <DataPanel title="Results" flush>
    <template #actions
      ><RouterLink
        :to="{ path: '/messages', query: { broadcast: broadcast.id } }"
        class="text-link text-[13px]"
        >All messages</RouterLink
      ></template
    >
    <dl class="grid grid-cols-2 sm:grid-cols-4 sm:divide-x">
      <div v-for="step in funnel" :key="step.label" class="grid gap-1 p-4">
        <dt class="flex items-center gap-2 text-muted-foreground">
          <span
            v-if="step.of"
            class="size-2 rounded-[2px]"
            :class="step.color"
            aria-hidden="true"
          />{{ step.label }}
        </dt>
        <dd class="text-[22px]/7 font-semibold tracking-tight">
          <NumberFlow :value="step.value" />
        </dd>
        <dd class="text-[13px] tabular-nums text-muted-foreground">{{ step.rate }}</dd>
      </div>
    </dl>
    <div class="px-4 pb-4">
      <ReachBar
        :channel="broadcast.channel"
        :stats="broadcast.stats"
        :total="broadcast.recipients ?? 0"
      />
    </div>
    <dl class="grid grid-cols-2 gap-4 border-t p-4 sm:grid-cols-4">
      <div
        v-for="(label, key) in channels[broadcast.channel].problems"
        :key="key"
        class="grid gap-0.5"
      >
        <dt class="text-[13px] text-muted-foreground">{{ label }}</dt>
        <dd class="tabular-nums">
          <RouterLink
            v-if="broadcast.stats[key]"
            :to="{ path: '/messages', query: { broadcast: broadcast.id, status: key } }"
            class="text-link font-medium"
            >{{ formatNumber(broadcast.stats[key]) }}</RouterLink
          >
          <span v-else class="text-muted-foreground">0</span>
          <span
            v-if="broadcast.stats[key] && broadcast.stats.sent"
            class="ml-2 text-muted-foreground"
            >{{ formatRate(broadcast.stats[key], broadcast.stats.sent) }}</span
          >
        </dd>
      </div>
    </dl>
  </DataPanel>
</template>
