import { keepPreviousData, useQuery } from "@tanstack/vue-query";
import { computed } from "vue";
import { addCounts, barHours, groupHours, timezone } from "@/lib/activity";
import type { EventActivity } from "@/lib/api";
import { api, query } from "@/lib/api";

type Counts = Record<string, number>;

async function load(days: string, contact?: string) {
  const params = query({ days, timezone, contact });
  const { data } = await api<{ data: EventActivity[] }>("GET", `/events/activity?${params}`);
  return data;
}

const addActivity = (total: EventActivity, row: EventActivity) => ({
  at: total.at,
  events: addCounts(total.events, row.events),
});

const countByName = (rows: EventActivity[]) =>
  rows.reduce<Counts>((total, row) => addCounts(total, row.events), {});

const sortByCount = (counts: Counts) =>
  Object.entries(counts).sort(
    ([nameA, countA], [nameB, countB]) => countB - countA || nameA.localeCompare(nameB),
  );

export function useEventActivity(days: () => string, contact?: string) {
  const { data } = useQuery({
    queryKey: ["events", "activity", days, contact],
    queryFn: async () => {
      const hours = barHours(Number(days()));
      const rows = groupHours(await load(days(), contact), hours, addActivity);
      return { days: days(), hours, rows, counts: sortByCount(countByName(rows)) };
    },
    placeholderData: keepPreviousData,
    refetchInterval: 15000,
  });
  return data;
}

export function useEventColors() {
  const { data } = useQuery({
    queryKey: ["events", "colors"],
    queryFn: async () => {
      const counts = countByName(await load("30"));
      return sortByCount(counts).map(([name]) => name);
    },
    staleTime: Infinity,
  });
  const top = computed(() => (data.value ?? []).slice(0, 16));
  const color = (name: string) => `bg-event-${top.value.indexOf(name) + 1}`;

  return { top, color };
}
