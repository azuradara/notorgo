<script setup lang="ts">
import type { MergeTag } from "@templatical/types";
import { computed, ref } from "vue";
import FormDialog from "@/components/form-dialog.vue";
import FormField from "@/components/form-field.vue";
import OptionSelect from "@/components/option-select.vue";
import { fieldLabel, fieldTag, links, readField } from "@/lib/field";

const props = defineProps<{ fields: string[] }>();
const field = ref(readField());
const resolve = ref<(tag: MergeTag | null) => void>();
const options = computed(() =>
  Object.fromEntries(props.fields.map((name) => [name, fieldLabel(name)])),
);

function finish(tag: MergeTag | null) {
  resolve.value?.(tag);
  resolve.value = undefined;
}

function pick(tag?: string) {
  finish(null);
  field.value = readField(tag);
  if (!props.fields.includes(field.value.name)) {
    field.value = { name: props.fields[0]!, fallback: "" };
  }

  return new Promise<MergeTag | null>((done) => {
    resolve.value = done;
  });
}

function insert() {
  const { name, fallback } = field.value;
  finish(fieldTag({ name, fallback: links[name] ? "" : fallback.trim() }));
}

defineExpose({ pick });
</script>

<template>
  <FormDialog
    :open="!!resolve"
    title="Insert field"
    action="Insert"
    class="sm:max-w-sm"
    @update:open="finish(null)"
    @submit="insert()"
  >
    <OptionSelect v-model="field.name" label="Field" :options="options" />
    <FormField
      v-if="!links[field.name]"
      v-model="field.fallback"
      label="Fallback"
      hint="Used for contacts that do not have this field."
      maxlength="200"
      dir="auto"
    />
  </FormDialog>
</template>
