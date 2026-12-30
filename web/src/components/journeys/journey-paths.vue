<script setup lang="ts">
import { computed, nextTick, useTemplateRef, watch } from "vue";
import ConfirmButton from "@/components/confirm-button.vue";
import SegmentGroup from "@/components/segments/segment-group.vue";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import type { PathForm, StepForm } from "@/lib/journey-form";
import { elsePath, newPath } from "@/lib/journey-form";
import { allSteps } from "@/lib/journey-steps";
import { pathLetter } from "@/lib/journey-text";
import type { JourneyScope } from "@/lib/segment";

const props = defineProps<{ scope: JourneyScope; selected: string }>();
const step = defineModel<StepForm>({ required: true });
const list = useTemplateRef<HTMLElement>("list");
const paths = computed(() => step.value.paths.filter((path) => path.id !== elsePath));
const isSplit = computed(() => step.value.kind === "split");

function add() {
  step.value.paths.splice(paths.value.length, 0, newPath());
}

function remove(path: PathForm) {
  step.value.paths.splice(step.value.paths.indexOf(path), 1);
}

function moveUp(path: PathForm) {
  const index = step.value.paths.indexOf(path);
  step.value.paths.splice(index, 1);
  step.value.paths.splice(index - 1, 0, path);
}

function deleteText(path: PathForm) {
  const count = allSteps(path.steps).length;
  return count === 1
    ? "The step in it is deleted too."
    : `The ${count} steps in it are deleted too.`;
}

watch(
  () => props.selected,
  async (id) => {
    await nextTick();
    list.value?.querySelector(`[data-path="${id}"]`)?.scrollIntoView({ block: "nearest" });
  },
  { immediate: true },
);
</script>

<template>
  <div ref="list" class="grid gap-6">
    <section
      v-for="(path, i) in paths"
      :key="path.id"
      :data-path="`${step.id}/${path.id}`"
      class="grid gap-3 border-t pt-4"
    >
      <div class="flex items-center gap-2">
        <h3 class="font-medium mr-auto">Path {{ isSplit ? pathLetter(i) : i + 1 }}</h3>
        <Button v-if="i && !isSplit" type="button" variant="ghost" size="sm" @click="moveUp(path)"
          >Move up</Button
        >
        <template v-if="paths.length > 1">
          <ConfirmButton
            v-if="path.steps.length"
            label="Delete path"
            title="Delete this path?"
            :text="deleteText(path)"
            @confirm="remove(path)"
          />
          <Button v-else type="button" variant="outline" size="sm" @click="remove(path)"
            >Delete path</Button
          >
        </template>
      </div>
      <div class="flex items-center gap-2">
        <Input v-model="path.name" placeholder="Name" aria-label="Path name" maxlength="100" />
        <label v-if="isSplit" class="flex items-center gap-2"
          ><Input
            v-model="path.percent"
            type="number"
            min="0"
            max="100"
            aria-label="Percent"
            class="w-20"
          />%</label
        >
      </div>
      <SegmentGroup v-if="!isSplit" v-model="path.conditions" :scope="scope" />
    </section>
    <Button
      v-if="paths.length < 20"
      type="button"
      variant="outline"
      size="sm"
      class="justify-self-start"
      @click="add()"
      >Add path</Button
    >
  </div>
</template>
