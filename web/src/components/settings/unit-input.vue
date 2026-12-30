<script setup lang="ts">
import { Input } from "@/components/ui/input";

defineOptions({ inheritAttrs: false });
defineProps<{ unit: string }>();
const model = defineModel<string>({ required: true });
</script>

<template>
  <div
    class="flex h-9 w-full items-center rounded-md border border-input bg-background pr-3 transition-[border-color,box-shadow] focus-within:border-ring focus-within:ring-3 focus-within:ring-ring/50 dark:bg-input/30"
  >
    <Input
      v-model="model"
      type="number"
      v-bind="$attrs"
      class="h-full flex-1 border-0 bg-transparent tabular-nums [appearance:textfield] focus-visible:ring-0 dark:bg-transparent [&::-webkit-inner-spin-button]:appearance-none"
    />
    <span class="shrink-0 text-sm text-muted-foreground">{{ unit }}</span>
  </div>
</template>
