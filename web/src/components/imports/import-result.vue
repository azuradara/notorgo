<script setup lang="ts">
import { computed } from "vue";
import DataPanel from "@/components/data-panel.vue";
import { Button } from "@/components/ui/button";
import type { ImportDetails } from "@/lib/api";
import { formatNumber } from "@/lib/format";

const props = defineProps<{ item: ImportDetails }>();
const finished = computed(() => props.item.status === "finished");
const counts = computed(() => [
  [finished.value ? "Updated" : "To update", props.item.updated] as const,
  [finished.value ? "Created" : "To create", props.item.created] as const,
  ["Refused", props.item.refused] as const,
]);
</script>

<template>
  <DataPanel :title="finished ? 'Result' : 'Check'">
    <template v-if="item.refused && item.has_file" #actions>
      <Button as-child variant="outline" size="sm"
        ><a :href="`/v1/imports/${item.id}/refused`" download>Download refused rows</a></Button
      >
    </template>
    <dl class="grid grid-cols-3 gap-4">
      <div v-for="[label, value] in counts" :key="label">
        <dt class="text-[13px] text-muted-foreground">{{ label }}</dt>
        <dd class="text-xl font-semibold tabular-nums">{{ formatNumber(value) }}</dd>
      </div>
    </dl>
    <ul v-if="item.reasons.length" class="mt-4 grid gap-1.5 border-t pt-4">
      <li v-for="{ reason, rows } in item.reasons" :key="reason" class="flex justify-between gap-4">
        <span class="min-w-0 break-words first-letter:uppercase">{{ reason }}</span>
        <span class="tabular-nums text-muted-foreground">{{ formatNumber(rows) }}</span>
      </li>
    </ul>
    <p v-if="finished && item.segment" class="mt-4 border-t pt-4">
      Added to
      <RouterLink :to="`/segments/${item.segment}`" class="font-mono font-medium underline">{{
        item.segment
      }}</RouterLink>
    </p>
  </DataPanel>
</template>
