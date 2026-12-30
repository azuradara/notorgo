<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed, ref } from "vue";
import { toast } from "vue-sonner";
import ConfirmDialog from "@/components/confirm-dialog.vue";
import MailerDialog from "@/components/settings/mailer-dialog.vue";
import MailerEvents from "@/components/settings/mailer-events.vue";
import MailerTest from "@/components/settings/mailer-test.vue";
import NoticeText from "@/components/notice-text.vue";
import RowMenu from "@/components/row-menu.vue";
import SettingsCard from "@/components/settings/settings-card.vue";
import UsageBar from "@/components/usage-bar.vue";
import { Button } from "@/components/ui/button";
import { DropdownMenuItem } from "@/components/ui/dropdown-menu";
import { useAction } from "@/composables/use-action";
import type { Mailer, MailerStatus } from "@/lib/api";
import { api } from "@/lib/api";
import { formatNumber } from "@/lib/format";

const props = defineProps<{ mailer: Mailer }>();
const editing = ref(false);
const testing = ref(false);
const connecting = ref(false);
const deleting = ref(false);

const { data: status, error } = useQuery({
  queryKey: ["mailers", props.mailer.id, "status"],
  queryFn: () => api<MailerStatus>("GET", `/mailers/${props.mailer.id}/status`),
  refetchInterval: 15_000,
  retry: false,
});
const { mutate: remove } = useAction(
  () => api("DELETE", `/mailers/${props.mailer.id}`),
  () => toast.success("Mailer deleted"),
);

const problem = computed(() => {
  if (error.value) {
    return error.value.message;
  }

  if (status.value?.paused) {
    return "Sending is paused by AWS";
  }

  return status.value?.sandbox ? "SES sandbox: only verified addresses get email" : undefined;
});
const eventsText = computed(() => {
  const { events, opens, clicks } = status.value ?? {};
  switch (events) {
    case "connected":
      return ["Received", opens && "opens", clicks && "clicks"].filter(Boolean).join(", ");
    case "pending":
      return "Waiting for AWS";
    case "unknown":
      return "No AWS permission";
    default:
      return undefined;
  }
});
</script>

<template>
  <SettingsCard
    :icon="mailer.ses ? 'i-lucide-cloud' : 'i-lucide-server'"
    :title="mailer.name"
    :text="mailer.ses ? `Amazon SES, ${mailer.ses.region}` : `SMTP, ${mailer.smtp?.host}`"
  >
    <template #actions>
      <Button type="button" variant="outline" size="sm" @click="testing = true">Send test</Button>
      <RowMenu :name="mailer.name" large>
        <DropdownMenuItem @select="editing = true">Edit</DropdownMenuItem>
        <DropdownMenuItem
          v-if="mailer.ses"
          :disabled="!status || status.events === 'unknown'"
          @select="connecting = true"
          >Set up events</DropdownMenuItem
        >
        <DropdownMenuItem variant="destructive" @select="deleting = true">Delete</DropdownMenuItem>
      </RowMenu>
    </template>
    <NoticeText v-if="problem" :warning="!error && !status?.paused">{{ problem }}</NoticeText>
    <dl v-if="status" class="grid gap-x-8 gap-y-4 sm:grid-cols-[6rem_minmax(0,1fr)_7rem]">
      <div class="grid content-start gap-1">
        <dt class="text-[13px] text-muted-foreground">Send rate</dt>
        <dd class="tabular-nums">{{ formatNumber(status.per_second) }} per second</dd>
      </div>
      <div class="grid content-start gap-1">
        <dt class="text-[13px] text-muted-foreground">Last 24 hours</dt>
        <dd class="grid gap-3">
          <UsageBar
            v-for="q in status.quotas"
            :key="String(q.account)"
            :label="q.account ? 'Account' : 'Mailer'"
            :value="q.sent"
            :limit="q.daily"
          />
          <template v-if="!status.quotas.length">No daily limit</template>
        </dd>
      </div>
      <div v-if="mailer.ses" class="grid content-start justify-items-start gap-1">
        <dt class="text-[13px] text-muted-foreground">Events</dt>
        <dd>
          <button
            v-if="status.events === 'missing'"
            type="button"
            class="text-link rounded-sm outline-none focus-visible:ring-2 focus-visible:ring-ring"
            @click="connecting = true"
          >
            Set up
          </button>
          <template v-else>{{ eventsText }}</template>
        </dd>
      </div>
    </dl>
    <MailerDialog v-model:open="editing" :mailer="mailer" />
    <MailerTest v-model:open="testing" :mailer="mailer" />
    <MailerEvents v-if="mailer.ses" v-model:open="connecting" :mailer="mailer" :status="status" />
    <ConfirmDialog
      v-model:open="deleting"
      label="Delete"
      :title="`Delete ${mailer.name}?`"
      text="Its credentials are deleted."
      @confirm="remove()"
    />
  </SettingsCard>
</template>
