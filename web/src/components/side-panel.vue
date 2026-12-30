<script setup lang="ts">
import { onClickOutside, onKeyStroke } from "@vueuse/core";
import { useTemplateRef } from "vue";
import { Button } from "@/components/ui/button";

const props = defineProps<{ open: boolean; label: string; previous?: string; next?: string }>();
const emit = defineEmits<{ close: []; go: [id: string] }>();
const panel = useTemplateRef<HTMLElement>("panel");

const interactive =
  "input, textarea, select, [role=dialog], [role=alertdialog], [role=menu], [role=listbox]";

function isShortcut(e: KeyboardEvent) {
  const isInteracting = e.target instanceof Element && e.target.closest(interactive);
  return props.open && !e.defaultPrevented && !e.metaKey && !e.ctrlKey && !isInteracting;
}

function step(e: KeyboardEvent, id?: string) {
  if (id && isShortcut(e)) {
    e.preventDefault();
    emit("go", id);
  }
}

onClickOutside(panel, () => emit("close"), {
  ignore: [
    `[data-opens="${props.label}"]`,
    "[role=dialog]",
    "[role=alertdialog]",
    "[role=menu]",
    "[data-slot$=overlay]",
    "[data-sonner-toaster]",
  ],
});
onKeyStroke("Escape", (e) => isShortcut(e) && emit("close"));
onKeyStroke(["ArrowUp", "k"], (e) => step(e, props.previous));
onKeyStroke(["ArrowDown", "j"], (e) => step(e, props.next));
</script>

<template>
  <Transition
    enter-active-class="transition-[transform,opacity] duration-250 ease-out"
    enter-from-class="translate-x-6 opacity-0"
    leave-active-class="transition-[transform,opacity] duration-150 ease-out"
    leave-to-class="translate-x-6 opacity-0"
  >
    <aside
      v-if="open"
      ref="panel"
      :aria-label="label"
      class="fixed inset-y-0 right-0 z-30 flex w-full flex-col border-l bg-background shadow-xl sm:w-130"
    >
      <div class="flex items-center gap-1 border-b px-3 h-13 shrink-0">
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label="Previous"
          :disabled="!previous"
          @click="$emit('go', previous!)"
          ><span class="i-lucide-chevron-up size-4" aria-hidden="true"
        /></Button>
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label="Next"
          :disabled="!next"
          @click="$emit('go', next!)"
          ><span class="i-lucide-chevron-down size-4" aria-hidden="true"
        /></Button>
        <div class="ml-auto flex items-center gap-1">
          <slot name="actions" />
          <Button variant="ghost" size="icon-sm" aria-label="Close" @click="$emit('close')"
            ><span class="i-lucide-x size-4" aria-hidden="true"
          /></Button>
        </div>
      </div>
      <div class="min-h-0 flex-1 overflow-y-auto p-5 pb-12"><slot /></div>
    </aside>
  </Transition>
</template>
