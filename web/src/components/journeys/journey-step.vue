<script setup lang="ts">
import { useId } from "vue";
import FormField from "@/components/form-field.vue";
import JourneyAttributes from "@/components/journeys/journey-attributes.vue";
import JourneyDelivery from "@/components/journeys/journey-delivery.vue";
import JourneyEmail from "@/components/journeys/journey-email.vue";
import JourneyNumbers from "@/components/journeys/journey-numbers.vue";
import JourneyPaths from "@/components/journeys/journey-paths.vue";
import JourneyPush from "@/components/journeys/journey-push.vue";
import JourneyWait from "@/components/journeys/journey-wait.vue";
import JourneyWindow from "@/components/journeys/journey-window.vue";
import PickField from "@/components/pick-field.vue";
import SegmentGroup from "@/components/segments/segment-group.vue";
import SegmentedControl from "@/components/segmented-control.vue";
import { Label } from "@/components/ui/label";
import WhatsAppFields from "@/components/whatsapp/whatsapp-fields.vue";
import { useManualSegments } from "@/composables/use-names";
import type { StepCounts, UtmTags } from "@/lib/api";
import type { StepForm } from "@/lib/journey-form";
import { kinds, sendsMessage } from "@/lib/journey-form";
import type { JourneyScope } from "@/lib/segment";

defineProps<{
  scope: JourneyScope;
  selected: string;
  journey: string;
  trigger: string;
  campaign: string;
  utm: UtmTags;
  counts?: StepCounts;
}>();
const step = defineModel<StepForm>({ required: true });
const segments = useManualSegments();
const textId = useId();
</script>

<template>
  <h2 class="font-medium">{{ kinds[step.kind] }}</h2>
  <FormField
    v-if="step.kind !== 'exit'"
    v-model="step.name"
    label="Name"
    :placeholder="kinds[step.kind]"
    maxlength="100"
  />

  <JourneyEmail
    v-if="step.kind === 'send'"
    v-model="step.message"
    :trigger="trigger"
    :campaign="campaign"
    :utm="utm"
  />
  <WhatsAppFields v-else-if="step.kind === 'whatsapp'" v-model="step.message" />
  <div v-else-if="step.kind === 'reply'" class="grid gap-2">
    <Label :for="textId">Text</Label>
    <textarea
      :id="textId"
      v-model="step.text"
      maxlength="4096"
      dir="auto"
      :aria-describedby="`${textId}-hint`"
      class="field-sizing-content min-h-24 w-full rounded-md border bg-transparent px-3 py-2 outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"
    />
    <p :id="`${textId}-hint`" class="text-sm text-muted-foreground">
      Only sent within 24 hours of the last WhatsApp message from the contact.
    </p>
  </div>
  <JourneyPush v-else-if="step.kind === 'push'" v-model="step.message" :trigger="trigger" />

  <JourneyDelivery v-if="sendsMessage(step)" v-model="step" />
  <JourneyWait v-else-if="step.kind === 'wait' || step.kind === 'wait_until'" v-model="step" />
  <JourneyWindow v-else-if="step.kind === 'window'" v-model="step" />
  <JourneyAttributes
    v-else-if="step.kind === 'update'"
    v-model="step.attributes"
    :object="scope.object"
  />
  <div v-else-if="step.kind === 'membership'" class="grid gap-4">
    <SegmentedControl
      v-model="step.action"
      label="Action"
      :options="{ add: 'Add', remove: 'Remove' }"
      class="justify-self-start"
    />
    <PickField
      v-model="step.segment"
      label="Manual segment"
      :options="segments ?? []"
      empty="No manual segments"
    />
  </div>
  <FormField
    v-else-if="step.kind === 'webhook'"
    v-model="step.url"
    label="URL"
    type="url"
    placeholder="https://example.com/hooks/journeys"
    maxlength="2000"
  />
  <p v-else-if="step.kind === 'exit'" class="text-muted-foreground">
    The contact leaves the journey here.
  </p>

  <template v-if="step.paths.length">
    <p v-if="step.kind !== 'split'" class="text-sm text-muted-foreground">
      The contact takes the first path that matches.
    </p>
    <label v-else class="flex items-center gap-2">
      <input v-model="step.same" type="checkbox" class="size-4 shrink-0 accent-primary" />
      Same path when a contact enters again
    </label>
    <JourneyPaths v-model="step" :scope="scope" :selected="selected" />
  </template>

  <section v-if="step.kind !== 'exit'" class="grid gap-3 border-t pt-4">
    <h3 class="font-medium">Only if</h3>
    <p class="text-sm text-muted-foreground">
      Contacts who do not match skip this step and go to the next one.
    </p>
    <SegmentGroup v-model="step.only" :scope="scope" />
  </section>

  <JourneyNumbers v-if="counts" :journey="journey" :counts="counts" />
</template>
