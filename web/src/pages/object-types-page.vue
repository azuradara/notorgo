<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed, ref } from "vue";
import { toast } from "vue-sonner";
import ConfirmDialog from "@/components/confirm-dialog.vue";
import DataPanel from "@/components/data-panel.vue";
import FormDialog from "@/components/form-dialog.vue";
import FormField from "@/components/form-field.vue";
import ListState from "@/components/list-state.vue";
import RowMenu from "@/components/row-menu.vue";
import { Button } from "@/components/ui/button";
import { DropdownMenuItem } from "@/components/ui/dropdown-menu";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useAction } from "@/composables/use-action";
import type { ObjectType } from "@/lib/api";
import { api } from "@/lib/api";
import { icons } from "@/lib/object-icons";

const { data, isPending, error, refetch } = useQuery({
  queryKey: ["names", "/object-types", "all"],
  queryFn: () => api<{ data: ObjectType[] }>("GET", "/object-types"),
});
const objectTypes = computed(() => data.value?.data ?? []);

const selected = ref<ObjectType>();
const isEditing = ref(false);
const isDeleting = ref(false);
const name = ref("");
const label = ref("");
const icon = ref("box");
const { mutate: save, isPending: isSaving } = useAction(
  () => api("PUT", `/object-types/${name.value}`, { label: label.value, icon: icon.value }),
  () => {
    isEditing.value = false;
    toast.success("Object type saved");
  },
);
const { mutate: remove } = useAction(() => api("DELETE", `/object-types/${selected.value!.name}`));

function edit(type?: ObjectType) {
  selected.value = type;
  name.value = type?.name ?? "";
  label.value = type?.label ?? "";
  icon.value = type?.icon ?? "box";
  isEditing.value = true;
}

function askToDelete(type: ObjectType) {
  selected.value = type;
  isDeleting.value = true;
}
</script>

<template>
  <ListState
    :pending="isPending"
    :error="error"
    :empty="!objectTypes.length"
    text="No object types"
    hint="An object is a thing that contacts share, e.g. a company or a project."
    @retry="refetch()"
  >
    <template #empty><Button @click="edit()">Create object type</Button></template>
    <DataPanel title="Object types" flush>
      <template #actions><Button size="sm" @click="edit()">Create object type</Button></template>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Label</TableHead>
            <TableHead>Name</TableHead>
            <TableHead class="w-14" />
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="type in objectTypes" :key="type.name">
            <TableCell class="font-medium"
              ><span class="flex items-center gap-2.5"
                ><span
                  :class="`i-lucide-${type.icon}`"
                  class="size-4 text-muted-foreground"
                  aria-hidden="true"
                />{{ type.label }}</span
              ></TableCell
            >
            <TableCell><span class="font-mono">{{ type.name }}</span></TableCell>
            <TableCell class="text-right">
              <RowMenu :name="type.label">
                <DropdownMenuItem @select="edit(type)">Edit</DropdownMenuItem>
                <DropdownMenuItem variant="destructive" @select="askToDelete(type)"
                  >Delete</DropdownMenuItem
                >
              </RowMenu>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </DataPanel>
  </ListState>

  <ConfirmDialog
    v-model:open="isDeleting"
    label="Delete"
    :title="`Delete ${selected?.label}?`"
    text="A type that still has objects cannot be deleted."
    @confirm="remove()"
  />
  <FormDialog
    v-model:open="isEditing"
    :title="selected ? `Edit ${selected.label}` : 'Create object type'"
    :disabled="isSaving"
    @submit="save()"
  >
    <FormField
      v-if="!selected"
      v-model="name"
      label="Name"
      hint="You use this name in the API, e.g. company. It cannot be changed later."
      pattern="[a-z][a-z0-9_]*"
      class="font-mono"
      maxlength="50"
      required
    />
    <FormField v-model="label" label="Label" placeholder="Companies" maxlength="50" required />
    <fieldset class="grid gap-2">
      <legend class="mb-2 text-sm font-medium">Icon</legend>
      <div class="grid grid-cols-8 gap-1.5">
        <label
          v-for="option in icons"
          :key="option"
          :title="option"
          class="relative grid h-10 cursor-pointer place-items-center rounded-md border text-muted-foreground transition-colors hover:bg-muted has-checked:border-foreground has-checked:text-foreground has-focus-visible:ring-2 has-focus-visible:ring-ring"
        >
          <input v-model="icon" type="radio" name="icon" :value="option" class="sr-only" />
          <span :class="`i-lucide-${option}`" class="size-4.5" aria-hidden="true" />
          <span class="sr-only">{{ option }}</span>
        </label>
      </div>
    </fieldset>
  </FormDialog>
</template>
