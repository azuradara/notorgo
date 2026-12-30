import { useQuery } from "@tanstack/vue-query";
import { computed, ref, watch } from "vue";
import type { Contact, ContactEvent } from "@/lib/api";
import { api } from "@/lib/api";

export function useSample(preferred = () => "") {
  const contact = ref<Contact | null>(null);
  const event = ref("");

  const { data: events } = useQuery({
    queryKey: ["contacts", () => contact.value?.id, "events", "sample"],
    queryFn: async () => {
      const id = encodeURIComponent(contact.value!.id);
      const { data: latest } = await api<{ data: ContactEvent[] }>(
        "GET",
        `/contacts/${id}/events?limit=100`,
      );
      return Object.fromEntries(latest.reverse().map((e) => [e.name, e.data]));
    },
    enabled: () => !!contact.value,
  });
  const data = computed(() => events.value?.[event.value]);

  watch(events, (found = {}) => {
    if (!(event.value in found)) {
      event.value = preferred() in found ? preferred() : "";
    }
  });

  return { contact, event, events, data };
}

export function testData(json: string, event?: Record<string, unknown>) {
  try {
    return { ...(event && { event }), ...JSON.parse(json || "{}") };
  } catch {
    throw new Error("The test data is not valid JSON");
  }
}
