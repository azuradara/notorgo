<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed } from "vue";
import DetailList from "@/components/detail-list.vue";
import ListState from "@/components/list-state.vue";
import SidePanel from "@/components/side-panel.vue";
import TimeLine from "@/components/time-line.vue";
import type { JourneyReport, JourneyRunDetail } from "@/lib/api";
import { api } from "@/lib/api";
import { contactLink, formatDateTime, objectLink, valueRows } from "@/lib/format";
import { runStatuses, stepTitles } from "@/lib/journey";

type Visit = JourneyRunDetail["steps"][number];

const props = defineProps<{
  id: string;
  about?: "contact" | "object";
  previous?: string;
  next?: string;
}>();
defineEmits<{ close: []; go: [id: string] }>();

const exitReasons = { conditions: "Exit conditions", relationship: "No longer related" };

const {
  data: run,
  isPending,
  error,
  refetch,
} = useQuery({
  queryKey: ["journey-run", () => props.id],
  queryFn: () => api<JourneyRunDetail>("GET", `/journey-runs/${props.id}`),
  enabled: () => !!props.id,
  refetchInterval: (q) => (q.state.data?.status === "active" ? 5000 : false),
});
const { data: journey } = useQuery({
  queryKey: ["journeys", () => run.value?.journey_id],
  queryFn: () => api<JourneyReport>("GET", `/journeys/${run.value?.journey_id}`),
  enabled: () => !!run.value,
});

const names = computed(() => stepTitles(journey.value?.definition));
const fields = computed(() => {
  if (!run.value) {
    return [];
  }

  const { contact_id, status, exit_reason, version } = run.value;
  const { entered_at, wake_at, converted_at, finished_at } = run.value;
  const rows: [string, string][] = [
    ["Contact ID", props.about === "contact" ? "" : contact_id],
    ["Status", runStatuses[status] ?? status],
    ["Reason", exit_reason ? exitReasons[exit_reason] : ""],
    ["Entered", formatDateTime(entered_at)],
    ["Waits until", wake_at ? formatDateTime(wake_at) : ""],
    ["Reached the goal", converted_at ? formatDateTime(converted_at) : ""],
    ["Left", finished_at ? formatDateTime(finished_at) : ""],
    ["Version", String(version)],
  ];
  return rows.filter(([, value]) => value);
});
const steps = computed(() =>
  (run.value?.steps ?? []).map((visit) => ({
    key: visit.step,
    title: visit.name || names.value[visit.step] || visit.step,
    note: noteOf(visit),
    detail: visit.error ?? "",
    at: visit.entered_at,
    color: colorOf(visit),
    to: visit.message_id ? `/messages/${visit.message_id}` : undefined,
  })),
);
const event = computed(() => valueRows(run.value?.event));

function noteOf({ step, outcome, message_status }: Visit): string {
  if (!outcome) {
    return message_status ?? "";
  }

  return outcome === "skipped" ? outcome : (names.value[`${step}/${outcome}`] ?? outcome);
}

function colorOf({ error: failure, left_at }: Visit): string | undefined {
  if (failure) {
    return "bg-bad";
  }

  return left_at ? "bg-good" : undefined;
}
</script>

<template>
  <SidePanel
    :open="!!id"
    :label="about ? 'Journey' : 'Contact'"
    :previous="previous"
    :next="next"
    @close="$emit('close')"
    @go="$emit('go', $event)"
  >
    <ListState
      :pending="isPending"
      :error="error"
      :empty="!run"
      text="Not found"
      @retry="refetch()"
    >
      <div v-if="run" class="grid gap-7 min-w-0">
        <h2 class="text-lg/6 font-semibold tracking-tight break-all">
          <RouterLink v-if="about" :to="`/journeys/${run.journey_id}`" class="text-link">{{
            journey?.name
          }}</RouterLink>
          <RouterLink v-else :to="contactLink(run.contact_id)" class="text-link">{{
            run.email ?? run.contact_id
          }}</RouterLink>
        </h2>
        <RouterLink
          v-if="run.object && about !== 'object'"
          :to="objectLink(run.object)"
          class="text-link -mt-5 justify-self-start break-all"
          >{{ run.object_name || run.object.id }}</RouterLink
        >
        <RouterLink
          v-if="about === 'object'"
          :to="contactLink(run.contact_id)"
          class="text-link -mt-5 justify-self-start break-all"
          >{{ run.email ?? run.contact_id }}</RouterLink
        >
        <TimeLine :items="steps" />
        <section class="grid gap-3">
          <h3 class="font-semibold">Details</h3>
          <DetailList :rows="fields" :mono="['Contact ID']" />
        </section>
        <section v-if="event.length" class="grid gap-3">
          <h3 class="font-semibold">First event</h3>
          <DetailList :rows="event" handles />
        </section>
      </div>
    </ListState>
  </SidePanel>
</template>
