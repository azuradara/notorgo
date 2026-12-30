<script setup lang="ts">
import type { Link } from "@/lib/nav";

defineProps<{ link: Link }>();
</script>

<template>
  <RouterLink v-slot="{ href, navigate, isActive, isExactActive }" :to="link.to" custom>
    <a
      :href="href"
      :aria-current="(link.to === '/' ? isExactActive : isActive) ? 'page' : undefined"
      class="group flex h-8 items-center gap-2.5 rounded-md px-2 text-foreground/75 outline-none transition-colors hover:bg-foreground/4 hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset aria-[current=page]:bg-foreground/7 aria-[current=page]:font-medium aria-[current=page]:text-foreground"
      @click="navigate"
    >
      <span
        :class="link.icon"
        class="size-4 text-muted-foreground group-aria-[current=page]:text-foreground"
        aria-hidden="true"
      />
      {{ link.label }}
      <slot />
    </a>
  </RouterLink>
</template>
