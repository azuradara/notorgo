import { useSession } from "@/composables/use-session";

const { defaultLocale } = useSession();

export const pickLocale = <T>(locales: Record<string, T>) =>
  locales[defaultLocale.value] ?? Object.values(locales)[0];
