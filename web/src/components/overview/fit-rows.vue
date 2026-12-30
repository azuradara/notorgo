<script setup lang="ts">
import { useElementSize } from "@vueuse/core";
import { computed, useTemplateRef } from "vue";

const headerHeight = 35;
const rowHeight = 40;

const props = defineProps<{ count: number }>();
const box = useTemplateRef<HTMLElement>("box");
const { height } = useElementSize(box);
const least = computed(() => Math.min(7, props.count));
const rows = computed(() =>
  Math.max(least.value, Math.floor((height.value - headerHeight) / rowHeight)),
);
</script>

<template>
  <div
    ref="box"
    class="relative h-full"
    :style="{ minHeight: `${headerHeight + least * rowHeight}px` }"
  >
    <div class="absolute inset-0"><slot :rows="rows" /></div>
  </div>
</template>
