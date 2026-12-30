<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { useLocalStorage } from "@vueuse/core";
import { computed } from "vue";
import CodeExample from "@/components/code-example.vue";
import DataPanel from "@/components/data-panel.vue";
import JourneyTable from "@/components/journeys/journey-table.vue";
import ListState from "@/components/list-state.vue";
import FitRows from "@/components/overview/fit-rows.vue";
import OverviewBroadcasts from "@/components/overview/overview-broadcasts.vue";
import OverviewChannels from "@/components/overview/overview-channels.vue";
import OverviewContacts from "@/components/overview/overview-contacts.vue";
import OverviewEvents from "@/components/overview/overview-events.vue";
import OverviewFailures from "@/components/overview/overview-failures.vue";
import OverviewGraph from "@/components/overview/overview-graph.vue";
import OverviewLive from "@/components/overview/overview-live.vue";
import OverviewProblems from "@/components/overview/overview-problems.vue";
import PageHeader from "@/components/page-header.vue";
import SegmentedControl from "@/components/segmented-control.vue";
import { useBroadcasts } from "@/composables/use-broadcasts";
import { useJourneys } from "@/composables/use-journeys";
import { useStats } from "@/composables/use-stats";
import { periods } from "@/lib/activity";
import type { Message, Page } from "@/lib/api";
import { api } from "@/lib/api";
import { sendExample } from "@/lib/example";

const days = useLocalStorage("overview-days", "7");
const { data: stats, isPending, error, refetch } = useStats(() => days.value);
const {
  data: latest,
  isPending: isLatestPending,
  error: latestError,
  refetch: refetchLatest,
} = useQuery({
  queryKey: ["messages", "latest"],
  queryFn: () => api<Page<Message>>("GET", "/messages?limit=1"),
});
const { data: broadcasts } = useBroadcasts();
const { data: journeys } = useJourneys();
const activeJourneys = computed(() =>
  (journeys.value ?? []).filter((journey) => journey.status === "active"),
);
</script>

<template>
  <PageHeader title="Overview" data-wide>
    <SegmentedControl v-model="days" label="Period" :options="periods" />
  </PageHeader>
  <ListState
    :pending="isPending || isLatestPending"
    :error="error ?? latestError"
    :empty="!latest?.data.length && !broadcasts?.data.length"
    text="No messages yet"
    hint="Create an API key and send your first message."
    @retry="
      refetch();
      refetchLatest();
    "
  >
    <template #empty><CodeExample :code="sendExample()" /></template>
    <div v-if="stats" class="flex flex-col gap-4 md:min-h-[calc(100dvh-6.5rem)]">
      <OverviewProblems
        v-if="broadcasts && journeys"
        :days="days"
        :stats="stats"
        :broadcasts="broadcasts.data"
        :journeys="activeJourneys"
      />
      <OverviewGraph :days="days" :stats="stats" />
      <div class="grid flex-1 gap-4 min-[1280px]:grid-cols-[minmax(0,1fr)_21rem]">
        <div class="board grid min-w-0 gap-4">
          <OverviewChannels class="[grid-area:channels]" :stats="stats" />
          <OverviewEvents class="list [grid-area:events]" :days="days" />
          <DataPanel
            title="Active journeys"
            flush
            class="list [grid-area:journeys]"
            :style="{ '--rows': activeJourneys.length }"
          >
            <template #actions
              ><RouterLink to="/journeys" class="text-link text-[13px]"
                >All journeys</RouterLink
              ></template
            >
            <p v-if="!activeJourneys.length" class="p-8 text-center text-muted-foreground">
              No active journeys
            </p>
            <FitRows v-else v-slot="{ rows }" :count="activeJourneys.length"
              ><JourneyTable :journeys="activeJourneys" :days="days" :limit="rows" compact
            /></FitRows>
          </DataPanel>
          <div class="side">
            <OverviewBroadcasts
              v-if="broadcasts"
              class="[grid-area:broadcasts]"
              :days="days"
              :broadcasts="broadcasts.data"
            />
            <div class="flex min-w-0 flex-col gap-4 [grid-area:numbers]">
              <OverviewContacts class="max-h-60 flex-1" :days="days" />
              <OverviewFailures :stats="stats" />
            </div>
          </div>
        </div>
        <OverviewLive />
      </div>
    </div>
  </ListState>
</template>

<style scoped>
.board {
  grid-template: "channels" "broadcasts" "numbers" "events" "journeys" / minmax(0, 1fr);
}
.side {
  display: contents;
}
@media (min-width: 1024px) {
  .list {
    height: 100%;
    max-height: calc(85px + 40px * max(3, var(--rows)));
  }
  .board {
    grid-template:
      "channels channels channels" auto
      "broadcasts broadcasts numbers" auto
      "events journeys journeys" 1fr
      / 23.75rem minmax(0, 3fr) minmax(14.5rem, 4fr);
  }
}
@media (min-width: 1840px) {
  .board {
    grid-template:
      "channels channels side" auto
      "events journeys side" 1fr
      / 23.75rem minmax(0, 1fr) minmax(0, 1fr);
  }
  .side {
    display: grid;
    grid: "broadcasts" auto "numbers" 1fr / minmax(0, 1fr);
    grid-area: side;
    gap: 1rem;
  }
}
@media (min-width: 2200px) {
  .board {
    grid-template:
      "channels side events" auto
      "journeys side events" 1fr
      / minmax(0, 5fr) minmax(0, 4fr) minmax(0, 3fr);
  }
}
</style>
