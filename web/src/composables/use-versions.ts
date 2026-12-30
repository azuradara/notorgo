import type { Ref } from "vue";
import { computed, ref } from "vue";
import { useUnsaved } from "@/composables/use-unsaved";

export function useVersions<T extends { locale: string }>(initial: T[]) {
  const versions = ref(initial) as Ref<T[]>;
  const selected = ref(0);
  const version = computed(() => versions.value[selected.value]!);
  const current = computed(() => JSON.stringify(versions.value));
  const saved = ref(current.value);
  useUnsaved(() => current.value !== saved.value);

  function load(list: T[]) {
    if (current.value !== saved.value) {
      return;
    }

    const { locale } = version.value;
    const index = list.findIndex((v) => v.locale === locale);
    versions.value = list;
    selected.value = Math.max(index, 0);
    saved.value = current.value;
  }

  function add(copy: T) {
    versions.value.push(copy);
    selected.value = versions.value.length - 1;
  }

  function drop() {
    versions.value.splice(selected.value, 1);
    selected.value = 0;
  }

  return { versions, selected, version, current, saved, load, add, drop };
}

export function byLocale<T>(entries: (readonly [string, T])[]) {
  const locales = Object.fromEntries(entries);
  if (Object.keys(locales).length < entries.length) {
    throw new Error("Two versions have the same language");
  }

  return locales;
}
