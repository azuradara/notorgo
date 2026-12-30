<script setup lang="ts">
import { computed, ref } from "vue";
import DataPanel from "@/components/data-panel.vue";
import JourneyRunPanel from "@/components/journeys/journey-run-panel.vue";
import ListState from "@/components/list-state.vue";
import PageButtons from "@/components/page-buttons.vue";
import TimeAgo from "@/components/time-ago.vue";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { usePages } from "@/composables/use-pages";
import type { ContactRun } from "@/lib/api";
import { runStatuses } from "@/lib/journey";

const props = defineProps<{ path: string; about: "contact" | "object" }>();
const { rows, isPending, error, refetch, pager } = usePages(
  () => `${props.path}/journey-runs`,
  (row: ContactRun) => row.id,
  { poll: true },
);
const otherHead = computed(() => {
  if (props.about === "object") {
    return "Contact";
  }

  return rows.value.some((r) => r.object) ? "Object" : "";
});

const opened = ref("");
const position = computed(() => rows.value.findIndex((r) => r.id === opened.value));

function toggle(id: string) {
  opened.value = opened.value === id ? "" : id;
}
</script>

<template>
  <ListState
    :pending="isPending"
    :error="error"
    :empty="!rows.length && about === 'contact'"
    text="No journeys"
    @retry="refetch()"
  >
    <DataPanel :title="about === 'object' ? 'Journeys' : undefined" flush>
      <p v-if="!rows.length" class="p-8 text-center text-muted-foreground">No journeys</p>
      <Table v-else class="table-fixed">
        <TableHeader>
          <TableRow>
            <TableHead>Journey</TableHead>
            <TableHead v-if="otherHead" class="hidden md:table-cell">{{ otherHead }}</TableHead>
            <TableHead class="w-24">Status</TableHead>
            <TableHead class="hidden w-36 md:table-cell">Step</TableHead>
            <TableHead class="hidden w-20 md:table-cell">Goal</TableHead>
            <TableHead class="w-28 text-right">Entered</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow
            v-for="run in rows"
            :key="run.id"
            class="cursor-pointer"
            :data-state="run.id === opened ? 'selected' : undefined"
            data-opens="Journey"
            @click="toggle(run.id)"
          >
            <TableCell class="truncate">
              <button
                type="button"
                class="truncate max-w-full text-left outline-none focus-visible:underline"
                @click.stop="toggle(run.id)"
              >
                {{ run.journey_name }}
              </button>
            </TableCell>
            <TableCell
              v-if="otherHead"
              class="hidden truncate md:table-cell text-muted-foreground"
              >{{
                about === "object"
                  ? (run.email ?? run.contact_id)
                  : run.object_name || run.object?.id
              }}</TableCell
            >
            <TableCell>{{ runStatuses[run.status] }}</TableCell>
            <TableCell class="hidden truncate md:table-cell text-muted-foreground">{{
              run.step_name || run.step
            }}</TableCell>
            <TableCell class="hidden md:table-cell text-muted-foreground">{{
              run.converted_at ? "Reached" : ""
            }}</TableCell>
            <TableCell class="text-right"><TimeAgo :at="run.entered_at" /></TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <template #footer><PageButtons :pager="pager" /></template>
    </DataPanel>
  </ListState>
  <JourneyRunPanel
    :id="opened"
    :about="about"
    :previous="rows[position - 1]?.id"
    :next="position < 0 ? undefined : rows[position + 1]?.id"
    @close="opened = ''"
    @go="opened = $event"
  />
</template>
