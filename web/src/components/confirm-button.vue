<script setup lang="ts">
import { ref } from "vue";
import ConfirmDialog from "@/components/confirm-dialog.vue";
import { Button } from "@/components/ui/button";

defineProps<{ label: string; title: string; text: string }>();
defineEmits<{ confirm: [] }>();
const open = ref(false);
</script>

<template>
  <Button type="button" variant="outline" size="sm" @click="open = true">
    {{ label }}
  </Button>
  <ConfirmDialog
    v-model:open="open"
    :label="label"
    :title="title"
    :text="text"
    @confirm="$emit('confirm')"
  />
</template>
