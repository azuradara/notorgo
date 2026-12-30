<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { useLocalStorage } from "@vueuse/core";
import { computed, ref, watch } from "vue";
import ChannelIcon from "@/components/channel-icon.vue";
import DataPanel from "@/components/data-panel.vue";
import EventPanel from "@/components/events/event-panel.vue";
import MessagePanel from "@/components/messages/message-panel.vue";
import MessageTrail from "@/components/messages/message-trail.vue";
import SegmentedControl from "@/components/segmented-control.vue";
import TimeAgo from "@/components/time-ago.vue";
import { useEventColors } from "@/composables/use-event-activity";
import type { LoggedEvent, Message, Page } from "@/lib/api";
import { api } from "@/lib/api";
import { recipientOf } from "@/lib/format";

interface Row {
  id: string;
  at: string;
  title: string;
  who?: string;
  event?: LoggedEvent;
  message?: Message;
}

const kinds = { messages: "Messages", events: "Events" };
const kind = useLocalStorage<keyof typeof kinds>("overview-live", "messages");
const { color } = useEventColors();
const { data } = useQuery({
  queryKey: ["live", kind],
  queryFn: () => (kind.value === "events" ? loadEvents() : loadMessages()),
  refetchInterval: 3000,
});
const rows = computed(() => data.value ?? []);

const openId = ref("");
const openEvent = ref<LoggedEvent>();
const openMessage = ref("");
const neighbors = computed(() => {
  const index = rows.value.findIndex((row) => row.id === openId.value);
  return {
    previous: rows.value[index - 1]?.id,
    next: index < 0 ? undefined : rows.value[index + 1]?.id,
  };
});

async function loadEvents(): Promise<Row[]> {
  const page = await api<Page<LoggedEvent>>("GET", "/events?limit=25");
  return page.data.map((event) => ({
    id: String(event.id),
    at: event.occurred_at,
    title: event.name,
    who: event.contact.email ?? event.contact.id,
    event,
  }));
}

async function loadMessages(): Promise<Row[]> {
  const page = await api<Page<Message>>("GET", "/messages?limit=25");
  return page.data.map((message) => ({
    id: message.id,
    at: message.created_at,
    title: message.subject || message.type,
    who: recipientOf(message),
    message,
  }));
}

function open(id = "") {
  const row = rows.value.find((r) => r.id === id);
  openId.value = id;
  openEvent.value = row?.event;
  openMessage.value = row?.message?.id ?? "";
}

watch(kind, () => open());
</script>

<template>
  <div class="relative min-w-0 max-[1279px]:h-120">
    <DataPanel title="Live" flush class="absolute inset-0">
      <template #actions
        ><SegmentedControl v-model="kind" label="Show" :options="kinds"
      /></template>
      <p v-if="data && !rows.length" class="p-8 text-center text-muted-foreground">
        {{ kind === "events" ? "No events" : "No messages" }}
      </p>
      <TransitionGroup :key="kind" tag="ul" name="row" class="h-full divide-y overflow-y-auto">
        <li v-for="r in rows" :key="r.id">
          <button
            type="button"
            :aria-pressed="r.id === openId"
            class="grid h-14.5 w-full grid-cols-[1rem_minmax(0,1fr)] content-center gap-x-2.5 gap-y-0.5 px-4 text-left outline-none transition-colors hover:bg-muted/50 focus-visible:bg-muted aria-pressed:bg-muted"
            :data-opens="r.message ? 'Message' : 'Event'"
            @click="open(r.id === openId ? '' : r.id)"
          >
            <ChannelIcon v-if="r.message" :channel="r.message.channel" class="self-center" />
            <span
              v-else
              class="size-2.5 place-self-center rounded-[3px]"
              :class="color(r.title)"
              aria-hidden="true"
            />
            <span class="flex items-center gap-3"
              ><span class="min-w-0 flex-1 truncate font-medium"
                ><bdi :class="{ 'font-mono': r.title === (r.message?.type ?? r.title) }">{{
                  r.title
                }}</bdi></span
              ><TimeAgo :at="r.at"
            /></span>
            <span class="col-start-2 flex items-center gap-3 text-[13px]"
              ><span class="min-w-0 flex-1 truncate text-muted-foreground">{{ r.who }}</span
              ><MessageTrail v-if="r.message" :message="r.message"
            /></span>
          </button>
        </li>
      </TransitionGroup>
    </DataPanel>
    <MessagePanel :id="openMessage" v-bind="neighbors" @close="open()" @go="open($event)" />
    <EventPanel :event="openEvent" v-bind="neighbors" @close="open()" @go="open($event)" />
  </div>
</template>
