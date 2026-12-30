<script setup lang="ts">
import NumberFlow from "@number-flow/vue";
import { computed, ref } from "vue";
import ChannelIcon from "@/components/channel-icon.vue";
import ChannelLimits from "@/components/overview/channel-limits.vue";
import ReachBar from "@/components/reach-bar.vue";
import SortHead from "@/components/sort-head.vue";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useSession } from "@/composables/use-session";
import { useSort } from "@/composables/use-sort";
import type { SourceStats } from "@/composables/use-stats";
import type { Channel } from "@/lib/api";
import { channels, isTracked } from "@/lib/channels";
import { formatNumber, formatRate, rate } from "@/lib/format";

const props = defineProps<{ channel: Channel; stats: SourceStats[] }>();
const counts = [
  "sent",
  "delivered",
  "opened",
  "clicked",
  "bounced",
  "complained",
  "failed",
  "suppressed",
  "total",
] as const;
type Count = (typeof counts)[number];

const { isAdmin } = useSession();
const isOpen = ref(false);
const showsAll = ref(false);

const definition = computed(() => channels[props.channel]);
const tracked = computed(() => isTracked(props.channel));
const channelStats = computed(() => props.stats.filter((row) => row.channel === props.channel));
const totals = computed(() => sumCounts(channelStats.value));
const types = computed(() =>
  [...Map.groupBy(channelStats.value, (row) => row.type)]
    .map(([type, rows]) => ({ type, ...sumCounts(rows) }))
    .sort((a, b) => b.sent - a.sent),
);
const { sort, sorted } = useSort(() => types.value, {
  type: (row) => row.type,
  sent: (row) => row.sent,
  rate: (row) => (tracked.value ? rate(row.opened, row.delivered) : rate(row.failed, row.total)),
});
const shownTypes = computed(() => (showsAll.value ? sorted.value : sorted.value.slice(0, 8)));

const cells = computed(() => {
  const { sent, delivered, opened, clicked, bounced, failed, total } = totals.value;
  const trackedRate = (part: number, of: number) => (tracked.value ? formatRate(part, of) : "");
  return [
    { label: "Delivered", value: trackedRate(delivered, sent), class: "max-md:hidden" },
    { label: "Opened", value: trackedRate(opened, delivered), class: "" },
    { label: "Clicked", value: trackedRate(clicked, delivered), class: "max-md:hidden" },
    {
      label: "Not delivered",
      value: formatRate(bounced + failed, total),
      class: "max-md:hidden text-muted-foreground",
    },
  ];
});

const problems = computed(() =>
  (Object.entries(definition.value.problems) as [Count, string][]).map(([key, label]) => ({
    key,
    label,
    value: totals.value[key],
    isOverLimit: isOverLimit(key),
  })),
);

function sumCounts(rows: SourceStats[]) {
  const sums = counts.map((key) => [key, rows.reduce((sum, row) => sum + row[key], 0)]);
  return Object.fromEntries(sums) as Record<Count, number>;
}

function isOverLimit(key: Count) {
  const limit = definition.value.limits?.find((l) => l.key === key)?.limit;
  return limit !== undefined && totals.value[key] / (totals.value.sent || 1) >= limit;
}

const rateOf = (row: Record<Count, number>) =>
  tracked.value ? formatRate(row.opened, row.delivered) : formatRate(row.failed, row.total);
</script>

<template>
  <button
    type="button"
    :aria-expanded="isOpen"
    class="group col-span-full grid h-10 grid-cols-subgrid items-center border-t px-4 text-right tabular-nums outline-none transition-colors hover:bg-muted/60 focus-visible:bg-muted"
    @click="isOpen = !isOpen"
  >
    <span class="flex items-center gap-2.5 font-medium"
      ><ChannelIcon :channel="channel" />{{ definition.label }}</span
    >
    <NumberFlow :value="totals.sent" class="font-semibold" />
    <ReachBar :channel="channel" :stats="totals" :total="totals.sent" class="max-md:hidden" />
    <span v-for="c in cells" :key="c.label" :class="c.class"
      ><span v-if="c.value" class="sr-only">{{ c.label }} </span>{{ c.value }}</span
    >
    <span
      class="i-lucide-chevron-down size-4 text-muted-foreground transition-transform duration-200"
      :class="isOpen ? 'rotate-180' : ''"
      aria-hidden="true"
    />
  </button>
  <div
    v-if="isOpen"
    class="col-span-full grid items-start gap-6 border-t bg-canvas p-4 lg:grid-cols-[minmax(0,1fr)_14rem]"
  >
    <div class="min-w-0">
      <Table v-if="types.length" class="table-fixed text-[13px] tabular-nums">
        <TableHeader>
          <TableRow>
            <SortHead v-model="sort" name="type">Type</SortHead>
            <TableHead v-if="tracked" class="hidden w-32 min-[2200px]:table-cell"
              ><span class="sr-only">Delivery</span></TableHead
            >
            <SortHead v-model="sort" name="sent" end class="w-22">Sent</SortHead>
            <SortHead v-model="sort" name="rate" end class="w-24">{{
              tracked ? "Opened" : "Failed"
            }}</SortHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="t in shownTypes" :key="t.type">
            <TableCell class="truncate">
              <RouterLink
                v-if="t.type"
                :to="{ path: '/messages', query: { type: t.type, channel } }"
                class="font-mono text-link"
                >{{ t.type }}</RouterLink
              ><span v-else class="text-muted-foreground">No type</span>
            </TableCell>
            <TableCell v-if="tracked" class="hidden min-[2200px]:table-cell">
              <ReachBar :channel="channel" :stats="t" :total="t.sent" slim />
            </TableCell>
            <TableCell class="text-right">{{ formatNumber(t.sent) }}</TableCell>
            <TableCell class="text-right text-muted-foreground">{{ rateOf(t) }}</TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <button
        v-if="types.length > 8"
        type="button"
        class="text-link mt-2 ml-4 text-[13px] text-muted-foreground"
        @click="showsAll = !showsAll"
      >
        {{ showsAll ? "Show fewer" : `Show all ${types.length}` }}
      </button>
    </div>
    <div class="grid gap-5 text-[13px]">
      <dl class="grid grid-cols-[minmax(0,1fr)_auto] gap-y-1.5">
        <template v-for="p in problems" :key="p.key">
          <dt class="text-muted-foreground">{{ p.label }}</dt>
          <dd class="text-right tabular-nums" :class="p.isOverLimit ? 'text-bad' : ''">
            <RouterLink
              :to="{ path: '/messages', query: { channel, status: p.key } }"
              class="text-link"
              >{{ formatNumber(p.value) }}</RouterLink
            >
          </dd>
        </template>
      </dl>
      <ChannelLimits v-if="isAdmin" :channel="channel" />
      <RouterLink
        :to="{ path: '/messages', query: { channel } }"
        class="text-link justify-self-start"
        >All messages</RouterLink
      >
    </div>
  </div>
</template>
