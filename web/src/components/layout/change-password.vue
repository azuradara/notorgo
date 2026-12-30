<script setup lang="ts">
import { ref, watch } from "vue";
import { toast } from "vue-sonner";
import FormDialog from "@/components/form-dialog.vue";
import FormField from "@/components/form-field.vue";
import { useAction } from "@/composables/use-action";
import { api } from "@/lib/api";

const open = defineModel<boolean>("open", { required: true });
const current = ref("");
const password = ref("");

const { mutate, isPending } = useAction(
  () => api("PUT", "/session/password", { current: current.value, password: password.value }),
  () => {
    open.value = false;
    toast.success("Password changed");
  },
);

watch(open, () => {
  current.value = "";
  password.value = "";
});
</script>

<template>
  <FormDialog
    v-model:open="open"
    title="Change password"
    action="Change password"
    :disabled="isPending"
    class="sm:max-w-sm"
    @submit="mutate()"
  >
    <FormField
      v-model="current"
      label="Current password"
      type="password"
      autocomplete="current-password"
      required
    />
    <FormField
      v-model="password"
      label="New password"
      type="password"
      autocomplete="new-password"
      hint="At least 12 characters. Your other sessions are logged out."
      minlength="12"
      maxlength="128"
      required
    />
  </FormDialog>
</template>
