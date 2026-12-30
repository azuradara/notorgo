<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed, reactive, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import ContactPicker from "@/components/contacts/contact-picker.vue";
import DataPanel from "@/components/data-panel.vue";
import EventTable from "@/components/events/event-table.vue";
import ListState from "@/components/list-state.vue";
import OptionSelect from "@/components/option-select.vue";
import PageButtons from "@/components/page-buttons.vue";
import PageHeader from "@/components/page-header.vue";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useEvents } from "@/composables/use-names";
import { usePages } from "@/composables/use-pages";
import type { Contact, LoggedEvent } from "@/lib/api";
import { api } from "@/lib/api";

const route = useRoute();
const router = useRouter();
const eventNames = useEvents();
const fromQuery = (key: string) => String(route.query[key] ?? "");

const filters = reactive({
  contact: fromQuery("contact"),
  name: fromQuery("name") || "all",
  from: fromQuery("from"),
  to: fromQuery("to"),
});
const active = computed(() => ({
  contact: filters.contact || undefined,
  name: filters.name === "all" ? undefined : filters.name,
  from: filters.from || undefined,
  to: filters.to || undefined,
}));
const isFiltered = computed(() => Object.values(active.value).some(Boolean));
const types = computed(() => ({
  all: "All types",
  ...Object.fromEntries((eventNames.value ?? []).map(({ name }) => [name, name])),
}));

const contact = ref<Contact | null>(null);
useQuery({
  queryKey: ["contact", filters.contact, "picked"],
  queryFn: async () => {
    contact.value = await api<Contact>("GET", `/contacts/${encodeURIComponent(filters.contact)}`);
    return contact.value;
  },
  enabled: !!filters.contact,
  staleTime: Infinity,
  gcTime: 0,
});

const { rows, isPending, error, refetch, pager } = usePages(
  () => "/events",
  (event: LoggedEvent) => String(event.id),
  {
    params: () => ({
      ...active.value,
      from: midnight(filters.from),
      to: midnight(filters.to, 1),
    }),
    poll: true,
  },
);

function midnight(day: string, daysLater = 0) {
  if (!day) {
    return undefined;
  }

  const [year, month, date] = day.split("-").map(Number);
  return new Date(year!, month! - 1, date! + daysLater).toISOString();
}

function choose(value: Contact | null) {
  contact.value = value;
  filters.contact = value?.id ?? "";
}

function reset() {
  choose(null);
  Object.assign(filters, { name: "all", from: "", to: "" });
}

watch(active, (query) => router.replace({ path: route.path, query }));
</script>

<template>
  <PageHeader title="All events" :back="{ to: '/events', label: 'Events' }" />
  <div class="mb-3 flex flex-wrap items-center gap-2">
    <div class="w-full sm:w-72">
      <ContactPicker aria-label="Contact" :model-value="contact" @update:model-value="choose" />
    </div>
    <OptionSelect v-model="filters.name" label="Type" :options="types" handles />
    <label class="flex items-center gap-2 text-muted-foreground"
      >From<Input v-model="filters.from" type="date" :max="filters.to" class="w-38"
    /></label>
    <label class="flex items-center gap-2 text-muted-foreground"
      >To<Input v-model="filters.to" type="date" :min="filters.from" class="w-38"
    /></label>
    <Button v-if="isFiltered" variant="ghost" size="sm" @click="reset()">Clear filters</Button>
  </div>
  <ListState
    :pending="isPending"
    :error="error"
    :empty="!rows.length"
    :text="isFiltered ? 'No events found' : 'No events yet'"
    @retry="refetch()"
  >
    <DataPanel flush>
      <EventTable :key="pager.page" :events="rows" contact />
      <template #footer><PageButtons :pager="pager" /></template>
    </DataPanel>
  </ListState>
</template>
