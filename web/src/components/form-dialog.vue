<script setup lang="ts">
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";

defineOptions({ inheritAttrs: false });
withDefaults(
  defineProps<{
    title: string;
    text?: string;
    action?: string;
    disabled?: boolean;
    handle?: boolean;
    autocomplete?: string;
  }>(),
  { action: "Save" },
);
defineEmits<{ submit: [] }>();
const open = defineModel<boolean>("open", { required: true });
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent v-bind="text ? $attrs : { ...$attrs, 'aria-describedby': undefined }">
      <form
        class="grid min-w-0 gap-5"
        :autocomplete="autocomplete"
        @submit.prevent="$emit('submit')"
      >
        <DialogHeader>
          <DialogTitle><span :class="{ 'font-mono': handle }">{{ title }}</span></DialogTitle>
          <DialogDescription v-if="text">{{ text }}</DialogDescription>
        </DialogHeader>
        <slot />
        <DialogFooter>
          <slot name="footer" />
          <Button type="submit" :disabled="disabled">{{ action }}</Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
