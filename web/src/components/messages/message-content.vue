<script setup lang="ts">
import { computed } from "vue";
import PushPreview from "@/components/push/push-preview.vue";
import SegmentedControl from "@/components/segmented-control.vue";
import TemplateFrame from "@/components/templates/template-frame.vue";
import type { MessageDetail, Platform } from "@/lib/api";
import { formatSize } from "@/lib/format";
import { platforms } from "@/lib/push";

const props = defineProps<{ message: MessageDetail }>();
const view = defineModel<string>("view", { required: true });

const isMissing = computed(() => props.message.html === null && props.message.text === null);
const hasBothFormats = computed(() => !!props.message.html && !!props.message.text);
const shown = computed(() => {
  if (hasBothFormats.value) {
    return view.value;
  }

  return props.message.html ? "html" : "text";
});
const platformsReached = computed(() => {
  const all = Object.keys(platforms) as Platform[];
  const reached = all.filter((platform) =>
    props.message.events.some((event) => event.detail.startsWith(platforms[platform].label)),
  );
  return reached.length ? reached : all;
});
</script>

<template>
  <section class="grid gap-3 min-w-0">
    <div class="flex items-center justify-between gap-4 min-h-8">
      <h3 class="font-semibold">Content</h3>
      <SegmentedControl
        v-if="hasBothFormats"
        v-model="view"
        label="Content format"
        :options="{ html: 'HTML', text: 'Text' }"
      />
    </div>
    <p v-if="isMissing" class="text-muted-foreground">
      {{
        message.broadcast_id
          ? "The content of a broadcast is not kept for each recipient."
          : "The content is deleted or was sent as private."
      }}
    </p>
    <PushPreview v-else-if="message.push" :content="message.push" :devices="platformsReached" />
    <TemplateFrame
      v-else-if="shown === 'html' && message.html"
      :html="message.html"
      title="Email content"
      class="h-130 w-full rounded-md border"
    />
    <pre
      v-else
      class="whitespace-pre-wrap break-words rounded-md border p-4 font-sans"
      dir="auto"
      >{{ message.text }}</pre>
    <ul v-if="message.attachments.length" class="grid gap-1">
      <li
        v-for="(attachment, index) in message.attachments"
        :key="index"
        class="flex items-center gap-2 rounded-md border px-3 py-2"
      >
        <span class="i-lucide-paperclip size-4 text-muted-foreground" aria-hidden="true" /><span
          class="truncate"
          >{{ attachment.filename }}</span
        >
        <span class="ml-auto whitespace-nowrap tabular-nums text-muted-foreground">{{
          formatSize(attachment.size)
        }}</span>
      </li>
    </ul>
  </section>
</template>
