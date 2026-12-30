import { computed, shallowRef } from "vue";
import type { Visitor } from "@/lib/api";
import { api, ApiError } from "@/lib/api";

const user = shallowRef<Visitor | null>();

async function loadVisitor() {
  try {
    return await api<Visitor>("GET", "/session");
  } catch (e) {
    if (e instanceof ApiError && e.status === 401) {
      return null;
    }

    throw e;
  }
}

export function useSession() {
  return {
    user,
    isAdmin: computed(() => user.value?.role === "admin"),
    canWrite: computed(() => !!user.value && user.value.role !== "viewer"),
    defaultLocale: computed(() => user.value?.default_locale ?? ""),
    async load() {
      if (user.value === undefined) {
        user.value = await loadVisitor();
      }

      return user.value;
    },
  };
}
