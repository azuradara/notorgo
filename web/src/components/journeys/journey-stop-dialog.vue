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
import { countContacts } from "@/lib/journey-text";

defineProps<{ inside: number }>();
const open = defineModel<boolean>("open", { required: true });
defineEmits<{ stop: [removeContacts: boolean] }>();
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent>
      <DialogHeader>
        <DialogTitle>Stop this journey?</DialogTitle>
        <DialogDescription>
          No new contacts will enter.
          {{ countContacts(inside, "is inside now", "are inside now") }}.
        </DialogDescription>
      </DialogHeader>
      <DialogFooter>
        <Button variant="outline" @click="$emit('stop', true)">Stop and remove contacts</Button>
        <Button @click="$emit('stop', false)">Stop and let contacts finish</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
