<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed } from "vue";
import ListState from "@/components/list-state.vue";
import SettingsForm from "@/components/settings/settings-form.vue";
import type { Bucket, Mailer, PushApp, Settings, WhatsAppNumber } from "@/lib/api";
import { api } from "@/lib/api";

const mailers = useQuery({
  queryKey: ["mailers"],
  queryFn: () => api<{ data: Mailer[] }>("GET", "/mailers"),
});
const numbers = useQuery({
  queryKey: ["whatsapp"],
  queryFn: () => api<{ data: WhatsAppNumber[] }>("GET", "/whatsapp/numbers"),
});
const apps = useQuery({
  queryKey: ["push-apps"],
  queryFn: () => api<{ data: PushApp[] }>("GET", "/push/apps"),
});
const settings = useQuery({
  queryKey: ["settings"],
  queryFn: () => api<Settings>("GET", "/settings"),
});
const bucket = useQuery({
  queryKey: ["bucket"],
  queryFn: () => api<Bucket>("GET", "/bucket"),
});
const queries = [mailers, numbers, apps, settings, bucket];
const isPending = computed(() => queries.some((query) => query.isPending.value));
const error = computed(() => queries.find((query) => query.error.value)?.error.value ?? null);

const retry = () => queries.forEach((query) => void query.refetch());
</script>

<template>
  <ListState :pending="isPending" :error="error" :empty="false" text="" @retry="retry">
    <SettingsForm
      v-if="settings.data.value && bucket.data.value"
      :settings="settings.data.value"
      :mailers="mailers.data.value?.data ?? []"
      :numbers="numbers.data.value?.data ?? []"
      :apps="apps.data.value?.data ?? []"
      :bucket="bucket.data.value"
      :tab="String($route.params.tab)"
    />
  </ListState>
</template>
