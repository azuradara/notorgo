<script setup lang="ts">
import PageHeader from "@/components/page-header.vue";
import { tabs } from "@/lib/nav";
</script>

<template>
  <PageHeader title="Settings" />
  <div class="grid grid-cols-1 gap-6 lg:grid-cols-[10rem_minmax(0,1fr)] lg:gap-10">
    <nav
      class="flex content-start gap-5 overflow-x-auto border-b pb-3 lg:grid lg:border-0 lg:pb-0"
      aria-label="Settings"
    >
      <div v-for="g in tabs" :key="g.title" class="flex gap-px lg:grid">
        <h2 class="mb-1 hidden px-2 text-xs text-muted-foreground lg:block">{{ g.title }}</h2>
        <RouterLink
          v-for="t in g.links"
          :key="t.to"
          :to="t.to"
          class="flex h-8 items-center rounded-md px-2 whitespace-nowrap text-foreground/75 outline-none transition-colors hover:bg-foreground/4 hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset aria-[current=page]:bg-foreground/7 aria-[current=page]:font-medium aria-[current=page]:text-foreground"
          >{{ t.label }}</RouterLink
        >
      </div>
    </nav>
    <div class="min-w-0"><RouterView /></div>
  </div>
</template>
