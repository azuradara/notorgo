<script setup lang="ts">
import { computed, ref, useId, watch } from "vue";
import { toast } from "vue-sonner";
import FormDialog from "@/components/form-dialog.vue";
import FormField from "@/components/form-field.vue";
import SuggestInput from "@/components/suggest-input.vue";
import { Label } from "@/components/ui/label";
import { useAction } from "@/composables/use-action";
import type { Bucket } from "@/lib/api";
import { api } from "@/lib/api";
import { regions } from "@/lib/regions";

const props = defineProps<{ bucket: Bucket }>();
const open = defineModel<boolean>("open", { required: true });
const id = useId();

const read = () => ({
  ...props.bucket,
  region: props.bucket.region || "us-east-1",
  path_style: !props.bucket.endpoint || props.bucket.path_style,
  secret: "",
});
const form = ref(read());
const isSecretSaved = computed(() => {
  const { access_key_id, endpoint } = props.bucket;
  return (
    !!access_key_id &&
    access_key_id === form.value.access_key_id &&
    endpoint === form.value.endpoint.replace(/\/+$/, "")
  );
});

const { mutate: save, isPending } = useAction(
  () => {
    const { endpoint, path_style } = form.value;
    return api<Bucket>("PUT", "/bucket", { ...form.value, path_style: !!endpoint && path_style });
  },
  () => {
    open.value = false;
    toast.success("Bucket saved");
  },
);

watch(open, (isOpen) => {
  if (isOpen) {
    form.value = read();
  }
});
</script>

<template>
  <FormDialog
    v-model:open="open"
    :title="bucket.name ? 'Edit bucket' : 'Connect bucket'"
    :action="isPending ? 'Uploading a test file' : 'Save'"
    :disabled="isPending"
    class="max-h-dvh overflow-y-auto"
    autocomplete="off"
    @submit="save()"
  >
    <FormField v-model="form.name" label="Bucket name" maxlength="255" required />
    <FormField
      v-model="form.endpoint"
      label="Endpoint"
      type="url"
      placeholder="Amazon S3"
      maxlength="2048"
    />
    <label v-if="form.endpoint" class="flex items-center gap-3 justify-self-start">
      <input v-model="form.path_style" type="checkbox" class="size-4 accent-primary" />
      Path-style endpoint
    </label>
    <div class="grid gap-2">
      <Label :for="id">Region</Label>
      <SuggestInput
        :id="id"
        v-model="form.region"
        :options="regions"
        pattern="[a-z0-9\-]+"
        maxlength="32"
        required
      />
    </div>
    <FormField
      v-model="form.access_key_id"
      label="Access key ID"
      placeholder="Server default"
      maxlength="128"
    />
    <FormField
      v-model="form.secret"
      label="Secret access key"
      :placeholder="isSecretSaved ? '••••••••' : undefined"
      type="password"
      autocomplete="new-password"
      maxlength="1024"
      :required="!!form.access_key_id && !isSecretSaved"
    />
    <FormField
      v-model="form.public_url"
      label="CDN URL"
      type="url"
      placeholder="Address of the bucket"
      maxlength="2048"
    />
  </FormDialog>
</template>
