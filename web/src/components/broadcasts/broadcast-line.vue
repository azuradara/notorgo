<script setup lang="ts">
import NumberFlow from "@number-flow/vue";
import { computed } from "vue";
import ChannelIcon from "@/components/channel-icon.vue";
import StatusBadge from "@/components/status-badge.vue";
import ReachBar from "@/components/reach-bar.vue";
import TimeAgo from "@/components/time-ago.vue";
import { useBroadcast } from "@/composables/use-broadcasts";
import type { Broadcast } from "@/lib/api";
import { isTracked } from "@/lib/channels";
import { formatNumber, formatRate } from "@/lib/format";

const props = defineProps<{ broadcast: Broadcast }>();
const { data } = useBroadcast(
  () => props.broadcast.id,
  () => !!props.broadcast.started_at,
);
const stats = computed(() => data.value?.stats);
const isSending = computed(() => props.broadcast.status === "sending");
const total = computed(() => props.broadcast.recipients ?? 0);

function rateOf(key: "opened" | "clicked") {
  if (!stats.value || !isTracked(props.broadcast.channel)) {
    return "";
  }

  return formatRate(stats.value[key], stats.value.delivered);
}
</script>

<template>
  <RouterLink
    :to="`/broadcasts/${broadcast.id}`"
    class="col-span-full grid grid-cols-subgrid items-center gap-y-1.5 border-t px-4 py-2 text-right tabular-nums outline-none transition-colors hover:bg-muted/50 focus-visible:bg-muted"
  >
    <span class="flex min-w-0 items-center gap-2.5 text-left">
      <ChannelIcon :channel="broadcast.channel" />
      <span class="truncate font-medium">{{ broadcast.name }}</span>
      <StatusBadge
        v-if="!isSending && broadcast.status !== 'sent'"
        :status="broadcast.status"
        class="-my-0.5 shrink-0"
      />
    </span>
    <template v-if="stats">
      <span
        v-if="isSending"
        class="font-medium text-good"
        :title="`${formatNumber(stats.sent)} of ${formatNumber(total)} sent`"
        ><span class="sr-only">Sending </span>{{ formatRate(stats.sent, total) }}</span
      >
      <NumberFlow v-else :value="stats.sent" />
      <span>{{ rateOf("opened") }}</span>
      <span class="max-sm:hidden">{{ rateOf("clicked") }}</span>
      <ReachBar
        :channel="broadcast.channel"
        :stats="stats"
        :total="total"
        slim
        :running="isSending"
        class="col-span-full"
      />
    </template>
    <TimeAgo
      v-else-if="broadcast.send_at"
      :at="broadcast.send_at"
      class="col-span-2 sm:col-span-3"
    />
  </RouterLink>
</template>
