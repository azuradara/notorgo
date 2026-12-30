<script setup lang="ts">
import type { MergeTag } from "@templatical/types";
import { useId, useTemplateRef } from "vue";
import { Button } from "@/components/ui/button";
import { useSession } from "@/composables/use-session";

const props = defineProps<{
  saved: boolean;
  canRemove: boolean;
  pick: () => Promise<MergeTag | null>;
}>();
const version = defineModel<{ locale: string; subject: string }>({ required: true });
const title = defineModel<string>("title", { required: true });
defineEmits<{ remove: [] }>();

const id = useId();
const { canWrite } = useSession();
const input = useTemplateRef<HTMLInputElement>("subject");

async function insertField() {
  const { selectionStart, selectionEnd } = input.value!;
  const tag = await props.pick();
  if (tag) {
    const { subject } = version.value;
    version.value.subject =
      subject.slice(0, selectionStart!) + tag.value + subject.slice(selectionEnd!);
  }
}
</script>

<template>
  <fieldset :disabled="!canWrite" class="shrink-0 divide-y border-b">
    <label v-if="!saved" class="grid h-11 grid-cols-[6.5rem_minmax(0,1fr)_auto] items-center">
      <span class="pl-4 text-muted-foreground">Name</span>
      <input
        v-model="title"
        class="font-mono h-full bg-transparent outline-none placeholder:text-muted-foreground/60"
        placeholder="order_confirmation"
        pattern="[a-z0-9_]+"
        title="Lowercase letters, digits and underscores"
        maxlength="100"
        autocapitalize="off"
        spellcheck="false"
        required
      />
      <span class="px-4 text-[13px] text-muted-foreground max-sm:hidden"
        >Cannot be changed later</span
      >
    </label>
    <div class="grid h-11 grid-cols-[6.5rem_minmax(0,1fr)_auto] items-center">
      <label :for="`${id}-locale`" class="pl-4 text-muted-foreground">Language</label>
      <input
        :id="`${id}-locale`"
        v-model="version.locale"
        class="h-full bg-transparent outline-none placeholder:text-muted-foreground/60"
        placeholder="fr"
        autocapitalize="off"
        spellcheck="false"
        required
      />
      <Button
        v-if="canRemove"
        type="button"
        variant="ghost"
        size="sm"
        class="mr-2"
        @click="$emit('remove')"
        >Remove language</Button
      >
    </div>
    <div class="grid h-11 grid-cols-[6.5rem_minmax(0,1fr)_auto] items-center">
      <label :for="`${id}-subject`" class="pl-4 text-muted-foreground">Subject</label>
      <input
        :id="`${id}-subject`"
        ref="subject"
        v-model="version.subject"
        name="subject"
        class="h-full min-w-0 bg-transparent font-medium outline-none"
        maxlength="998"
        dir="auto"
        required
      />
      <Button type="button" variant="ghost" size="sm" class="mr-2" @click="insertField()"
        >Insert field</Button
      >
    </div>
  </fieldset>
</template>
