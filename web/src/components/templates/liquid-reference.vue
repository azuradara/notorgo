<script setup lang="ts">
import { useClipboard } from "@vueuse/core";
import { computed, ref } from "vue";
import { toast } from "vue-sonner";
import { Input } from "@/components/ui/input";
import { Sheet, SheetContent, SheetTitle } from "@/components/ui/sheet";
import { useAttributes, useEvents, useObjectTypes } from "@/composables/use-names";
import { useOrganization } from "@/composables/use-organization";
import type { Contact } from "@/lib/api";
import type { Samples } from "@/lib/liquid-reference";
import { liquidReference } from "@/lib/liquid-reference";

const props = defineProps<{ contact: Contact | null; samples?: Samples }>();
const open = defineModel<boolean>("open", { required: true });
const attributes = useAttributes();
const events = useEvents();
const types = useObjectTypes();
const organization = useOrganization();
const { copy } = useClipboard({ legacy: true });
const search = ref("");
const groups = computed(() => {
  const words = search.value.toLowerCase().trim();
  const all = liquidReference(
    attributes.value ?? [],
    events.value ?? [],
    types.value ?? [],
    organization.value,
    props.contact,
    props.samples,
  );
  return all
    .map((group) => ({
      ...group,
      items: group.items.filter(({ code, text = "" }) =>
        `${group.title} ${code} ${text}`.toLowerCase().includes(words),
      ),
    }))
    .filter((group) => group.items.length);
});

async function copyCode(code: string) {
  await copy(code);
  toast.success("Copied");
}
</script>

<template>
  <Sheet v-model:open="open" :modal="false">
    <SheetContent
      class="w-full gap-0 sm:max-w-88"
      :aria-describedby="undefined"
      @interact-outside.prevent
    >
      <div class="grid gap-3 border-b p-4">
        <SheetTitle class="text-sm">Liquid reference</SheetTitle>
        <Input v-model="search" type="search" aria-label="Search" placeholder="Search" />
      </div>
      <div class="grid content-start gap-5 overflow-y-auto p-4">
        <p v-if="!groups.length" class="text-muted-foreground">No results</p>
        <section v-for="group in groups" :key="group.title" class="grid gap-1">
          <h3 class="flex items-baseline justify-between gap-3 font-medium">
            <span class="truncate">{{ group.title }}</span>
            <span v-if="group.where" class="shrink-0 text-xs font-normal text-muted-foreground">{{
              group.where
            }}</span>
          </h3>
          <button
            v-for="item in group.items"
            :key="item.code"
            type="button"
            class="group -mx-2 grid gap-0.5 rounded-md px-2 py-1.5 text-left outline-none transition-colors hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring"
            :aria-label="`Copy ${item.code}`"
            @click="copyCode(item.code)"
          >
            <span class="flex items-start gap-2">
              <code class="min-w-0 flex-1 font-mono text-xs break-words">{{ item.code }}</code>
              <span
                class="i-lucide-copy mt-px size-3.5 shrink-0 text-muted-foreground opacity-0 group-hover:opacity-100 group-focus-visible:opacity-100"
                aria-hidden="true"
              />
            </span>
            <span v-if="item.text" class="truncate text-[13px] text-muted-foreground">{{
              item.text
            }}</span>
          </button>
        </section>
      </div>
    </SheetContent>
  </Sheet>
</template>
