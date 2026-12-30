<script setup lang="ts">
import { useElementSize } from "@vueuse/core";
import { computed, useTemplateRef } from "vue";

const props = defineProps<{ html: string; title?: string }>();
const frame = useTemplateRef<HTMLElement>("frame");
const { width, height } = useElementSize(frame);
const emailWidth = 700;
const scale = computed(() => Math.min(1, width.value / emailWidth));

const source = computed(() => {
  const doc = new DOMParser().parseFromString(props.html, "text/html");
  for (const map of doc.querySelectorAll("map")) {
    map.remove();
  }

  for (const link of doc.links) {
    link.inert = true;
  }

  const doctype = doc.doctype ? new XMLSerializer().serializeToString(doc.doctype) : "";
  return doctype + doc.documentElement.outerHTML;
});
</script>

<template>
  <span
    ref="frame"
    class="block overflow-hidden bg-white"
    :class="title ? '' : 'pointer-events-none'"
    :aria-hidden="!title"
  >
    <iframe
      v-if="width"
      :srcdoc="source"
      sandbox=""
      referrerpolicy="no-referrer"
      loading="lazy"
      :title="title"
      :tabindex="title ? 0 : -1"
      class="origin-top-left border-0 max-w-none"
      :style="{
        width: `${width / scale}px`,
        height: `${height / scale}px`,
        transform: `scale(${scale})`,
      }"
    />
  </span>
</template>
