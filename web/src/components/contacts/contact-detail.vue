<script setup lang="ts">
import { keepPreviousData, useQuery } from "@tanstack/vue-query";
import { computed, ref } from "vue";
import ContactDevices from "@/components/contacts/contact-devices.vue";
import ContactEvents from "@/components/contacts/contact-events.vue";
import ContactMessages from "@/components/contacts/contact-messages.vue";
import ContactObjects from "@/components/contacts/contact-objects.vue";
import ContactTopics from "@/components/contacts/contact-topics.vue";
import DataPanel from "@/components/data-panel.vue";
import DetailList from "@/components/detail-list.vue";
import RunTable from "@/components/journeys/run-table.vue";
import ListState from "@/components/list-state.vue";
import PageHeader from "@/components/page-header.vue";
import SegmentedControl from "@/components/segmented-control.vue";
import { useObjectTypes } from "@/composables/use-names";
import type { Channel, Contact, Device, Subscriptions } from "@/lib/api";
import { api } from "@/lib/api";
import { channelKeys } from "@/lib/channels";
import { formatDateTime, valueRows } from "@/lib/format";

const props = defineProps<{ id: string }>();
const path = `/contacts/${encodeURIComponent(props.id)}`;
const view = ref("events");
const objectTypes = useObjectTypes();
const {
  data: contact,
  isPending,
  error,
  refetch,
} = useQuery({
  queryKey: ["contact", props.id],
  queryFn: () => api<Contact>("GET", path),
});
const { data: devices } = useQuery({
  queryKey: ["contact", props.id, "devices"],
  queryFn: () => api<{ data: Device[] }>("GET", `${path}/devices`),
});

const reachableChannels = computed(() => {
  const isReachable: Record<Channel, boolean> = {
    email: true,
    whatsapp: !!contact.value?.phone,
    push: !!devices.value?.data.length,
  };
  return channelKeys.filter((channel) => isReachable[channel]);
});
const { data: subscriptions } = useQuery({
  queryKey: ["contact", props.id, "subscriptions", reachableChannels],
  queryFn: () => Promise.all(reachableChannels.value.map(loadSubscriptions)),
  placeholderData: keepPreviousData,
});

const details = computed(() => {
  if (!contact.value) {
    return [];
  }

  const { id, email, phone, locale, created_at, updated_at } = contact.value;
  const rows = [
    ["ID", id],
    ["Email", email ?? ""],
    ["Phone", phone ?? ""],
    ["Locale", locale ?? ""],
    ["Created", formatDateTime(created_at)],
    ["Updated", formatDateTime(updated_at)],
  ] as const;
  return rows.filter(([, value]) => value);
});
const attributes = computed(() => valueRows(contact.value?.attributes));

function loadSubscriptions(channel: Channel) {
  return api<Subscriptions>("GET", `${path}/subscriptions?channel=${channel}`);
}
</script>

<template>
  <ListState
    :pending="isPending"
    :error="error"
    :empty="!contact"
    text="Contact not found"
    @retry="refetch()"
  >
    <div>
      <PageHeader :title="contact?.email ?? id" :back="{ to: '/contacts', label: 'Contacts' }">
        <SegmentedControl
          v-model="view"
          label="View"
          :options="{ events: 'Events', messages: 'Messages', journeys: 'Journeys' }"
        />
      </PageHeader>
      <div class="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_22rem]">
        <ContactEvents v-if="view === 'events'" :id="id" />
        <ContactMessages v-else-if="view === 'messages'" :id="id" />
        <div v-else class="min-w-0">
          <RunTable about="contact" :path="path" />
        </div>
        <div class="grid min-w-0 gap-5">
          <DataPanel title="Details"><DetailList :rows="details" :mono="['ID']" /></DataPanel>
          <DataPanel v-if="attributes.length" title="Attributes"
            ><DetailList :rows="attributes" handles
          /></DataPanel>
          <ContactObjects v-for="type in objectTypes" :id="id" :key="type.name" :type="type" />
          <ContactDevices v-if="devices?.data.length" :devices="devices.data" />
          <ContactTopics :subscriptions="subscriptions ?? []" />
        </div>
      </div>
    </div>
  </ListState>
</template>
