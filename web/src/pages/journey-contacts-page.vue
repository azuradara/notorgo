<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { refDebounced } from "@vueuse/core";
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import DataPanel from "@/components/data-panel.vue";
import JourneyRunPanel from "@/components/journeys/journey-run-panel.vue";
import ListState from "@/components/list-state.vue";
import OptionSelect from "@/components/option-select.vue";
import PageButtons from "@/components/page-buttons.vue";
import PageHeader from "@/components/page-header.vue";
import SearchInput from "@/components/search-input.vue";
import TimeAgo from "@/components/time-ago.vue";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useNeighbors } from "@/composables/use-neighbors";
import { usePages } from "@/composables/use-pages";
import type { JourneyReport, JourneyRun } from "@/lib/api";
import { api } from "@/lib/api";
import { capitalize } from "@/lib/format";
import { runStatuses, stepTitles } from "@/lib/journey";

const route = useRoute();
const router = useRouter();
const path = computed(() => `/journeys/${String(route.params.id)}`);
const selected = computed(() => String(route.params.run ?? ""));
const status = ref("all");
const contact = ref("");
const typed = refDebounced(contact, 300);

const { data: journey } = useQuery({
  queryKey: ["journeys", () => String(route.params.id)],
  queryFn: () => api<JourneyReport>("GET", path.value),
});
const { rows, isPending, error, refetch, pager } = usePages(
  () => `${path.value}/runs`,
  (run: JourneyRun) => run.id,
  {
    params: () => ({
      status: status.value === "all" ? undefined : status.value,
      contact: typed.value.trim(),
    }),
    poll: true,
  },
);
const { previous, next } = useNeighbors(
  () => rows.value,
  () => selected.value,
);

const stepNames = computed(() => stepTitles(journey.value?.definition));
const objectType = computed(() => journey.value?.definition.object);
const hasGoal = computed(() => !!journey.value?.definition.goal);

const close = () => router.push(`${path.value}/contacts`);
const toggle = (id: string) =>
  id === selected.value ? close() : router.push(`${path.value}/contacts/${id}`);
</script>

<template>
  <div class="transition-[padding] duration-250 ease-out" :class="selected ? 'xl:pr-130' : ''">
    <PageHeader title="Contacts" :back="{ to: path, label: journey?.name ?? 'Journey' }" />
    <div class="flex flex-wrap gap-2 mb-4">
      <SearchInput v-model="contact" label="Email address or ID" class="w-72" />
      <OptionSelect
        v-model="status"
        label="Status"
        :options="{ all: 'All statuses', ...runStatuses }"
      />
    </div>
    <ListState
      :pending="isPending"
      :error="error"
      :empty="!rows.length"
      text="No contacts"
      @retry="refetch()"
    >
      <DataPanel flush>
        <Table class="table-fixed">
          <TableHeader>
            <TableRow>
              <TableHead>Contact</TableHead>
              <TableHead v-if="objectType" class="hidden md:table-cell">{{
                capitalize(objectType)
              }}</TableHead>
              <TableHead class="w-28">Status</TableHead>
              <TableHead class="hidden w-40 md:table-cell">Step</TableHead>
              <TableHead v-if="hasGoal" class="hidden w-24 md:table-cell">Goal</TableHead>
              <TableHead class="text-right w-24">Entered</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow
              v-for="run in rows"
              :key="run.id"
              class="cursor-pointer"
              :data-state="run.id === selected ? 'selected' : undefined"
              data-opens="Contact"
              @click="toggle(run.id)"
            >
              <TableCell class="truncate">
                <button
                  type="button"
                  class="truncate max-w-full text-left outline-none focus-visible:underline"
                  @click.stop="toggle(run.id)"
                >
                  {{ run.email ?? run.contact_id }}
                </button>
              </TableCell>
              <TableCell
                v-if="objectType"
                class="hidden truncate md:table-cell text-muted-foreground"
                >{{ run.object_name || run.object?.id }}</TableCell
              >
              <TableCell>{{ runStatuses[run.status] }}</TableCell>
              <TableCell class="hidden truncate md:table-cell text-muted-foreground">{{
                run.step && (stepNames[run.step] ?? run.step)
              }}</TableCell>
              <TableCell v-if="hasGoal" class="hidden md:table-cell text-muted-foreground">{{
                run.converted_at ? "Reached" : ""
              }}</TableCell>
              <TableCell class="text-right"><TimeAgo :at="run.entered_at" /></TableCell>
            </TableRow>
          </TableBody>
        </Table>
        <template #footer><PageButtons :pager="pager" /></template
      ></DataPanel>
    </ListState>
  </div>
  <JourneyRunPanel :id="selected" :previous="previous" :next="next" @close="close()" @go="toggle" />
</template>
