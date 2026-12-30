<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import FormField from "@/components/form-field.vue";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { api } from "@/lib/api";

const open = defineModel<boolean>("open", { required: true });
const { data } = useQuery({
  queryKey: ["whatsapp", "setup"],
  queryFn: () => api<{ callback_url: string; verify_token: string }>("GET", "/whatsapp/setup"),
  enabled: open,
});
const select = (e: FocusEvent) => (e.target as HTMLInputElement).select();
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>Set up the webhook</DialogTitle>
        <DialogDescription>
          Enter these values under WhatsApp, Configuration in your Meta app and subscribe to
          <code>messages</code>, <code>user_preferences</code>,
          <code>message_template_status_update</code> and <code>template_category_update</code>.
        </DialogDescription>
      </DialogHeader>
      <FormField
        :model-value="data?.callback_url ?? ''"
        label="Callback URL"
        readonly
        @focus="select"
      />
      <FormField
        :model-value="data?.verify_token ?? ''"
        label="Verify token"
        readonly
        @focus="select"
      />
    </DialogContent>
  </Dialog>
</template>
