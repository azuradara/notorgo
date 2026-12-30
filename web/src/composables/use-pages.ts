import { keepPreviousData, useQuery } from "@tanstack/vue-query";
import { computed, reactive, ref, toValue, watch } from "vue";
import type { Page } from "@/lib/api";
import { api, query } from "@/lib/api";

export interface Pager {
  page: number;
  more: boolean;
  next: () => void;
  previous: () => void;
}

interface PagesOptions {
  params?: () => Record<string, string | undefined>;
  body?: () => object;
  poll?: boolean | (() => boolean);
  enabled?: () => boolean;
  limit?: number;
}

export function usePages<T>(
  path: () => string,
  cursorOf: (row: T) => string,
  { params = () => ({}), body, poll = false, enabled = () => true, limit = 25 }: PagesOptions = {},
) {
  const cursors = ref<string[]>([]);
  const cursor = computed(() => cursors.value.at(-1));
  const pathAfter = (after?: string) => `${path()}?${query({ ...params(), limit, after })}`;
  const source = computed(() => (body ? `${path()} ${JSON.stringify(body())}` : pathAfter()));
  watch(source, () => (cursors.value = []), { flush: "sync" });

  function load() {
    return body
      ? api<Page<T>>("POST", path(), { ...body(), limit, after: cursor.value })
      : api<Page<T>>("GET", pathAfter(cursor.value));
  }

  const { data, ...list } = useQuery({
    queryKey: ["pages", source, cursor],
    queryFn: async () => {
      const page = cursors.value.length + 1;
      return { ...(await load()), page };
    },
    refetchInterval: () => (toValue(poll) ? 5000 : false),
    placeholderData: keepPreviousData,
    enabled,
  });
  const rows = computed(() => data.value?.data ?? []);

  function next() {
    if (list.isPlaceholderData.value) {
      return;
    }

    cursors.value.push(cursorOf(rows.value.at(-1)!));
    window.scrollTo(0, 0);
  }

  function previous() {
    cursors.value.pop();
    window.scrollTo(0, 0);
  }

  const pager: Pager = reactive({
    page: computed(() => data.value?.page ?? 1),
    more: computed(() => !!data.value?.has_more),
    next,
    previous,
  });
  return { ...list, rows, pager };
}
