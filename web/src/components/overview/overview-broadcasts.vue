<script setup lang="ts">
import { computed } from "vue";
import BroadcastLine from "@/components/broadcasts/broadcast-line.vue";
import DataPanel from "@/components/data-panel.vue";
import { periodStart } from "@/lib/activity";
import type { Broadcast } from "@/lib/api";

const props = defineProps<{ days: string; broadcasts: Broadcast[] }>();
const statusOrder = ["sending", "paused", "scheduled", "sent"];

const rows = computed(() => {
  const start = periodStart(props.days);
  const isShown = (b: Broadcast) =>
    b.status === "sent" ? Date.parse(b.started_at ?? "") > start : statusOrder.includes(b.status);
  return props.broadcasts
    .filter(isShown)
    .sort((a, b) => statusOrder.indexOf(a.status) - statusOrder.indexOf(b.status))
    .slice(0, 5);
});
</script>

<template>
  <DataPanel title="Broadcasts" flush>
    <template #actions
      ><RouterLink to="/broadcasts" class="text-link text-[13px]"
        >All broadcasts</RouterLink
      ></template
    >
    <p v-if="!rows.length" class="p-8 text-center text-muted-foreground">No broadcasts</p>
    <div
      v-else
      class="grid grid-cols-[minmax(0,1fr)_auto_auto] gap-x-5 sm:grid-cols-[minmax(0,1fr)_auto_auto_auto]"
    >
      <div
        class="col-span-full grid h-9 grid-cols-subgrid items-center bg-canvas px-4 text-right text-xs font-medium text-muted-foreground"
        aria-hidden="true"
      >
        <span class="text-left">Name</span>
        <span>Sent</span>
        <span>Opened</span>
        <span class="max-sm:hidden">Clicked</span>
      </div>
      <BroadcastLine v-for="b in rows" :key="b.id" :broadcast="b" />
    </div>
  </DataPanel>
</template>
