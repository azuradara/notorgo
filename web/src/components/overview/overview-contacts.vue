<script setup lang="ts">
import NumberFlow from "@number-flow/vue";
import { keepPreviousData, useQuery } from "@tanstack/vue-query";
import { computed } from "vue";
import DataPanel from "@/components/data-panel.vue";
import SparkLine from "@/components/charts/spark-line.vue";
import { timezone } from "@/lib/activity";
import type { ContactActivity } from "@/lib/api";
import { api, query } from "@/lib/api";

const props = defineProps<{ days: string }>();
const { data } = useQuery({
  queryKey: ["contacts", "activity", () => props.days],
  queryFn: async () => {
    const search = query({ days: props.days, timezone });
    const activity = await api<{ data: ContactActivity[] }>("GET", `/contacts/activity?${search}`);
    return activity.data.map((row) => row.created);
  },
  placeholderData: keepPreviousData,
  refetchInterval: 15000,
});
const created = computed(() => (data.value ?? []).reduce((sum, count) => sum + count, 0));
</script>

<template>
  <DataPanel title="New contacts" flush>
    <template #actions
      ><RouterLink to="/contacts" class="text-link text-[13px]">All contacts</RouterLink></template
    >
    <div class="flex h-full min-h-20 gap-4">
      <NumberFlow
        :value="created"
        class="self-start p-4 pr-0 text-[26px]/8 font-semibold tracking-tight"
      />
      <SparkLine
        v-if="data"
        :values="data"
        label="New contacts"
        filled
        class="h-0 min-h-full min-w-0 flex-1 text-trend"
      />
    </div>
  </DataPanel>
</template>
