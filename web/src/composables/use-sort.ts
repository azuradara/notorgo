import { computed, ref } from "vue";

export interface Sort {
  key: string;
  up: boolean;
}

type Value = string | number | null | undefined;

function compare(a: Value, b: Value, up: boolean) {
  if (a == null || b == null) {
    return Number(a == null) - Number(b == null);
  }

  const order =
    typeof a === "number" && typeof b === "number" ? a - b : String(a).localeCompare(String(b));
  return up ? order : -order;
}

export function useSort<T>(rows: () => T[], values: Record<string, (row: T) => Value>) {
  const sort = ref<Sort>();
  const sorted = computed(() => {
    if (!sort.value) {
      return rows();
    }

    const { key, up } = sort.value;
    return rows()
      .map((row) => ({ row, value: values[key]!(row) }))
      .sort((a, b) => compare(a.value, b.value, up))
      .map(({ row }) => row);
  });
  return { sort, sorted };
}
