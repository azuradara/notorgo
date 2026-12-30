<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { toast } from "vue-sonner";
import FormDialog from "@/components/form-dialog.vue";
import FormField from "@/components/form-field.vue";
import SampleFields from "@/components/templates/sample-fields.vue";
import { useAction } from "@/composables/use-action";
import { useSession } from "@/composables/use-session";
import type { Contact } from "@/lib/api";

const props = defineProps<{
  events?: Record<string, unknown>;
  push?: boolean;
  send: (to: string[]) => Promise<unknown>;
}>();
const open = defineModel<boolean>("open", { required: true });
const contact = defineModel<Contact | null>("contact", { required: true });
const event = defineModel<string>("event", { default: "" });
const { user } = useSession();
const to = ref("");
const noun = computed(() => (props.push ? "notification" : "email"));

const { mutate: send, isPending } = useAction(
  () => props.send(to.value.split(",").map((address) => address.trim())),
  () => {
    open.value = false;
    toast.success(`Test ${noun.value} sent`);
  },
);

watch(open, () => {
  to.value ||= user.value?.email ?? "";
});
</script>

<template>
  <FormDialog
    v-model:open="open"
    :title="`Send test ${noun}`"
    action="Send"
    :disabled="isPending || (push && !contact)"
    class="sm:max-w-sm"
    @submit="send()"
  >
    <FormField v-if="!push" v-model="to" label="Send to" type="email" multiple required />
    <SampleFields v-model:contact="contact" v-model:event="event" :events="events" />
  </FormDialog>
</template>
