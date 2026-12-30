<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed } from "vue";
import EmailCheck from "@/components/templates/email-check.vue";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import type { Findings } from "@/lib/api";
import { api } from "@/lib/api";
import type { JourneyForm } from "@/lib/journey-form";
import { countContacts } from "@/lib/journey-text";
import { writeCondition } from "@/lib/segment";

const props = defineProps<{
  id: string;
  form: JourneyForm;
  isActive: boolean;
  inside: number;
  messages: Record<string, string>;
  isPublishing: boolean;
  flush: () => Promise<void>;
}>();
const open = defineModel<boolean>("open", { required: true });
defineEmits<{ publish: [] }>();

const conditions = computed(() =>
  props.form.trigger === "match" && !props.form.object
    ? writeCondition(props.form.conditions)
    : undefined,
);
const { data: matching } = useQuery({
  queryKey: ["segment-preview", () => JSON.stringify(conditions.value)],
  queryFn: () =>
    api<{ count: number }>("POST", "/segments/preview", { conditions: conditions.value }),
  enabled: () => open.value && !!conditions.value,
});

const { data: findings, error: checkError } = useQuery({
  queryKey: ["journeys", props.id, "check"],
  queryFn: async () => {
    await props.flush();
    return api<Findings>("GET", `/journeys/${props.id}/check`);
  },
  enabled: () => open.value,
  gcTime: 0,
  refetchOnWindowFocus: false,
  retry: false,
});
const isRefused = computed(() => findings.value?.issues.some((issue) => issue.level === "error"));

const insideText = computed(() => {
  if (!props.inside) {
    return "Contacts can enter as soon as it is published.";
  }

  const stays = countContacts(props.inside, "inside stays", "inside stay");
  return `New contacts get this version. ${stays} on the version they started with.`;
});
const matchingText = computed(() => {
  if (!conditions.value || !matching.value) {
    return "";
  }

  const { count } = matching.value;
  const text = countContacts(count, "matches the trigger now", "match the trigger now");
  if (!count || props.isActive) {
    return `${text}.`;
  }

  return props.form.existing ? `${text} and will enter.` : `${text} and will not enter.`;
});
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent>
      <DialogHeader>
        <DialogTitle>Publish this journey?</DialogTitle>
        <DialogDescription>{{
          [insideText, matchingText].filter(Boolean).join(" ")
        }}</DialogDescription>
      </DialogHeader>
      <EmailCheck
        v-if="Object.keys(messages).length"
        :findings="findings"
        :error="checkError"
        :steps="messages"
        class="max-h-[50dvh] overflow-y-auto"
      />
      <DialogFooter>
        <Button variant="outline" @click="open = false">Close</Button>
        <Button :disabled="isPublishing || isRefused" @click="$emit('publish')">Publish</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
