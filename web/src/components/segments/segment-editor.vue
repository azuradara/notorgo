<script setup lang="ts">
import NumberFlow from "@number-flow/vue";
import { keepPreviousData, useQuery } from "@tanstack/vue-query";
import { watchDebounced } from "@vueuse/core";
import { computed, ref, useTemplateRef, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { toast } from "vue-sonner";
import ConfirmButton from "@/components/confirm-button.vue";
import ContactTable from "@/components/contacts/contact-table.vue";
import DataPanel from "@/components/data-panel.vue";
import FormField from "@/components/form-field.vue";
import PageHeader from "@/components/page-header.vue";
import SegmentGroup from "@/components/segments/segment-group.vue";
import SegmentedControl from "@/components/segmented-control.vue";
import { Button } from "@/components/ui/button";
import { useAction } from "@/composables/use-action";
import { useSession } from "@/composables/use-session";
import { useUnsaved } from "@/composables/use-unsaved";
import type { Contact, Segment } from "@/lib/api";
import { api } from "@/lib/api";
import type { GroupRow } from "@/lib/segment";
import { fromQuery, newGroup, readCondition, writeCondition } from "@/lib/segment";

const props = defineProps<{ segment?: Segment }>();
const route = useRoute();
const router = useRouter();
const { canWrite } = useSession();
const form = useTemplateRef<HTMLFormElement>("form");

const name = props.segment?.name;
const title = ref(name ?? "");
const kind = ref("conditions");
const isManual = computed(() => kind.value === "manual");

const group = ref<GroupRow>(newGroup());
const conditions = computed(() => writeCondition(group.value));
const current = computed(() => JSON.stringify(conditions.value));
const saved = ref(current.value);
if (!name) {
  group.value = fromQuery(route.query.filter);
}

useUnsaved(() => current.value !== saved.value);
watch(
  () => props.segment,
  (segment) => {
    if (segment?.conditions && current.value === saved.value) {
      group.value = readCondition(segment.conditions);
      saved.value = current.value;
    }
  },
  { immediate: true },
);

const settled = ref("");
watchDebounced(
  current,
  (value) => {
    if (value && !form.value?.querySelector("section :invalid")) {
      settled.value = value;
    }
  },
  { debounce: 600, immediate: true },
);
const {
  data: preview,
  error: previewError,
  isFetching: isCounting,
} = useQuery({
  queryKey: ["segment-preview", settled],
  queryFn: ({ signal }) =>
    api<{ count: number; contacts: Contact[] }>(
      "POST",
      "/segments/preview",
      { conditions: JSON.parse(settled.value) },
      signal,
    ),
  enabled: () => !!settled.value,
  placeholderData: keepPreviousData,
  staleTime: 60000,
  retry: false,
});
const isStale = computed(() => isCounting.value || settled.value !== current.value);

const { mutate: save, isPending: isSaving } = useAction(
  () => {
    const body = isManual.value ? {} : { conditions: conditions.value };
    return api("PUT", `/segments/${title.value}`, body);
  },
  () => {
    saved.value = current.value;
    toast.success("Segment saved");
    void router.replace(`/segments/${title.value}`);
  },
);
const { mutate: remove } = useAction(
  () => api("DELETE", `/segments/${name}`),
  () => {
    saved.value = current.value;
    void router.push("/segments");
  },
);
</script>

<template>
  <form ref="form" @submit.prevent="save()">
    <PageHeader
      :title="name ?? 'Create segment'"
      :handle="!!name"
      :back="{ to: '/segments', label: 'Segments' }"
    >
      <div v-if="canWrite" class="flex gap-2">
        <ConfirmButton
          v-if="name"
          label="Delete"
          title="Delete this segment?"
          text="A scheduled broadcast that uses it will fail."
          @confirm="remove()"
        />
        <Button type="submit" size="sm" :disabled="isSaving || (!isManual && !conditions)"
          >Save</Button
        >
      </div>
    </PageHeader>
    <div class="grid grid-cols-1 items-start gap-5 2xl:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
      <fieldset :disabled="!canWrite" class="grid gap-6 min-w-0">
        <FormField
          v-if="!name"
          v-model="title"
          label="Name"
          hint="Used in the API, e.g. active_customers. It cannot be changed later."
          pattern="[a-z0-9_]+"
          class="font-mono sm:max-w-80"
          maxlength="100"
          required
        />
        <SegmentedControl
          v-if="!name"
          v-model="kind"
          label="Kind"
          :options="{ conditions: 'Conditions', manual: 'Manual' }"
          class="justify-self-start"
        />
        <DataPanel v-if="!isManual" title="Conditions"
          ><div class="grid gap-3">
            <SegmentGroup v-model="group" />
            <p class="text-sm text-muted-foreground">
              Contacts have the attributes email, phone, locale and created_at, and your own. Quote
              a number that is saved as text, e.g. "1042".
            </p>
          </div></DataPanel
        >
      </fieldset>
      <DataPanel v-if="!isManual && settled && conditions" title="Matching contacts" flush>
        <template v-if="preview" #status
          ><span
            class="flex items-baseline gap-2 transition-opacity"
            :class="isStale ? 'opacity-50' : ''"
            :aria-busy="isStale"
            ><NumberFlow :value="preview.count" class="font-medium" /><span
              v-if="preview.count > preview.contacts.length"
              class="text-[13px] text-muted-foreground"
              >First {{ preview.contacts.length }} shown</span
            ></span
          ></template
        >
        <template v-if="preview?.count" #actions
          ><Button as-child variant="outline" size="sm"
            ><RouterLink :to="{ path: '/contacts', query: { filter: settled } }"
              >View all</RouterLink
            ></Button
          ></template
        >
        <p v-if="previewError" role="alert" class="p-4 text-bad">{{ previewError.message }}</p>
        <ContactTable v-else-if="preview?.contacts.length" :contacts="preview.contacts" />
        <p v-else-if="!preview && isCounting" class="p-4 text-muted-foreground">Counting</p>
        <p v-else class="p-4 text-muted-foreground">No contacts</p>
      </DataPanel>
    </div>
  </form>
</template>
