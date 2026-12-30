<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import DataPanel from "@/components/data-panel.vue";
import ListState from "@/components/list-state.vue";
import RowLink from "@/components/row-link.vue";
import SearchInput from "@/components/search-input.vue";
import SortHead from "@/components/sort-head.vue";
import TemplatesHeader from "@/components/templates/templates-header.vue";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import WhatsAppEditor from "@/components/whatsapp/whatsapp-editor.vue";
import WhatsAppStatus from "@/components/whatsapp/whatsapp-status.vue";
import { useSearch } from "@/composables/use-search";
import { useSort } from "@/composables/use-sort";
import type { WhatsAppTemplate } from "@/lib/api";
import { api } from "@/lib/api";

const newTemplate = "new-template";
const route = useRoute();
const router = useRouter();
const name = computed(() => String(route.params.name ?? ""));
const { data, isPending, isFetching, error, refetch } = useQuery({
  queryKey: ["whatsapp-templates"],
  queryFn: () => api<{ data: WhatsAppTemplate[] }>("GET", "/whatsapp/templates"),
  refetchInterval: 30_000,
});
const groups = computed(() => Map.groupBy(data.value?.data ?? [], (template) => template.name));
const chosen = computed(() => groups.value.get(name.value) ?? []);
const { search, found } = useSearch(
  () => [...groups.value],
  ([name, versions]) => [name, ...versions.map((version) => version.text)],
);
const { sort, sorted } = useSort(() => found.value, {
  name: ([name]) => name,
  category: ([, versions]) => categoriesOf(versions),
  status: ([, versions]) => versions[0]!.status,
});

function categoriesOf(versions: WhatsAppTemplate[]) {
  const names = versions.map(({ marketing }) => (marketing ? "Marketing" : "Utility"));
  return [...new Set(names)].join(", ");
}

function languagesByStatus(versions: WhatsAppTemplate[]) {
  const groups = Map.groupBy(versions, ({ status }) => status);
  return [...groups].map(([status, versions]) => ({
    status,
    languages: versions.map(({ language }) => language).join(", "),
  }));
}
</script>

<template>
  <WhatsAppEditor v-if="name === newTemplate" />
  <ListState
    v-else-if="name"
    :pending="isPending || (isFetching && !chosen.length)"
    :error="error"
    :empty="!chosen.length"
    text="Template not found"
    @retry="refetch()"
  >
    <WhatsAppEditor :key="name" :name="name" :templates="chosen" />
  </ListState>
  <template v-else>
    <TemplatesHeader channel="whatsapp" />
    <SearchInput v-model="search" label="Name or text" class="mb-3" />
    <ListState
      :pending="isPending"
      :error="error"
      :empty="!found.length"
      :text="groups.size ? 'Nothing found' : 'No WhatsApp templates yet'"
      :hint="groups.size ? undefined : 'Choose the WhatsApp numbers in the settings first.'"
      @retry="refetch()"
    >
      <DataPanel flush>
        <Table class="table-fixed">
          <TableHeader>
            <TableRow>
              <SortHead v-model="sort" name="name" class="sm:w-60">Name</SortHead>
              <SortHead v-model="sort" name="category" class="hidden w-32 sm:table-cell"
                >Category</SortHead
              >
              <SortHead v-model="sort" name="status" class="w-44 sm:w-72">Status</SortHead>
              <TableHead class="hidden lg:table-cell">Text</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow
              v-for="[template, versions] in sorted"
              :key="template"
              class="cursor-pointer"
              @click="router.push(`/templates/whatsapp/${template}`)"
            >
              <TableCell class="truncate font-medium">
                <RowLink :to="`/templates/whatsapp/${template}`"
                  ><span class="font-mono">{{ template }}</span></RowLink
                >
              </TableCell>
              <TableCell class="hidden sm:table-cell">{{ categoriesOf(versions) }}</TableCell>
              <TableCell>
                <span class="flex flex-wrap gap-x-4 gap-y-1">
                  <span
                    v-for="{ status, languages } in languagesByStatus(versions)"
                    :key="status"
                    class="flex items-center gap-2"
                    ><WhatsAppStatus :status="status" />{{ languages }}</span
                  >
                </span>
              </TableCell>
              <TableCell class="hidden truncate text-muted-foreground lg:table-cell"
                ><bdi>{{ versions[0]!.content?.body ?? versions[0]!.text }}</bdi></TableCell
              >
            </TableRow>
          </TableBody>
        </Table>
      </DataPanel>
    </ListState>
  </template>
</template>
