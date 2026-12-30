<script setup lang="ts">
import { keepPreviousData, useQuery } from "@tanstack/vue-query";
import { computed, ref } from "vue";
import { toast } from "vue-sonner";
import ChannelIcon from "@/components/channel-icon.vue";
import ConfirmButton from "@/components/confirm-button.vue";
import DetailList from "@/components/detail-list.vue";
import ListState from "@/components/list-state.vue";
import MessageContent from "@/components/messages/message-content.vue";
import MessageTrail from "@/components/messages/message-trail.vue";
import NoticeText from "@/components/notice-text.vue";
import SidePanel from "@/components/side-panel.vue";
import TimeLine from "@/components/time-line.vue";
import { useAction } from "@/composables/use-action";
import { useSession } from "@/composables/use-session";
import type { MessageDetail } from "@/lib/api";
import { api } from "@/lib/api";
import { capitalize, contactLink, formatDateTime } from "@/lib/format";

const props = defineProps<{ id: string; previous?: string; next?: string }>();
defineEmits<{ close: []; go: [id: string] }>();
const { canWrite } = useSession();
const view = ref("html");

const {
  data: message,
  isPending,
  error,
  refetch,
} = useQuery({
  queryKey: ["message", () => props.id],
  queryFn: () => api<MessageDetail>("GET", `/messages/${props.id}`),
  enabled: () => !!props.id,
  refetchInterval: 3000,
  placeholderData: keepPreviousData,
});
const { mutate: cancel } = useAction(
  () => api("POST", `/messages/${props.id}/cancel`),
  () => toast.success("Message cancelled"),
);

const source = computed(() => {
  if (message.value?.broadcast_id) {
    return { to: `/broadcasts/${message.value.broadcast_id}`, label: "Open the broadcast" };
  }

  if (message.value?.journey_id) {
    return { to: `/journeys/${message.value.journey_id}`, label: "Open the journey" };
  }

  return undefined;
});

const timeline = computed(() => (message.value ? timelineOf(message.value) : []));
const details = computed(() => (message.value ? detailsOf(message.value) : []));
const metadata = computed(() =>
  Object.entries({ ...message.value?.metadata, ...message.value?.headers }),
);

const eventColors: Record<string, string> = {
  delivered: "bg-delivered",
  opened: "bg-delivered",
  clicked: "bg-delivered",
  bounced: "bg-bad",
  complained: "bg-bad",
  failed: "bg-bad",
};

const plainEvent = (type: string, occurred_at: string) => ({
  type,
  recipient: "",
  detail: "",
  bot: false,
  occurred_at,
});

function timelineOf({ id, to, created_at, sent_at, events }: MessageDetail) {
  const all = [plainEvent("created", created_at)];
  if (sent_at && !events.some((event) => event.type === "sent")) {
    all.push(plainEvent("sent", sent_at));
  }

  all.push(...events);
  all.sort((a, b) => a.occurred_at.localeCompare(b.occurred_at));

  return all.map((event, index) => {
    const recipient = to.length > 1 ? event.recipient : "";
    return {
      key: `${id}-${index}`,
      title: capitalize(event.type),
      note: event.bot ? "by a mail scanner" : recipient,
      detail: event.detail,
      at: event.occurred_at,
      color: event.bot ? undefined : eventColors[event.type],
    };
  });
}

function detailsOf(message: MessageDetail) {
  const isPushToContact = message.channel === "push" && message.contact;
  const rows = [
    ["To", isPushToContact ? "" : message.to.join(", ")],
    ["Cc", message.cc.join(", ")],
    ["Bcc", message.bcc.join(", ")],
    ["From", message.from],
    ["Reply to", message.reply_to.join(", ")],
    ["Type", message.type],
    ["Topic", message.topic ?? ""],
    ["Link", message.push?.link ?? ""],
    ["Scheduled for", message.send_at ? formatDateTime(message.send_at) : ""],
    ["ID", message.id],
  ] as const;
  return rows.filter(([, value]) => value);
}
</script>

<template>
  <SidePanel
    :open="!!id"
    label="Message"
    :previous="previous"
    :next="next"
    @close="$emit('close')"
    @go="$emit('go', $event)"
  >
    <template v-if="message?.status === 'scheduled' && canWrite" #actions>
      <ConfirmButton
        label="Cancel message"
        title="Cancel this message?"
        text="It will not be sent, and it cannot be scheduled again."
        @confirm="cancel()"
      />
    </template>
    <ListState
      :pending="isPending"
      :error="error"
      :empty="!message"
      text="Message not found"
      @retry="refetch()"
    >
      <div v-if="message" class="grid gap-7 min-w-0">
        <div class="grid gap-3">
          <h2 class="text-lg/6 font-semibold tracking-tight break-words" dir="auto">
            <span :class="{ 'font-mono': message.subject === message.type }">{{
              message.subject
            }}</span>
          </h2>
          <RouterLink
            v-if="message.contact"
            :to="contactLink(message.contact.id)"
            class="text-link justify-self-start break-all"
            >{{ message.contact.email ?? message.contact.id }}</RouterLink
          >
          <div class="flex items-center gap-2">
            <ChannelIcon :channel="message.channel" />
            <MessageTrail :message="message" />
          </div>
          <NoticeText v-if="message.error">{{ message.error }}</NoticeText>
          <p v-if="source">
            <RouterLink :to="source.to" class="text-link">{{ source.label }}</RouterLink>
          </p>
        </div>

        <TimeLine :items="timeline" />

        <MessageContent v-model:view="view" :message="message" />

        <section class="grid gap-3">
          <h3 class="font-semibold">Details</h3>
          <DetailList :rows="details" :mono="['ID', 'Type', 'Topic']" />
          <DetailList v-if="metadata.length" :rows="metadata" handles />
        </section>
      </div>
    </ListState>
  </SidePanel>
</template>
