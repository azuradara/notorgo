<script setup lang="ts">
import { ref, watch } from "vue";
import { toast } from "vue-sonner";
import FormDialog from "@/components/form-dialog.vue";
import FormField from "@/components/form-field.vue";
import { useAction } from "@/composables/use-action";
import { useSession } from "@/composables/use-session";
import type { Mailer } from "@/lib/api";
import { api } from "@/lib/api";

const props = defineProps<{ mailer: Mailer }>();
const open = defineModel<boolean>("open", { required: true });
const { user } = useSession();
const to = ref("");
const { mutate: send, isPending } = useAction(
  () => api("POST", `/mailers/${props.mailer.id}/test`, { to: to.value }),
  () => {
    open.value = false;
    toast.success("Test email sent");
  },
);

watch(open, () => {
  to.value = user.value?.email ?? "";
});
</script>

<template>
  <FormDialog
    v-model:open="open"
    :title="`Test ${mailer.name}`"
    action="Send test email"
    :disabled="isPending"
    class="sm:max-w-sm"
    @submit="send()"
  >
    <FormField v-model="to" label="Send to" type="email" required />
  </FormDialog>
</template>
