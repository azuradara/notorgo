<script setup lang="ts">
import { computed, ref } from "vue";
import FormField from "@/components/form-field.vue";
import NoticeText from "@/components/notice-text.vue";
import PickField from "@/components/pick-field.vue";
import SegmentedControl from "@/components/segmented-control.vue";
import WhatsAppPreview from "@/components/whatsapp/whatsapp-preview.vue";
import { useTopics, useWhatsApp } from "@/composables/use-names";
import { readVersion } from "@/lib/whatsapp";

const { broadcast } = defineProps<{ broadcast?: boolean }>();
const model = defineModel<{ template: string; topic: string; data: Record<string, unknown> }>({
  required: true,
});
const saved = useWhatsApp();
const topics = useTopics();

const templates = computed(() => (saved.value ?? []).filter((t) => t.marketing || !broadcast));
const names = computed(() => [...new Set(templates.value.map((t) => t.name))]);
const versionsOf = (name: string) => templates.value.filter((t) => t.name === name);

const versions = computed(() => versionsOf(model.value.template));
const language = ref("");
const shown = computed(
  () => versions.value.find((t) => t.language === language.value) ?? versions.value[0],
);
const problems = computed(() => versions.value.filter((t) => t.problem));
const variables = computed(() => [...new Set(versions.value.flatMap((t) => t.variables))]);
const isMarketing = computed(() => versions.value.some((t) => t.marketing));

const template = computed({
  get: () => model.value.template,
  set: (name) => {
    const { topic, data } = model.value;
    const next = versionsOf(name);
    const kept = next.flatMap((t) => t.variables);
    model.value = {
      ...model.value,
      template: name,
      topic: next.some((t) => t.marketing) ? topic : "",
      data: Object.fromEntries(Object.entries(data).filter(([key]) => kept.includes(key))),
    };
  },
});

function labelOf(variable: string) {
  const [, button] = /^button_(\d+)$/.exec(variable) ?? [];
  if (button) {
    return `Link of button ${button}`;
  }

  return variable === "header" ? "Header" : `{{${variable}}}`;
}
</script>

<template>
  <PickField v-model="template" label="Template" :options="names" empty="No templates" />
  <div v-if="shown" class="grid justify-items-start gap-2">
    <SegmentedControl
      v-if="versions.length > 1"
      :model-value="shown.language"
      label="Language"
      :options="Object.fromEntries(versions.map((t) => [t.language, t.language]))"
      @update:model-value="language = $event"
    />
    <WhatsAppPreview
      v-if="shown.content"
      :version="readVersion(shown)"
      class="w-full rounded-md border"
    />
    <p v-else class="w-full rounded-md border p-3 break-words whitespace-pre-wrap" dir="auto">
      {{ shown.text }}
    </p>
  </div>
  <NoticeText v-for="{ language: code, problem } in problems" :key="code">{{
    versions.length > 1 ? `${code}: ${problem}` : problem
  }}</NoticeText>
  <FormField
    v-for="variable in variables"
    :key="variable"
    :model-value="String(model.data[variable] ?? '')"
    :label="labelOf(variable)"
    placeholder="{{ contact.name | default: 'there' }}"
    @update:model-value="model.data[variable] = $event"
  />
  <PickField
    v-if="broadcast || isMarketing || model.topic"
    v-model="model.topic"
    label="Topic"
    :options="topics ?? []"
    empty="No topics"
  />
</template>
