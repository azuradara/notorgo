<script setup lang="ts">
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

defineProps<{ label: string; placeholder?: string }>();
const rows = defineModel<{ name: string; value: string }[]>({ required: true });
</script>

<template>
  <fieldset class="grid min-w-0 justify-items-start gap-2">
    <legend class="mb-2 text-sm leading-none font-medium">{{ label }}</legend>
    <div v-for="(row, i) in rows" :key="i" class="flex w-full gap-2">
      <Input
        v-model="row.name"
        class="font-mono placeholder:font-sans"
        placeholder="Name"
        aria-label="Name"
        maxlength="100"
        autocapitalize="off"
        spellcheck="false"
        required
      />
      <Input v-model="row.value" :placeholder="placeholder ?? 'Value'" aria-label="Value" />
      <Button
        type="button"
        variant="ghost"
        size="icon"
        aria-label="Remove value"
        @click="rows.splice(i, 1)"
        ><span class="i-lucide-x size-4" aria-hidden="true"
      /></Button>
    </div>
    <Button type="button" variant="outline" size="sm" @click="rows.push({ name: '', value: '' })"
      >Add value</Button
    >
  </fieldset>
</template>
