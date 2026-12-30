<script setup lang="ts">
import { computed, ref } from "vue";
import JourneyIcon from "@/components/journeys/journey-icon.vue";
import { Input } from "@/components/ui/input";
import type { Kind } from "@/lib/journey-form";
import { kindGroups, kinds } from "@/lib/journey-form";
import type { Placing } from "@/lib/journey-steps";

const placing = defineModel<Placing | null>("placing", { required: true });
const search = ref("");
const groups = computed(() => {
  const words = search.value.trim().toLowerCase();
  return Object.entries(kindGroups)
    .map(([name, list]) => ({
      name,
      found: list.filter((kind) => kinds[kind].toLowerCase().includes(words)),
    }))
    .filter(({ found }) => found.length);
});

function startCopy(e: DragEvent, kind: Kind) {
  e.dataTransfer!.effectAllowed = "copy";
  e.dataTransfer!.setData("text/plain", kinds[kind]);
  placing.value = { type: "new", kind };
}
</script>

<template>
  <div class="grid gap-5 content-start">
    <h2 class="font-medium">Add a step</h2>
    <Input v-model="search" type="search" placeholder="Search" aria-label="Search steps" />
    <section v-for="{ name, found } in groups" :key="name" class="grid gap-1">
      <h3 class="text-xs text-muted-foreground">{{ name }}</h3>
      <div class="-mx-2 grid">
        <button
          v-for="kind in found"
          :key="kind"
          type="button"
          draggable="true"
          class="flex h-9 items-center gap-2.5 rounded-md px-2 text-left outline-none transition-colors hover:bg-accent focus-visible:bg-accent aria-pressed:bg-accent aria-pressed:font-medium cursor-grab"
          :aria-pressed="placing?.type === 'new' && placing.kind === kind"
          @click="placing = { type: 'new', kind }"
          @dragstart="startCopy($event, kind)"
          @dragend="placing = null"
        >
          <JourneyIcon :kind="kind" />
          {{ kinds[kind] }}
        </button>
      </div>
    </section>
    <p v-if="!groups.length" class="text-muted-foreground">No steps found</p>
  </div>
</template>
