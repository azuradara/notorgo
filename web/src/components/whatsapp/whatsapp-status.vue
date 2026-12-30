<script setup lang="ts">
import { statusLabel } from "@/lib/whatsapp";

defineProps<{ status: string }>();
const tones: Record<string, string> = {
  PENDING: "bg-warn/12 text-warn",
  IN_APPEAL: "bg-warn/12 text-warn",
};
</script>

<template>
  <span v-if="status === 'APPROVED'">{{ statusLabel(status) }}</span>
  <span
    v-else
    class="inline-flex h-5.5 items-center rounded-full px-2 text-xs font-medium whitespace-nowrap"
    :class="tones[status] ?? 'bg-bad/10 text-bad'"
    >{{ statusLabel(status) }}</span
  >
</template>
