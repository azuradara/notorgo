import { useQuery } from "@tanstack/vue-query";
import type { Channel, Content, PushContent } from "@/lib/api";
import { api } from "@/lib/api";
import { channels } from "@/lib/channels";
import { pickLocale } from "@/lib/locale";

const useVersion = <T>(channel: Channel, name: () => string) =>
  useQuery({
    queryKey: ["templates", channel, name],
    queryFn: () =>
      api<{ locales: Record<string, T> }>(
        "GET",
        `${channels[channel].templates}/${encodeURIComponent(name())}`,
      ),
    select: ({ locales }) => pickLocale(locales),
    enabled: () => !!name(),
    staleTime: 60000,
    retry: false,
  });

export const useTemplate = (name: () => string) => useVersion<Content>("email", name);
export const usePushTemplate = (name: () => string) => useVersion<PushContent>("push", name);
