<script setup lang="ts">
import PushNotification from "@/components/push/push-notification.vue";
import type { Platform, PushContent } from "@/lib/api";
import { platforms } from "@/lib/push";

const { devices = ["android", "ios"] } = defineProps<{
  content: PushContent;
  devices?: Platform[];
}>();
</script>

<template>
  <ul class="mx-auto grid w-full max-w-100 gap-4">
    <li v-for="device in devices" :key="device" class="grid min-w-0 gap-2">
      <span class="flex items-center justify-center gap-1.5 text-[13px] text-muted-foreground">
        <span class="size-3.5" :class="platforms[device].icon" aria-hidden="true" />{{
          platforms[device].label
        }}
      </span>
      <PushNotification :content="content" :device="device" />
    </li>
  </ul>
</template>
