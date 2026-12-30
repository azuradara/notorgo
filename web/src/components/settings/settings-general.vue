<script setup lang="ts">
import BucketCard from "@/components/settings/bucket-card.vue";
import SettingsRow from "@/components/settings/settings-row.vue";
import SettingsSection from "@/components/settings/settings-section.vue";
import UnitInput from "@/components/settings/unit-input.vue";
import SuggestInput from "@/components/suggest-input.vue";
import { Input } from "@/components/ui/input";
import type { Bucket } from "@/lib/api";
import type { SettingsForm } from "@/lib/settings";

defineProps<{ bucket: Bucket }>();
const form = defineModel<SettingsForm>({ required: true });
const zones = Intl.supportedValuesOf("timeZone");
</script>

<template>
  <SettingsSection title="Organization">
    <div class="divide-y rounded-lg border bg-background">
      <SettingsRow v-slot="{ id }" label="Name">
        <Input :id="id" v-model="form.organization.name" maxlength="100" placeholder="Acme" />
      </SettingsRow>
      <SettingsRow v-slot="{ id }" label="Postal address">
        <Input
          :id="id"
          v-model="form.organization.address"
          maxlength="300"
          placeholder="12 Harbor Street, Casablanca"
        />
      </SettingsRow>
      <SettingsRow v-slot="{ id }" label="Email domains">
        <Input
          :id="id"
          v-model="form.organization.domains"
          placeholder="acme.com, acme.org"
          autocapitalize="off"
          spellcheck="false"
        />
      </SettingsRow>
      <SettingsRow v-slot="{ id }" label="Timezone">
        <SuggestInput
          :id="id"
          v-model="form.organization.timezone"
          :options="zones"
          maxlength="64"
          class="w-full"
          required
        />
      </SettingsRow>
    </div>
  </SettingsSection>
  <SettingsSection title="Marketing">
    <div class="divide-y rounded-lg border bg-background">
      <SettingsRow v-slot="{ id }" label="Time between messages to a contact">
        <UnitInput
          :id="id"
          v-model="form.marketingGapHours"
          unit="hours"
          min="0"
          max="168"
          required
        />
      </SettingsRow>
    </div>
  </SettingsSection>
  <SettingsSection title="Retention">
    <div class="divide-y rounded-lg border bg-background">
      <SettingsRow v-slot="{ id }" label="Message content">
        <UnitInput :id="id" v-model="form.bodyDays" unit="days" min="1" max="3650" required />
      </SettingsRow>
      <SettingsRow v-slot="{ id }" label="Messages and stats">
        <UnitInput :id="id" v-model="form.messageDays" unit="days" min="1" max="3650" required />
      </SettingsRow>
    </div>
  </SettingsSection>
  <SettingsSection title="Images"><BucketCard :bucket="bucket" /></SettingsSection>
</template>
