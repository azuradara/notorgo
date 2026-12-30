<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed, ref, watch } from "vue";
import DataPanel from "@/components/data-panel.vue";
import ImportColumns from "@/components/imports/import-columns.vue";
import ImportResult from "@/components/imports/import-result.vue";
import ListState from "@/components/list-state.vue";
import StatusBadge from "@/components/status-badge.vue";
import NoticeText from "@/components/notice-text.vue";
import PageHeader from "@/components/page-header.vue";
import SuggestInput from "@/components/suggest-input.vue";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { useAction } from "@/composables/use-action";
import { useManualSegments } from "@/composables/use-names";
import { useSession } from "@/composables/use-session";
import type { ImportColumn, ImportDetails } from "@/lib/api";
import { api } from "@/lib/api";
import { formatNumber } from "@/lib/format";

const props = defineProps<{ id: string }>();
const path = `/imports/${props.id}`;
const { canWrite } = useSession();
const segments = useManualSegments();
const {
  data: item,
  isPending,
  error,
  refetch,
} = useQuery({
  queryKey: ["import", props.id],
  queryFn: () => api<ImportDetails>("GET", path),
  refetchInterval: (query) => (isInProgress(query.state.data) ? 1000 : false),
});

const columns = ref<ImportColumn[]>([]);
const segment = ref("");
const create = ref(false);

const isRunning = computed(() => isInProgress(item.value));
const isEditable = computed(
  () =>
    canWrite.value && item.value?.has_file && !isRunning.value && item.value.status !== "finished",
);
const options = computed(() => optionsOf(columns.value, segment.value, create.value));
const isChecked = computed(() => {
  if (item.value?.status !== "checked") {
    return false;
  }

  const checked = optionsOf(item.value.columns, item.value.segment ?? "", item.value.create);
  return JSON.stringify(options.value) === JSON.stringify(checked);
});
const contactCount = computed(() => (item.value ? item.value.updated + item.value.created : 0));
const importLabel = computed(() => {
  const noun = contactCount.value === 1 ? "contact" : "contacts";
  return `Import ${formatNumber(contactCount.value)} ${noun}`;
});

const { mutate: check, isPending: isChecking } = useAction(() =>
  api("POST", `${path}/check`, options.value),
);
const { mutate: start, isPending: isStarting } = useAction(() => api("POST", `${path}/start`));

function isInProgress(details?: ImportDetails) {
  return details?.status === "checking" || details?.status === "importing";
}

function optionsOf(columns: ImportColumn[], segment: string, create: boolean) {
  return {
    columns: columns.map(({ attribute, type }) => ({ attribute, type })),
    segment: segment || undefined,
    create,
  };
}

watch(
  item,
  (loaded) => {
    if (loaded && !columns.value.length) {
      columns.value = loaded.columns;
      segment.value = loaded.segment ?? "";
      create.value = loaded.create;
    }
  },
  { immediate: true },
);
</script>

<template>
  <PageHeader :title="item?.filename ?? 'Import'" :back="{ to: '/imports', label: 'Imports' }">
    <template v-if="item" #status><StatusBadge :status="item.status" /></template>
    <template v-if="isEditable">
      <Button v-if="isChecked" size="sm" :disabled="isStarting || !contactCount" @click="start()">{{
        importLabel
      }}</Button>
      <Button
        v-else
        size="sm"
        :disabled="isChecking || !columns.some((column) => column.attribute === 'id')"
        @click="check()"
        >Check</Button
      >
    </template>
  </PageHeader>
  <ListState :pending="isPending" :error="error" :empty="!item" text="Not found" @retry="refetch()">
    <div v-if="item" class="grid gap-5">
      <NoticeText v-if="item.error" :warning="isRunning">{{ item.error }}</NoticeText>
      <DataPanel v-if="isRunning">
        <div class="grid gap-2">
          <p class="tabular-nums">
            {{ formatNumber(item.done) }} of {{ formatNumber(item.total) }} rows
            {{ item.status === "checking" ? "checked" : "imported" }}
          </p>
          <progress :value="item.done" :max="item.total" class="sr-only" />
          <div class="h-1.5 overflow-hidden rounded-full bg-track" aria-hidden="true">
            <div
              class="h-full origin-left bg-primary transition-transform duration-700 ease-out"
              :style="{ transform: `scaleX(${item.done / item.total})` }"
            />
          </div>
        </div>
      </DataPanel>
      <ImportResult v-if="isChecked || item.status === 'finished'" :item="item" />
      <template v-if="isEditable">
        <ImportColumns v-model="columns" />
        <DataPanel>
          <div class="grid gap-4">
            <div class="grid gap-2 sm:max-w-80">
              <Label for="import-segment">Add to manual segment</Label>
              <SuggestInput
                id="import-segment"
                v-model="segment"
                :options="segments ?? []"
                placeholder="None"
                maxlength="100"
                aria-describedby="import-segment-hint"
              />
              <p id="import-segment-hint" class="text-sm text-muted-foreground">
                Choose a segment or enter a new name, e.g. beta_testers.
              </p>
            </div>
            <label class="flex items-center gap-2">
              <input v-model="create" type="checkbox" class="size-4 shrink-0 accent-primary" />
              Create contacts for new IDs
            </label>
          </div>
        </DataPanel>
      </template>
    </div>
  </ListState>
</template>
