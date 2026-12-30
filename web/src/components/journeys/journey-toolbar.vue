<script setup lang="ts">
import { computed } from "vue";
import { Button } from "@/components/ui/button";
import type { JourneyForm } from "@/lib/journey-form";
import { kinds } from "@/lib/journey-form";
import { arrange } from "@/lib/journey-layout";
import type { Placing } from "@/lib/journey-steps";
import { fits } from "@/lib/journey-steps";
import { titleOf } from "@/lib/journey-text";

const props = defineProps<{ form: JourneyForm }>();
const placing = defineModel<Placing | null>("placing", { required: true });
defineEmits<{ copy: []; move: []; remove: [] }>();

const hint = computed(() => {
  const item = placing.value;
  if (!item) {
    return "";
  }

  const title = item.type === "new" ? kinds[item.kind] : titleOf(item.step);
  const hasPlace = arrange(props.form, false).items.some(
    ({ type, id }) => type === "slot" && fits(props.form, id, item),
  );
  if (hasPlace) {
    return `Choose a place for ${title}`;
  }

  const kind = item.type === "new" ? item.kind : item.step.kind;
  return kind === "exit"
    ? "An exit can only be placed at the end of a path"
    : `There is no place for ${title}`;
});
</script>

<template>
  <div
    class="absolute bottom-4 inset-x-0 mx-auto w-fit max-w-[calc(100%-2rem)] flex items-center gap-1 rounded-md border bg-background p-1 shadow-sm"
  >
    <template v-if="placing">
      <span class="px-2 text-sm">{{ hint }}</span>
      <Button variant="ghost" size="sm" @click="placing = null">Cancel</Button>
    </template>
    <template v-else>
      <Button variant="ghost" size="sm" @click="$emit('copy')"
        ><span class="i-lucide-copy size-4" aria-hidden="true" />Copy</Button
      >
      <Button variant="ghost" size="sm" @click="$emit('move')"
        ><span class="i-lucide-move size-4" aria-hidden="true" />Move</Button
      >
      <Button variant="ghost" size="sm" @click="$emit('remove')"
        ><span class="i-lucide-trash-2 size-4" aria-hidden="true" />Delete</Button
      >
    </template>
  </div>
</template>
