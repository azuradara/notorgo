import { useQuery } from "@tanstack/vue-query";
import type { Journey, Page } from "@/lib/api";
import { api, query } from "@/lib/api";

export const useJourneys = (enabled = () => true) =>
  useQuery({
    queryKey: ["journeys", "all"],
    queryFn: async () => {
      const journeys: Journey[] = [];
      let page: Page<Journey>;
      do {
        const params = query({ limit: 100, after: journeys.at(-1)?.id });
        page = await api<Page<Journey>>("GET", `/journeys?${params}`);
        journeys.push(...page.data);
      } while (page.has_more);

      return journeys;
    },
    enabled,
    refetchInterval: 30000,
  });
