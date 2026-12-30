<script setup lang="ts">
import { useId } from "vue";
import FormField from "@/components/form-field.vue";
import OptionSelect from "@/components/option-select.vue";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import WhatsAppButtons from "@/components/whatsapp/whatsapp-buttons.vue";
import WhatsAppFile from "@/components/whatsapp/whatsapp-file.vue";
import type { VersionForm } from "@/lib/whatsapp";
import { headerTypes, sampleNames } from "@/lib/whatsapp";

defineProps<{ disabled: boolean }>();
const version = defineModel<VersionForm>({ required: true });
const id = useId();

function setHeader(type: string) {
  version.value.header = { type, text: "", handle: "", url: "" };
}

const exampleLabel = (name: string) =>
  name === "header" ? "Example of the header" : `Example of {{${name}}}`;
</script>

<template>
  <fieldset :disabled="disabled" class="grid min-w-0 gap-5">
    <div class="grid gap-2">
      <Label>Header</Label>
      <div class="flex gap-2">
        <OptionSelect
          :model-value="version.header.type"
          label="Header"
          class="w-36 shrink-0"
          :options="headerTypes"
          @update:model-value="setHeader"
        />
        <Input
          v-if="version.header.type === 'text'"
          v-model="version.header.text"
          aria-label="Header text"
          maxlength="60"
          dir="auto"
          required
        />
        <WhatsAppFile
          v-else-if="version.header.type !== 'none'"
          v-model="version.header"
          :marketing="version.marketing"
        />
      </div>
    </div>
    <div class="grid gap-2">
      <Label :for="`${id}-body`">Body</Label>
      <textarea
        :id="`${id}-body`"
        v-model="version.body"
        class="field-sizing-content min-h-32 w-full rounded-md border bg-transparent px-3 py-2 outline-none placeholder:text-muted-foreground/60 focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:opacity-50"
        placeholder="Hi {{name}}, your order is on its way."
        maxlength="1024"
        dir="auto"
        required
      />
    </div>
    <FormField v-model="version.footer" label="Footer" maxlength="60" dir="auto" />
    <FormField
      v-for="name in sampleNames(version)"
      :key="name"
      :model-value="version.examples[name] ?? ''"
      :label="exampleLabel(name)"
      dir="auto"
      required
      @update:model-value="version.examples[name] = $event"
    />
    <WhatsAppButtons
      v-model="version.buttons"
      :marketing="version.marketing"
      :language="version.language"
    />
  </fieldset>
</template>
