<script setup lang="ts">
import { computed } from "vue";
import DataPanel from "@/components/data-panel.vue";
import HandleText from "@/components/handle-text.vue";
import { useWhatsApp } from "@/composables/use-names";
import { periodStart } from "@/lib/activity";
import type { Broadcast, Channel, Journey, Stats } from "@/lib/api";
import { channelKeys, channels } from "@/lib/channels";
import { formatRate } from "@/lib/format";
import { statusLabel } from "@/lib/whatsapp";

const props = defineProps<{
  days: string;
  stats: Stats[];
  broadcasts: Broadcast[];
  journeys: Journey[];
}>();
const templates = useWhatsApp();

const problems = computed(() => [
  ...channelKeys.flatMap(limitProblems),
  ...channelKeys.flatMap(failureProblems),
  ...broadcastProblems(),
  ...templateProblems(),
]);

const sum = (channel: Channel, key: "sent" | "bounced" | "complained" | "failed") =>
  props.stats.filter((row) => row.channel === channel).reduce((total, row) => total + row[key], 0);

function limitProblems(channel: Channel) {
  const sent = sum(channel, "sent");
  const limits = channels[channel].limits ?? [];
  return limits
    .filter(({ key, limit }) => sum(channel, key) / (sent || 1) >= limit)
    .map(({ key, limit }) => {
      const result = key === "bounced" ? "bounced" : "were reported as spam";
      return {
        text: `${formatRate(sum(channel, key), sent)} of emails ${result}`,
        note: `The limit is ${formatRate(limit, 1)}`,
        to: { path: "/messages", query: { channel, status: key } },
      };
    });
}

function failureProblems(channel: Channel) {
  const failed = sum(channel, "failed");
  const total = sum(channel, "sent") + failed;
  if (failed <= 0.05 * total) {
    return [];
  }

  return {
    text: `${formatRate(failed, total)} of ${channels[channel].label} messages failed`,
    note: "",
    to: { path: "/messages", query: { channel, status: "failed" } },
  };
}

function broadcastProblems() {
  const start = periodStart(props.days);
  const hasProblem = ({ status, created_at }: Broadcast) =>
    status === "paused" || (status === "failed" && Date.parse(created_at) > start);
  return props.broadcasts.filter(hasProblem).map((b) => ({
    text: `The broadcast ${b.name} ${b.status === "paused" ? "is paused" : "failed"}`,
    note: b.error ?? "",
    to: `/broadcasts/${b.id}`,
  }));
}

function templateProblems() {
  const inUse = JSON.stringify([
    props.journeys.map((j) => j.definition),
    props.broadcasts.filter((b) => b.status === "scheduled"),
  ]);
  return (templates.value ?? [])
    .filter((t) => !["APPROVED", "PENDING", "IN_APPEAL"].includes(t.status))
    .filter((t) => inUse.includes(`"template":"${t.name}"`))
    .map((t) => ({
      text: `The WhatsApp template \`${t.name}\` (${t.language}) is ${statusLabel(t.status).toLowerCase()}`,
      note: t.problem ?? t.reason ?? "",
      to: `/templates/whatsapp/${t.name}`,
    }));
}
</script>

<template>
  <DataPanel v-if="problems.length" title="Needs attention" flush>
    <ul class="divide-y">
      <li v-for="(p, i) in problems" :key="i">
        <RouterLink
          :to="p.to"
          class="flex min-h-10 items-center gap-3 px-4 py-2 outline-none transition-colors hover:bg-muted/50 focus-visible:bg-muted"
        >
          <span class="i-lucide-triangle-alert size-4 text-warn" aria-hidden="true" />
          <span class="min-w-0 break-words"><HandleText :text="p.text" /></span>
          <span
            class="ml-auto inline-block truncate text-muted-foreground first-letter:uppercase max-sm:hidden"
            >{{ p.note }}</span
          >
          <span class="i-lucide-chevron-right size-4 text-muted-foreground" aria-hidden="true" />
        </RouterLink>
      </li>
    </ul>
  </DataPanel>
</template>
