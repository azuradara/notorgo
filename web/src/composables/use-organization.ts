import { useQuery } from "@tanstack/vue-query";
import type { Organization } from "@/lib/api";
import { api } from "@/lib/api";

export const useOrganization = () =>
  useQuery({
    queryKey: ["organization"],
    queryFn: () => api<Organization & { logo_url: string }>("GET", "/organization"),
    staleTime: Infinity,
  }).data;
