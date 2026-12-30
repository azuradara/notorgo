<script setup lang="ts">
import { refDebounced, watchDebounced } from "@vueuse/core";
import { computed, ref, useTemplateRef, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import ContactTable from "@/components/contacts/contact-table.vue";
import DataPanel from "@/components/data-panel.vue";
import ListState from "@/components/list-state.vue";
import PageButtons from "@/components/page-buttons.vue";
import SearchInput from "@/components/search-input.vue";
import SegmentCount from "@/components/segments/segment-count.vue";
import SegmentGroup from "@/components/segments/segment-group.vue";
import { Button } from "@/components/ui/button";
import { usePages } from "@/composables/use-pages";
import { useSession } from "@/composables/use-session";
import type { Contact } from "@/lib/api";
import { fromQuery, newGroup, writeCondition } from "@/lib/segment";

const props = defineProps<{ segment?: string }>();
defineSlots<{ actions?: (props: { contact: Contact }) => unknown; empty?: () => unknown }>();
const route = useRoute();
const router = useRouter();
const { canWrite } = useSession();

const searchText = ref(String(route.query.search ?? ""));
const typed = refDebounced(searchText, 300);
const search = computed(() => typed.value.trim() || undefined);

const form = useTemplateRef<HTMLFormElement>("form");
const group = ref(fromQuery(route.query.filter));
const isFilterOpen = ref(group.value.rows.length > 0);
const groupJson = computed(() => JSON.stringify(writeCondition(group.value)));
const filter = ref(groupJson.value);

const isFiltered = computed(() => !!(search.value || filter.value));
const body = computed(() => {
  const conditions = [];
  if (props.segment) {
    conditions.push({ segment: props.segment });
  }

  if (filter.value) {
    conditions.push(JSON.parse(filter.value));
  }

  return {
    search: search.value,
    conditions: conditions.length > 1 ? { and: conditions } : conditions[0],
  };
});
const { rows, isPending, isPlaceholderData, error, refetch, pager } = usePages(
  () => "/contacts/search",
  (contact: Contact) => contact.id,
  { body: () => body.value },
);

function clear() {
  searchText.value = "";
  group.value = newGroup();
}

watchDebounced(
  groupJson,
  (json) => {
    if (!form.value?.querySelector(":invalid")) {
      filter.value = json;
    }
  },
  { debounce: 500 },
);
watch([search, filter], () =>
  router.replace({ path: route.path, query: { search: search.value, filter: filter.value } }),
);
</script>

<template>
  <div class="mb-3 grid gap-3">
    <div class="flex gap-2">
      <SearchInput v-model="searchText" label="Name, email, phone or ID" class="min-w-0 flex-1" />
      <Button variant="outline" :aria-expanded="isFilterOpen" @click="isFilterOpen = !isFilterOpen"
        ><span class="i-lucide-list-filter size-4" aria-hidden="true" />Filter<span
          v-if="group.rows.length"
          class="tabular-nums text-muted-foreground"
          >{{ group.rows.length }}</span
        ></Button
      >
    </div>
    <DataPanel v-if="isFilterOpen">
      <form ref="form" @submit.prevent><SegmentGroup v-model="group" /></form>
      <template v-if="filter && !segment && canWrite" #footer>
        <div class="flex justify-end border-t px-4 py-2">
          <Button as-child variant="ghost" size="sm"
            ><RouterLink :to="{ path: '/segments/new-segment', query: { filter } }"
              >Save as segment</RouterLink
            ></Button
          >
        </div>
      </template>
    </DataPanel>
  </div>
  <ListState
    :pending="isPending"
    :error="error"
    :empty="!rows.length"
    :text="isFiltered ? 'No contacts found' : 'No contacts yet'"
    @retry="refetch()"
  >
    <template #empty>
      <Button v-if="isFiltered" variant="outline" size="sm" @click="clear()">Clear filters</Button>
      <slot v-else name="empty" />
    </template>
    <DataPanel title="Contacts" flush>
      <template #status><SegmentCount :query="body" /></template>
      <ContactTable
        :contacts="rows"
        class="transition-opacity"
        :class="isPlaceholderData ? 'opacity-50' : ''"
      >
        <template v-if="$slots.actions" #actions="{ contact }"
          ><slot name="actions" :contact="contact"
        /></template>
      </ContactTable>
      <template #footer><PageButtons :pager="pager" /></template>
    </DataPanel>
  </ListState>
</template>
