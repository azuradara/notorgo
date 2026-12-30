<script setup lang="ts">
import NumberFlow from "@number-flow/vue";
import { computed } from "vue";
import ChannelIcon from "@/components/channel-icon.vue";
import StatusBadge from "@/components/status-badge.vue";
import ReachBar from "@/components/reach-bar.vue";
import RowLink from "@/components/row-link.vue";
import TimeAgo from "@/components/time-ago.vue";
import { TableCell, TableRow } from "@/components/ui/table";
import { useBroadcast } from "@/composables/use-broadcasts";
import type { Broadcast } from "@/lib/api";
import type { Rate } from "@/lib/channels";
import { formatNumber, formatRate } from "@/lib/format";

const props = defineProps<{ broadcast: Broadcast; rates: Rate[] }>();
const { data } = useBroadcast(
  () => props.broadcast.id,
  () => !!props.broadcast.started_at,
);
const stats = computed(() => data.value?.stats);
const total = computed(() => props.broadcast.recipients ?? 0);

function rateOf({ key, of, only }: Rate) {
  if (!stats.value || (only && !only.includes(props.broadcast.channel))) {
    return "";
  }

  return formatRate(stats.value[key], of ? stats.value[of] : total.value);
}
</script>

<template>
  <TableRow class="h-16 cursor-pointer" @click="$router.push(`/broadcasts/${broadcast.id}`)">
    <TableCell>
      <span class="flex min-w-0 items-center gap-2">
        <ChannelIcon :channel="broadcast.channel" />
        <RowLink :to="`/broadcasts/${broadcast.id}`" class="truncate font-medium">{{
          broadcast.name
        }}</RowLink>
      </span>
      <StatusBadge
        v-if="broadcast.status !== 'sent'"
        :status="broadcast.status"
        class="mt-0.5 md:hidden"
      />
      <span
        class="truncate text-[13px] text-muted-foreground"
        :class="broadcast.status === 'sent' ? 'block' : 'hidden md:block'"
        ><span class="font-mono">{{ broadcast.template }}</span> to
        <span class="font-mono">{{ broadcast.segment }}</span></span
      >
    </TableCell>
    <TableCell class="hidden md:table-cell"><StatusBadge :status="broadcast.status" /></TableCell>
    <TableCell class="hidden xl:table-cell">
      <span v-if="stats && total" class="grid gap-1.5 text-xs text-muted-foreground tabular-nums">
        <ReachBar :channel="broadcast.channel" :stats="stats" :total="total" slim />
        <span v-if="broadcast.status === 'sending'"
          ><NumberFlow :value="stats.sent" /> of {{ formatNumber(total) }} sent</span
        >
      </span>
    </TableCell>
    <TableCell class="hidden text-right tabular-nums lg:table-cell">{{
      total ? formatNumber(total) : ""
    }}</TableCell>
    <TableCell
      v-for="rate in rates"
      :key="rate.key"
      class="text-right tabular-nums"
      :class="rate.key === 'delivered' ? 'hidden sm:table-cell' : ''"
      >{{ rateOf(rate) }}</TableCell
    >
    <TableCell class="hidden text-right sm:table-cell"
      ><TimeAgo v-if="broadcast.send_at" :at="broadcast.send_at"
    /></TableCell>
  </TableRow>
</template>
