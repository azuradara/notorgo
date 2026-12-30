<script setup lang="ts">
import { ref } from "vue";
import EventPanel from "@/components/events/event-panel.vue";
import HandleText from "@/components/handle-text.vue";
import TimeAgo from "@/components/time-ago.vue";
import { Table, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { useEventColors } from "@/composables/use-event-activity";
import { useNeighbors } from "@/composables/use-neighbors";
import type { LoggedEvent } from "@/lib/api";
import { summarize } from "@/lib/format";

const props = defineProps<{ events: LoggedEvent[]; contact?: boolean }>();
const { color } = useEventColors();
const selected = ref<LoggedEvent>();
const { previous, next } = useNeighbors(
  () => props.events,
  () => String(selected.value?.id ?? ""),
);

function toggle(event: LoggedEvent) {
  selected.value = event.id === selected.value?.id ? undefined : event;
}

function go(id: string) {
  selected.value = props.events.find((event) => String(event.id) === id);
}
</script>

<template>
  <Table class="table-fixed">
    <TableHeader>
      <TableRow>
        <TableHead class="w-56">Type</TableHead>
        <TableHead v-if="contact" class="max-sm:hidden">Contact</TableHead>
        <TableHead class="max-md:hidden">Data</TableHead>
        <TableHead class="w-24 text-right">Occurred</TableHead>
      </TableRow>
    </TableHeader>
    <TransitionGroup tag="tbody" name="row" class="[&_tr:last-child]:border-0">
      <TableRow
        v-for="event in events"
        :key="event.id"
        class="cursor-pointer"
        :data-state="event.id === selected?.id ? 'selected' : undefined"
        data-opens="Event"
        @click="toggle(event)"
      >
        <TableCell class="truncate"
          ><button
            type="button"
            class="flex max-w-full items-center gap-2.5 outline-none focus-visible:underline"
            @click.stop="toggle(event)"
          >
            <span
              class="size-2 shrink-0 rounded-[2px]"
              :class="color(event.name)"
              aria-hidden="true"
            />
            <span class="font-mono truncate">{{ event.name }}</span>
          </button></TableCell
        >
        <TableCell v-if="contact" class="truncate max-sm:hidden">{{
          event.contact.email ?? event.contact.id
        }}</TableCell>
        <TableCell class="truncate text-muted-foreground max-md:hidden"
          ><HandleText :text="summarize(event.data)"
        /></TableCell>
        <TableCell class="text-right"><TimeAgo :at="event.occurred_at" /></TableCell>
      </TableRow>
    </TransitionGroup>
  </Table>
  <EventPanel
    :event="selected"
    :previous="previous"
    :next="next"
    @close="selected = undefined"
    @go="go"
  />
</template>
