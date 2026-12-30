<script setup lang="ts">
import type {
  MediaAsset,
  MediaProvider,
  TemplateContent,
  TemplaticalEditor,
} from "@templatical/editor";
import { init } from "@templatical/editor";
import type { MergeTag } from "@templatical/types";
import { hashKey } from "@tanstack/vue-query";
import { markRaw, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import type { Image, Page } from "@/lib/api";
import { api, ApiError, query, upload } from "@/lib/api";
import { localize } from "@/lib/design";
import { fieldTags } from "@/lib/field";

const props = defineProps<{
  locale: string;
  fields: string[];
  pick: (tag?: string) => Promise<MergeTag | null>;
}>();
const design = defineModel<TemplateContent>({ required: true });
const host = useTemplateRef<HTMLDivElement>("host");
const error = ref("");
let editor: TemplaticalEditor | undefined;
let closed = false;

const colors = {
  bg: "oklch(var(--background))",
  bgElevated: "oklch(var(--background))",
  bgHover: "oklch(var(--accent))",
  bgActive: "oklch(var(--border))",
  border: "oklch(var(--border))",
  borderLight: "oklch(var(--border))",
  text: "oklch(var(--foreground))",
  textMuted: "oklch(var(--muted-foreground))",
  textDim: "oklch(var(--ring))",
  canvasBg: "oklch(var(--canvas))",
  primary: "oklch(var(--primary))",
  primaryHover: "oklch(var(--primary) / 80%)",
  primaryLight: "oklch(var(--accent))",
  secondary: "oklch(var(--muted-foreground))",
  secondaryHover: "oklch(var(--foreground))",
  secondaryLight: "oklch(var(--accent))",
};

const toAsset = (image: Image): MediaAsset => ({
  id: image.id,
  url: image.url,
  filename: image.filename,
  mimeType: image.content_type,
  size: image.size,
  createdAt: image.created_at,
});

const listImages = (search?: string, after?: string) =>
  api<Page<Image>>("GET", `/images?${query({ search, after })}`);

const media: MediaProvider = {
  list: async ({ search, cursor } = {}) => {
    const page = await listImages(search, cursor);
    return {
      items: page.data.map(toAsset),
      nextCursor: page.has_more ? page.data.at(-1)?.id : undefined,
    };
  },
  create: async ({ file }) => toAsset(await upload(file)),
  update: false,
  delete: false,
  folders: false,
  replace: false,
  importFromUrl: false,
  checkUsage: false,
  frequentlyUsed: false,
  storage: false,
  maxFileSize: 5 * 1024 * 1024,
  mimeTypes: { images: ["image/png", "image/jpeg", "image/gif", "image/webp"] },
};

async function hasBucket() {
  try {
    await listImages();
    return true;
  } catch (e) {
    if (e instanceof ApiError && e.status === 501) {
      return false;
    }

    throw e;
  }
}

async function requestTag(current?: string) {
  const tag = await props.pick(current);
  if (tag) {
    editor!.setMergeTags([...fieldTags(props.fields, editor!.getContent()), tag]);
  }

  return tag;
}

function addDarkOutlines() {
  const outlines = new CSSStyleSheet();
  outlines.replaceSync(
    ".tpl[data-tpl-theme=dark] .tpl-block { --tpl-primary: oklch(var(--ring)) }",
  );
  host.value!.shadowRoot!.adoptedStyleSheets.push(outlines);
}

async function start() {
  const uploads = await hasBucket();
  if (closed) {
    return;
  }

  editor = await init({
    container: host.value!,
    content: localize(design.value, props.locale),
    onChange: (content) => {
      design.value = markRaw(content);
    },
    changeDebounce: 300,
    mergeTags: {
      tags: fieldTags(props.fields, design.value),
      onRequest: (context) => requestTag(context?.current?.value),
    },
    ...(uploads && { media }),
    templateSettings: {
      fields: [
        "width",
        "backgroundColor",
        "textColor",
        "linkColor",
        "linkUnderline",
        "fontFamily",
        "preheaderText",
      ],
    },
    theme: { ...colors, dark: colors },
    branding: false,
  });
  if (closed) {
    editor.unmount();
    return;
  }

  addDarkOutlines();
}

function flush() {
  if (editor) {
    design.value = markRaw(editor.getContent());
  }
}

defineExpose({ flush });

onMounted(async () => {
  try {
    await start();
  } catch (e) {
    error.value = (e as Error).message;
  }
});
onBeforeUnmount(() => {
  closed = true;
  editor?.unmount();
});
watch(design, (value) => {
  if (editor && hashKey([value]) !== hashKey([editor.getContent()])) {
    editor.setMergeTags(fieldTags(props.fields, value));
    editor.setContent(localize(value, props.locale));
  }
});
watch(
  () => props.locale,
  (locale) => editor?.setContent(localize(editor.getContent(), locale)),
);
</script>

<template>
  <p v-if="error" role="alert" class="text-bad break-words">{{ error }}</p>
  <div v-show="!error" ref="host" class="min-h-0 min-w-0 overflow-hidden" />
</template>
