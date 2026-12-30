<script setup lang="ts">
import { computed } from "vue";

const props = defineProps<{
  editable: boolean;
  failure: string;
  conflict: boolean;
  unsaved: boolean;
  unpublished: boolean;
}>();
defineEmits<{ reload: []; retry: []; discard: [] }>();

const status = computed(() => {
  if (props.unsaved) {
    return "Saving";
  }

  return props.unpublished ? "Saved. The changes are not published." : "Saved";
});
</script>

<template>
  <p v-if="failure" role="alert" class="text-sm text-bad">
    {{ conflict ? "Somebody else changed the journey." : `Not saved. ${failure}` }}
    <button
      type="button"
      class="underline underline-offset-4"
      @click="conflict ? $emit('reload') : $emit('retry')"
    >
      {{ conflict ? "Load their version" : "Try again" }}
    </button>
  </p>
  <template v-else-if="editable">
    <span
      class="text-sm"
      :class="unpublished ? 'text-warn' : 'text-muted-foreground'"
      aria-live="polite"
      >{{ status }}</span
    >
    <button
      v-if="unpublished"
      type="button"
      class="text-sm underline underline-offset-4"
      @click="$emit('discard')"
    >
      Discard changes
    </button>
  </template>
</template>
