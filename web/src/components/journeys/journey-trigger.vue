<script setup lang="ts">
import { computed } from "vue";
import EventFilters from "@/components/events/event-filters.vue";
import OptionSelect from "@/components/option-select.vue";
import SegmentGroup from "@/components/segments/segment-group.vue";
import SuggestInput from "@/components/suggest-input.vue";
import { Input } from "@/components/ui/input";
import { useAttributes, useEvents, useObjectTypes } from "@/composables/use-names";
import type { JourneyForm } from "@/lib/journey-form";
import { triggers } from "@/lib/journey-form";

const form = defineModel<JourneyForm>({ required: true });
const events = useEvents();
const attributes = useAttributes();
const types = useObjectTypes();

const trigger = computed({
  get: () => form.value.trigger,
  set: (value) => {
    form.value.trigger = value;
    form.value.frequency = value === "match" ? "once" : "always";
  },
});
const subject = computed({
  get: () => form.value.object || "contact",
  set: (value) => {
    form.value.object = value === "contact" ? "" : value;
  },
});
const subjects = computed(() => {
  const names = new Set([...(types.value ?? []).map(({ name }) => name), form.value.object]);
  return {
    contact: "Contact",
    ...Object.fromEntries([...names].filter(Boolean).map((name) => [name, `Contact and ${name}`])),
  };
});
const dates = computed(() => {
  const { object } = form.value;
  const own = object
    ? types.value?.find(({ name }) => name === object)?.attributes
    : attributes.value;
  return ["created_at", ...(own ?? [])];
});
</script>

<template>
  <h2 class="font-medium">Trigger</h2>
  <div class="grid gap-3" role="radiogroup" aria-label="Trigger">
    <label v-for="([name, text], value) in triggers" :key="value" class="flex gap-2">
      <input
        v-model="trigger"
        type="radio"
        name="trigger"
        :value="value"
        class="mt-0.5 size-4 shrink-0 accent-primary"
      />
      <span>{{ name }}<span class="block text-sm text-muted-foreground">{{ text }}</span></span>
    </label>
  </div>
  <section
    v-if="form.trigger && Object.keys(subjects).length > 1"
    class="grid gap-3 justify-items-start"
  >
    <h3 class="font-medium">One run for each</h3>
    <OptionSelect v-model="subject" label="One run for each" :options="subjects" />
    <p v-if="form.object && form.trigger === 'event'" class="text-sm text-muted-foreground">
      Only events sent with a <span class="font-mono">{{ form.object }}</span> that the contact is
      related to start a run.
    </p>
  </section>
  <section v-if="form.trigger === 'event'" class="grid gap-3">
    <h3 class="font-medium">Event</h3>
    <SuggestInput
      v-model="form.event"
      :options="events?.map((e) => e.name)"
      placeholder="order_paid"
      aria-label="Event"
      maxlength="100"
    />
    <EventFilters v-model="form.where" :event="form.event" />
  </section>
  <section v-if="form.trigger === 'date'" class="grid gap-3 justify-items-start">
    <h3 class="font-medium">Date</h3>
    <SuggestInput
      v-model="form.attribute"
      :options="dates"
      placeholder="trial_ends_at"
      aria-label="Date attribute"
      maxlength="255"
    />
    <div class="flex flex-wrap items-center gap-2">
      <OptionSelect
        v-model="form.offset"
        label="Day"
        :options="{ on: 'On the date', before: 'Before it', after: 'After it' }"
      />
      <label v-if="form.offset !== 'on'" class="flex items-center gap-2"
        ><Input v-model="form.offsetDays" type="number" min="1" max="365" class="w-20" />
        days</label
      >
      <label class="flex items-center gap-2"
        >at<Input v-model="form.time" type="time" class="w-32"
      /></label>
    </div>
    <OptionSelect
      v-model="form.repeat"
      label="Repeat"
      :options="{ once: 'Once', monthly: 'Every month', yearly: 'Every year' }"
    />
  </section>
  <section v-if="form.trigger" class="grid gap-3">
    <h3 class="font-medium">
      {{ form.trigger === "match" ? "Conditions" : "Only contacts that match" }}
    </h3>
    <SegmentGroup v-model="form.conditions" :current="form.object" />
  </section>
  <section v-if="form.trigger === 'match'" class="grid gap-3 justify-items-start">
    <h3 class="font-medium">When you publish</h3>
    <OptionSelect
      :model-value="form.existing ? 'all' : 'new'"
      label="When you publish"
      :options="{
        new: 'Only contacts who start to match later',
        all: 'Also contacts who already match',
      }"
      @update:model-value="form.existing = $event === 'all'"
    />
  </section>
  <section
    v-if="form.trigger === 'event' || form.trigger === 'match'"
    class="grid gap-3 justify-items-start"
  >
    <h3 class="font-medium">
      A contact can enter{{ form.object ? ` for the same ${form.object}` : "" }}
    </h3>
    <div class="flex flex-wrap items-center gap-2">
      <OptionSelect
        v-model="form.frequency"
        label="A contact can enter"
        :options="{
          once: 'Only once',
          always:
            form.trigger === 'event' ? 'For every event' : 'Every time the contact starts to match',
          interval: 'Once in a number of days',
        }"
      />
      <label v-if="form.frequency === 'interval'" class="flex items-center gap-2"
        ><Input v-model="form.frequencyDays" type="number" min="1" max="3650" class="w-24" />
        days</label
      >
    </div>
  </section>
</template>
