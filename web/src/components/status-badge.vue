<script setup lang="ts">
import { computed } from "vue";
import { capitalize } from "@/lib/format";

const props = defineProps<{ status: string }>();

const plain = ["sent", "delivered", "active", "finished"];
const failed = ["bounced", "complained", "failed"];
const running = ["sending", "checking", "importing"];

const isPlain = computed(() => plain.includes(props.status));
const isRunning = computed(() => running.includes(props.status));
const color = computed(() => {
  if (failed.includes(props.status)) {
    return "bg-bad/10 text-bad";
  }

  if (isRunning.value) {
    return "bg-good/10 text-good";
  }

  return props.status === "paused" ? "bg-warn/12 text-warn" : "bg-muted text-muted-foreground";
});
</script>

<template>
  <span v-if="isPlain">{{ capitalize(status) }}</span>
  <span
    v-else
    class="inline-flex h-5.5 items-center gap-1.5 rounded-full px-2 text-xs font-medium"
    :class="color"
    ><span v-if="isRunning" class="size-1.5 rounded-full bg-current animate-pulse" />{{
      capitalize(status)
    }}</span
  >
</template>
