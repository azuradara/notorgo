<script setup lang="ts">
import { refDebounced } from "@vueuse/core";
import { computed, ref, watch } from "vue";
import { useRoute } from "vue-router";
import CodeExample from "@/components/code-example.vue";
import DataPanel from "@/components/data-panel.vue";
import HandleText from "@/components/handle-text.vue";
import ListState from "@/components/list-state.vue";
import ObjectDetail from "@/components/objects/object-detail.vue";
import PageButtons from "@/components/page-buttons.vue";
import PageHeader from "@/components/page-header.vue";
import RowLink from "@/components/row-link.vue";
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
import { useObjectTypes } from "@/composables/use-names";
import { usePages } from "@/composables/use-pages";
import type { SavedObject } from "@/lib/api";
import { objectExample } from "@/lib/example";
import { objectLink, objectName, summarize } from "@/lib/format";

const route = useRoute();
const type = computed(() => String(route.params.type));
const id = computed(() => String(route.params.id ?? ""));
const types = useObjectTypes();
const label = computed(
  () => types.value?.find(({ name }) => name === type.value)?.label ?? type.value,
);

const searchText = ref("");
const typed = refDebounced(searchText, 300);
const search = computed(() => typed.value.trim() || undefined);
const { rows, isPending, error, refetch, pager } = usePages(
  () => `/objects/${type.value}`,
  (object: SavedObject) => object.id,
  { params: () => ({ search: search.value }), enabled: () => !id.value && !!route.params.type },
);

function summarizeWithoutName({ attributes }: SavedObject) {
  const { name: _, ...rest } = attributes;
  return summarize(rest);
}

watch(type, () => (searchText.value = ""));
</script>

<template>
  <ObjectDetail v-if="id" :id="id" :key="`${type}/${id}`" :type="type" :label="label" />
  <template v-else>
    <PageHeader :title="label" />
    <SearchInput v-model="searchText" label="Name or ID" class="mb-3" />
    <ListState
      :pending="isPending"
      :error="error"
      :empty="!rows.length"
      :text="search ? 'Nothing found' : 'Nothing saved yet'"
      @retry="refetch()"
    >
      <template v-if="!search" #empty><CodeExample :code="objectExample(type)" /></template>
      <DataPanel flush>
        <Table class="table-fixed">
          <TableHeader>
            <TableRow>
              <TableHead>Name</TableHead>
              <TableHead class="hidden w-[40%] sm:table-cell">Attributes</TableHead>
              <TableHead class="hidden w-84 xl:table-cell">ID</TableHead>
              <TableHead class="w-28 text-right">Created</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow
              v-for="object in rows"
              :key="object.id"
              class="cursor-pointer"
              @click="$router.push(objectLink(object))"
            >
              <TableCell class="truncate"
                ><RowLink :to="objectLink(object)">{{ objectName(object) }}</RowLink></TableCell
              >
              <TableCell class="hidden truncate text-muted-foreground sm:table-cell"
                ><HandleText :text="summarizeWithoutName(object)"
              /></TableCell>
              <TableCell class="hidden truncate font-mono text-muted-foreground xl:table-cell">{{
                object.id
              }}</TableCell>
              <TableCell class="text-right"><TimeAgo :at="object.created_at" /></TableCell>
            </TableRow>
          </TableBody>
        </Table>
        <template #footer><PageButtons :pager="pager" /></template>
      </DataPanel>
    </ListState>
  </template>
</template>
