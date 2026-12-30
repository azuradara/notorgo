<script setup lang="ts">
import { computed } from "vue";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";

defineOptions({ inheritAttrs: false });
const props = defineProps<{
  label: string;
  options: Record<string, string> | string[];
  placeholder?: string;
  handles?: boolean;
}>();
const model = defineModel<string>({ required: true });
const entries = computed(() =>
  Array.isArray(props.options)
    ? props.options.map((option) => [option, option] as const)
    : Object.entries(props.options),
);
const selected = computed(() => entries.value.find(([value]) => value === model.value));

const isHandle = (value: string, text: string) => props.handles && value.endsWith(text);
</script>

<template>
  <Select v-model="model">
    <SelectTrigger :aria-label="label" class="max-w-full" v-bind="$attrs"
      ><SelectValue
        :placeholder="placeholder"
        :class="{ 'font-mono': selected && isHandle(...selected) }"
    /></SelectTrigger>
    <SelectContent>
      <SelectItem
        v-for="[value, text] in entries"
        :key="value"
        :value="value"
        :class="{ 'font-mono': isHandle(value, text) }"
        >{{ text }}</SelectItem
      >
    </SelectContent>
  </Select>
</template>
