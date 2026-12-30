<script setup lang="ts">
import { keepPreviousData, useQuery } from "@tanstack/vue-query";
import { refDebounced } from "@vueuse/core";
import {
  ComboboxAnchor,
  ComboboxCancel,
  ComboboxContent,
  ComboboxInput,
  ComboboxItem,
  ComboboxPortal,
  ComboboxRoot,
  ComboboxViewport,
} from "reka-ui";
import { ref } from "vue";
import type { Contact, Page } from "@/lib/api";
import { api, query } from "@/lib/api";

defineOptions({ inheritAttrs: false });
withDefaults(defineProps<{ placeholder?: string }>(), { placeholder: "Name, email or ID" });
const model = defineModel<Contact | null>({ required: true });
const open = ref(false);
const text = ref("");
const typed = refDebounced(text, 200);
const { data: found } = useQuery({
  queryKey: ["contacts", "pick", typed],
  queryFn: () =>
    api<Page<Contact>>("GET", `/contacts?${query({ search: typed.value.trim(), limit: 8 })}`),
  enabled: open,
  placeholderData: keepPreviousData,
});

const name = (contact?: Contact | null) => contact?.email ?? contact?.id ?? "";

function clear() {
  model.value = null;
  text.value = "";
}
</script>

<template>
  <ComboboxRoot v-model="model" v-model:open="open" ignore-filter open-on-click by="id">
    <ComboboxAnchor
      class="flex h-9 items-center gap-2 rounded-md border bg-background px-3 focus-within:ring-2 focus-within:ring-ring"
    >
      <span class="i-lucide-search size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
      <ComboboxInput
        v-bind="$attrs"
        v-model="text"
        :display-value="name"
        :placeholder="placeholder"
        class="min-w-0 flex-1 bg-transparent outline-none placeholder:text-muted-foreground"
        @keydown.enter.prevent
      />
      <ComboboxCancel
        v-if="model"
        aria-label="Clear"
        class="grid rounded-sm text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
        @click="clear()"
        ><span class="i-lucide-x size-4" aria-hidden="true"
      /></ComboboxCancel>
    </ComboboxAnchor>
    <ComboboxPortal>
      <ComboboxContent
        position="popper"
        :side-offset="4"
        class="z-50 w-(--reka-combobox-trigger-width) rounded-md border bg-popover p-1 shadow-md"
      >
        <ComboboxViewport>
          <p v-if="found && !found.data.length" class="px-2 py-1.5 text-muted-foreground">
            No contacts found
          </p>
          <ComboboxItem
            v-for="contact in found?.data"
            :key="contact.id"
            :value="contact"
            class="flex cursor-pointer items-baseline justify-between gap-3 rounded-sm px-2 py-1.5 outline-none data-[highlighted]:bg-accent"
          >
            <span class="truncate">{{ name(contact) }}</span>
            <span v-if="contact.email" class="shrink-0 text-[13px] text-muted-foreground">{{
              contact.id
            }}</span>
          </ComboboxItem>
        </ComboboxViewport>
      </ComboboxContent>
    </ComboboxPortal>
  </ComboboxRoot>
</template>
