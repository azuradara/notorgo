<script setup lang="ts">
import { computed } from "vue";
import type { JourneyReport } from "@/lib/api";
import { formatNumber, formatRate } from "@/lib/format";

const props = defineProps<{ report: JourneyReport }>();
const totals = computed(() => {
  const { runs, definition } = props.report;
  const goal = {
    label: "Reached the goal",
    count: runs.converted,
    rate: formatRate(runs.converted, runs.entered),
  };
  return [
    { label: "Entered", count: runs.entered, rate: "" },
    { label: "Inside now", count: runs.active, rate: "" },
    { label: "Finished", count: runs.completed, rate: "" },
    { label: "Left early", count: runs.exited + runs.cancelled, rate: "" },
    ...(definition.goal ? [goal] : []),
  ];
});
</script>

<template>
  <div class="flex flex-wrap items-center gap-x-6 gap-y-1 px-4 py-2 border-b text-sm">
    <dl class="flex flex-wrap gap-x-6 gap-y-1 tabular-nums">
      <div v-for="{ label, count, rate } in totals" :key="label" class="flex gap-1.5">
        <dt class="text-muted-foreground">{{ label }}</dt>
        <dd>
          {{ formatNumber(count) }}
          <span v-if="rate" class="text-muted-foreground">{{ rate }}</span>
        </dd>
      </div>
    </dl>
    <RouterLink :to="`/journeys/${report.id}/contacts`" class="text-link ml-auto"
      >Contacts</RouterLink
    >
  </div>
</template>
