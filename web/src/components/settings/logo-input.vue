<script setup lang="ts">
import { useFileDialog } from "@vueuse/core";
import { Button } from "@/components/ui/button";
import { useAction } from "@/composables/use-action";
import { upload } from "@/lib/api";

defineProps<{ dark?: boolean }>();
const model = defineModel<string>({ required: true });

const { open, onChange } = useFileDialog({
  accept: "image/png,image/jpeg,image/gif,image/webp",
  multiple: false,
  reset: true,
});
const { mutate: send, isPending } = useAction(
  async (file: File) => {
    const { width, height } = await createImageBitmap(file);
    if (width !== height) {
      throw new Error(`The logo is not square (${width} × ${height})`);
    }

    return upload(file);
  },
  (image) => (model.value = image.url),
);

onChange((files) => {
  if (files?.[0]) {
    send(files[0]);
  }
});
</script>

<template>
  <div class="flex w-full items-center justify-end gap-2">
    <img
      v-if="model"
      :src="model"
      alt="Logo"
      class="mr-auto h-9 max-w-28 rounded-sm object-contain p-1"
      :class="dark ? 'bg-[#121212]' : 'bg-white'"
    />
    <Button v-if="model" type="button" variant="ghost" size="sm" @click="model = ''">Remove</Button>
    <Button type="button" variant="outline" size="sm" :disabled="isPending" @click="open()">{{
      model ? "Replace" : "Upload"
    }}</Button>
  </div>
</template>
