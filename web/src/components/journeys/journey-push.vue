<script setup lang="ts">
import { keepPreviousData, useQuery } from "@tanstack/vue-query";
import { computed, ref } from "vue";
import NoticeText from "@/components/notice-text.vue";
import PickField from "@/components/pick-field.vue";
import PushPreview from "@/components/push/push-preview.vue";
import TestDialog from "@/components/templates/test-dialog.vue";
import { Button } from "@/components/ui/button";
import { useTemplates } from "@/composables/use-names";
import { useSample } from "@/composables/use-sample";
import type { PushContent } from "@/lib/api";
import { api } from "@/lib/api";
import type { StepForm } from "@/lib/journey-form";

const props = defineProps<{ trigger: string }>();
const model = defineModel<StepForm["message"]>({ required: true });
const templates = useTemplates("push");
const testing = ref(false);
const { contact, event, events, data } = useSample(() => props.trigger);
const input = computed(() => ({
  template: model.value.template,
  contact_id: contact.value?.id,
  data: { ...model.value.data, ...(data.value && { event: data.value }) },
}));
const { data: preview, error } = useQuery({
  queryKey: ["push-preview", input],
  queryFn: () => api<PushContent>("POST", "/push/preview", input.value),
  enabled: () => !!model.value.template,
  placeholderData: keepPreviousData,
  retry: false,
});
</script>

<template>
  <PickField
    v-model="model.template"
    label="Template"
    :options="templates ?? []"
    empty="No templates"
  />
  <div v-if="model.template" class="grid gap-2">
    <NoticeText v-if="error">{{ error.message }}</NoticeText>
    <PushPreview v-else-if="preview" :content="preview" />
    <div class="flex items-center justify-between gap-4">
      <RouterLink :to="`/templates/push/${model.template}`" class="text-link"
        >Open template</RouterLink
      >
      <Button type="button" variant="outline" size="sm" @click="testing = true">Send test</Button>
    </div>
  </div>
  <TestDialog
    v-model:open="testing"
    v-model:contact="contact"
    v-model:event="event"
    :events="events"
    push
    :send="() => api('POST', '/push/test', input)"
  />
</template>
