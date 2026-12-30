<script setup lang="ts">
import ChannelTabs from "@/components/channel-tabs.vue";
import PageHeader from "@/components/page-header.vue";
import { Button } from "@/components/ui/button";
import { useSession } from "@/composables/use-session";
import type { Channel } from "@/lib/api";
import { channelNames } from "@/lib/channels";

defineProps<{ channel: Channel }>();
const { canWrite } = useSession();
</script>

<template>
  <PageHeader title="Templates">
    <template v-if="canWrite">
      <slot />
      <Button as-child>
        <RouterLink :to="`/templates/${channel}/new-template`">Create template</RouterLink>
      </Button>
    </template>
  </PageHeader>
  <ChannelTabs :options="channelNames" :current="channel" :to="(key) => `/templates/${key}`" />
</template>
