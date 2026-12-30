<script setup lang="ts">
import { computed, reactive, watch } from "vue";
import FormDialog from "@/components/form-dialog.vue";
import FormField from "@/components/form-field.vue";
import PickField from "@/components/pick-field.vue";
import SegmentedControl from "@/components/segmented-control.vue";
import UtmFields from "@/components/utm-fields.vue";
import WhatsAppFields from "@/components/whatsapp/whatsapp-fields.vue";
import { useAction } from "@/composables/use-action";
import { useAllTemplates, useSegments, useTopics } from "@/composables/use-names";
import type { Broadcast, Channel, UtmTags } from "@/lib/api";
import { api } from "@/lib/api";
import { channelNames } from "@/lib/channels";

const props = defineProps<{ broadcast?: Broadcast }>();
const emit = defineEmits<{ saved: [id: string] }>();
const open = defineModel<boolean>("open", { required: true });
const segments = useSegments();
const topics = useTopics();
const templates = useAllTemplates();

const form = reactive({
  name: "",
  channel: "email" as Channel,
  segment: "",
  topic: "",
  template: "",
  data: {} as Record<string, unknown>,
  utm: {} as UtmTags,
});
const channel = computed({
  get: () => form.channel,
  set: (value) => Object.assign(form, { channel: value, template: "", data: {} }),
});
const whatsapp = computed({
  get: () => ({ template: form.template, topic: form.topic, data: form.data }),
  set: (value) => Object.assign(form, value),
});

const { mutate: save, isPending } = useAction(
  () => {
    const { broadcast } = props;
    if (!broadcast) {
      return api<Broadcast>("POST", "/broadcasts", form);
    }

    const { id, channel, from, reply_to } = broadcast;
    return api<Broadcast>("PUT", `/broadcasts/${id}`, {
      ...form,
      ...(channel === form.channel && { from, reply_to }),
    });
  },
  (saved) => {
    open.value = false;
    emit("saved", saved.id);
  },
);

watch(open, () => {
  const { broadcast } = props;
  Object.assign(form, {
    name: broadcast?.name ?? "",
    channel: broadcast?.channel ?? "email",
    segment: broadcast?.segment ?? "",
    topic: broadcast?.topic ?? "",
    template: broadcast?.template ?? "",
    data: { ...broadcast?.data },
    utm: { ...broadcast?.utm },
  });
});
</script>

<template>
  <FormDialog
    v-model:open="open"
    :title="broadcast ? 'Edit broadcast' : 'Create broadcast'"
    :disabled="isPending || !form.segment || !form.topic || !form.template"
    @submit="save()"
  >
    <SegmentedControl
      v-model="channel"
      label="Channel"
      :options="channelNames"
      class="justify-self-start"
    />
    <FormField v-model="form.name" label="Name" maxlength="100" required />
    <PickField
      v-model="form.segment"
      label="Segment"
      :options="segments ?? []"
      empty="No segments"
    />
    <WhatsAppFields v-if="form.channel === 'whatsapp'" v-model="whatsapp" broadcast />
    <template v-else>
      <PickField v-model="form.topic" label="Topic" :options="topics ?? []" empty="No topics" />
      <PickField
        v-model="form.template"
        label="Template"
        :options="templates[form.channel].value ?? []"
        empty="No templates"
      />
      <UtmFields v-if="form.channel === 'email'" v-model="form.utm" campaign="Broadcast name" />
    </template>
  </FormDialog>
</template>
