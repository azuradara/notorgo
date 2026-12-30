<script setup lang="ts">
import type { Component } from "vue";
import { computed, ref, watch } from "vue";
import { toast } from "vue-sonner";
import OptionSelect from "@/components/option-select.vue";
import MailerCard from "@/components/settings/mailer-card.vue";
import MailerDialog from "@/components/settings/mailer-dialog.vue";
import PushCard from "@/components/settings/push-card.vue";
import PushDialog from "@/components/settings/push-dialog.vue";
import SettingsBranding from "@/components/settings/settings-branding.vue";
import SettingsEmail from "@/components/settings/settings-email.vue";
import SettingsGeneral from "@/components/settings/settings-general.vue";
import SettingsRow from "@/components/settings/settings-row.vue";
import SettingsSection from "@/components/settings/settings-section.vue";
import WhatsAppCard from "@/components/settings/whatsapp-card.vue";
import WhatsAppDialog from "@/components/settings/whatsapp-dialog.vue";
import { Button } from "@/components/ui/button";
import { useAction } from "@/composables/use-action";
import { useUnsaved } from "@/composables/use-unsaved";
import type { Bucket, Channel, Mailer, PushApp, Settings, WhatsAppNumber } from "@/lib/api";
import { api } from "@/lib/api";
import { capitalize } from "@/lib/format";
import { reloadIcon } from "@/lib/brand-icon";
import { none, readSettings, streams, writeSettings } from "@/lib/settings";

const props = defineProps<{
  settings: Settings;
  mailers: Mailer[];
  numbers: WhatsAppNumber[];
  apps: PushApp[];
  bucket: Bucket;
  tab: string;
}>();

const form = ref(readSettings(props.settings));
const saved = ref(props.settings);
const changed = computed(() => {
  const unchanged = writeSettings(readSettings(saved.value));
  return JSON.stringify(writeSettings(form.value)) !== JSON.stringify(unchanged);
});
useUnsaved(() => changed.value, true);

const { mutate: save, isPending } = useAction(
  () => api<Settings>("PUT", "/settings", writeSettings(form.value)),
  (settings) => {
    if (settings.brand.color !== saved.value.brand.color) {
      reloadIcon();
    }

    reset(settings);
    toast.success("Settings saved");
  },
);

const senders = computed(() => ({
  email: {
    noun: "mailer" as const,
    rows: props.mailers,
    options: Object.fromEntries(props.mailers.map((mailer) => [mailer.id, mailer.name])),
    card: MailerCard,
    dialog: MailerDialog,
  },
  whatsapp: {
    noun: "number" as const,
    rows: props.numbers,
    options: {
      [none]: "None",
      ...Object.fromEntries(
        props.numbers.map((number) => [number.id, `${number.name}, ${number.phone}`]),
      ),
    },
    card: WhatsAppCard,
    dialog: WhatsAppDialog,
  },
  push: {
    noun: "app" as const,
    rows: props.apps,
    options: {
      [none]: "None",
      ...Object.fromEntries(props.apps.map((app) => [app.id, app.project_id])),
    },
    card: PushCard,
    dialog: PushDialog,
  },
}));
const sender = computed(() =>
  props.tab in senders.value ? senders.value[props.tab as Channel] : undefined,
);
const isAdding = ref(false);

function reset(settings: Settings) {
  saved.value = settings;
  form.value = readSettings(settings);
}

watch(
  () => props.settings,
  (settings) => {
    if (!changed.value) {
      reset(settings);
    }
  },
);
</script>

<template>
  <form class="grid max-w-4xl gap-10 pb-8" @submit.prevent="save()">
    <SettingsSection v-if="sender" :title="`${capitalize(sender.noun)}s`">
      <template #action>
        <Button type="button" variant="outline" size="sm" class="mt-2" @click="isAdding = true"
          >Add {{ sender.noun }}</Button
        >
      </template>
      <component
        :is="sender.card as Component"
        v-for="r in sender.rows"
        :key="r.id"
        v-bind="{ [sender.noun]: r }"
      />
      <p
        v-if="!sender.rows.length"
        class="rounded-lg border border-dashed p-6 text-center text-muted-foreground"
      >
        No {{ sender.noun }}s yet
      </p>
      <component :is="sender.dialog" v-model:open="isAdding" />
    </SettingsSection>
    <SettingsGeneral v-if="tab === 'general'" v-model="form" :bucket="bucket" />
    <SettingsEmail v-else-if="tab === 'email'" v-model="form" :mailers="senders.email.options" />
    <SettingsSection v-else-if="sender?.rows.length" title="Used for">
      <div class="divide-y rounded-lg border bg-background">
        <SettingsRow v-for="s in streams" :key="s.key" :label="`${s.title} messages`">
          <OptionSelect
            v-model="form[s.key][sender.noun]"
            class="w-full"
            :label="`${s.title} ${sender.noun}`"
            :options="sender.options"
          />
        </SettingsRow>
      </div>
    </SettingsSection>
    <SettingsBranding v-else-if="tab === 'branding'" v-model="form" />
    <Transition
      enter-active-class="transition-[opacity,transform] duration-200 ease-out"
      enter-from-class="opacity-0 translate-y-2"
      leave-active-class="transition-opacity duration-150"
      leave-to-class="opacity-0"
    >
      <div
        v-if="changed"
        class="sticky bottom-4 z-10 flex items-center justify-end gap-2 rounded-lg border bg-popover py-2 pr-2 pl-4 shadow-lg"
      >
        <p class="mr-auto">Unsaved changes</p>
        <Button type="button" variant="ghost" size="sm" @click="reset(saved)">Discard</Button>
        <Button type="submit" size="sm" :disabled="isPending">Save</Button>
      </div>
    </Transition>
  </form>
</template>
