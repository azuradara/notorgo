import { computed } from "vue";

export function useNeighbors(rows: () => { id: string | number }[], selected: () => string) {
  const ids = computed(() => rows().map((row) => String(row.id)));
  const index = computed(() => ids.value.indexOf(selected()));
  const previous = computed(() => ids.value[index.value - 1]);
  const next = computed(() => (index.value < 0 ? undefined : ids.value[index.value + 1]));

  return { previous, next };
}
