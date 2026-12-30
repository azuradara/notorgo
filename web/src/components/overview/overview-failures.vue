<script setup lang="ts">
import NumberFlow from "@number-flow/vue";
import { computed } from "vue";
import DataPanel from "@/components/data-panel.vue";
import type { SourceStats } from "@/composables/use-stats";
import { formatNumber } from "@/lib/format";

const props = defineProps<{ stats: SourceStats[] }>();
const statuses = [
  { key: "bounced", label: "Bounced", color: "bg-bad" },
  { key: "complained", label: "Spam", color: "bg-complained" },
  { key: "failed", label: "Failed", color: "bg-failed" },
] as const;

const reasons = computed(() =>
  statuses.map((status) => ({
    ...status,
    value: props.stats.reduce((sum, row) => sum + row[status.key], 0),
  })),
);
const total = computed(() => reasons.value.reduce((sum, reason) => sum + reason.value, 0));
</script>

<template>
  <DataPanel title="Failures">
    <div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-1">
      <NumberFlow :value="total" class="text-[26px]/8 font-semibold tracking-tight" />
      <ul class="flex flex-wrap gap-x-5 gap-y-1 text-[13px]">
        <li v-for="r in reasons" :key="r.key">
          <RouterLink
            :to="{ path: '/messages', query: { status: r.key } }"
            class="flex items-center gap-1.5 outline-none hover:underline focus-visible:underline"
          >
            <span class="size-2.5 rounded-[3px]" :class="r.color" aria-hidden="true" />{{ r.label }}
            <span class="text-muted-foreground tabular-nums">{{ formatNumber(r.value) }}</span>
          </RouterLink>
        </li>
      </ul>
    </div>
    <div class="mt-3 flex h-2.5 gap-0.5 overflow-hidden rounded-full bg-track" aria-hidden="true">
      <span
        v-for="r in reasons.filter((x) => x.value)"
        :key="r.key"
        class="min-w-1 transition-[flex-grow] duration-700 ease-out"
        :class="r.color"
        :style="{ flexGrow: r.value, flexBasis: 0 }"
      />
    </div>
  </DataPanel>
</template>
