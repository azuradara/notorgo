<script setup lang="ts">
import { ref, watch } from "vue";
import { toast } from "vue-sonner";
import FormDialog from "@/components/form-dialog.vue";
import { Input } from "@/components/ui/input";
import { useAction } from "@/composables/use-action";
import type { Mailer, MailerStatus } from "@/lib/api";
import { api } from "@/lib/api";

const props = defineProps<{ mailer: Mailer; status?: MailerStatus }>();
const open = defineModel<boolean>("open", { required: true });
const tracking = ref({ opens: false, clicks: false, tracking_domain: "" });
const { mutate: connect, isPending } = useAction(
  () => api("POST", `/mailers/${props.mailer.id}/events`, tracking.value),
  () => {
    open.value = false;
    toast.success("Events set up");
  },
);

watch(open, () => {
  const { opens = false, clicks = false, tracking_domain = "" } = props.status ?? {};
  tracking.value = { opens, clicks, tracking_domain };
});
</script>

<template>
  <FormDialog
    v-model:open="open"
    title="Set up events"
    text="A configuration set and an SNS topic are created in your AWS account."
    action="Set up events"
    :disabled="isPending"
    class="sm:max-w-md"
    @submit="connect()"
  >
    <fieldset class="grid gap-3">
      <legend class="mb-2 font-medium">Also track</legend>
      <label class="flex items-center gap-3">
        <input v-model="tracking.opens" type="checkbox" class="size-4 accent-primary" />
        Opens
      </label>
      <label class="flex items-center gap-3">
        <input v-model="tracking.clicks" type="checkbox" class="size-4 accent-primary" />
        Clicks
      </label>
    </fieldset>
    <label class="grid gap-2">
      <span class="font-medium">Tracking domain</span>
      <Input
        v-model.trim="tracking.tracking_domain"
        placeholder="links.acme.com"
        autocapitalize="off"
        spellcheck="false"
      />
    </label>
  </FormDialog>
</template>
