<script setup lang="ts">
import NumberFlow from "@number-flow/vue";
import { keepPreviousData, useQuery } from "@tanstack/vue-query";
import { computed, ref } from "vue";
import ActivityChart from "@/components/charts/activity-chart.vue";
import ChannelChart from "@/components/charts/channel-chart.vue";
import ChannelIcon from "@/components/channel-icon.vue";
import { useLongStats, sources } from "@/composables/use-stats";
import type { Source, SourceStats } from "@/composables/use-stats";
import { addRows, barHours, groupHours, timezone } from "@/lib/activity";
import type { Activity, Channel } from "@/lib/api";
import { api, query } from "@/lib/api";
import { barsOf, channelKeys, channels } from "@/lib/channels";
import { formatNumber, formatRate } from "@/lib/format";

const props = defineProps<{ days: string; stats: SourceStats[] }>();
const channel = ref<Channel>();
const source = ref<Source>();

const { data: longStats } = useLongStats(() => props.days);
const { data: activity } = useQuery({
  queryKey: ["activity", () => props.days, source],
  queryFn: async () => {
    const { days } = props;
    const hours = barHours(Number(days));
    const load = async (key: Channel) => {
      const search = query({ days, timezone, channel: key, source: source.value });
      const { data } = await api<{ data: Activity[] }>("GET", `/messages/activity?${search}`);
      return [key, groupHours(data, hours, addRows)];
    };
    const entries = await Promise.all(channelKeys.map(load));
    return {
      days,
      hours,
      rows: Object.fromEntries(entries) as Record<Channel, Activity[]>,
    };
  },
  placeholderData: keepPreviousData,
  refetchInterval: () => (props.days === "1" ? 5000 : 15000),
});
const columns = computed(() => {
  const rows = activity.value?.rows;
  if (!rows) {
    return [];
  }

  return rows.email.map(({ at }, i) => {
    const sent = Object.fromEntries(channelKeys.map((key) => [key, rows[key][i]?.sent ?? 0]));
    return { at, ...(sent as Record<Channel, number>) };
  });
});

const total = computed(() => sentCount(props.stats, channel.value, source.value));
const change = computed(() => {
  if (!longStats.value) {
    return "";
  }

  const before = sentCount(longStats.value, channel.value, source.value) - total.value;
  if (before <= 0) {
    return "";
  }

  const period = props.days === "1" ? "24 hours" : `${props.days} days`;
  if (total.value === before) {
    return `Same as the previous ${period}`;
  }

  const difference = formatRate(Math.abs(total.value - before), before);
  const direction = total.value > before ? "more" : "less";
  return `${difference} ${direction} than the previous ${period}`;
});
const title = computed(() => {
  const names = [
    channel.value && channels[channel.value].label,
    source.value && sources[source.value],
  ];
  return names.filter(Boolean).join(", ") || "All messages";
});
const legend = computed(() =>
  channel.value ? [...barsOf(channel.value), { label: "Not delivered", color: "bg-bad" }] : [],
);

const channelGroup = computed(() => {
  const all = sentCount(props.stats, undefined, source.value);
  return {
    title: "Channel",
    chosen: !!channel.value,
    clear: () => (channel.value = undefined),
    rows: channelKeys.map((key) => {
      const value = sentCount(props.stats, key, source.value);
      const pressed = channel.value === key;
      return {
        key,
        label: channels[key].label,
        color: channels[key].bar,
        value,
        share: all ? value / all : 0,
        pressed,
        select: () => (channel.value = pressed ? undefined : key),
      };
    }),
  };
});
const sourceGroup = computed(() => {
  const all = sentCount(props.stats, channel.value);
  return {
    title: "Source",
    chosen: !!source.value,
    clear: () => (source.value = undefined),
    rows: (Object.keys(sources) as Source[]).map((key) => {
      const value = sentCount(props.stats, channel.value, key);
      const pressed = source.value === key;
      return {
        key,
        label: sources[key],
        color: "bg-foreground/50",
        value,
        share: all ? value / all : 0,
        pressed,
        select: () => (source.value = pressed ? undefined : key),
      };
    }),
  };
});
const groups = computed(() => [channelGroup.value, sourceGroup.value]);

