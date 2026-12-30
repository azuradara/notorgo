<script setup lang="ts">
import { useId } from "vue";
import ContactPicker from "@/components/contacts/contact-picker.vue";
import OptionSelect from "@/components/option-select.vue";
import { Label } from "@/components/ui/label";
import type { Contact } from "@/lib/api";

defineProps<{ events?: Record<string, unknown> }>();
const contact = defineModel<Contact | null>("contact", { required: true });
const event = defineModel<string>("event", { default: "" });
const id = useId();
</script>

<template>
  <div class="grid content-start gap-2">
    <Label :for="id">Contact</Label>
    <ContactPicker :id="id" v-model="contact" />
  </div>
  <div v-if="events && Object.keys(events).length" class="grid content-start gap-2">
    <span class="text-sm leading-none font-medium">Event</span>
    <OptionSelect
      v-model="event"
      class="w-full"
      label="Event"
      :options="Object.keys(events)"
      handles
      placeholder="Select an event"
    />
  </div>
</template>
