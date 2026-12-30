<script setup lang="ts">
import { defineAsyncComponent, ref } from "vue";
import ContactPicker from "@/components/contacts/contact-picker.vue";
import OptionSelect from "@/components/option-select.vue";
import TemplateFrame from "@/components/templates/template-frame.vue";
import { Button } from "@/components/ui/button";
import type { Contact, Content } from "@/lib/api";

const CodeEditor = defineAsyncComponent(() => import("@/components/templates/code-editor.vue"));
defineProps<{
  content?: Content;
  error: Error | null;
  events?: Record<string, unknown>;
}>();
const contact = defineModel<Contact | null>("contact", { required: true });
const event = defineModel<string>("event", { required: true });
const data = defineModel<string>("data", { required: true });
const editing = ref(false);
</script>

<template>
  <section aria-label="Preview" class="flex min-h-0 min-w-0 flex-col">
    <div class="flex min-h-12 flex-wrap items-center gap-2 border-b px-3 py-1.5">
      <div class="w-60"><ContactPicker v-model="contact" aria-label="Preview as contact" /></div>
      <OptionSelect
        v-if="events && Object.keys(events).length"
        v-model="event"
        label="Event"
        :options="Object.keys(events)"
        handles
        placeholder="Select an event"
      />
      <Button
        type="button"
        variant="ghost"
        size="sm"
        class="ml-auto aria-pressed:bg-muted"
        :aria-pressed="editing"
        @click="editing = !editing"
        >Test data</Button
      >
    </div>
    <CodeEditor
      v-if="editing"
      v-model="data"
      label="Test data"
      lang="json"
      class="h-40 shrink-0 border-b"
    />
    <p v-if="error" role="alert" class="break-words p-4 text-bad">{{ error.message }}</p>
    <slot v-else-if="$slots.default" />
    <template v-else-if="content">
      <p class="shrink-0 break-words border-b px-4 py-3 font-medium" dir="auto">
        {{ content.subject }}
      </p>
      <TemplateFrame :html="content.html" title="Email content" class="min-h-0 w-full flex-1" />
    </template>
  </section>
</template>
