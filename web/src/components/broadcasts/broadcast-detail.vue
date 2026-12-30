<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import BroadcastContent from "@/components/broadcasts/broadcast-content.vue";
import BroadcastForm from "@/components/broadcasts/broadcast-form.vue";
import BroadcastResults from "@/components/broadcasts/broadcast-results.vue";
import ConfirmButton from "@/components/confirm-button.vue";
import DataPanel from "@/components/data-panel.vue";
import DetailList from "@/components/detail-list.vue";
import FormDialog from "@/components/form-dialog.vue";
import FormField from "@/components/form-field.vue";
import ListState from "@/components/list-state.vue";
import StatusBadge from "@/components/status-badge.vue";
import NoticeText from "@/components/notice-text.vue";
import PageHeader from "@/components/page-header.vue";
import EmailCheck from "@/components/templates/email-check.vue";
import TestDialog from "@/components/templates/test-dialog.vue";
import { Button } from "@/components/ui/button";
import { useAction } from "@/composables/use-action";
import { useBroadcast } from "@/composables/use-broadcasts";
import { useSession } from "@/composables/use-session";
import { usePushTemplate, useTemplate } from "@/composables/use-template";
import type { BroadcastPreview, Contact, Findings } from "@/lib/api";
import { api } from "@/lib/api";
import { formatDateTime, formatNumber } from "@/lib/format";

const props = defineProps<{ id: string }>();
const router = useRouter();
const { canWrite } = useSession();

const { data: broadcast, isPending, error, refetch } = useBroadcast(() => props.id);
const isDraft = computed(() => broadcast.value?.status === "draft");
const isEmail = computed(() => broadcast.value?.channel === "email");
const isWhatsApp = computed(() => broadcast.value?.channel === "whatsapp");
const isPush = computed(() => broadcast.value?.channel === "push");

const {
  data: preview,
  error: previewError,
  isPending: isCounting,
} = useQuery({
  queryKey: ["broadcast", () => props.id, "preview"],
  queryFn: () => api<BroadcastPreview>("GET", `/broadcasts/${props.id}/preview`),
  enabled: () => !!props.id && isDraft.value,
  retry: false,
});
const { data: findings, error: checkError } = useQuery({
  queryKey: ["broadcast", () => props.id, "check"],
  queryFn: () => api<Findings>("GET", `/broadcasts/${props.id}/check`),
  enabled: () => !!props.id && isDraft.value,
  refetchOnWindowFocus: false,
  retry: false,
});
const isRefused = computed(() => findings.value?.issues.some((issue) => issue.level === "error"));

const sentTemplate = computed(() =>
  broadcast.value && !isDraft.value ? broadcast.value.template : "",
);
const { data: emailTemplate } = useTemplate(() => (isEmail.value ? sentTemplate.value : ""));
const { data: pushTemplate } = usePushTemplate(() => (isPush.value ? sentTemplate.value : ""));
const email = computed(() => preview.value ?? emailTemplate.value);
const notification = computed(() => preview.value?.push ?? pushTemplate.value);

const fields = computed(() => {
  if (!broadcast.value) {
    return [];
  }

  const { from, reply_to, send_at, started_at, finished_at } = broadcast.value;
  const rows: [string, string][] = [
    ["Subject", email.value?.subject ?? ""],
    ["Link", notification.value?.link ?? ""],
    ["From", from],
    ["Reply to", reply_to.join(", ")],
    ["Send time", send_at ? formatDateTime(send_at) : ""],
    ["Started", started_at ? formatDateTime(started_at) : ""],
    ["Finished", finished_at ? formatDateTime(finished_at) : ""],
  ];
  return rows.filter(([, value]) => value);
});

const editing = ref(false);
const testing = ref(false);
const sending = ref(false);
const sendTime = ref("");
const contact = ref<Contact | null>(null);

function openSend() {
  sendTime.value = "";
  sending.value = true;
}

const post = (action: string, body?: unknown) =>
  api("POST", `/broadcasts/${props.id}/${action}`, body);

function sendTest(to: string[]) {
  return post("test", { ...(!isPush.value && { to }), contact_id: contact.value?.id });
}

const { mutate: send, isPending: isSending } = useAction(
  () => {
    const at = sendTime.value;
    return post("send", at ? { send_at: new Date(at).toISOString() } : {});
  },
  () => {
    sending.value = false;
  },
);
const { mutate: pause } = useAction(() => post("pause"));
const { mutate: resume } = useAction(() => post("resume"));
const { mutate: cancel } = useAction(() => post("cancel"));
const { mutate: remove } = useAction(
  () => api("DELETE", `/broadcasts/${props.id}`),
  () => router.push("/broadcasts"),
);

