<script setup lang="ts">
import DataPanel from "@/components/data-panel.vue";
import FitRows from "@/components/overview/fit-rows.vue";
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
import { useEventActivity, useEventColors } from "@/composables/use-event-activity";
import { useSort } from "@/composables/use-sort";
import { formatNumber } from "@/lib/format";

const props = defineProps<{ days: string }>();
const activity = useEventActivity(() => props.days);
const { color } = useEventColors();
const { sort, sorted } = useSort(() => activity.value?.counts ?? [], {
  name: ([name]) => name,
  count: ([, count]) => count,
});
</script>

<template>
  <DataPanel title="Events" flush :style="{ '--rows': activity?.counts.length ?? 0 }">
    <template #actions
      ><RouterLink to="/events" class="text-link text-[13px]">All events</RouterLink></template
    >
    <p v-if="activity && !activity.counts.length" class="p-8 text-center text-muted-foreground">
      No events
    </p>
    <FitRows v-else-if="activity" v-slot="{ rows }" :count="activity.counts.length">
      <Table class="table-fixed tabular-nums">
        <TableHeader>
          <TableRow>
            <SortHead v-model="sort" name="name">Type</SortHead>
            <TableHead class="w-11 px-0 sm:w-14 min-[2200px]:w-28"
              ><span class="sr-only">Events over time</span></TableHead
            >
            <SortHead v-model="sort" name="count" end class="w-22">Received</SortHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow
            v-for="[name, count] in sorted.slice(0, rows)"
            :key="name"
            class="cursor-pointer"
            @click="$router.push({ path: '/events', query: { name } })"
          >
            <TableCell>
              <span class="flex items-center gap-2.5">
                <span
                  class="size-2 shrink-0 rounded-[2px]"
                  :class="color(name)"
                  aria-hidden="true"
                />
                <RowLink :to="{ path: '/events', query: { name } }" class="font-mono truncate">{{
                  name
                }}</RowLink>
              </span>
            </TableCell>
            <TableCell class="px-0"
              ><SparkLine
                class="text-trend"
                :values="activity.rows.map((r) => r.events[name] ?? 0)"
                :label="name"
            /></TableCell>
            <TableCell class="text-right">{{ formatNumber(count) }}</TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </FitRows>
  </DataPanel>
</template>
