<script setup lang="ts">
import SuggestInput from "@/components/suggest-input.vue";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useAttributes } from "@/composables/use-names";
import type { StepForm } from "@/lib/journey-form";

defineProps<{ object: string }>();
const values = defineModel<StepForm["attributes"]>({ required: true });
const attributes = useAttributes();
const idTag = (type: string) => `{{ ${type}.id }}`;
</script>

<template>
  <section class="grid gap-3 justify-items-start">
    <h3 class="font-medium">Attributes</h3>
    <div v-for="(attribute, i) in values" :key="i" class="flex gap-2 w-full">
      <SuggestInput
        v-model="attribute.name"
        :options="attributes"
        placeholder="Attribute"
        aria-label="Attribute"
        maxlength="255"
      />
      <Input v-model="attribute.value" placeholder="Value" aria-label="Value" />
      <Button
        type="button"
        variant="ghost"
        size="icon"
        aria-label="Remove attribute"
        @click="values.splice(i, 1)"
        ><span class="i-lucide-x size-4" aria-hidden="true"
      /></Button>
    </div>
    <Button type="button" variant="outline" size="sm" @click="values.push({ name: '', value: '' })"
      >Add attribute</Button
    >
    <p class="text-sm text-muted-foreground">
      Copy a value from the first event with <code v-pre>{{ event.city }}</code> or from the contact
      with <code v-pre>{{ contact.city }}</code
      ><template v-if="object">
        and from the {{ object }} with <code>{{ idTag(object) }}</code></template
      >.
    </p>
  </section>
</template>
