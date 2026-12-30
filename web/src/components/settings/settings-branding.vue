<script setup lang="ts">
import LogoInput from "@/components/settings/logo-input.vue";
import SettingsRow from "@/components/settings/settings-row.vue";
import SettingsSection from "@/components/settings/settings-section.vue";
import { Input } from "@/components/ui/input";
import type { SettingsForm } from "@/lib/settings";

const form = defineModel<SettingsForm>({ required: true });
</script>

<template>
  <SettingsSection title="Brand">
    <div class="divide-y rounded-lg border bg-background">
      <SettingsRow label="Logo"><LogoInput v-model="form.brand.logo_url" /></SettingsRow>
      <SettingsRow v-if="form.brand.logo_url" label="Logo in dark mode"
        ><LogoInput v-model="form.brand.dark_logo_url" dark
      /></SettingsRow>
      <SettingsRow v-slot="{ id }" label="Brand color">
        <div class="flex w-full gap-2">
          <input
            type="color"
            aria-label="Pick a brand color"
            class="h-9 w-10 shrink-0 cursor-pointer rounded-md border bg-transparent p-1 outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
            :value="form.brand.color || '#171717'"
            @input="form.brand.color = ($event.target as HTMLInputElement).value"
          />
          <Input
            :id="id"
            v-model="form.brand.color"
            pattern="#[0-9a-fA-F]{6}"
            maxlength="7"
            placeholder="#1a73e8"
          />
        </div>
      </SettingsRow>
    </div>
  </SettingsSection>
</template>
