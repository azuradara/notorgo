<script setup lang="ts">
import { useFileDialog } from "@vueuse/core";
import { Button } from "@/components/ui/button";
import { useAction } from "@/composables/use-action";
import { api } from "@/lib/api";
import type { HeaderForm } from "@/lib/whatsapp";
import { accepts } from "@/lib/whatsapp";

const props = defineProps<{ marketing: boolean }>();
const header = defineModel<HeaderForm>({ required: true });
const { open, onChange } = useFileDialog({ multiple: false, reset: true });
const { mutate: upload, isPending } = useAction(
  (file: File) => {
    const body = new FormData();
    body.set("file", file);
    return api<{ handle: string }>("POST", `/whatsapp/media?marketing=${props.marketing}`, body);
  },
  ({ handle }, file) => {
    header.value = { ...header.value, handle, url: URL.createObjectURL(file) };
  },
);
onChange((files) => {
  if (files?.[0]) {
    upload(files[0]);
  }
});
</script>

<template>
  <Button
    type="button"
    variant="outline"
    :disabled="isPending"
    @click="open({ accept: accepts[header.type] })"
    >{{ header.url || header.handle ? "Replace example" : "Upload example" }}</Button
  >
</template>
