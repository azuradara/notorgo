import { useTitle } from "@vueuse/core";
import type { MaybeRefOrGetter } from "vue";
import { toValue } from "vue";
import { useOrganization } from "@/composables/use-organization";

export function usePageTitle(page: MaybeRefOrGetter<string>) {
  const organization = useOrganization();
  useTitle(() => {
    const parts = [organization.value?.name, toValue(page), "Notorgo"];
    return parts.filter(Boolean).join(" · ");
  });
}
