<script setup lang="ts">
import NumberFlow from "@number-flow/vue";
import { useQuery } from "@tanstack/vue-query";
import { useLocalStorage } from "@vueuse/core";
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import EventChart from "@/components/charts/event-chart.vue";
import CodeExample from "@/components/code-example.vue";
import DataPanel from "@/components/data-panel.vue";
import EventTable from "@/components/events/event-table.vue";
import ListState from "@/components/list-state.vue";
import PageHeader from "@/components/page-header.vue";
import SegmentedControl from "@/components/segmented-control.vue";
import { Button } from "@/components/ui/button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useEventActivity, useEventColors } from "@/composables/use-event-activity";
import { useLatestEvents } from "@/composables/use-latest-events";
import { periods } from "@/lib/activity";
import type { EventName } from "@/lib/api";
import { api } from "@/lib/api";
import { eventExample } from "@/lib/example";
import { formatNumber, formatRate } from "@/lib/format";

const route = useRoute();
const router = useRouter();
const days = useLocalStorage("events-days", "7");
const selected = computed(() => String(route.query.name ?? ""));

const {
  data: names,
  isPending,
  error,
  refetch,
} = useQuery({
  queryKey: ["event-names"],
  queryFn: () => api<{ data: EventName[] }>("GET", "/event-names"),
  refetchInterval: 15000,
});
const activity = useEventActivity(() => days.value);
const { color } = useEventColors();

const types = computed(() => {
  const counts = new Map(activity.value?.counts);
  return (names.value?.data ?? [])
    .map(({ name }) => ({ name, count: counts.get(name) ?? 0 }))
    .sort((a, b) => b.count - a.count || a.name.localeCompare(b.name));
});
const total = computed(() => types.value.reduce((sum, type) => sum + type.count, 0));
const shownCount = computed(() => {
  if (!selected.value) {
    return total.value;
  }

  return types.value.find((type) => type.name === selected.value)?.count ?? 0;
});

const visibleRows = computed(() => Math.min(10, Math.max(6, types.value.length)));
const { data: latest } = useLatestEvents(() => ({
  name: selected.value || undefined,
  limit: visibleRows.value,
}));

const toggle = (name: string) =>
  router.replace({ query: { name: name === selected.value ? undefined : name } });
</script>

<template>
  <PageHeader title="Events">
    <SegmentedControl v-model="days" label="Period" :options="periods" />
  </PageHeader>
  <ListState
    :pending="isPending"
    :error="error"
    :empty="!types.length"
    text="No events yet"
    hint="Create an API key and send your first event."
    @retry="refetch()"
  >
    <template #empty><CodeExample :code="eventExample()" /></template>
    <div class="grid gap-5">
      <DataPanel>
        <div class="mb-4 flex items-baseline gap-2">
          <NumberFlow :value="shownCount" class="text-[22px]/7 font-semibold tracking-tight" />
          <span class="text-muted-foreground" :class="{ 'font-mono': selected }">{{
            selected || "events"
          }}</span>
        </div>
        <EventChart
          v-if="activity"
          :key="activity.days"
          :rows="activity.rows"
          :hours="activity.hours"
          :height="200"
          :name="selected"
        />
      </DataPanel>
      <div class="grid gap-5 xl:grid-cols-[26rem_minmax(0,1fr)]">
        <DataPanel title="Types" flush>
          <template v-if="selected" #actions
            ><Button variant="ghost" size="xs" @click="toggle(selected)">Show all</Button></template
          >
          <div class="overflow-y-auto" :style="{ maxHeight: `${visibleRows * 40 + 37}px` }">
            <Table class="table-fixed tabular-nums">
              <TableHeader class="sticky top-0 z-1">
                <TableRow>
                  <TableHead>Type</TableHead>
                  <TableHead class="w-20 text-right">Events</TableHead>
                  <TableHead class="w-20 text-right">Share</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow
                  v-for="type in types"
                  :key="type.name"
                  class="cursor-pointer"
                  :data-state="type.name === selected ? 'selected' : undefined"
                  @click="toggle(type.name)"
                >
                  <TableCell>
                    <button
                      type="button"
                      :aria-pressed="type.name === selected"
                      class="flex max-w-full items-center gap-2.5 outline-none focus-visible:underline"
                      @click.stop="toggle(type.name)"
                    >
                      <span
                        class="size-2.5 shrink-0 rounded-[3px]"
                        :class="color(type.name)"
                        aria-hidden="true"
                      />
                      <span class="font-mono truncate">{{ type.name }}</span>
                    </button>
                  </TableCell>
                  <TableCell class="text-right">{{ formatNumber(type.count) }}</TableCell>
                  <TableCell class="text-right text-muted-foreground">{{
                    formatRate(type.count, total)
                  }}</TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>
        </DataPanel>
        <DataPanel title="Latest events" flush>
          <template #actions
            ><RouterLink
              :to="{ path: '/events/all', query: { name: selected || undefined } }"
              class="text-link text-[13px]"
              >All events</RouterLink
            ></template
          >
          <EventTable v-if="latest" :events="latest.data" contact />
        </DataPanel>
      </div>
    </div>
  </ListState>
</template>
