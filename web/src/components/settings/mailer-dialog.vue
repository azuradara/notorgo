<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { toast } from "vue-sonner";
import FormDialog from "@/components/form-dialog.vue";
import FormField from "@/components/form-field.vue";
import OptionSelect from "@/components/option-select.vue";
import SegmentedControl from "@/components/segmented-control.vue";
import SuggestInput from "@/components/suggest-input.vue";
import { useAction } from "@/composables/use-action";
import type { Mailer } from "@/lib/api";
import { createOrUpdate } from "@/lib/api";
import { regions } from "@/lib/regions";

const props = defineProps<{ mailer?: Mailer }>();
const open = defineModel<boolean>("open", { required: true });
const encryptions = { starttls: "STARTTLS", tls: "TLS", none: "None" };

const read = (mailer?: Mailer) => ({
  kind: mailer?.smtp ? "smtp" : "ses",
  name: mailer?.name ?? "",
  region: mailer?.ses?.region ?? "",
  accessKeyId: mailer?.ses?.access_key_id ?? "",
  configurationSet: mailer?.ses?.configuration_set ?? "",
  topicArn: mailer?.ses?.topic_arn ?? "",
  host: mailer?.smtp?.host ?? "",
  port: String(mailer?.smtp?.port ?? 587),
  username: mailer?.smtp?.username ?? "",
  encryption: mailer?.smtp?.encryption ?? "starttls",
  secret: "",
  perSecond: String(mailer?.per_second ?? ""),
  daily: String(mailer?.daily ?? ""),
});
const form = ref(read());
const isSecretSaved = computed(() => {
  const { ses, smtp } = props.mailer ?? {};
  const { accessKeyId, host, username } = form.value;
  if (ses) {
    return !!ses.access_key_id && ses.access_key_id === accessKeyId;
  }

  return !!smtp?.username && smtp.host === host && smtp.username === username;
});

const { mutate: save, isPending } = useAction(
  () => createOrUpdate<Mailer>("/mailers", props.mailer?.id, write()),
  () => {
    open.value = false;
    toast.success(props.mailer ? "Mailer saved" : "Mailer added");
  },
);

function write() {
  const { kind, name, secret, perSecond, daily } = form.value;
  return {
    name,
    ...(kind === "ses" ? { ses: writeSes() } : { smtp: writeSmtp() }),
    secret,
    ...(perSecond && { per_second: Number(perSecond) }),
    ...(daily && { daily: Number(daily) }),
  };
}

function writeSes() {
  const { region, accessKeyId, configurationSet, topicArn } = form.value;
  return {
    region,
    access_key_id: accessKeyId,
    configuration_set: configurationSet,
    topic_arn: topicArn,
  };
}

function writeSmtp() {
  const { host, port, username, encryption } = form.value;
  return { host, port: Number(port), username, encryption };
}

watch(open, (isOpen) => {
  if (isOpen) {
    form.value = read(props.mailer);
  }
});
</script>

<template>
  <FormDialog
    v-model:open="open"
    :title="mailer ? `Edit ${mailer.name}` : 'Add mailer'"
    :action="isPending ? 'Checking the connection' : 'Save'"
    :disabled="isPending"
    class="max-h-dvh overflow-y-auto"
    autocomplete="off"
    @submit="save()"
  >
    <SegmentedControl
      v-if="!mailer"
      v-model="form.kind"
      label="Type"
      :options="{ ses: 'Amazon SES', smtp: 'SMTP' }"
      class="justify-self-start"
    />
    <FormField v-model="form.name" label="Name" maxlength="100" required />
    <template v-if="form.kind === 'ses'">
      <div class="grid gap-2">
        <span class="text-sm font-medium">Region</span>
        <SuggestInput
          v-model="form.region"
          :options="regions"
          aria-label="Region"
          placeholder="eu-central-1"
          pattern="[a-z0-9\-]+"
          maxlength="32"
          required
        />
      </div>
      <FormField
        v-model="form.accessKeyId"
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
        :required="!!form.accessKeyId && !isSecretSaved"
      />
    </template>
    <template v-else>
      <div class="grid grid-cols-[minmax(0,1fr)_6rem] gap-3">
        <FormField
          v-model="form.host"
          label="Host"
          placeholder="smtp.acme.test"
          maxlength="255"
          required
        />
        <FormField v-model="form.port" label="Port" type="number" min="1" max="65535" required />
      </div>
      <div class="grid gap-2">
        <span class="text-sm font-medium">Encryption</span>
        <OptionSelect v-model="form.encryption" label="Encryption" :options="encryptions" />
      </div>
      <FormField v-model="form.username" label="Username" maxlength="255" />
      <FormField
        v-model="form.secret"
        label="Password"
        :placeholder="isSecretSaved ? '••••••••' : undefined"
        type="password"
        autocomplete="new-password"
        maxlength="1024"
        :required="!!form.username && !isSecretSaved"
      />
    </template>
    <div class="grid gap-4 border-t pt-5 sm:grid-cols-2">
      <FormField
        v-model="form.perSecond"
        label="Emails per second"
        type="number"
        min="1"
        max="10000"
        :placeholder="form.kind === 'ses' ? 'Rate of the account' : '10'"
      />
      <FormField
        v-model="form.daily"
        label="Emails per day"
        type="number"
        min="1"
        max="2147483647"
        :placeholder="form.kind === 'ses' ? 'Limit of the account' : 'No limit'"
      />
    </div>
    <details v-if="form.kind === 'ses'" class="border-t pt-5">
      <summary
        class="cursor-pointer rounded-sm font-medium outline-none focus-visible:ring-2 focus-visible:ring-ring"
      >
        Existing event setup
      </summary>
      <div class="mt-4 grid gap-5">
        <FormField
          v-model="form.configurationSet"
          label="Configuration set"
          pattern="[A-Za-z0-9_\-]*"
          maxlength="64"
        />
        <FormField v-model="form.topicArn" label="SNS topic ARN" maxlength="2048" />
      </div>
    </details>
  </FormDialog>
</template>
