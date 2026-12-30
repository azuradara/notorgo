import { computed, ref } from "vue";

export function useSearch<T>(rows: () => T[], texts: (row: T) => string[]) {
  const search = ref("");
  const found = computed(() => {
    const wanted = search.value.trim().toLowerCase();
    return rows().filter((row) => texts(row).some((t) => t.toLowerCase().includes(wanted)));
  });
  return { search, found };
}
