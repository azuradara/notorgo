<script setup lang="ts">
import { computed, ref } from "vue";
import JourneyIcon from "@/components/journeys/journey-icon.vue";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import type { JourneyForm, StepForm } from "@/lib/journey-form";
import { kindGroups, kinds } from "@/lib/journey-form";
import type { Placing } from "@/lib/journey-steps";
import { fits } from "@/lib/journey-steps";
import { titleOf } from "@/lib/journey-text";

const props = defineProps<{
  id: string;
  form: JourneyForm;
  placing: Placing | null;
  copied: StepForm | null;
  editable: boolean;
}>();
const emit = defineEmits<{ place: [item: Placing] }>();

const isOver = ref(false);
const canPlace = computed(() => !!props.placing && fits(props.form, props.id, props.placing));

function drop() {
  isOver.value = false;
  emit("place", props.placing!);
}
</script>

<template>
  <button
    v-if="canPlace"
    type="button"
    class="pointer-events-auto nopan grid place-items-center w-full h-8 my-2 rounded-md border border-dashed bg-background text-muted-foreground outline-none hover:border-foreground hover:text-foreground focus-visible:border-foreground focus-visible:text-foreground"
    :class="{ 'border-foreground bg-accent text-foreground': isOver }"
    aria-label="Place here"
    @click.stop="drop()"
    @dragover.prevent="isOver = true"
    @dragleave="isOver = false"
    @drop.prevent="drop()"
  >
    <span class="i-lucide-plus size-4 pointer-events-none" aria-hidden="true" />
  </button>
  <span v-else-if="editable && !placing" class="grid place-items-center size-full">
    <DropdownMenu>
      <DropdownMenuTrigger as-child>
        <button
          type="button"
          class="pointer-events-auto nopan grid place-items-center size-5 rounded-full border bg-background text-muted-foreground outline-none hover:border-ring hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring data-[state=open]:border-foreground data-[state=open]:text-foreground"
          aria-label="Add a step here"
        >
          <span class="i-lucide-plus size-3" aria-hidden="true" />
        </button>
      </DropdownMenuTrigger>
      <DropdownMenuContent>
        <DropdownMenuGroup v-for="(list, group) in kindGroups" :key="group">
          <DropdownMenuLabel class="text-muted-foreground font-normal text-xs">{{
            group
          }}</DropdownMenuLabel>
          <template v-for="kind in list" :key="kind">
            <DropdownMenuItem
              v-if="fits(form, id, { type: 'new', kind })"
              @select="emit('place', { type: 'new', kind })"
            >
              <JourneyIcon :kind="kind" />
              {{ kinds[kind] }}
            </DropdownMenuItem>
          </template>
        </DropdownMenuGroup>
        <template v-if="copied && fits(form, id, { type: 'copy', step: copied })">
          <DropdownMenuSeparator />
          <DropdownMenuItem @select="emit('place', { type: 'copy', step: copied })"
            >Paste {{ titleOf(copied) }}</DropdownMenuItem
          >
        </template>
      </DropdownMenuContent>
    </DropdownMenu>
  </span>
</template>
