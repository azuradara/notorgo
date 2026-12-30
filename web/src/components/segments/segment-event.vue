<script setup lang="ts">
import EventFilters from "@/components/events/event-filters.vue";
import OptionSelect from "@/components/option-select.vue";
import SuggestInput from "@/components/suggest-input.vue";
import { Input } from "@/components/ui/input";
import { useEvents } from "@/composables/use-names";
import type { EventRow, JourneyScope } from "@/lib/segment";

defineProps<{ scope?: JourneyScope }>();
const row = defineModel<EventRow>({ required: true });
const events = useEvents();
</script>

<template>
  <div class="grid gap-2 min-w-0">
    <div class="flex flex-wrap items-center gap-2">
      <OptionSelect
        v-model="row.did"
        label="Event happened"
        :options="{ did: 'Did', 'did not': 'Did not do' }"
      />
      <SuggestInput
        v-model="row.name"
        :options="events?.map((e) => e.name)"
        class="w-44"
        placeholder="Event"
        aria-label="Event"
        maxlength="100"
        required
      />
      <label class="flex items-center gap-2 whitespace-nowrap"
        >at least<Input v-model="row.atLeast" type="number" min="1" class="w-18" required
      /></label>
      <label class="flex items-center gap-2 whitespace-nowrap"
        >at most<Input
          v-model="row.atMost"
          type="number"
          min="1"
          placeholder="Any"
          class="w-18"
        />times</label
      >
      <label
        v-if="!row.sinceStart && !scope?.alwaysSinceStart"
        class="flex items-center gap-2 whitespace-nowrap"
        >in the last<Input
          v-model="row.days"
          type="number"
          min="1"
          max="3650"
          placeholder="All"
          class="w-20"
        />days</label
      >
    </div>
    <label v-if="scope && !scope.alwaysSinceStart" class="flex items-center gap-2">
      <input
        v-model="row.sinceStart"
        type="checkbox"
        class="size-4 shrink-0 accent-primary"
        @change="row.days = ''"
      />
      Only events after the contact entered
    </label>
    <EventFilters v-model="row.where" :event="row.name" />
    <label v-if="scope?.hasEvent" class="grid gap-1.5">
      Same as in the first event
      <Input v-model="row.same" placeholder="order_id" />
    </label>
  </div>
</template>
