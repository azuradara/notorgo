<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed, ref } from "vue";
import { toast } from "vue-sonner";
import ConfirmDialog from "@/components/confirm-dialog.vue";
import NoticeText from "@/components/notice-text.vue";
import RowMenu from "@/components/row-menu.vue";
import SettingsCard from "@/components/settings/settings-card.vue";
import { DropdownMenuItem } from "@/components/ui/dropdown-menu";
import WhatsAppDialog from "@/components/settings/whatsapp-dialog.vue";
import WhatsAppWebhook from "@/components/settings/whatsapp-webhook.vue";
import { useAction } from "@/composables/use-action";
import type { WhatsAppNumber, WhatsAppStatus } from "@/lib/api";
import { api } from "@/lib/api";
import { formatNumber } from "@/lib/format";
import { readLimit, labelOf } from "@/lib/whatsapp";

const props = defineProps<{ number: WhatsAppNumber }>();
const editing = ref(false);
const connecting = ref(false);
const deleting = ref(false);
const { data: status, error } = useQuery({
  queryKey: ["whatsapp", props.number.id, "status"],
  queryFn: () => api<WhatsAppStatus>("GET", `/whatsapp/numbers/${props.number.id}/status`),
  refetchInterval: 60_000,
  retry: false,
});
const { mutate: remove } = useAction(
  () => api("DELETE", `/whatsapp/numbers/${props.number.id}`),
  () => toast.success("Number deleted"),
);
const { mutate: sync } = useAction(
  () => api("POST", "/whatsapp/templates/sync"),
  () => toast.success("Templates updated"),
);
const facts = computed(() => {
  if (!status.value) {
    return [];
  }

  const { quality, reached, limit, marketing } = status.value;
  const contactLimit = readLimit(limit);
  const reachedText = contactLimit
    ? `${formatNumber(reached)} of ${formatNumber(contactLimit)}`
    : formatNumber(reached);
  return [
    { name: "Quality", value: labelOf(quality) },
    { name: "Reached in 24 hours", value: reachedText },
    { name: "Marketing messages", value: labelOf(marketing) },
  ].filter((fact) => fact.value);
});
</script>

<template>
  <SettingsCard
    icon="i-simple-icons-whatsapp text-whatsapp"
    :title="number.name"
    :text="number.phone"
  >
    <template #actions>
      <RowMenu :name="number.name" large>
        <DropdownMenuItem @select="editing = true">Edit</DropdownMenuItem>
        <DropdownMenuItem @select="connecting = true">Set up webhook</DropdownMenuItem>
        <DropdownMenuItem @select="sync()">Update templates</DropdownMenuItem>
        <DropdownMenuItem variant="destructive" @select="deleting = true">Delete</DropdownMenuItem>
      </RowMenu>
    </template>
    <NoticeText v-if="error">{{ error.message }}</NoticeText>
    <dl v-if="facts.length" class="grid gap-x-8 gap-y-4 sm:grid-cols-3">
      <div v-for="{ name, value } in facts" :key="name" class="grid content-start gap-1">
        <dt class="text-[13px] text-muted-foreground">{{ name }}</dt>
        <dd>{{ value }}</dd>
      </div>
    </dl>
    <WhatsAppDialog v-model:open="editing" :number="number" />
    <WhatsAppWebhook v-model:open="connecting" />
    <ConfirmDialog
      v-model:open="deleting"
      label="Delete"
      :title="`Delete ${number.name}?`"
      text="Its credentials are deleted."
      @confirm="remove()"
    />
  </SettingsCard>
</template>
