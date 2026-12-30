import { useQuery, useQueryClient } from "@tanstack/vue-query";
import { useDebouncedRefHistory, useEventListener, watchDebounced } from "@vueuse/core";
import { computed, ref, watch } from "vue";
import { onBeforeRouteLeave, onBeforeRouteUpdate } from "vue-router";
import type { Journey, JourneyReport } from "@/lib/api";
import { api, ApiError } from "@/lib/api";
import { readJourney, writeJourney } from "@/lib/journey";
import type { JourneyForm } from "@/lib/journey-form";

export function useJourneyDraft(id: string) {
  const client = useQueryClient();
  const queryKey = ["journeys", id];
  const path = `/journeys/${id}`;

  const name = ref("");
  const form = ref<JourneyForm>(readJourney());
  const saved = ref("");
  const failure = ref("");
  const conflict = ref(false);
  let seen = "";
  let running: Promise<void> | undefined;

  const {
    data: journey,
    isPending,
    error,
    refetch,
  } = useQuery({
    queryKey,
    queryFn: () => api<JourneyReport>("GET", path),
    refetchInterval: 10000,
  });

  const current = computed(() =>
    JSON.stringify({ name: name.value.trim(), definition: writeJourney(form.value) }),
  );
  const unsaved = computed(() => !!saved.value && current.value !== saved.value);

  const history = useDebouncedRefHistory(form, {
    deep: true,
    debounce: 300,
    capacity: 100,
    dump: (value) => JSON.stringify(value) as unknown as JourneyForm,
    parse: (value) => JSON.parse(value as unknown as string),
  });

  function commitPending() {
    if (JSON.stringify(form.value) !== (history.last.value.snapshot as unknown)) {
      history.commit();
    }
  }

  function undo() {
    commitPending();
    history.undo();
  }

  function redo() {
    commitPending();
    history.redo();
  }

  function markSaved() {
    saved.value = current.value;
  }

  function adopt(next: Journey) {
    seen = next.updated_at;
    name.value = next.name;
    const text = JSON.stringify(readJourney(next.definition));
    if (text !== JSON.stringify(form.value)) {
      form.value = JSON.parse(text);
      history.commit();
      history.clear();
    }

    markSaved();
  }

  async function store() {
    while (unsaved.value && !conflict.value) {
      const sent = current.value;
      const body = JSON.parse(sent);
      if (!body.name) {
        failure.value = "The name is missing";
        return;
      }

      try {
        const stored = await api<Journey>("PUT", path, { ...body, seen });
        seen = stored.updated_at;
        saved.value = sent;
        failure.value = "";
        client.setQueryData<JourneyReport>(queryKey, (old) => old && { ...old, ...stored });
      } catch (e) {
        failure.value = (e as Error).message;
        conflict.value = e instanceof ApiError && e.status === 409;
        return;
      }
    }
  }

  function flush() {
    running ??= store().finally(() => {
      running = undefined;
    });
    return running;
  }

  async function reload() {
    conflict.value = false;
    failure.value = "";
    const { data } = await refetch();
    if (data) {
      adopt(data);
    }
  }

  async function publish() {
    const published = await api<Journey>("POST", `${path}/publish`);
    seen = published.updated_at;
  }

  async function discard() {
    await flush();
    return api<Journey>("POST", `${path}/discard`);
  }

  function restore(published: Journey) {
    conflict.value = false;
    failure.value = "";
    adopt(published);
  }

  async function leave() {
    await flush();
    return !unsaved.value || window.confirm("Leave without saving your changes?");
  }

  watch(
    journey,
    (next) => {
      const isNewer = !seen || (!!next && new Date(next.updated_at) > new Date(seen));
      if (next && isNewer && !unsaved.value && !running) {
        adopt(next);
      }
    },
    { immediate: true },
  );
  watchDebounced(current, () => unsaved.value && flush(), { debounce: 800 });
  onBeforeRouteLeave(leave);
  onBeforeRouteUpdate(leave);
  useEventListener(window, "beforeunload", (e) => unsaved.value && e.preventDefault());

  return {
    journey,
    isPending,
    error,
    refetch,
    name,
    form,
    current,
    unsaved,
    failure,
    conflict,
    canUndo: history.canUndo,
    canRedo: history.canRedo,
    undo,
    redo,
    markSaved,
    flush,
    reload,
    publish,
    discard,
    restore,
  };
}
