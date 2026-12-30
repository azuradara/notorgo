<script setup lang="ts">
import { ref, useId, watch } from "vue";
import { toast } from "vue-sonner";
import FormDialog from "@/components/form-dialog.vue";
import DataFields from "@/components/data-fields.vue";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useAction } from "@/composables/use-action";
import type { PushApp } from "@/lib/api";
import { createOrUpdate } from "@/lib/api";
import { readData, writeData } from "@/lib/push";

const props = defineProps<{ app?: PushApp }>();
const open = defineModel<boolean>("open", { required: true });
const id = useId();
const soundId = useId();
const key = ref<File>();
const sound = ref("");
const data = ref(readData());

const { mutate: save, isPending } = useAction(
  async () =>
    createOrUpdate("/push/apps", props.app?.id, {
      service_account: await key.value?.text(),
      sound: sound.value,
      data: writeData(data.value),
    }),
  () => {
    open.value = false;
    toast.success(props.app ? "App saved" : "App added");
  },
);

watch(open, () => {
  key.value = undefined;
  sound.value = props.app?.sound ?? "";
  data.value = readData(props.app?.data);
});
</script>

<template>
  <FormDialog
    v-model:open="open"
    :title="app ? `Edit ${app.project_id}` : 'Add app'"
    :action="isPending ? 'Checking the key' : 'Save'"
    :disabled="isPending"
    class="max-h-dvh overflow-y-auto sm:max-w-md"
    @submit="save()"
  >
    <div class="grid gap-2">
      <Label :for="id">{{
        app ? "New service account key" : "Firebase service account key"
      }}</Label>
      <input
        :id="id"
        type="file"
        accept=".json,application/json"
        class="w-full min-w-0 rounded-md border bg-background text-muted-foreground outline-none file:mr-3 file:h-9 file:border-0 file:border-r file:bg-muted file:px-3 file:font-medium file:text-foreground focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"
        :required="!app"
        @change="key = ($event.target as HTMLInputElement).files?.[0]"
      />
    </div>
    <div class="grid gap-2">
      <Label :for="soundId">Sound</Label>
      <Input
        :id="soundId"
        v-model="sound"
        placeholder="default"
        maxlength="100"
        autocapitalize="off"
        spellcheck="false"
      />
    </div>
    <DataFields v-model="data" label="Data in every notification" placeholder="{{ link }}" />
  </FormDialog>
</template>
