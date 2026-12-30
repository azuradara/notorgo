import { QueryCache, QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { useDark } from "@vueuse/core";
import { createApp } from "vue";
import App from "@/app.vue";
import { useSession } from "@/composables/use-session";
import { ApiError } from "@/lib/api";
import { router } from "@/router";
import "@fontsource/almarai/arabic-400.css";
import "@fontsource/almarai/arabic-700.css";
import "@fontsource-variable/paper-mono";
import "virtual:uno.css";
import "@/style.css";

useDark({ storageKey: null });

function logoutWhenExpired(error: Error) {
  const { user } = useSession();
  if (error instanceof ApiError && error.status === 401 && user.value) {
    user.value = null;
    void router.push({ path: "/login", query: { next: router.currentRoute.value.fullPath } });
  }
}

function shouldRetry(failures: number, error: Error) {
  const isRefused = error instanceof ApiError && error.status < 500;
  return !isRefused && failures < 2;
}

const queryClient = new QueryClient({
  queryCache: new QueryCache({ onError: logoutWhenExpired }),
  defaultOptions: { queries: { retry: shouldRetry } },
});

createApp(App).use(router).use(VueQueryPlugin, { queryClient }).mount("#app");
