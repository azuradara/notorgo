<script setup lang="ts">
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import type { StepForm } from "@/lib/journey-form";
import { weekdays } from "@/lib/journey-form";

const step = defineModel<StepForm>({ required: true });

function toggleDay(day: number) {
  const { days } = step.value;
  step.value.days = days.includes(day) ? days.filter((d) => d !== day) : [...days, day].sort();
}
</script>

<template>
  <section class="grid gap-3">
    <h3 class="font-medium">Days</h3>
    <div class="flex flex-wrap gap-1">
      <Button
        v-for="(day, i) in weekdays"
        :key="day"
        type="button"
        size="sm"
        :variant="step.days.includes(i + 1) ? 'default' : 'outline'"
        :aria-pressed="step.days.includes(i + 1)"
        class="px-2.5"
        @click="toggleDay(i + 1)"
        >{{ day }}</Button
      >
    </div>
  </section>
  <section class="grid gap-3">
    <h3 class="font-medium">Time</h3>
    <div class="flex items-center gap-2">
      <Input v-model="step.from" type="time" aria-label="From" class="w-32" />to<Input
        v-model="step.to"
        type="time"
        aria-label="To"
        class="w-32"
      />
    </div>
    <p class="text-sm text-muted-foreground">
      A contact who arrives outside these hours waits until they start.
    </p>
  </section>
</template>
