<script setup lang="ts">
import { Button } from "@/components/ui/button";
import { useSession } from "@/composables/use-session";

defineProps<{ languages: string[] }>();
defineEmits<{ add: [] }>();
const selected = defineModel<number>({ required: true });
const { canWrite } = useSession();
</script>

<template>
  <div class="flex flex-wrap items-center gap-1" role="group" aria-label="Languages">
    <Button
      v-for="(language, i) in languages"
      :key="i"
      type="button"
      size="sm"
      :variant="i === selected ? 'secondary' : 'ghost'"
      :aria-pressed="i === selected"
      @click="selected = i"
      >{{ language || "New language" }}<slot :index="i"
    /></Button>
    <Button v-if="canWrite" type="button" size="sm" variant="ghost" @click="$emit('add')"
      ><span class="i-lucide-plus size-4" aria-hidden="true" />Add language</Button
    >
  </div>
</template>
