<script setup lang="ts">
import { computed } from "vue";
import type { Message } from "@/lib/api";
import { channels } from "@/lib/channels";
import { capitalize } from "@/lib/format";

const props = defineProps<{ message: Message; aligned?: boolean }>();
const steps = computed(() => channels[props.message.channel].steps);
const reached = computed(() => {
  const last = steps.value.findLastIndex(({ key }) => props.message[`${key}_at`]);
  return steps.value.slice(0, last + 1);
});
const isWaiting = computed(() => props.message.status === "queued");
const isFailed = computed(() => ["bounced", "complained", "failed"].includes(props.message.status));
const failedStep = computed(() =>
  Math.min(Math.max(reached.value.length, 1), steps.value.length - 1),
);
const label = computed(() => {
  const { status } = props.message;
  return capitalize(status === "delivered" ? reached.value.at(-1)!.key : status);
});
const labelColor = computed(() => {
  if (isFailed.value) {
    return "text-bad";
  }

  return isWaiting.value ? "text-muted-foreground" : "";
});

const isFilled = (index: number) =>
  index < reached.value.length || (isFailed.value && index <= failedStep.value);
</script>

<template>
  <span class="flex items-center gap-3">
    <span class="flex gap-0.5 max-sm:hidden" :class="aligned ? 'w-15.5' : ''" aria-hidden="true">
      <span
        v-for="(step, index) in steps"
        :key="step.key"
        class="relative h-1.5 w-3.5 overflow-hidden bg-track first:rounded-l-full last:rounded-r-full"
      >
        <span
          class="absolute inset-0 origin-left transition-transform duration-500 ease-out"
          :class="[
            isFailed && index === failedStep ? 'bg-bad' : step.color,
            isFilled(index) ? '' : 'scale-x-0',
          ]"
        />
        <span
          v-if="isWaiting && index === 0"
          class="absolute inset-0 bg-muted-foreground/60 animate-pulse"
        />
      </span>
    </span>
    <span :class="labelColor">{{ label }}</span>
  </span>
</template>
