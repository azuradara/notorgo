import { keepPreviousData, useQuery } from "@tanstack/vue-query";
import type { LoggedEvent, Page } from "@/lib/api";
import { api, query } from "@/lib/api";

export const useLatestEvents = (params: () => { contact?: string; name?: string; limit: number }) =>
  useQuery({
    queryKey: ["events", "latest", params],
    queryFn: () => api<Page<LoggedEvent>>("GET", `/events?${query(params())}`),
    placeholderData: keepPreviousData,
    refetchInterval: 5000,
  });
