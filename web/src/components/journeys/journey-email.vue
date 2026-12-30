<script setup lang="ts">
import { ref } from "vue";
import PickField from "@/components/pick-field.vue";
import TemplateFrame from "@/components/templates/template-frame.vue";
import TestDialog from "@/components/templates/test-dialog.vue";
import { Button } from "@/components/ui/button";
import { useTemplates } from "@/composables/use-names";
import { useSample } from "@/composables/use-sample";
import { useTemplate } from "@/composables/use-template";
import type { UtmTags } from "@/lib/api";
import { api } from "@/lib/api";
import type { StepForm } from "@/lib/journey-form";

const props = defineProps<{ trigger: string; campaign: string; utm: UtmTags }>();
const message = defineModel<StepForm["message"]>({ required: true });
const templates = useTemplates("email");
const { data: email } = useTemplate(() => message.value.template);
const { contact, event, events, data } = useSample(() => props.trigger);
const testing = ref(false);

function sendTest(to: string[]) {
  return api("POST", "/messages/test", {
    to,
    template: message.value.template,
    from: message.value.from,
    reply_to: message.value.reply_to,
    contact_id: contact.value?.id,
    campaign: props.campaign,
    utm: props.utm,
    data: { ...message.value.data, event: data.value ?? {} },
  });
}
</script>

<template>
  <PickField
    v-model="message.template"
    label="Template"
    :options="templates ?? []"
    empty="No templates"
  />
  <div v-if="email" class="grid gap-2">
    <p class="font-medium break-words" dir="auto">{{ email.subject }}</p>
    <TemplateFrame :html="email.html" class="h-64 rounded-md border" />
    <div class="flex items-center justify-between gap-4">
      <RouterLink :to="`/templates/email/${message.template}`" class="text-link"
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
    :send="sendTest"
  />
</template>
