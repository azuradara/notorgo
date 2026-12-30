<script setup lang="ts">
import { computed, ref } from "vue";
import DataPanel from "@/components/data-panel.vue";
import OptionSelect from "@/components/option-select.vue";
import SuggestInput from "@/components/suggest-input.vue";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useAttributes } from "@/composables/use-names";
import type { ImportColumn } from "@/lib/api";
import { capitalize } from "@/lib/format";

const columns = defineModel<ImportColumn[]>({ required: true });
const fields = ["email", "phone", "locale", "created_at"];
const attributes = useAttributes();
const suggestions = computed(() => [...fields, ...(attributes.value ?? [])]);
const names = computed(() =>
  Object.fromEntries(
    columns.value.map((column, index) => [index, column.name || `Column ${index + 1}`]),
  ),
);
const chosenId = ref(columns.value.findIndex((column) => column.attribute === "id"));
const idColumn = computed({
  get: () => String(chosenId.value),
  set: (value) => {
    chosenId.value = Number(value);
    columns.value = columns.value.map((column, index) => {
      if (index === chosenId.value) {
        return { ...column, attribute: "id" };
      }

      return column.attribute === "id" ? { ...column, attribute: "" } : column;
    });
  },
});

const hasTypeChoice = ({ attribute, detected }: ImportColumn) =>
  detected !== "text" && attribute && attribute !== "id" && !fields.includes(attribute);

function update(changed: number, change: Partial<ImportColumn>) {
  columns.value = columns.value.map((column, index) =>
    index === changed ? { ...column, ...change } : column,
  );
}
</script>

<template>
  <DataPanel title="Columns" flush>
    <template #actions>
      <span class="text-[13px] text-muted-foreground">Contact ID</span>
      <OptionSelect
        v-model="idColumn"
        label="Contact ID"
        :options="names"
        placeholder="Choose a column"
        class="w-48"
      />
    </template>
    <Table class="table-fixed">
      <TableHeader>
        <TableRow>
          <TableHead>Column</TableHead>
          <TableHead class="w-1/2 sm:w-64">Save as</TableHead>
          <TableHead class="hidden w-40 sm:table-cell">Type</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow v-for="(column, index) in columns" :key="index" class="h-14">
          <TableCell>
            <span class="font-mono block truncate font-medium">{{ names[index] }}</span>
            <span class="block truncate text-[13px] text-muted-foreground">{{
              column.samples.join(", ")
            }}</span>
          </TableCell>
          <TableCell v-if="idColumn === String(index)">Contact ID</TableCell>
          <TableCell v-else
            ><SuggestInput
              :model-value="column.attribute"
              :options="suggestions"
              :aria-label="`Save ${names[index]} as`"
              placeholder="Not imported"
              maxlength="255"
              @update:model-value="update(index, { attribute: $event })"
          /></TableCell>
          <TableCell class="hidden sm:table-cell"
            ><OptionSelect
              v-if="hasTypeChoice(column)"
              :model-value="column.type"
              :label="`Type of ${names[index]}`"
              :options="{ [column.detected]: capitalize(column.detected), text: 'Text' }"
              @update:model-value="update(index, { type: $event })"
            /><template v-else-if="column.attribute">Text</template></TableCell
          >
        </TableRow>
      </TableBody>
    </Table>
  </DataPanel>
</template>