function countContacts(count?: number | null) {
  if (count === undefined || count === null) {
    return "Contacts";
  }

  return `${formatNumber(count)} ${count === 1 ? "contact" : "contacts"}`;
}
</script>

<template>
  <ListState
    :pending="isPending"
    :error="error"
    :empty="!broadcast"
    text="Broadcast not found"
    @retry="refetch()"
  >
    <template v-if="broadcast">
      <PageHeader :title="broadcast.name" :back="{ to: '/broadcasts', label: 'Broadcasts' }">
        <template #status><StatusBadge :status="broadcast.status" /></template>
        <template v-if="canWrite">
          <template v-if="isDraft">
            <ConfirmButton
              label="Delete"
              title="Delete this draft?"
              text="The segment, the topic and the template are kept."
              @confirm="remove()"
            />
            <Button variant="outline" size="sm" @click="editing = true">Edit</Button>
            <Button v-if="!isWhatsApp" variant="outline" size="sm" @click="testing = true"
              >Send test</Button
            >
            <Button size="sm" :disabled="!preview || isRefused" @click="openSend()">Send</Button>
          </template>
          <ConfirmButton
            v-if="['sending', 'paused'].includes(broadcast.status)"
            label="Stop"
            title="Stop this broadcast?"
            text="Contacts who did not get it yet will not get it. It cannot be resumed."
            @confirm="cancel()"
          />
          <Button v-if="broadcast.status === 'sending'" variant="outline" size="sm" @click="pause()"
            >Pause</Button
          >
          <Button v-if="broadcast.status === 'paused'" size="sm" @click="resume()">Resume</Button>
          <Button
            v-if="broadcast.status === 'scheduled'"
            variant="outline"
            size="sm"
            @click="cancel()"
            >Back to draft</Button
          >
        </template>
      </PageHeader>

      <div class="grid items-start gap-5 lg:grid-cols-[minmax(0,1.35fr)_minmax(0,1fr)]">
        <div class="grid min-w-0 content-start gap-5">
          <NoticeText v-if="broadcast.error" :warning="broadcast.status === 'paused'">{{
            broadcast.error
          }}</NoticeText>

          <BroadcastResults
            v-if="broadcast.started_at && broadcast.recipients"
            :broadcast="broadcast"
          />

          <DataPanel v-if="isDraft" title="Check">
            <EmailCheck :findings="findings" :error="checkError" />
          </DataPanel>

          <DataPanel title="Audience"
            ><div class="grid gap-4">
              <p class="text-pretty">
                {{ countContacts(broadcast.recipients ?? preview?.recipients) }}
                in
                <RouterLink :to="`/segments/${broadcast.segment}`" class="font-mono text-link">{{
                  broadcast.segment
                }}</RouterLink>
                subscribed to
                <RouterLink to="/topics" class="font-mono text-link">{{
                  broadcast.topic
                }}</RouterLink>
              </p>
              <p v-if="previewError" role="alert" class="text-bad">{{ previewError.message }}</p>
            </div></DataPanel
          >

          <DataPanel v-if="fields.length" title="Details">
            <DetailList :rows="fields" />
          </DataPanel>
        </div>

        <BroadcastContent
          :broadcast="broadcast"
          :preview="preview"
          :email="email"
          :notification="notification"
          :is-counting="isDraft && isCounting"
        />
      </div>
    </template>
  </ListState>

  <BroadcastForm v-model:open="editing" :broadcast="broadcast" />
  <TestDialog v-model:open="testing" v-model:contact="contact" :push="isPush" :send="sendTest" />
  <FormDialog
    v-model:open="sending"
    title="Send broadcast"
    :text="`${countContacts(preview?.recipients ?? 0)} will get this message.`"
    :action="sendTime ? 'Schedule' : 'Send now'"
    :disabled="isSending"
    @submit="send()"
  >
    <EmailCheck
      v-if="findings?.issues.length"
      :findings="findings"
      brief
      class="max-h-[40dvh] overflow-y-auto"
    />
    <FormField
      v-model="sendTime"
      label="Send time"
      hint="Leave it empty to send now."
      type="datetime-local"
    />
  </FormDialog>
</template>
