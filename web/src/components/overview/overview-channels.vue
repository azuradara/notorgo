<script setup lang="ts">
import DataPanel from "@/components/data-panel.vue";
import OverviewChannel from "@/components/overview/overview-channel.vue";
import type { SourceStats } from "@/composables/use-stats";
import { channelKeys } from "@/lib/channels";

defineProps<{ stats: SourceStats[] }>();
</script>

<template>
  <DataPanel title="Channels" flush>
    <div
      class="grid grid-cols-[minmax(0,1fr)_auto_auto_2rem] gap-x-5 md:grid-cols-[auto_auto_minmax(0,1fr)_auto_auto_auto_auto_2rem] md:gap-x-6"
    >
      <div
        class="col-span-full grid h-9 grid-cols-subgrid items-center bg-canvas px-4 text-right text-xs font-medium text-muted-foreground"
        aria-hidden="true"
      >
        <span class="text-left">Channel</span>
        <span>Sent</span>
        <span class="max-md:hidden" />
        <span class="max-md:hidden">Delivered</span>
        <span>Opened</span>
        <span class="max-md:hidden">Clicked</span>
        <span class="max-md:hidden">Not delivered</span>
        <span />
      </div>
      <OverviewChannel v-for="c in channelKeys" :key="c" :channel="c" :stats="stats" />
    </div>
  </DataPanel>
</template>
