<script setup lang="ts">
import OptionSelect from "@/components/option-select.vue";
import { Input } from "@/components/ui/input";
import type { StepForm } from "@/lib/journey-form";
import { units } from "@/lib/journey-form";

const step = defineModel<StepForm>({ required: true });

function toggleRandom() {
  step.value.upTo = step.value.upTo ? "" : String(Number(step.value.amount) + 1);
}
</script>

<template>
  <div class="grid gap-3">
    <h3 class="font-medium">
      {{ step.kind === "wait" ? "Time" : "Longest time to wait" }}
    </h3>
    <div class="flex flex-wrap items-center gap-2">
      <Input v-model="step.amount" type="number" min="1" aria-label="Amount" class="w-20" />
      <template v-if="step.upTo"
        >to<Input v-model="step.upTo" type="number" min="1" aria-label="Longest" class="w-20"
      /></template>
      <OptionSelect v-model="step.unit" label="Unit" :options="units" />
    </div>
    <label v-if="step.kind === 'wait'" class="flex items-center gap-2">
      <input
        type="checkbox"
        class="size-4 shrink-0 accent-primary"
        :checked="!!step.upTo"
        @change="toggleRandom()"
      />
      Random time between two values
    </label>
  </div>
</template>
