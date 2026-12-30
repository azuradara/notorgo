<script setup lang="ts">
import { keepPreviousData, useQuery } from "@tanstack/vue-query";
import { computed } from "vue";
import StatusBadge from "@/components/status-badge.vue";
import RowLink from "@/components/row-link.vue";
import SortHead from "@/components/sort-head.vue";
import SparkLine from "@/components/charts/spark-line.vue";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useSort } from "@/composables/use-sort";
import { timezone } from "@/lib/activity";
import type { Journey, JourneyTrend } from "@/lib/api";
import { api, query } from "@/lib/api";
import { formatNumber, formatRate, rate } from "@/lib/format";

const props = defineProps<{
  journeys: Journey[];
  days: string;
  compact?: boolean;
  limit?: number;
}>();
const { data } = useQuery({
  queryKey: ["journeys", "activity", () => props.days],
  queryFn: () =>
    api<{ data: JourneyTrend[] }>(
      "GET",
      `/journeys/activity?${query({ days: props.days, timezone })}`,
    ),
  placeholderData: keepPreviousData,
  refetchInterval: 15000,
});
const rows = computed(() =>
  props.journeys.map((journey) => {
    const trend = data.value?.data.find((t) => t.id === journey.id);
    return { journey, trend, entered: trend?.entries.reduce((a, b) => a + b, 0) ?? 0 };
  }),
);
const { sort, sorted } = useSort(() => rows.value, {
  name: (r) => r.journey.name,
  entered: (r) => r.trend && r.entered,
  active: (r) => r.trend?.active,
  sent: (r) => r.trend?.sent,
  opened: (r) => r.trend && rate(r.trend.opened, r.trend.delivered),
  clicked: (r) => r.trend && rate(r.trend.clicked, r.trend.delivered),
  goal: (r) => (r.trend && r.journey.definition.goal ? rate(r.trend.converted, r.entered) : null),
});
</script>

<template>
  <Table class="table-fixed tabular-nums">
    <TableHeader>
      <TableRow>
        <SortHead v-model="sort" name="name">Name</SortHead>
        <TableHead
          :class="compact ? 'w-11 px-0 sm:w-14 min-[2200px]:w-28' : 'hidden w-36 lg:table-cell'"
          ><span class="sr-only">Entries over time</span></TableHead
        >
        <SortHead v-model="sort" name="entered" end :class="compact ? 'w-18' : 'w-24'"
          >Entered</SortHead
        >
        <SortHead
          v-model="sort"
          name="active"
          end
          class="hidden w-28"
          :class="compact ? 'min-[2200px]:table-cell' : 'sm:table-cell'"
          >In progress</SortHead
        >
        <template v-if="!compact">
          <SortHead v-model="sort" name="sent" end class="hidden w-24 md:table-cell">Sent</SortHead>
          <SortHead v-model="sort" name="opened" end class="hidden w-24 md:table-cell"
            >Opened</SortHead
          >
          <SortHead v-model="sort" name="clicked" end class="hidden w-24 md:table-cell"
            >Clicked</SortHead
          >
        </template>
        <SortHead
          v-model="sort"
          name="goal"
          end
          class="hidden sm:table-cell"
          :class="compact ? 'w-18' : 'w-30'"
          >{{ compact ? "Goal" : "Goal reached" }}</SortHead
        >
      </TableRow>
    </TableHeader>
    <TableBody>
      <TableRow
        v-for="{ journey: j, trend: t, entered } in sorted.slice(0, limit)"
        :key="j.id"
        class="cursor-pointer"
        @click="$router.push(`/journeys/${j.id}`)"
      >
        <TableCell>
          <span class="flex items-center gap-2.5">
            <RowLink :to="`/journeys/${j.id}`" class="truncate font-medium">{{ j.name }}</RowLink>
            <StatusBadge v-if="j.status !== 'active'" :status="j.status" />
          </span>
        </TableCell>
        <TableCell :class="compact ? 'px-0' : 'hidden lg:table-cell'"
          ><SparkLine v-if="t" class="text-trend" :values="t.entries" label="Contacts that entered"
        /></TableCell>
        <TableCell class="text-right">{{ t && formatNumber(entered) }}</TableCell>
        <TableCell
          class="hidden text-right"
          :class="compact ? 'min-[2200px]:table-cell' : 'sm:table-cell'"
          >{{ t && formatNumber(t.active) }}</TableCell
        >
        <TableCell v-if="!compact" class="hidden text-right md:table-cell">{{
          t && formatNumber(t.sent)
        }}</TableCell>
        <TableCell v-if="!compact" class="hidden text-right md:table-cell">{{
          t && formatRate(t.opened, t.delivered)
        }}</TableCell>
        <TableCell v-if="!compact" class="hidden text-right md:table-cell">{{
          t && formatRate(t.clicked, t.delivered)
        }}</TableCell>
        <TableCell class="hidden text-right sm:table-cell">{{
          t && j.definition.goal ? formatRate(t.converted, entered) : ""
        }}</TableCell>
      </TableRow>
    </TableBody>
  </Table>
</template>
