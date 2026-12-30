<script setup lang="ts">
import { useQueries, useQuery } from "@tanstack/vue-query";
import { computed } from "vue";
import UsageBar from "@/components/usage-bar.vue";
import type {
  Channel,
  Mailer,
  MailerStatus,
  PushApp,
  WhatsAppNumber,
  WhatsAppStatus,
} from "@/lib/api";
import { api } from "@/lib/api";
import { readLimit } from "@/lib/whatsapp";

const props = defineProps<{ channel: Channel }>();
const title = {
  email: "Sent in 24 hours",
  whatsapp: "Contacts reached in 24 hours",
  push: "Devices",
};

const { data: mailers } = useQuery({
  queryKey: ["mailers"],
  queryFn: () => api<{ data: Mailer[] }>("GET", "/mailers"),
  enabled: props.channel === "email",
});
const mailerStates = useQueries({
  queries: computed(() =>
    (mailers.value?.data ?? []).map((mailer) => ({
      queryKey: ["mailers", mailer.id, "status"],
      queryFn: () => api<MailerStatus>("GET", `/mailers/${mailer.id}/status`),
      refetchInterval: 60000,
      retry: false,
    })),
  ),
});
const mailerRows = computed(() =>
  (mailers.value?.data ?? []).flatMap((mailer, i) => {
    const quotas = mailerStates.value[i]?.data?.quotas ?? [];
    return quotas.map((quota) => ({
      label: quota.account ? `Account of ${mailer.name}` : mailer.name,
      value: quota.sent,
      limit: quota.daily,
    }));
  }),
);

const { data: numbers } = useQuery({
  queryKey: ["whatsapp"],
  queryFn: () => api<{ data: WhatsAppNumber[] }>("GET", "/whatsapp/numbers"),
  enabled: props.channel === "whatsapp",
});
const numberStates = useQueries({
  queries: computed(() =>
    (numbers.value?.data ?? []).map((number) => ({
      queryKey: ["whatsapp", number.id, "status"],
      queryFn: () => api<WhatsAppStatus>("GET", `/whatsapp/numbers/${number.id}/status`),
      refetchInterval: 60000,
      retry: false,
    })),
  ),
});
const numberRows = computed(() =>
  (numbers.value?.data ?? []).flatMap(({ name }, i) => {
    const status = numberStates.value[i]?.data;
    if (!status) {
      return [];
    }

    return {
      label: status.quality ? `${name}, ${status.quality.toLowerCase()} quality` : name,
      value: status.reached,
      limit: readLimit(status.limit),
    };
  }),
);

const { data: apps } = useQuery({
  queryKey: ["push-apps"],
  queryFn: () => api<{ data: PushApp[] }>("GET", "/push/apps"),
  enabled: props.channel === "push",
});
const appRows = computed(() =>
  (apps.value?.data ?? []).map((app) => ({
    label: app.project_id,
    value: app.devices,
    limit: undefined,
  })),
);

const rowsOf = { email: mailerRows, whatsapp: numberRows, push: appRows };
const rows = computed(() => rowsOf[props.channel].value);
</script>

<template>
  <section v-if="rows.length" class="grid gap-2">
    <h3 class="text-muted-foreground">{{ title[channel] }}</h3>
    <UsageBar v-for="r in rows" :key="r.label" v-bind="r" />
  </section>
</template>
