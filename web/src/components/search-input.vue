<script setup lang="ts">
import { Input } from "@/components/ui/input";

defineProps<{ label: string; placeholder?: string }>();
const model = defineModel<string>({ required: true });
</script>

<template>
  <div class="relative">
    <span
      class="i-lucide-search pointer-events-none absolute left-3 top-2.5 size-4 text-muted-foreground"
      aria-hidden="true"
    />
    <Input
      v-model="model"
      type="search"
      :placeholder="placeholder ?? label"
      :aria-label="label"
      class="pl-9"
    />
  </div>
</template>
