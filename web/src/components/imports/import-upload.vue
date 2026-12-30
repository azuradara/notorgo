<script setup lang="ts">
import { useFileDialog } from "@vueuse/core";
import { useRouter } from "vue-router";
import { Button } from "@/components/ui/button";
import { useAction } from "@/composables/use-action";
import type { Import } from "@/lib/api";
import { api } from "@/lib/api";

const router = useRouter();
const { open, onChange } = useFileDialog({
  accept: ".csv,.tsv,.txt,text/csv",
  multiple: false,
  reset: true,
});
const { mutate: send, isPending } = useAction(
  (file: File) => {
    const body = new FormData();
    body.set("file", file);
    return api<Import>("POST", "/imports", body);
  },
  (saved) => router.push(`/imports/${saved.id}`),
);
onChange((files) => files?.[0] && send(files[0]));
</script>

<template>
  <Button :disabled="isPending" @click="open()">{{
    isPending ? "Uploading" : "Upload CSV file"
  }}</Button>
</template>
