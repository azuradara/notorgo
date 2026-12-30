<script setup lang="ts">
import { useId } from "vue";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

defineOptions({ inheritAttrs: false });
defineProps<{ label: string; hint?: string }>();
const model = defineModel<string>({ required: true });
const id = useId();
</script>

<template>
  <div class="grid gap-2">
    <Label :for="id">{{ label }}</Label>
    <Input
      :id="id"
      v-model="model"
      v-bind="$attrs"
      :aria-describedby="hint ? `${id}-hint` : undefined"
    />
    <p v-if="hint" :id="`${id}-hint`" class="text-sm text-muted-foreground">
      {{ hint }}
    </p>
  </div>
</template>
