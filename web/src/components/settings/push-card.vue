<script setup lang="ts">
import { ref } from "vue";
import { toast } from "vue-sonner";
import ConfirmDialog from "@/components/confirm-dialog.vue";
import PushDialog from "@/components/settings/push-dialog.vue";
import RowMenu from "@/components/row-menu.vue";
import SettingsCard from "@/components/settings/settings-card.vue";
import { DropdownMenuItem } from "@/components/ui/dropdown-menu";
import { useAction } from "@/composables/use-action";
import type { PushApp } from "@/lib/api";
import { api } from "@/lib/api";
import { formatNumber } from "@/lib/format";

const props = defineProps<{ app: PushApp }>();
const editing = ref(false);
const deleting = ref(false);
const { mutate: remove } = useAction(
  () => api("DELETE", `/push/apps/${props.app.id}`),
  () => toast.success("App deleted"),
);
</script>

<template>
  <SettingsCard
    icon="i-simple-icons-firebase"
    :title="app.project_id"
    :text="`${formatNumber(app.devices)} ${app.devices === 1 ? 'device' : 'devices'}`"
  >
    <template #actions>
      <RowMenu :name="app.project_id">
        <DropdownMenuItem @select="editing = true">Edit</DropdownMenuItem>
        <DropdownMenuItem variant="destructive" @select="deleting = true">Delete</DropdownMenuItem>
      </RowMenu>
    </template>
    <PushDialog v-model:open="editing" :app="app" />
    <ConfirmDialog
      v-model:open="deleting"
      label="Delete"
      :title="`Delete ${app.project_id}?`"
      text="Its service account key and its devices are deleted."
      @confirm="remove()"
    />
  </SettingsCard>
</template>
