<script setup lang="ts">
import { formatDateTime } from "@/lib/format";

interface TimelineItem {
  key: string;
  title: string;
  note?: string;
  detail?: string;
  at: string;
  color?: string;
  to?: string;
}

defineProps<{ items: TimelineItem[] }>();
</script>

<template>
  <TransitionGroup tag="ol" name="row">
    <li
      v-for="item in items"
      :key="item.key"
      class="group relative grid grid-cols-[minmax(0,1fr)_auto] gap-x-4 pb-4 pl-6 last:pb-0"
    >
      <span
        class="absolute left-[3.5px] top-3 bottom-[-0.5rem] w-px bg-border group-last:hidden"
        aria-hidden="true"
      />
      <span
        class="absolute left-0 top-1.5 size-2 rounded-full"
        :class="item.color ?? 'bg-muted-foreground/50'"
        aria-hidden="true"
      />
      <span class="min-w-0 break-words">
        <RouterLink v-if="item.to" :to="item.to" class="text-link">{{ item.title }}</RouterLink>
        <template v-else>{{ item.title }}</template>
        <span v-if="item.note" class="ml-1.5 text-muted-foreground">{{ item.note }}</span>
      </span>
      <time class="tabular-nums text-[13px] text-muted-foreground" :datetime="item.at">{{
        formatDateTime(item.at)
      }}</time>
      <span v-if="item.detail" class="col-span-2 break-words text-[13px] text-muted-foreground">{{
        item.detail
      }}</span>
    </li>
  </TransitionGroup>
</template>
