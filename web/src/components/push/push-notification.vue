<script setup lang="ts">
import { useResizeObserver } from "@vueuse/core";
import { computed, ref, useTemplateRef, watch } from "vue";
import { useOrganization } from "@/composables/use-organization";
import type { Platform, PushContent } from "@/lib/api";
import { icon } from "@/lib/brand-icon";

const props = defineProps<{ content: PushContent; device: Platform }>();
const organization = useOrganization();
const isIos = computed(() => props.device === "ios");
const expanded = ref(false);
const isCut = ref(false);
const title = useTemplateRef("title");
const body = useTemplateRef("body");

const clampClass = computed(() => {
  if (expanded.value) {
    return "";
  }

  return isIos.value ? "line-clamp-4" : "line-clamp-2";
});

function measure() {
  isCut.value = [title.value, body.value].some(
    (el) => !!el && (el.scrollWidth > el.clientWidth || el.scrollHeight > el.clientHeight),
  );
}

useResizeObserver([title, body], measure);
watch(() => props.content, measure, { flush: "post" });
</script>

<template>
  <button
    type="button"
    dir="auto"
    :disabled="isIos && !expanded && !isCut && !content.image"
    :aria-expanded="expanded"
    class="flex w-full min-w-0 text-start text-white shadow-md ring-1 ring-white/12 ring-inset outline-none focus-visible:ring-3 focus-visible:ring-ring"
    :class="[
      isIos
        ? 'gap-3 rounded-[26px] bg-[#39403c] px-3.5 py-3 [font-family:-apple-system,BlinkMacSystemFont,Almarai,sans-serif]'
        : 'gap-4 bg-[#2d2b2a] py-3 ps-4 pe-3.5 [font-family:Roboto,system-ui,sans-serif]',
      expanded ? 'items-start' : 'items-center',
      !isIos && (expanded ? 'rounded-[30px]' : 'rounded-[38px]'),
    ]"
    @click="expanded = !expanded"
  >
    <img
      :src="organization?.logo_url || icon"
      alt=""
      class="shrink-0 object-contain"
      :class="[
        isIos ? 'size-9.5 rounded-[9px]' : 'size-11 rounded-[13px]',
        organization?.logo_url && 'bg-white',
      ]"
    />
    <span class="block min-w-0 flex-1">
      <span
        v-if="!isIos && expanded"
        dir="auto"
        class="block truncate text-start text-xs text-white/60"
        >{{ organization?.name }}</span
      >
      <span class="flex items-baseline gap-2" :class="isIos && 'justify-between'">
        <span
          ref="title"
          class="min-w-0 text-[15px]/5 font-semibold"
          :class="expanded ? 'break-words' : 'truncate'"
          >{{ content.title }}</span
        >
        <span class="shrink-0 text-[13px] text-white/65">now</span>
      </span>
      <span
        ref="body"
        class="block text-[15px]/5 break-words whitespace-pre-line text-white/95"
        :class="clampClass"
        >{{ content.body }}</span
      >
      <img
        v-if="content.image && expanded"
        :src="content.image"
        alt=""
        class="mt-2.5 max-h-44 w-full rounded-2xl object-cover"
      />
    </span>
    <img
      v-if="content.image && !expanded"
      :src="content.image"
      alt=""
      class="shrink-0 object-cover"
      :class="isIos ? 'size-9.5 rounded-lg' : 'size-12 rounded'"
    />
    <span
      v-if="!isIos"
      class="i-lucide-chevron-down size-5 shrink-0 text-white/70 transition-transform"
      :class="expanded && 'rotate-180'"
      aria-hidden="true"
    />
  </button>
</template>
