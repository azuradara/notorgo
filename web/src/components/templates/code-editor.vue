<script setup lang="ts">
import { File } from "@pierre/diffs";
import { Editor } from "@pierre/diffs/edit";
import { onBeforeUnmount, onMounted, useTemplateRef, watch } from "vue";
import { highlight } from "@/lib/highlight";

const props = defineProps<{ label: string; lang: "liquid" | "json"; readonly?: boolean }>();
const model = defineModel<string>({ required: true });
const host = useTemplateRef<HTMLDivElement>("host");
const view = new File({ ...highlight, overflow: "wrap" });
const editor = new Editor("file", {
  onChange: (e) => {
    model.value = e.file.contents;
  },
});

const file = () => ({ name: props.label, contents: model.value, lang: props.lang });

onMounted(() => {
  view.render({ file: file(), containerWrapper: host.value! });
  if (!props.readonly) {
    editor.edit(view);
  }
});
watch(model, (value) => {
  if (props.readonly || value !== editor.getText()) {
    view.render({ file: file() });
  }
});
onBeforeUnmount(() => {
  editor.cleanUp();
  view.cleanUp();
});
</script>

<template>
  <div ref="host" class="code-editor overflow-y-auto" @click.self="editor.focus()" />
</template>

<style scoped>
.code-editor {
  --diffs-font-size: 13px;
  --diffs-line-height: 21px;
}
</style>
