<script setup lang="ts">
import type { Problem } from "@/lib/journey-problems";

defineProps<{ problems: Problem[] }>();
defineEmits<{ open: [id: string] }>();
</script>

<template>
  <h2 class="font-medium">Problems</h2>
  <ul v-if="problems.length" class="grid gap-2">
    <li v-for="problem in problems" :key="problem.id">
      <button
        type="button"
        class="w-full rounded-md border px-3 py-2 text-left outline-none hover:border-ring focus-visible:border-ring"
        @click="$emit('open', problem.id)"
      >
        <span class="block font-medium">{{ problem.title }}</span>
        <span class="block text-muted-foreground">{{ problem.text }}</span>
      </button>
    </li>
  </ul>
  <p v-else class="text-muted-foreground">No problems</p>
</template>
