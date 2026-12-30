import { useQuery } from "@tanstack/vue-query";
import { computed } from "vue";
import type { Broadcast, BroadcastReport, Page } from "@/lib/api";
import { api } from "@/lib/api";
import { formatRate } from "@/lib/format";

export const useBroadcast = (id: () => string, enabled = () => true) =>
  useQuery({
    queryKey: ["broadcast", id],
    queryFn: () => api<BroadcastReport>("GET", `/broadcasts/${id()}`),
    enabled: () => !!id() && enabled(),
    refetchInterval: (q) => (q.state.data?.status === "sending" ? 2000 : 15000),
  });

export const useBroadcasts = () =>
  useQuery({
    queryKey: ["broadcasts", "latest"],
    queryFn: () => api<Page<Broadcast>>("GET", "/broadcasts?limit=20"),
    refetchInterval: 10000,
  });

export function useActiveBroadcast() {
  const { data } = useBroadcasts();
  const id = computed(() => data.value?.data.find((b) => b.status === "sending")?.id ?? "");
  const { data: report } = useBroadcast(() => id.value);

  return computed(() => {
    if (!id.value || !report.value?.recipients) {
      return "";
    }

    return formatRate(report.value.stats.sent, report.value.recipients);
  });
}
