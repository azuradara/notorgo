<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed, ref } from "vue";
import { toast } from "vue-sonner";
import DataPanel from "@/components/data-panel.vue";
import FormDialog from "@/components/form-dialog.vue";
import FormField from "@/components/form-field.vue";
import ListState from "@/components/list-state.vue";
import PageHeader from "@/components/page-header.vue";
import { Button } from "@/components/ui/button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useAction } from "@/composables/use-action";
import { useSession } from "@/composables/use-session";
import { byLocale } from "@/composables/use-versions";
import type { Topic } from "@/lib/api";
import { api } from "@/lib/api";
import { pickLocale } from "@/lib/locale";

const defaults = {
  subscribed: "Contacts get it until they unsubscribe",
  unsubscribed: "Contacts get it once they subscribe",
};
const { canWrite, defaultLocale } = useSession();
const { data, isPending, error, refetch } = useQuery({
  queryKey: ["topics"],
  queryFn: () => api<{ data: Topic[] }>("GET", "/topics"),
});
const topics = computed(() => data.value?.data ?? []);

const isEditing = ref(false);
const isSaved = ref(false);
const name = ref("");
const defaultState = ref<Topic["default"]>("subscribed");
const translations = ref<{ locale: string; title: string; description: string }[]>([]);
const { mutate: save, isPending: isSaving } = useAction(
  () =>
    api("PUT", `/topics/${name.value}`, {
      default: defaultState.value,
      locales: byLocale(translations.value.map(({ locale, ...texts }) => [locale, texts] as const)),
    }),
  () => {
    isEditing.value = false;
    toast.success("Topic saved");
  },
);

function edit(topic?: Topic) {
  const locales = topic?.locales ?? { [defaultLocale.value]: { title: "" } };
  isSaved.value = !!topic;
  name.value = topic?.name ?? "";
  defaultState.value = topic?.default ?? "subscribed";
  translations.value = Object.entries(locales).map(([locale, texts]) => ({
    locale,
    title: texts.title,
    description: texts.description ?? "",
  }));
  isEditing.value = true;
}
</script>

<template>
  <PageHeader title="Topics">
    <Button v-if="canWrite" @click="edit()">Create topic</Button>
  </PageHeader>
  <ListState
    :pending="isPending"
    :error="error"
    :empty="!topics.length"
    text="No topics yet"
    hint="Marketing email needs a topic. Contacts choose their topics on the preferences page."
    @retry="refetch()"
  >
    <DataPanel flush>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Name</TableHead>
            <TableHead class="hidden sm:table-cell">Title</TableHead>
            <TableHead>Default</TableHead>
            <TableHead class="hidden sm:table-cell">Languages</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow
            v-for="topic in topics"
            :key="topic.name"
            :class="canWrite ? 'cursor-pointer' : ''"
            @click="canWrite && edit(topic)"
          >
            <TableCell class="font-medium"
              ><button
                type="button"
                :disabled="!canWrite"
                class="font-mono outline-none focus-visible:underline"
                @click.stop="edit(topic)"
              >
                {{ topic.name }}
              </button></TableCell
            >
            <TableCell class="hidden sm:table-cell" dir="auto">{{
              pickLocale(topic.locales)?.title
            }}</TableCell>
            <TableCell class="capitalize">{{ topic.default }}</TableCell>
            <TableCell class="hidden text-muted-foreground sm:table-cell">{{
              Object.keys(topic.locales).join(", ")
            }}</TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </DataPanel>
  </ListState>

  <FormDialog
    v-model:open="isEditing"
    :title="isSaved ? name : 'Create topic'"
    :handle="isSaved"
    :disabled="isSaving"
    class="max-h-dvh overflow-y-auto"
    @submit="save()"
  >
    <template v-if="!isSaved">
      <FormField
        v-model="name"
        label="Name"
        hint="You use this name in the API, e.g. product_news. It cannot be changed later."
        pattern="[a-z0-9_]+"
        class="font-mono"
        maxlength="100"
        required
      />
      <fieldset class="grid gap-3">
        <legend class="font-medium mb-2">Default</legend>
        <label v-for="(text, value) in defaults" :key="value" class="flex gap-3 items-start">
          <input
            v-model="defaultState"
            type="radio"
            name="default"
            :value="value"
            class="mt-0.5 size-4 shrink-0 accent-primary"
          />
          <span
            ><span class="capitalize">{{ value }}</span
            ><span class="block text-sm text-muted-foreground">{{ text }}</span></span
          >
        </label>
      </fieldset>
    </template>
    <div v-for="(translation, index) in translations" :key="index" class="grid gap-4 border-t pt-4">
      <div class="grid grid-cols-[6rem_minmax(0,1fr)] gap-3">
        <FormField v-model="translation.locale" label="Language" placeholder="fr" required />
        <FormField v-model="translation.title" label="Title" maxlength="50" dir="auto" required />
      </div>
      <FormField v-model="translation.description" label="Description" maxlength="200" dir="auto" />
      <Button
        v-if="translations.length > 1"
        type="button"
        variant="outline"
        size="sm"
        class="justify-self-start"
        @click="translations.splice(index, 1)"
      >
        Remove language
      </Button>
    </div>
    <template #footer>
      <Button
        type="button"
        variant="outline"
        @click="translations.push({ locale: '', title: '', description: '' })"
        >Add language</Button
      >
    </template>
  </FormDialog>
</template>
