<script setup lang="ts">
import { ref, useId, watch } from "vue";
import { toast } from "vue-sonner";
import FormDialog from "@/components/form-dialog.vue";
import FormField from "@/components/form-field.vue";
import { Label } from "@/components/ui/label";
import { useAction } from "@/composables/use-action";
import type { WhatsAppNumber } from "@/lib/api";
import { createOrUpdate } from "@/lib/api";

const props = defineProps<{ number?: WhatsAppNumber }>();
const open = defineModel<boolean>("open", { required: true });
const id = useId();

const read = (number?: WhatsAppNumber) => ({
  name: number?.name ?? "",
  phone_number_id: number?.phone_number_id ?? "",
  account_id: number?.account_id ?? "",
  app_id: number?.app_id ?? "",
  token: "",
  app_secret: "",
  unknown_reply: number?.unknown_reply ?? "",
});
const form = ref(read());

const { mutate: save, isPending } = useAction(
  () => createOrUpdate("/whatsapp/numbers", props.number?.id, form.value),
  () => {
    open.value = false;
    toast.success(props.number ? "Number saved" : "Number added");
  },
);

watch(open, (isOpen) => {
  if (isOpen) {
    form.value = read(props.number);
  }
});
</script>

<template>
  <FormDialog
    v-model:open="open"
    :title="number ? `Edit ${number.name}` : 'Add WhatsApp number'"
    :action="isPending ? 'Checking the connection' : 'Save'"
    :disabled="isPending"
    class="max-h-dvh overflow-y-auto sm:max-w-md"
    autocomplete="off"
    @submit="save()"
  >
    <FormField v-model="form.name" label="Name" maxlength="100" required />
    <FormField
      v-model="form.phone_number_id"
      label="Phone number ID"
      inputmode="numeric"
      pattern="[0-9]+"
      maxlength="32"
      required
    />
    <FormField
      v-model="form.account_id"
      label="WhatsApp Business account ID"
      inputmode="numeric"
      pattern="[0-9]+"
      maxlength="32"
      required
    />
    <FormField
      v-model="form.app_id"
      label="Meta app ID"
      inputmode="numeric"
      pattern="[0-9]+"
      maxlength="32"
      required
    />
    <FormField
      v-model="form.token"
      label="Access token of a system user"
      type="password"
      autocomplete="new-password"
      maxlength="1024"
      :placeholder="number ? '••••••••' : undefined"
      :required="!number"
    />
    <FormField
      v-model="form.app_secret"
      label="App secret"
      type="password"
      autocomplete="new-password"
      maxlength="1024"
      :placeholder="number ? '••••••••' : undefined"
      :required="!number"
    />
    <div class="grid gap-2">
      <Label :for="id">Reply to unknown numbers</Label>
      <textarea
        :id="id"
        v-model="form.unknown_reply"
        maxlength="4096"
        dir="auto"
        class="field-sizing-content min-h-24 w-full rounded-md border bg-transparent px-3 py-2 outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"
      />
    </div>
  </FormDialog>
</template>
