import { keepPreviousData, useQuery } from "@tanstack/vue-query";
import type { Stats } from "@/lib/api";
import { api, query } from "@/lib/api";

export const sources = { broadcast: "Broadcasts", journey: "Journeys", api: "API" };
export type Source = keyof typeof sources;
export type SourceStats = Stats & { source: Source };

async function loadSource(days: number, source: Source): Promise<SourceStats[]> {
  const params = query({ days, source });
  const { data } = await api<{ data: Stats[] }>("GET", `/messages/stats?${params}`);
  return data.map((stats) => ({ ...stats, source }));
}

async function load(days: number) {
  const keys = Object.keys(sources) as Source[];
  const lists = await Promise.all(keys.map((source) => loadSource(days, source)));
  return lists.flat();
}

export const useStats = (days: () => string) =>
  useQuery({
    queryKey: ["stats", days],
    queryFn: () => load(Number(days())),
    placeholderData: keepPreviousData,
    refetchInterval: 15000,
  });

export const useLongStats = (days: () => string) =>
  useQuery({
    queryKey: ["stats", "long", days],
    queryFn: () => load(Number(days()) * 2),
    refetchInterval: 60000,
  });
