<script setup lang="ts">
import TemplateFrame from "@/components/templates/template-frame.vue";
import TimeAgo from "@/components/time-ago.vue";
import { useTemplate } from "@/composables/use-template";
import type { TemplateSummary } from "@/lib/api";

const props = defineProps<{ template: TemplateSummary }>();
const { data } = useTemplate(() => props.template.name);
</script>

<template>
  <RouterLink
    :to="`/templates/email/${template.name}`"
    class="group grid min-w-0 gap-3 outline-none"
  >
    <span
      class="block h-56 overflow-hidden rounded-lg border bg-canvas transition-[border-color,transform] duration-200 ease-out group-hover:border-foreground/30 group-focus-visible:border-ring group-active:scale-99"
    >
      <TemplateFrame v-if="data" :html="data.html" class="h-full" />
    </span>
    <span class="grid min-w-0 gap-0.5">
      <span class="flex items-baseline gap-3">
        <span class="font-mono truncate font-medium">{{ template.name }}</span>
        <TimeAgo :at="template.updated_at" class="ml-auto text-[13px]" />
      </span>
      <span class="truncate text-[13px] text-muted-foreground" dir="auto">{{
        data?.subject ?? "&nbsp;"
      }}</span>
      <span class="truncate text-[13px] text-muted-foreground"
        >{{ template.built ? "Drag and drop" : "HTML" }}, {{ template.locales.join(", ") }}</span
      >
    </span>
  </RouterLink>
</template>
