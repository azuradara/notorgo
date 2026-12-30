<script setup lang="ts">
import { computed } from "vue";
import DataPanel from "@/components/data-panel.vue";
import PushPreview from "@/components/push/push-preview.vue";
import TemplateFrame from "@/components/templates/template-frame.vue";
import WhatsAppPreview from "@/components/whatsapp/whatsapp-preview.vue";
import { useWhatsApp } from "@/composables/use-names";
import type { Broadcast, BroadcastPreview, Content, PushContent } from "@/lib/api";
import { channels } from "@/lib/channels";
import { contactLink } from "@/lib/format";
import { readVersion } from "@/lib/whatsapp";

const props = defineProps<{
  broadcast: Broadcast;
  preview?: BroadcastPreview;
  email?: Content;
  notification?: PushContent;
  isCounting: boolean;
}>();
const templates = useWhatsApp();
const whatsapp = computed(() =>
  props.broadcast.channel === "whatsapp"
    ? templates.value?.find((t) => t.name === props.broadcast.template)
    : undefined,
);
const text = computed(() => props.email?.text ?? whatsapp.value?.text);
</script>

<template>
  <DataPanel :title="channels[broadcast.channel].label" flush>
    <template #actions
      ><RouterLink
        :to="`/templates/${broadcast.channel}/${broadcast.template}`"
        class="text-link truncate text-[13px]"
        ><span class="font-mono">{{ broadcast.template }}</span></RouterLink
      ></template
    >
    <TemplateFrame v-if="email?.html" :html="email.html" title="Email content" class="h-130" />
    <div v-else-if="notification" class="p-4">
      <PushPreview :content="notification" />
    </div>
    <WhatsAppPreview v-else-if="whatsapp?.content" :version="readVersion(whatsapp)" />
    <pre v-else-if="text" class="whitespace-pre-wrap break-words p-4 font-sans" dir="auto">{{
      text
    }}</pre>
    <div v-else class="grid h-130 place-items-center">
      <p v-if="isCounting" class="text-muted-foreground">Counting recipients</p>
    </div>
    <p v-if="preview" class="border-t px-4 py-2.5 text-[13px] text-muted-foreground">
      Filled in for contact
      <RouterLink :to="contactLink(preview.contact_id)" class="text-link">{{
        preview.email ?? preview.phone ?? preview.contact_id
      }}</RouterLink>
    </p>
  </DataPanel>
</template>
