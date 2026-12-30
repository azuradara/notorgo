import { useQuery } from "@tanstack/vue-query";
import { computed } from "vue";
import type { Channel, EventName, ObjectType, Segment, WhatsAppTemplate } from "@/lib/api";
import { api } from "@/lib/api";
import { channelKeys, channels } from "@/lib/channels";

const whatsappReply: EventName = {
  name: "whatsapp_reply",
  fields: ["text", "type", "message_type", "journey", "step", "broadcast", "message_id"],
  last_occurred_at: "",
};

const useList = <Row, List>(path: string, select: (rows: Row[]) => List) =>
  useQuery({
    queryKey: ["names", path],
    queryFn: async () => (await api<{ data: Row[] }>("GET", path)).data,
    select,
    staleTime: 60000,
  }).data;

const uniqueNames = (rows: { name: string }[]) => [...new Set(rows.map((row) => row.name))];

export const useTemplates = (channel: Channel) => useList(channels[channel].templates, uniqueNames);

export const useAllTemplates = () =>
  Object.fromEntries(channelKeys.map((channel) => [channel, useTemplates(channel)])) as Record<
    Channel,
    ReturnType<typeof useTemplates>
  >;

export const useWhatsApp = () =>
  useList(channels.whatsapp.templates, (templates: WhatsAppTemplate[]) => templates);

export const useTopics = () => useList("/topics", uniqueNames);

export const useSegments = () => useList("/segments", uniqueNames);

export const useManualSegments = () =>
  useList("/segments", (segments: Segment[]) =>
    uniqueNames(segments.filter((segment) => !segment.conditions)),
  );

export const useObjectTypes = () => useList("/object-types", (types: ObjectType[]) => types);

export const useAttributes = () => useList("/attributes", (attributes: string[]) => attributes);

export function useEvents() {
  const events = useList("/event-names", (names: EventName[]) => names);
  const whatsappTemplates = useWhatsApp();

  return computed(() => {
    const hasReply = events.value?.some((event) => event.name === whatsappReply.name);
    if (!events.value || !whatsappTemplates.value?.length || hasReply) {
      return events.value;
    }

    return [...events.value, whatsappReply];
  });
}
