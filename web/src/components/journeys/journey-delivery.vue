<script setup lang="ts">
import { computed } from "vue";
import FormField from "@/components/form-field.vue";
import PickField from "@/components/pick-field.vue";
import { useTopics } from "@/composables/use-names";
import type { StepForm } from "@/lib/journey-form";

const step = defineModel<StepForm>({ required: true });
const topics = useTopics();

const noTopic = "No topic";
const topic = computed({
  get: () => step.value.message.topic || noTopic,
  set: (value) => {
    step.value.message.topic = value === noTopic ? "" : value;
  },
});
const rightAway = computed({
  get: () => !!step.value.message.right_away,
  set: (value) => {
    step.value.message.right_away = value || undefined;
  },
});
const from = computed({
  get: () => step.value.message.from ?? "",
  set: (value) => {
    step.value.message.from = value || undefined;
  },
});
const replyTo = computed({
  get: () => step.value.message.reply_to?.join(", ") ?? "",
  set: (value) => {
    const addresses = value
      .split(",")
      .map((address) => address.trim())
      .filter(Boolean);
    step.value.message.reply_to = addresses.length ? addresses : undefined;
  },
});
</script>

<template>
  <PickField
    v-if="step.kind === 'send' || step.kind === 'push'"
    v-model="topic"
    label="Topic"
    :options="[noTopic, ...(topics ?? [])]"
    empty=""
  />
  <label v-if="step.message.topic" class="flex items-center gap-2">
    <input v-model="rightAway" type="checkbox" class="size-4 shrink-0 accent-primary" />
    Send right after another marketing message
  </label>
  <template v-if="step.kind === 'send'">
    <FormField v-model="from" label="From" placeholder="The default sender" maxlength="320" />
    <FormField v-model.lazy="replyTo" label="Reply to" placeholder="No reply address" />
  </template>
</template>
