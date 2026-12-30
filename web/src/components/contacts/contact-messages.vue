<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import DataPanel from "@/components/data-panel.vue";
import MessageList from "@/components/messages/message-list.vue";
import type { Message, Page } from "@/lib/api";
import { api, query } from "@/lib/api";

const props = defineProps<{ id: string }>();
const { data: latest } = useQuery({
  queryKey: ["messages", "contact", () => props.id],
  queryFn: () => api<Page<Message>>("GET", `/messages?${query({ contact: props.id, limit: 15 })}`),
  refetchInterval: 5000,
});
</script>

<template>
  <DataPanel title="Latest messages" flush>
    <template #actions
      ><RouterLink :to="{ path: '/messages', query: { contact: id } }" class="text-link text-[13px]"
        >All messages</RouterLink
      ></template
    >
    <p v-if="latest && !latest.data.length" class="p-8 text-center text-muted-foreground">
      No messages
    </p>
    <MessageList v-else-if="latest" :messages="latest.data" />
  </DataPanel>
</template>
