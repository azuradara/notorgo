<script setup lang="ts">
import DataPanel from "@/components/data-panel.vue";
import TimeAgo from "@/components/time-ago.vue";
import type { Device } from "@/lib/api";
import { platforms } from "@/lib/push";

defineProps<{ devices: Device[] }>();
</script>

<template>
  <DataPanel title="Devices">
    <ul class="grid gap-2">
      <li v-for="device in devices" :key="device.token" class="flex items-center gap-3">
        <span
          class="size-4 shrink-0 text-muted-foreground"
          :class="platforms[device.platform].icon"
          aria-hidden="true"
        />
        <span class="truncate" :title="device.token"
          >{{ platforms[device.platform].label }} {{ device.app_version }}</span
        >
        <TimeAgo :at="device.seen_at" class="ml-auto text-[13px]" />
      </li>
    </ul>
  </DataPanel>
</template>
