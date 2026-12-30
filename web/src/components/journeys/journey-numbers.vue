<script setup lang="ts">
import { computed } from "vue";
import type { StepCounts } from "@/lib/api";
import { capitalize, formatNumber } from "@/lib/format";

const props = defineProps<{ journey: string; counts: StepCounts }>();

const statuses = [
  "sent",
  "delivered",
  "opened",
  "clicked",
  "bounced",
  "failed",
  "suppressed",
] as const;
const messages = computed(() => {
  const counts = props.counts.messages;
  if (!counts) {
    return [];
  }

  return statuses
    .filter((status) => counts[status] || status === "sent")
    .map((status) => ({ label: capitalize(status), count: formatNumber(counts[status]) }));
});
</script>

<template>
  <section v-if="messages.length || counts.skipped" class="grid gap-3 border-t pt-4">
    <h3 class="font-medium">Numbers</h3>
    <dl class="grid grid-cols-[auto_minmax(0,1fr)] gap-x-6 gap-y-1.5">
      <template v-for="{ label, count } in messages" :key="label">
        <dt class="text-muted-foreground">{{ label }}</dt>
        <dd class="tabular-nums">{{ count }}</dd>
      </template>
      <template v-if="counts.skipped">
        <dt class="text-muted-foreground">Skipped</dt>
        <dd class="tabular-nums">{{ formatNumber(counts.skipped) }}</dd>
      </template>
    </dl>
    <RouterLink
      v-if="messages.length"
      :to="{ path: '/messages', query: { journey } }"
      class="text-link justify-self-start"
      >Messages of this journey</RouterLink
    >
  </section>
</template>
