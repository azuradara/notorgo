<script setup lang="ts">
import { computed } from "vue";
import OptionSelect from "@/components/option-select.vue";
import { Input } from "@/components/ui/input";
import { useAllTemplates } from "@/composables/use-names";
import type { JourneyScope, MessageRow } from "@/lib/segment";
import { messageActivities } from "@/lib/segment";

const props = defineProps<{ scope?: JourneyScope }>();
const row = defineModel<MessageRow>({ required: true });
const templates = useAllTemplates();

const options = computed(() => {
  const steps = Object.entries(props.scope?.messages ?? {});
  const names = Object.values(templates).flatMap((list) => list.value ?? []);
  return {
    any: "any message",
    ...Object.fromEntries(steps.map(([id, name]) => [`step:${id}`, `${name} in this journey`])),
    ...Object.fromEntries(names.map((name) => [`type:${name}`, name])),
  };
});
const message = computed({
  get: () => {
    if (row.value.step) {
      return `step:${row.value.step}`;
    }

    return row.value.type ? `type:${row.value.type}` : "any";
  },
  set: (value) => {
    row.value.step = value.startsWith("step:") ? value.slice(5) : "";
    row.value.type = value.startsWith("type:") ? value.slice(5) : "";
  },
});
</script>

<template>
  <div class="flex flex-wrap items-center gap-2">
    <OptionSelect v-model="row.did" label="Message activity" :options="messageActivities" />
    <OptionSelect v-model="message" label="Message" :options="options" handles />
    <label class="flex items-center gap-2 whitespace-nowrap"
      >in the last<Input
        v-model="row.days"
        type="number"
        min="1"
        max="3650"
        placeholder="All"
        class="w-20"
      />days</label
    >
  </div>
</template>
