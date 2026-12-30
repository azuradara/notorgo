<script setup lang="ts">
import { useId } from "vue";

defineProps<{ label: string }>();
const id = useId();
</script>

<template>
  <div class="flex flex-wrap items-center justify-between gap-x-8 gap-y-3 px-4 py-3.5">
    <div class="grid min-w-0 flex-1 basis-32">
      <label :for="id" class="justify-self-start font-medium">{{ label }}</label>
    </div>
    <div v-if="$slots.default" class="flex w-full justify-end sm:w-64"><slot :id="id" /></div>
  </div>
</template>
