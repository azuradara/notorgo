<script setup lang="ts">
import { computed } from "vue";
import DetailList from "@/components/detail-list.vue";
import SidePanel from "@/components/side-panel.vue";
import type { LoggedEvent } from "@/lib/api";
import { contactLink, formatDateTime, objectLink, valueRows } from "@/lib/format";

const props = defineProps<{ event?: LoggedEvent; previous?: string; next?: string }>();
defineEmits<{ close: []; go: [id: string] }>();

const data = computed(() => valueRows(props.event?.data));
</script>

<template>
  <SidePanel
    :open="!!event"
    label="Event"
    :previous="previous"
    :next="next"
    @close="$emit('close')"
    @go="$emit('go', $event)"
  >
    <div v-if="event" class="grid gap-8">
      <div class="grid gap-1">
        <h2 class="break-words text-lg font-semibold tracking-tight">
          <span class="font-mono">{{ event.name }}</span>
        </h2>
        <RouterLink
          :to="contactLink(event.contact.id)"
          class="text-link justify-self-start break-all"
          >{{ event.contact.email ?? event.contact.id }}</RouterLink
        >
        <RouterLink
          v-if="event.object"
          :to="objectLink(event.object)"
          class="text-link justify-self-start break-all"
          ><span class="font-mono">{{ event.object.type }} {{ event.object.id }}</span></RouterLink
        >
      </div>
      <DetailList
        :rows="[
          ['Occurred', formatDateTime(event.occurred_at)],
          ['Received', formatDateTime(event.received_at)],
        ]"
      />
      <section v-if="data.length" class="grid gap-4">
        <h3 class="font-semibold">Data</h3>
        <DetailList :rows="data" handles />
      </section>
    </div>
  </SidePanel>
</template>
