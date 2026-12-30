<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import DataPanel from "@/components/data-panel.vue";
import ListState from "@/components/list-state.vue";
import PushEditor from "@/components/push/push-editor.vue";
import RowLink from "@/components/row-link.vue";
import SearchInput from "@/components/search-input.vue";
import SortHead from "@/components/sort-head.vue";
import TemplatesHeader from "@/components/templates/templates-header.vue";
import TimeAgo from "@/components/time-ago.vue";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useSearch } from "@/composables/use-search";
import { useSort } from "@/composables/use-sort";
import type { PushTemplate } from "@/lib/api";
import { api } from "@/lib/api";
import { pickLocale } from "@/lib/locale";

const newTemplate = "new-template";
const route = useRoute();
const router = useRouter();
const name = computed(() => String(route.params.name ?? ""));
const { data, isPending, isFetching, error, refetch } = useQuery({
  queryKey: ["push-templates"],
  queryFn: () => api<{ data: PushTemplate[] }>("GET", "/push/templates"),
});
const templates = computed(() => data.value?.data ?? []);
const chosen = computed(() => templates.value.find((template) => template.name === name.value));
const { search, found } = useSearch(
  () => templates.value,
  ({ name, locales }) => [
    name,
    ...Object.values(locales).flatMap(({ title, body }) => [title, body]),
  ],
);
const { sort, sorted } = useSort(() => found.value, {
  name: (template) => template.name,
  updated: (template) => template.updated_at,
});
</script>

<template>
  <PushEditor v-if="name === newTemplate" />
  <ListState
    v-else-if="name"
    :pending="isPending || (isFetching && !chosen)"
    :error="error"
    :empty="!chosen"
    text="Template not found"
    @retry="refetch()"
  >
    <PushEditor :key="name" :template="chosen" />
  </ListState>
  <template v-else>
    <TemplatesHeader channel="push" />
    <SearchInput v-model="search" label="Name or text" class="mb-3" />
    <ListState
      :pending="isPending"
      :error="error"
      :empty="!found.length"
      :text="templates.length ? 'Nothing found' : 'No push templates yet'"
      :hint="templates.length ? undefined : 'Broadcasts, journeys and the API use them.'"
      @retry="refetch()"
    >
      <DataPanel flush>
        <Table class="table-fixed">
          <TableHeader>
            <TableRow>
              <SortHead v-model="sort" name="name" class="w-60">Name</SortHead>
              <TableHead class="hidden sm:table-cell">Title</TableHead>
              <TableHead class="w-32">Languages</TableHead>
              <SortHead v-model="sort" name="updated" end class="w-32">Updated</SortHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow
              v-for="template in sorted"
              :key="template.name"
              class="cursor-pointer"
              @click="router.push(`/templates/push/${template.name}`)"
            >
              <TableCell class="truncate font-medium">
                <RowLink :to="`/templates/push/${template.name}`"
                  ><span class="font-mono">{{ template.name }}</span></RowLink
                >
              </TableCell>
              <TableCell class="hidden truncate text-muted-foreground sm:table-cell"
                ><bdi>{{ pickLocale(template.locales)?.title }}</bdi></TableCell
              >
              <TableCell class="truncate">{{ Object.keys(template.locales).join(", ") }}</TableCell>
              <TableCell class="text-right"><TimeAgo :at="template.updated_at" /></TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </DataPanel>
    </ListState>
  </template>
</template>
