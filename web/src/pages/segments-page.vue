<script setup lang="ts">
import { useQueries, useQuery } from "@tanstack/vue-query";
import { computed } from "vue";
import { useRoute } from "vue-router";
import DataPanel from "@/components/data-panel.vue";
import HandleText from "@/components/handle-text.vue";
import ListState from "@/components/list-state.vue";
import PageHeader from "@/components/page-header.vue";
import RowLink from "@/components/row-link.vue";
import SegmentContacts from "@/components/segments/segment-contacts.vue";
import SegmentCount from "@/components/segments/segment-count.vue";
import SegmentEditor from "@/components/segments/segment-editor.vue";
import SortHead from "@/components/sort-head.vue";
import { Button } from "@/components/ui/button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useSession } from "@/composables/use-session";
import { useSort } from "@/composables/use-sort";
import type { Segment } from "@/lib/api";
import { api } from "@/lib/api";
import { countQuery, describeCondition, plain, readCondition } from "@/lib/segment";

const newSegment = "new-segment";
const route = useRoute();
const name = computed(() => String(route.params.name ?? ""));
const { canWrite } = useSession();

const { data, isPending, error, refetch } = useQuery({
  queryKey: ["segments"],
  queryFn: () => api<{ data: Segment[] }>("GET", "/segments"),
  enabled: () => !name.value,
});
const {
  data: opened,
  isPending: isOpening,
  error: openError,
  refetch: reopen,
} = useQuery({
  queryKey: ["segments", name],
  queryFn: () => api<Segment>("GET", `/segments/${name.value}`),
  enabled: () => !!name.value && name.value !== newSegment,
});

const segments = computed(() => data.value?.data ?? []);
const counts = useQueries({
  queries: computed(() => segments.value.map((segment) => countQuery(contactsQuery(segment)))),
});
const { sort, sorted } = useSort(() => segments.value, {
  name: (segment) => segment.name,
  contacts: (segment) => counts.value[segments.value.indexOf(segment)]?.data,
});

function contactsQuery({ name, conditions }: Segment) {
  return { conditions: conditions ?? { segment: name } };
}

function summaryOf({ conditions }: Segment) {
  return conditions ? describeCondition(readCondition(conditions)) : "Manual";
}

function startsWithAttribute({ conditions }: Segment) {
  return !!conditions && readCondition(conditions).rows[0]?.kind === "attribute";
}
</script>

<template>
  <SegmentEditor v-if="name === newSegment" />
  <ListState
    v-else-if="name"
    :pending="isOpening"
    :error="openError"
    :empty="!opened"
    text="Not found"
    @retry="reopen()"
  >
    <SegmentEditor v-if="opened?.conditions" :key="name" :segment="opened" />
    <SegmentContacts v-else :key="`${name}-contacts`" :name="name" />
  </ListState>
  <template v-else>
    <PageHeader title="Segments">
      <Button v-if="canWrite" as-child>
        <RouterLink :to="`/segments/${newSegment}`">Create segment</RouterLink>
      </Button>
    </PageHeader>
    <ListState
      :pending="isPending"
      :error="error"
      :empty="!segments.length"
      text="No segments yet"
      hint="A segment is the list of contacts that match your conditions, or that you add yourself."
      @retry="refetch()"
    >
      <DataPanel flush>
        <Table class="table-fixed">
          <TableHeader>
            <TableRow>
              <SortHead v-model="sort" name="name" class="w-64 max-sm:w-auto">Name</SortHead>
              <TableHead class="max-sm:hidden">Conditions</TableHead>
              <SortHead v-model="sort" name="contacts" end class="w-28">Contacts</SortHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow
              v-for="segment in sorted"
              :key="segment.name"
              class="cursor-pointer"
              @click="$router.push(`/segments/${segment.name}`)"
            >
              <TableCell class="truncate"
                ><RowLink :to="`/segments/${segment.name}`" class="font-mono font-medium">{{
                  segment.name
                }}</RowLink></TableCell
              >
              <TableCell
                class="truncate text-muted-foreground max-sm:hidden"
                :title="plain(summaryOf(segment))"
                ><span
                  class="inline-block"
                  :class="startsWithAttribute(segment) ? '' : 'first-letter:uppercase'"
                  ><HandleText :text="summaryOf(segment)" /></span
              ></TableCell>
              <TableCell class="text-right"
                ><SegmentCount :query="contactsQuery(segment)"
              /></TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </DataPanel>
    </ListState>
  </template>
</template>
