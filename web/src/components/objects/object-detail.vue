<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed } from "vue";
import { useRouter } from "vue-router";
import ConfirmButton from "@/components/confirm-button.vue";
import DataPanel from "@/components/data-panel.vue";
import DetailList from "@/components/detail-list.vue";
import EventTable from "@/components/events/event-table.vue";
import HandleText from "@/components/handle-text.vue";
import RunTable from "@/components/journeys/run-table.vue";
import ListState from "@/components/list-state.vue";
import PageButtons from "@/components/page-buttons.vue";
import PageHeader from "@/components/page-header.vue";
import RowLink from "@/components/row-link.vue";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useAction } from "@/composables/use-action";
import { usePages } from "@/composables/use-pages";
import { useSession } from "@/composables/use-session";
import type { LoggedEvent, RelatedContact, SavedObject } from "@/lib/api";
import { api } from "@/lib/api";
import { contactLink, formatDateTime, objectName, summarize, valueRows } from "@/lib/format";

const props = defineProps<{ type: string; label: string; id: string }>();
const router = useRouter();
const { canWrite } = useSession();
const path = `/objects/${props.type}/${encodeURIComponent(props.id)}`;
const {
  data: object,
  isPending,
  error,
  refetch,
} = useQuery({
  queryKey: ["object", props.type, props.id],
  queryFn: () => api<SavedObject>("GET", path),
});
const attributes = computed(() => valueRows(object.value?.attributes));
const { rows: contacts, pager: contactPager } = usePages(
  () => `${path}/contacts`,
  (contact: RelatedContact) => contact.id,
  { limit: 10 },
);
const { rows: events, pager: eventPager } = usePages(
  () => "/events",
  (event: LoggedEvent) => String(event.id),
  { params: () => ({ object_type: props.type, object: props.id }), limit: 10, poll: true },
);
const { mutate: remove } = useAction(
  () => api("DELETE", path),
  () => router.push(`/objects/${props.type}`),
);
</script>

<template>
  <ListState
    :pending="isPending"
    :error="error"
    :empty="!object"
    text="Not found"
    @retry="refetch()"
  >
    <div v-if="object">
      <PageHeader :title="objectName(object)" :back="{ to: `/objects/${type}`, label }">
        <ConfirmButton
          v-if="canWrite"
          label="Delete"
          :title="`Delete ${objectName(object)}?`"
          text="Its contacts and their events are kept."
          @confirm="remove()"
        />
      </PageHeader>
      <div class="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_22rem]">
        <div class="grid min-w-0 gap-5">
          <DataPanel title="Contacts" flush>
            <p v-if="!contacts.length" class="p-8 text-center text-muted-foreground">No contacts</p>
            <Table v-else class="table-fixed">
              <TableHeader>
                <TableRow>
                  <TableHead>Contact</TableHead>
                  <TableHead>Relationship</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow
                  v-for="contact in contacts"
                  :key="contact.id"
                  class="cursor-pointer"
                  @click="$router.push(contactLink(contact.id))"
                >
                  <TableCell class="truncate"
                    ><RowLink :to="contactLink(contact.id)">{{
                      contact.email ?? contact.id
                    }}</RowLink></TableCell
                  >
                  <TableCell class="truncate text-muted-foreground"
                    ><HandleText :text="summarize(contact.attributes)"
                  /></TableCell>
                </TableRow>
              </TableBody>
            </Table>
            <template #footer><PageButtons :pager="contactPager" /></template>
          </DataPanel>
          <RunTable about="object" :path="path" />
          <DataPanel title="Events" flush>
            <p v-if="!events.length" class="p-8 text-center text-muted-foreground">No events</p>
            <EventTable v-else :key="eventPager.page" :events="events" contact />
            <template #footer><PageButtons :pager="eventPager" /></template>
          </DataPanel>
        </div>
        <div class="grid min-w-0 gap-5">
          <DataPanel title="Details"
            ><DetailList
              :rows="[
                ['ID', object.id],
                ['Created', formatDateTime(object.created_at)],
                ['Updated', formatDateTime(object.updated_at)],
              ]"
              :mono="['ID']"
          /></DataPanel>
          <DataPanel v-if="attributes.length" title="Attributes"
            ><DetailList :rows="attributes" handles
          /></DataPanel>
        </div>
      </div>
    </div>
  </ListState>
</template>
