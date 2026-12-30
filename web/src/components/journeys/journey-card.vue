<script setup lang="ts">
import { computed } from "vue";
import HandleText from "@/components/handle-text.vue";
import JourneyIcon from "@/components/journeys/journey-icon.vue";
import ReachBar from "@/components/reach-bar.vue";
import TemplateFrame from "@/components/templates/template-frame.vue";
import { useTemplate } from "@/composables/use-template";
import type { StepCounts } from "@/lib/api";
import { isTracked } from "@/lib/channels";
import { formatNumber, formatRate } from "@/lib/format";
import type { StepForm } from "@/lib/journey-form";
import { stepChannels } from "@/lib/journey-form";
import { summary, titleOf } from "@/lib/journey-text";

const props = defineProps<{ step: StepForm; problem: string; counts?: StepCounts }>();
const { data: email } = useTemplate(() =>
  props.step.kind === "send" ? props.step.message.template : "",
);
const channel = computed(() => stepChannels[props.step.kind]);
const text = computed(() => props.problem || email.value?.subject || summary(props.step));
const stats = computed(() => {
  const { entered = 0, waiting, messages } = props.counts ?? {};
  const parts = [
    messages ? `${formatNumber(messages.sent)} sent` : `${formatNumber(entered)} entered`,
  ];
  if (messages && channel.value && isTracked(channel.value)) {
    const opened = formatRate(messages.opened, messages.delivered) || formatNumber(messages.opened);
    parts.push(`${opened} opened`);
  }

  if (waiting) {
    parts.push(`${formatNumber(waiting)} waiting`);
  }

  return parts.join(", ");
});
</script>

<template>
  <span class="flex items-start gap-3 min-w-0">
    <TemplateFrame
      v-if="step.kind === 'send' && email"
      :html="email.html"
      class="h-14 w-11 shrink-0 rounded-sm border"
    />
    <span class="grid gap-0.5 min-w-0 flex-1">
      <span class="flex items-center gap-2 min-w-0">
        <JourneyIcon :kind="step.kind" />
        <span class="font-medium truncate">{{ titleOf(step) }}</span>
      </span>
      <span class="truncate" :class="problem ? 'text-bad' : 'text-muted-foreground'"
        ><HandleText :text="text"
      /></span>
      <span v-if="counts" class="truncate text-muted-foreground tabular-nums" :title="stats"
        ><span v-if="counts.errors" class="text-bad"
          >{{ formatNumber(counts.errors) }} failed, </span
        >{{ stats }}</span
      >
      <ReachBar
        v-if="counts && channel && isTracked(channel)"
        :channel="channel"
        :total="counts.messages?.sent ?? 0"
        :stats="counts.messages"
        slim
        class="mt-1"
      />
    </span>
    <span v-if="step.only.rows.length" class="text-sm text-muted-foreground shrink-0">Only if</span>
  </span>
</template>