function sentCount(stats: SourceStats[], byChannel?: Channel, bySource?: Source) {
  return stats
    .filter((row) => !byChannel || row.channel === byChannel)
    .filter((row) => !bySource || row.source === bySource)
    .reduce((sum, row) => sum + row.sent, 0);
}
</script>

<template>
  <section
    aria-label="Messages"
    class="grid min-w-0 overflow-clip rounded-lg border bg-background lg:grid-cols-[minmax(0,1fr)_calc(21rem-1px)]"
  >
    <div class="min-w-0 p-4">
      <div class="mb-6 flex flex-wrap items-end gap-x-6 gap-y-3">
        <div class="grid gap-0.5">
          <h2 class="font-semibold">{{ title }}</h2>
          <p class="flex flex-wrap items-baseline gap-x-3">
            <NumberFlow :value="total" class="text-[34px]/10 font-semibold tracking-tight" />
            <span class="text-muted-foreground">{{ change }}</span>
          </p>
        </div>
        <ul class="ml-auto flex flex-wrap gap-x-4 gap-y-1 pb-1 text-[13px] max-lg:ml-0">
          <li v-for="l in legend" :key="l.label" class="flex items-center gap-1.5">
            <span class="size-2.5 rounded-[3px]" :class="l.color" aria-hidden="true" />{{ l.label }}
          </li>
        </ul>
      </div>
      <div class="h-81">
        <template v-if="activity">
          <ActivityChart
            v-if="channel"
            :key="`${activity.days} ${channel}`"
            label="Messages"
            :rows="activity.rows[channel]"
            :hours="activity.hours"
            :height="300"
            :channel="channel"
          />
          <ChannelChart
            v-else
            :key="activity.days"
            :rows="columns"
            :hours="activity.hours"
            :height="300"
          />
        </template>
      </div>
    </div>
    <div class="grid content-start gap-6 border-t px-2 py-4 lg:border-t-0 lg:border-l">
      <div v-for="g in groups" :key="g.title" role="group" :aria-label="g.title">
        <div class="mb-1 flex h-6 items-center justify-between px-2 text-[13px]">
          <h3 class="text-muted-foreground">{{ g.title }}</h3>
          <button v-if="g.chosen" type="button" class="text-link" @click="g.clear()">
            Show all
          </button>
        </div>
        <button
          v-for="r in g.rows"
          :key="r.key"
          type="button"
          :aria-pressed="r.pressed"
          class="grid w-full gap-2 rounded-md px-2 py-2 text-left outline-none transition-colors hover:bg-muted/60 focus-visible:ring-2 focus-visible:ring-ring aria-pressed:bg-accent"
          :class="g.chosen && !r.pressed ? 'text-muted-foreground' : ''"
          @click="r.select()"
        >
          <span class="flex items-center gap-2 tabular-nums">
            <ChannelIcon v-if="g.title === 'Channel'" :channel="r.key as Channel" />
            <span class="font-medium">{{ r.label }}</span>
            <span class="ml-auto">{{ formatNumber(r.value) }}</span>
            <span class="w-11 text-right text-muted-foreground">{{
              r.share ? formatRate(r.share, 1) : "0%"
            }}</span>
          </span>
          <span
            class="h-1.5 overflow-hidden rounded-full bg-track"
            :class="g.chosen && !r.pressed ? 'opacity-40' : ''"
            aria-hidden="true"
            ><span
              class="block h-full origin-left rounded-full transition-transform duration-700 ease-out"
              :class="r.color"
              :style="{ transform: `scaleX(${r.share})` }"
          /></span>
        </button>
      </div>
    </div>
  </section>
</template>
