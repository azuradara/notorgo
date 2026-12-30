<script setup lang="ts">
import OptionSelect from "@/components/option-select.vue";
import SegmentGroup from "@/components/segments/segment-group.vue";
import SuggestInput from "@/components/suggest-input.vue";
import UtmFields from "@/components/utm-fields.vue";
import { Input } from "@/components/ui/input";
import type { JourneyForm } from "@/lib/journey-form";
import type { JourneyScope } from "@/lib/segment";

defineProps<{ scope: JourneyScope }>();
const form = defineModel<JourneyForm>({ required: true });
const zones = Intl.supportedValuesOf("timeZone");
</script>

<template>
  <h2 class="font-medium">Settings</h2>
  <section class="grid gap-3">
    <h3 class="font-medium">Goal</h3>
    <SegmentGroup v-model="form.goal" :scope="{ ...scope, alwaysSinceStart: true }" />
    <div v-if="form.goal.rows.length" class="flex flex-wrap items-center gap-2">
      <label class="flex items-center gap-2"
        >within<Input v-model="form.goalDays" type="number" min="1" max="90" class="w-20" />days
        of</label
      >
      <OptionSelect
        v-model="form.goalAfter"
        label="Goal counts after"
        :options="{
          sent: 'the last message',
          opened: 'opening a message',
          clicked: 'clicking a link',
        }"
      />
    </div>
  </section>
  <section class="grid gap-3">
    <h3 class="font-medium">Exit early</h3>
    <p class="text-sm text-muted-foreground">
      A contact who matches these conditions leaves the journey at any step.
    </p>
    <SegmentGroup v-model="form.exit" :scope="{ ...scope, alwaysSinceStart: true }" />
  </section>
  <section class="grid gap-3">
    <h3 class="font-medium">Timezone</h3>
    <SuggestInput
      v-model="form.timezone"
      :options="zones"
      aria-label="Timezone"
      maxlength="64"
      class="sm:max-w-72"
    />
    <label class="flex gap-2">
      <input
        v-model="form.contactTimezone"
        type="checkbox"
        class="mt-0.5 size-4 shrink-0 accent-primary"
      />
      <span
        >Use the timezone of the contact<span class="block text-sm text-muted-foreground"
          >It is read from the attribute <code>timezone</code>, e.g. Africa/Casablanca.</span
        ></span
      >
    </label>
  </section>
  <section class="grid gap-3">
    <h3 class="font-medium">UTM tags</h3>
    <UtmFields v-model="form.utm" campaign="Journey name" />
  </section>
</template>
