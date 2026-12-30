<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { useEventListener, useThrottleFn } from "@vueuse/core";
import { computed, nextTick, useTemplateRef, watch } from "vue";
import { onBeforeRouteLeave, useRoute, useRouter } from "vue-router";
import CodeText from "@/components/reference/code-text.vue";
import ListState from "@/components/list-state.vue";
import OptionSelect from "@/components/option-select.vue";
import PageHeader from "@/components/page-header.vue";
import ApiEndpoint from "@/components/reference/api-endpoint.vue";
import ApiIntroduction from "@/components/reference/api-introduction.vue";
import type { Spec } from "@/lib/openapi";
import { readSections } from "@/lib/openapi";

const introduction = {
  slug: "",
  title: "Introduction",
  description: "",
  links: [
    { id: "requests", title: "Requests" },
    { id: "authentication", title: "Authentication" },
    { id: "errors", title: "Errors" },
    { id: "lists", title: "Lists" },
    { id: "retries", title: "Retries" },
  ],
};

const route = useRoute();
const router = useRouter();
const { data, error, isPending, refetch } = useQuery({
  queryKey: ["openapi"],
  queryFn: async () => {
    const response = await fetch("/openapi.json");
    if (!response.ok) {
      throw new Error("The reference could not be loaded");
    }

    return readSections((await response.json()) as Spec);
  },
  staleTime: Infinity,
});
const contents = computed(() => [
  introduction,
  ...(data.value ?? []).map((section) => ({ ...section, links: section.endpoints })),
]);

const slug = computed(() => String(route.params.section ?? ""));
const options = computed(() =>
  Object.fromEntries(contents.value.map(({ slug, title }) => [anchorOf(slug), title])),
);
const picked = computed({
  get: () => anchorOf(slug.value),
  set: (anchor) => void router.push(addressOf(anchor === "introduction" ? "" : anchor)),
});

function anchorOf(slug: string) {
  return slug || "introduction";
}

function addressOf(slug: string) {
  return slug ? `/reference/${slug}` : "/reference";
}

const nav = useTemplateRef<HTMLElement>("nav");
let followedPath = "";
let settledScroll = -1;
let isLeaving = false;

function show(anchor: string) {
  document.getElementById(anchor)?.scrollIntoView();
  settledScroll = window.scrollY;
}

function isPassed(anchor: string) {
  const top = document.getElementById(anchor)?.getBoundingClientRect().top;
  return top !== undefined && top < 160;
}

function currentAddress() {
  if (window.scrollY <= 0) {
    return "/reference";
  }

  const anchors = contents.value.flatMap(({ slug, links }) => [
    { id: anchorOf(slug), to: addressOf(slug) },
    ...links.map(({ id }) => ({ id, to: `${addressOf(slug)}#${id}` })),
  ]);
  return anchors.findLast(({ id }) => isPassed(id))?.to ?? "/reference";
}

function followScroll() {
  if (isLeaving || window.scrollY === settledScroll) {
    return;
  }

  settledScroll = -1;
  followedPath = router.resolve(currentAddress()).fullPath;
  if (followedPath !== route.fullPath) {
    void router.replace(followedPath);
  }
}

useEventListener("scroll", useThrottleFn(followScroll, 150, true), { passive: true });
onBeforeRouteLeave(() => {
  isLeaving = true;
});
watch(
  [() => route.fullPath, data],
  async ([path], [, loaded]) => {
    await nextTick();
    nav.value?.querySelector("[aria-current=location]")?.scrollIntoView({ block: "nearest" });
    if (path !== followedPath || !loaded) {
      show(route.hash.slice(1) || picked.value);
    }
  },
  { immediate: true },
);
</script>

<template>
  <PageHeader title="API reference" />
  <div
    class="sticky top-13 z-10 -mx-4 mb-5 bg-canvas px-4 py-2 md:top-0 md:-mx-8 md:px-8 lg:hidden"
  >
    <OptionSelect v-model="picked" label="Section" :options="options" class="w-full" />
  </div>
  <div class="lg:grid lg:grid-cols-[176px_minmax(0,1fr)] lg:gap-10">
    <nav
      ref="nav"
      class="sticky top-6 -m-1 hidden max-h-[calc(100dvh-3rem)] content-start gap-px self-start overflow-y-auto p-1 lg:grid"
      aria-label="API reference"
    >
      <template v-for="section in contents" :key="section.slug">
        <RouterLink
          :to="addressOf(section.slug)"
          :aria-current="section.slug === slug ? 'page' : undefined"
          class="rounded-md py-1.5 text-muted-foreground outline-none transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring aria-[current=page]:font-medium aria-[current=page]:text-foreground"
          @click="show(anchorOf(section.slug))"
          >{{ section.title }}</RouterLink
        >
        <div v-if="section.slug === slug" class="mb-2 grid border-l">
          <RouterLink
            v-for="link in section.links"
            :key="link.id"
            :to="{ hash: `#${link.id}` }"
            :aria-current="route.hash === `#${link.id}` ? 'location' : undefined"
            class="-ml-px border-l border-transparent py-1 pl-3 text-[13px] text-muted-foreground outline-none transition-colors hover:text-foreground focus-visible:text-foreground aria-[current=location]:border-foreground aria-[current=location]:text-foreground"
            @click="show(link.id)"
            >{{ link.title }}</RouterLink
          >
        </div>
      </template>
    </nav>
    <div class="min-w-0">
      <h2 id="introduction" class="mb-6 scroll-mt-60 text-xl font-semibold">Introduction</h2>
      <ApiIntroduction />
      <template v-for="section in data" :key="section.slug">
        <div
          :id="section.slug"
          class="mt-6 mb-8 grid scroll-mt-28 gap-2 border-t pt-12 md:scroll-mt-14 lg:scroll-mt-0"
        >
          <h2 class="text-xl font-semibold">{{ section.title }}</h2>
          <p class="max-w-160"><CodeText :text="section.description" /></p>
        </div>
        <div>
          <ApiEndpoint
            v-for="endpoint in section.endpoints"
            :key="endpoint.id"
            :endpoint="endpoint"
          />
        </div>
      </template>
      <ListState
        v-if="!data"
        :pending="isPending"
        :error="error"
        :empty="false"
        text=""
        @retry="refetch()"
      />
    </div>
  </div>
</template>
