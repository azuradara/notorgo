<script setup lang="ts">
import { useLocalStorage } from "@vueuse/core";
import { ref } from "vue";
import EventChart from "@/components/charts/event-chart.vue";
import DataPanel from "@/components/data-panel.vue";
import EventTable from "@/components/events/event-table.vue";
import SegmentedControl from "@/components/segmented-control.vue";
import { useEventActivity, useEventColors } from "@/composables/use-event-activity";
import { useLatestEvents } from "@/composables/use-latest-events";
import { periods } from "@/lib/activity";
import { formatNumber } from "@/lib/format";

const props = defineProps<{ id: string }>();
const days = useLocalStorage("contact-days", "30");
const name = ref("");
const activity = useEventActivity(() => days.value, props.id);
const { color } = useEventColors();
const { data: latest } = useLatestEvents(() => ({
  contact: props.id,
  name: name.value || undefined,
  limit: 10,
}));

function toggle(type: string) {
  name.value = name.value === type ? "" : type;
}
</script>

<template>
  <div class="grid content-start gap-5">
    <DataPanel title="Activity">
      <template #actions
        ><SegmentedControl v-model="days" label="Period" :options="periods"
      /></template>
      <EventChart
        v-if="activity"
        :key="activity.days"
        :rows="activity.rows"
        :hours="activity.hours"
        :height="110"
        :name="name"
      />
      <ul v-if="activity?.counts.length" class="mt-4 flex flex-wrap gap-1.5">
        <li v-for="[type, count] in activity.counts" :key="type">
          <button
            type="button"
            :aria-pressed="name === type"
            class="flex h-7 items-center gap-2 rounded-md border px-2 text-[13px] outline-none transition-colors hover:bg-muted/60 focus-visible:ring-2 focus-visible:ring-ring aria-pressed:border-foreground"
            @click="toggle(type)"
          >
            <span class="size-2 rounded-[2px]" :class="color(type)" aria-hidden="true" /><span
              class="font-mono"
              >{{ type }}</span
            >
            <span class="tabular-nums text-muted-foreground">{{ formatNumber(count) }}</span>
          </button>
        </li>
      </ul>
    </DataPanel>
    <DataPanel title="Latest events" flush>
      <template #actions
        ><RouterLink
          :to="{ path: '/events/all', query: { contact: id, name: name || undefined } }"
          class="text-link text-[13px]"
          >All events</RouterLink
        ></template
      >
      <p v-if="latest && !latest.data.length" class="p-8 text-center text-muted-foreground">
        No events
      </p>
      <EventTable v-else-if="latest" :events="latest.data" />
    </DataPanel>
  </div>
</template>
