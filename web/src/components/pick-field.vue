<script setup lang="ts">
import { useId } from "vue";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";

defineProps<{ label: string; options: string[]; empty: string }>();
const model = defineModel<string>({ required: true });
const id = useId();

const isHandle = (option: string) => !option.includes(" ");
</script>

<template>
  <div class="grid gap-2">
    <Label :for="id">{{ label }}</Label>
    <Select v-model="model" required>
      <SelectTrigger :id="id" class="w-full" :disabled="!options.length">
        <SelectValue
          :placeholder="options.length ? 'Choose' : empty"
          :class="{ 'font-mono': model && isHandle(model) }"
        />
      </SelectTrigger>
      <SelectContent>
        <SelectItem
          v-for="option in options"
          :key="option"
          :value="option"
          :class="{ 'font-mono': isHandle(option) }"
          >{{ option }}</SelectItem
        >
      </SelectContent>
    </Select>
  </div>
</template>
