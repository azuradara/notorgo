<script setup lang="ts">
import { useId } from "vue";
import { Input } from "@/components/ui/input";

defineOptions({ inheritAttrs: false });
defineProps<{ options?: string[] }>();
const model = defineModel<string>({ required: true });
const id = useId();
</script>

<template>
  <Input
    v-model="model"
    class="font-mono placeholder:font-sans"
    :list="id"
    autocomplete="off"
    v-bind="$attrs"
  />
  <datalist :id="id">
    <option v-for="option in options" :key="option" :value="option" />
  </datalist>
</template>
