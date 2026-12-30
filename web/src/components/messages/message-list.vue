<script setup lang="ts">
import { ref } from "vue";
import ChannelIcon from "@/components/channel-icon.vue";
import MessagePanel from "@/components/messages/message-panel.vue";
import MessageTrail from "@/components/messages/message-trail.vue";
import TimeAgo from "@/components/time-ago.vue";
import { useNeighbors } from "@/composables/use-neighbors";
import type { Message } from "@/lib/api";

const props = defineProps<{ messages: Message[] }>();
const selected = ref("");
const { previous, next } = useNeighbors(
  () => props.messages,
  () => selected.value,
);

function toggle(id: string) {
  selected.value = selected.value === id ? "" : id;
}
</script>

<template>
  <TransitionGroup tag="ul" name="row" class="divide-y">
    <li v-for="message in messages" :key="message.id">
      <button
        type="button"
        :aria-pressed="message.id === selected"
        class="grid h-10 w-full grid-cols-[4.5rem_minmax(0,1fr)_auto] items-center gap-4 px-4 text-left outline-none transition-colors hover:bg-muted/50 focus-visible:bg-muted aria-pressed:bg-muted sm:grid-cols-[9.5rem_minmax(0,1fr)_auto]"
        data-opens="Message"
        @click="toggle(message.id)"
      >
        <MessageTrail :message="message" aligned />
        <span class="flex min-w-0 items-center gap-2">
          <ChannelIcon :channel="message.channel" />
          <span class="truncate"
            ><bdi :class="{ 'font-mono': !message.subject || message.subject === message.type }">{{
              message.subject || message.type
            }}</bdi></span
          >
        </span>
        <TimeAgo :at="message.created_at" />
      </button>
    </li>
  </TransitionGroup>
  <MessagePanel
    :id="selected"
    :previous="previous"
    :next="next"
    @close="selected = ''"
    @go="selected = $event"
  />
</template>
