<script setup lang="ts">
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";

defineProps<{
  pending: boolean;
  error: Error | null;
  empty: boolean;
  text: string;
  hint?: string;
}>();
defineEmits<{ retry: [] }>();
</script>

<template>
  <div v-if="pending" class="grid gap-px" aria-busy="true">
    <Skeleton
      v-for="i in 8"
      :key="i"
      class="h-10 rounded-sm"
      :style="{ opacity: 1 - (i - 1) / 8 }"
    />
  </div>
  <div v-else-if="error" role="alert" class="py-20 grid justify-items-center gap-3">
    <p>{{ error.message }}</p>
    <Button variant="outline" size="sm" @click="$emit('retry')"> Try again </Button>
  </div>
  <div v-else-if="empty" class="py-20 grid grid-cols-1 justify-items-center gap-1.5 text-center">
    <p class="font-medium">{{ text }}</p>
    <p v-if="hint" class="max-w-md text-muted-foreground text-pretty">{{ hint }}</p>
    <div v-if="$slots.empty" class="mt-4 max-w-full"><slot name="empty" /></div>
  </div>
  <slot v-else />
</template>
