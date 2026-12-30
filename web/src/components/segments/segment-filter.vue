<script setup lang="ts">
import { computed } from "vue";
import OptionSelect from "@/components/option-select.vue";
import SuggestInput from "@/components/suggest-input.vue";
import { Input } from "@/components/ui/input";
import type { FilterRow } from "@/lib/segment";
import { inDays, isDate, operators } from "@/lib/segment";

const props = defineProps<{ label: string; options?: string[]; positive?: boolean }>();
const row = defineModel<FilterRow>({ required: true });

const comparisons = computed(() => {
  const hidden = props.positive ? /^not / : /^not (gt|lt|before|after)/;
  return Object.fromEntries(
    Object.entries(operators).filter(
      ([operator]) => operator === row.value.operator || !hidden.test(operator),
    ),
  );
});
const operator = computed(() => row.value.operator.replace("not ", ""));
const type = computed(() => {
  if (inDays(operator.value)) {
    return "number";
  }

  return isDate(operator.value) && !row.value.value.includes("T") ? "date" : "text";
});
const placeholder = computed(() => {
  if (inDays(operator.value)) {
    return "Days";
  }

  return operator.value === "in" ? "pro, free" : "Value";
});
</script>

<template>
  <SuggestInput
    v-model="row.name"
    :options="options"
    class="w-auto flex-1 min-w-32 max-w-64"
    :placeholder="label"
    :aria-label="label"
    maxlength="255"
    required
  />
  <OptionSelect v-model="row.operator" label="Comparison" :options="comparisons" />
  <Input
    v-if="operator !== 'exists'"
    v-model="row.value"
    class="w-auto flex-1 min-w-32 max-w-64"
    aria-label="Value"
    :type="type"
    :min="1"
    :max="3650"
    :placeholder="placeholder"
    required
  />
</template>
