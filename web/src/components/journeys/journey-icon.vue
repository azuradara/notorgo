<script setup lang="ts">
import type { Kind } from "@/lib/journey-form";

defineProps<{ kind?: Kind }>();
const icons = {
  send: "i-lucide-mail",
  whatsapp: "i-simple-icons-whatsapp",
  reply: "i-lucide-reply",
  push: "i-lucide-bell",
  wait: "i-lucide-clock",
  window: "i-lucide-calendar-clock",
  wait_until: "i-lucide-hourglass",
  branch: "i-lucide-split",
  split: "i-lucide-shuffle",
  exit: "i-lucide-log-out",
  update: "i-lucide-user-pen",
  membership: "i-lucide-filter",
  webhook: "i-lucide-webhook",
};
</script>

<template>
  <span
    class="size-4 shrink-0 text-muted-foreground"
    :class="kind ? icons[kind] : 'i-lucide-zap'"
    aria-hidden="true"
  />
</template>
