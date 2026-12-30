<script setup lang="ts">
import { computed } from "vue";
import FormField from "@/components/form-field.vue";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import type { WhatsAppButton } from "@/lib/api";
import type { ButtonForm } from "@/lib/whatsapp";
import { variables } from "@/lib/whatsapp";

const props = defineProps<{ marketing: boolean; language: string }>();
const buttons = defineModel<ButtonForm[]>({ required: true });

const maxButtons = 10;
const titles = { url: "Link", phone: "Phone number", reply: "Quick reply", form: "Form" };
const optOuts: Record<string, string> = { ar: "إيقاف", fr: "Arrêt" };
const optOut = computed(() => optOuts[props.language.split("_")[0]!] ?? "Stop");

const count = (type: string) => buttons.value.filter((button) => button.type === type).length;

function add(type: WhatsAppButton["type"], text = "") {
  const button: ButtonForm = {
    type,
    text,
    url: "",
    phone: "",
    example: "",
    ...(type === "form" && { form: { id: "" } }),
  };
  const firstReply = buttons.value.findIndex((b) => b.type === "reply");
  const index = type === "reply" || firstReply < 0 ? buttons.value.length : firstReply;
  buttons.value = buttons.value.toSpliced(index, 0, button);
}

function remove(index: number) {
  buttons.value = buttons.value.toSpliced(index, 1);
}
</script>

<template>
  <div class="grid gap-3">
    <div class="flex items-center justify-between">
      <h2 class="font-medium">Buttons</h2>
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button type="button" variant="outline" size="sm" :disabled="buttons.length >= maxButtons"
            >Add button</Button
          >
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuItem :disabled="count('url') >= 2" @select="add('url')"
            >Link</DropdownMenuItem
          >
          <DropdownMenuItem :disabled="count('phone') >= 1" @select="add('phone')"
            >Phone number</DropdownMenuItem
          >
          <DropdownMenuItem :disabled="count('form') >= 1" @select="add('form')"
            >Form</DropdownMenuItem
          >
          <DropdownMenuItem @select="add('reply')">Quick reply</DropdownMenuItem>
          <DropdownMenuItem v-if="marketing" @select="add('reply', optOut)"
            >Opt-out</DropdownMenuItem
          >
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
    <div v-for="(button, i) in buttons" :key="i" class="grid gap-3 rounded-lg border p-3">
      <div class="flex items-center justify-between">
        <span class="text-muted-foreground">{{ titles[button.type] }}</span>
        <Button
          type="button"
          variant="ghost"
          size="icon-xs"
          :aria-label="`Remove ${button.text || titles[button.type]}`"
          @click="remove(i)"
          ><span class="i-lucide-x size-4" aria-hidden="true"
        /></Button>
      </div>
      <FormField v-model="button.text" label="Text" maxlength="40" dir="auto" required />
      <FormField
        v-if="button.type === 'url'"
        :model-value="button.url ?? ''"
        label="Address"
        placeholder="https://acme.com/orders/{{1}}"
        pattern="https?://.+"
        title="An address that starts with https://"
        maxlength="2000"
        required
        @update:model-value="button.url = $event"
      />
      <FormField
        v-if="variables(button.url ?? '').length"
        v-model="button.example"
        label="Example of {{1}}"
        required
      />
      <FormField
        v-if="button.type === 'phone'"
        :model-value="button.phone ?? ''"
        label="Phone number"
        type="tel"
        placeholder="+212500000000"
        maxlength="20"
        required
        @update:model-value="button.phone = $event"
      />
      <template v-if="button.form">
        <FormField
          v-model="button.form.id"
          label="Flow ID"
          inputmode="numeric"
          pattern="[0-9]+"
          title="The number of the flow in Meta"
          maxlength="32"
          required
        />
        <FormField
          v-if="!button.form.endpoint"
          :model-value="button.form.screen ?? ''"
          label="First screen"
          placeholder="Entry screen"
          maxlength="200"
          @update:model-value="button.form.screen = $event || undefined"
        />
      </template>
    </div>
  </div>
</template>
