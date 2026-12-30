<script setup lang="ts">
import { computed } from "vue";
import SegmentFilter from "@/components/segments/segment-filter.vue";
import { Button } from "@/components/ui/button";
import { useEvents } from "@/composables/use-names";
import type { FilterRow } from "@/lib/segment";
import { newFilter } from "@/lib/segment";

const props = defineProps<{ event: string }>();
const filters = defineModel<FilterRow[]>({ required: true });
const events = useEvents();
const fields = computed(() => events.value?.find((event) => event.name === props.event)?.fields);
</script>

<template>
  <div class="grid gap-2 justify-items-start">
    <div
      v-for="(_, index) in filters"
      :key="index"
      class="grid grid-cols-[minmax(0,1fr)_auto] items-start gap-2 w-full"
    >
      <div class="flex flex-wrap items-center gap-2">
        <span>where</span>
        <SegmentFilter v-model="filters[index]!" label="Event data" :options="fields" positive />
      </div>
      <Button
        type="button"
        variant="ghost"
        size="icon"
        aria-label="Remove event data"
        @click="filters.splice(index, 1)"
        ><span class="i-lucide-x size-4" aria-hidden="true"
      /></Button>
    </div>
    <Button type="button" variant="outline" size="sm" @click="filters.push(newFilter())"
      >Add event data</Button
    >
  </div>
</template>
