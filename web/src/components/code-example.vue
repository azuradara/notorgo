<script setup lang="ts">
import type { File } from "@pierre/diffs";
import { useClipboard, useIntersectionObserver } from "@vueuse/core";
import { onBeforeUnmount, ref, useTemplateRef } from "vue";
import { Button } from "@/components/ui/button";
import { highlight } from "@/lib/highlight";

const props = withDefaults(
  defineProps<{ code: string; title?: string; lang?: "bash" | "json" }>(),
  { title: "Request", lang: "bash" },
);
const frame = useTemplateRef<HTMLElement>("frame");
const host = useTemplateRef<HTMLDivElement>("host");
const ready = ref(false);
let view: File | undefined;

const { copy, copied } = useClipboard({ legacy: true });
const { stop } = useIntersectionObserver(
  frame,
  ([entry]) => {
    if (entry?.isIntersecting) {
      stop();
      void render();
    }
  },
  { rootMargin: "800px" },
);

async function render() {
  const diffs = await import("@pierre/diffs");
  if (!host.value) {
    return;
  }

  view = new diffs.File({
    ...highlight,
    overflow: "scroll",
    disableLineNumbers: true,
    onPostRender: () => (ready.value = true),
  });
  view.render({
    file: { name: props.title, contents: props.code, lang: props.lang },
    containerWrapper: host.value,
  });
}

onBeforeUnmount(() => view?.cleanUp());
</script>

<template>
  <figure
    ref="frame"
    class="w-full min-w-0 overflow-clip rounded-lg border bg-background text-left"
  >
    <figcaption class="flex h-9 items-center border-b pl-3 pr-1 text-[13px] text-muted-foreground">
      {{ title }}
      <Button
        variant="ghost"
        size="icon"
        class="ml-auto size-7"
        :aria-label="copied ? 'Copied' : 'Copy'"
        @click="copy(code)"
        ><span
          :class="copied ? 'i-lucide-check' : 'i-lucide-copy'"
          class="size-3.5"
          aria-hidden="true"
      /></Button>
    </figcaption>
    <div class="max-h-96 overflow-auto">
      <pre v-if="!ready" class="px-3 py-2 font-mono text-xs/5">{{ code }}</pre>
      <div v-show="ready" ref="host" class="code px-1" />
    </div>
  </figure>
</template>

<style scoped>
.code {
  --diffs-font-size: 12px;
  --diffs-line-height: 20px;
}
</style>
