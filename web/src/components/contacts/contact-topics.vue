<script setup lang="ts">
import { computed } from "vue";
import ChannelIcon from "@/components/channel-icon.vue";
import DataPanel from "@/components/data-panel.vue";
import type { Subscriptions } from "@/lib/api";

const props = defineProps<{ subscriptions: Subscriptions[] }>();
const lists = computed(() => props.subscriptions.filter((list) => list.topics.length));

const isSubscribed = (list: Subscriptions, topic: string) =>
  !list.unsubscribed_at && list.topics.some((t) => t.topic === topic && t.subscribed);
</script>

<template>
  <DataPanel v-if="lists.length" title="Topics">
    <table class="w-full">
      <thead>
        <tr>
          <th class="sr-only">Topic</th>
          <th v-for="list in lists" :key="list.channel" class="w-14 pb-2">
            <ChannelIcon :channel="list.channel" class="mx-auto block" />
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="{ topic } in lists[0]?.topics" :key="topic">
          <td class="py-1 break-all"><span class="font-mono">{{ topic }}</span></td>
          <td v-for="list in lists" :key="list.channel" class="py-1">
            <span
              class="mx-auto block size-4"
              :class="
                isSubscribed(list, topic)
                  ? 'i-lucide-check text-good'
                  : 'i-lucide-x text-muted-foreground'
              "
              role="img"
              :aria-label="isSubscribed(list, topic) ? 'Subscribed' : 'Unsubscribed'"
              :title="isSubscribed(list, topic) ? 'Subscribed' : 'Unsubscribed'"
            />
          </td>
        </tr>
      </tbody>
    </table>
  </DataPanel>
</template>
