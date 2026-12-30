<script setup lang="ts">
import { computed } from "vue";
import type { VersionForm } from "@/lib/whatsapp";
import { fillText, formatParts, headerKey } from "@/lib/whatsapp";

const props = defineProps<{ version: VersionForm }>();
const header = computed(() => props.version.header);
const title = computed(() =>
  fillText(header.value.text, (name) => props.version.examples[headerKey(name)]),
);
const parts = computed(() =>
  formatParts(fillText(props.version.body, (name) => props.version.examples[name])),
);

const icons = {
  url: "i-lucide-external-link",
  phone: "i-lucide-phone",
  reply: "i-lucide-reply",
  form: "i-lucide-clipboard-list",
};
</script>

<template>
  <div class="overflow-y-auto bg-canvas p-6">
    <article
      aria-label="Preview"
      class="mx-auto max-w-80 overflow-hidden rounded-lg border bg-background text-[14px]/5"
    >
      <div class="grid grid-cols-1 gap-1.5 p-2">
        <template v-if="header.type !== 'none' && header.type !== 'text'">
          <img
            v-if="header.type === 'image' && header.url"
            :src="header.url"
            alt="Header example"
            class="w-full rounded-md"
          />
          <video
            v-else-if="header.type === 'video' && header.url"
            :src="header.url"
            controls
            class="w-full rounded-md"
          />
          <span
            v-else
            class="grid h-32 place-items-center rounded-md bg-muted text-muted-foreground"
          >
            <span
              class="size-6"
              :class="{
                'i-lucide-image': header.type === 'image',
                'i-lucide-video': header.type === 'video',
                'i-lucide-file-text': header.type === 'document',
              }"
              aria-hidden="true"
            />
          </span>
        </template>
        <h2
          v-if="header.type === 'text' && title"
          class="px-1 font-semibold break-words"
          dir="auto"
        >
          {{ title }}
        </h2>
        <p class="px-1 break-words whitespace-pre-wrap" dir="auto">
          <span v-for="(part, i) in parts" :key="i" :class="part.style">{{ part.text }}</span>
        </p>
        <p v-if="version.footer" class="px-1 text-[13px] text-muted-foreground" dir="auto">
          {{ version.footer }}
        </p>
      </div>
      <p
        v-for="(button, i) in version.buttons"
        :key="i"
        class="flex min-h-10 items-center justify-center gap-2 border-t px-3 font-medium text-whatsapp"
      >
        <span :class="icons[button.type]" class="size-4" aria-hidden="true" />
        <span class="truncate" dir="auto">{{ button.text }}</span>
      </p>
    </article>
  </div>
</template>
