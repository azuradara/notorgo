<script setup lang="ts">
import type { Channel } from "@/lib/api";
import { channels } from "@/lib/channels";

defineProps<{ channel: Channel }>();
</script>

<template>
  <span
    class="size-4 shrink-0"
    :class="[channels[channel].icon, channels[channel].color]"
    role="img"
    :aria-label="channels[channel].label"
    :title="channels[channel].label"
  />
</template>
