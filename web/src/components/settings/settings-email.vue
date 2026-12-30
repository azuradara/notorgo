<script setup lang="ts">
import OptionSelect from "@/components/option-select.vue";
import SettingsRow from "@/components/settings/settings-row.vue";
import SettingsSection from "@/components/settings/settings-section.vue";
import UnitInput from "@/components/settings/unit-input.vue";
import { Input } from "@/components/ui/input";
import type { SettingsForm } from "@/lib/settings";
import { streams } from "@/lib/settings";

defineProps<{ mailers: Record<string, string> }>();
const form = defineModel<SettingsForm>({ required: true });
</script>

<template>
  <SettingsSection v-for="s in streams" :key="s.key" :title="s.title" :text="s.text">
    <div class="divide-y rounded-lg border bg-background">
      <SettingsRow label="Mailer">
        <OptionSelect
          v-model="form[s.key].mailer"
          class="w-full"
          :label="`${s.title} mailer`"
          :options="mailers"
          placeholder="Select a mailer"
        />
      </SettingsRow>
      <SettingsRow v-slot="{ id }" label="Default sender">
        <Input
          :id="id"
          v-model="form[s.key].from"
          maxlength="320"
          :placeholder="s.placeholder"
          required
        />
      </SettingsRow>
      <SettingsRow v-if="s.key === 'marketing'" v-slot="{ id }" label="Broadcast share">
        <UnitInput
          :id="id"
          v-model="form.broadcastShare"
          unit="% of the daily limit"
          min="1"
          max="100"
          required
        />
      </SettingsRow>
    </div>
  </SettingsSection>
  <SettingsSection title="UTM tags" text="Added to the links of marketing emails">
    <div class="divide-y rounded-lg border bg-background">
      <SettingsRow v-slot="{ id }" label="Add to links">
        <input
          :id="id"
          v-model="form.utm.enabled"
          type="checkbox"
          class="size-4 shrink-0 accent-primary"
        />
      </SettingsRow>
      <template v-if="form.utm.enabled">
        <SettingsRow v-slot="{ id }" label="Source">
          <Input :id="id" v-model="form.utm.source" maxlength="100" required />
        </SettingsRow>
        <SettingsRow v-slot="{ id }" label="Medium">
          <Input :id="id" v-model="form.utm.medium" maxlength="100" required />
        </SettingsRow>
      </template>
    </div>
  </SettingsSection>
</template>
