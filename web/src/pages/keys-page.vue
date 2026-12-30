<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { useClipboard } from "@vueuse/core";
import { computed, ref, watch } from "vue";
import { toast } from "vue-sonner";
import ConfirmDialog from "@/components/confirm-dialog.vue";
import DataPanel from "@/components/data-panel.vue";
import FormDialog from "@/components/form-dialog.vue";
import FormField from "@/components/form-field.vue";
import ListState from "@/components/list-state.vue";
import RowMenu from "@/components/row-menu.vue";
import SortHead from "@/components/sort-head.vue";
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
import { useSort } from "@/composables/use-sort";
import type { ApiKey, Scope } from "@/lib/api";
import { api } from "@/lib/api";
import { formatDate, formatDateTime } from "@/lib/format";

const scopeTexts: Record<Scope, string> = {
  read: "Read messages, contacts, templates and segments",
  write: "Change contacts, templates, segments and blocked recipients, and record events",
  send: "Send messages and broadcasts, and publish journeys",
};

const { data, isPending, error, refetch } = useQuery({
  queryKey: ["keys"],
  queryFn: () => api<{ data: ApiKey[] }>("GET", "/keys"),
});
const { sort, sorted } = useSort(() => data.value?.data ?? [], {
  name: (key) => key.name,
  created: (key) => key.created_at,
  used: (key) => key.last_used_at,
});

const isCreating = ref(false);
const name = ref("");
const scopes = ref<Scope[]>([]);
const createdKey = ref("");
const { copy, copied } = useClipboard({ legacy: true });
const { mutate: create, isPending: isSaving } = useAction(
  () => api<{ key: string }>("POST", "/keys", { name: name.value, scopes: scopes.value }),
  (created) => (createdKey.value = created.key),
);
const createDialog = computed(() => {
  if (!createdKey.value) {
    return { title: "Create API key", action: "Create API key" };
  }

  return { title: name.value, action: copied.value ? "Copied" : "Copy key" };
});

const isRevoking = ref(false);
const keyToRevoke = ref<ApiKey>();
const { mutate: revoke } = useAction(
  (id: number) => api("DELETE", `/keys/${id}`),
  () => toast.success("API key revoked"),
);

const isSecretShown = ref(false);
const { data: signing } = useQuery({
  queryKey: ["webhook-secret"],
  queryFn: () => api<{ secret: string }>("GET", "/webhook-secret"),
  enabled: isSecretShown,
});

function submit() {
  if (createdKey.value) {
    void copy(createdKey.value);
  } else {
    create();
  }
}

function askToRevoke(key: ApiKey) {
  keyToRevoke.value = key;
  isRevoking.value = true;
}

watch(isCreating, (open) => {
  if (open) {
    name.value = "";
    scopes.value = [];
    createdKey.value = "";
  }
});
</script>

<template>
  <ListState
    :pending="isPending"
    :error="error"
    :empty="!data?.data.length"
    text="No API keys"
    @retry="refetch()"
  >
    <DataPanel title="API keys" flush>
      <template #actions
        ><Button size="sm" @click="isCreating = true"> Create API key </Button></template
      >
      <Table>
        <TableHeader>
          <TableRow>
            <SortHead v-model="sort" name="name">Name</SortHead>
            <TableHead>Scopes</TableHead>
            <SortHead v-model="sort" name="created" newest class="hidden md:table-cell"
              >Created</SortHead
            >
            <SortHead v-model="sort" name="used" newest class="hidden md:table-cell"
              >Last used</SortHead
            >
            <TableHead class="w-14" />
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="key in sorted" :key="key.id">
            <TableCell>{{ key.name }}</TableCell>
            <TableCell>{{ key.scopes.join(", ") }}</TableCell>
            <TableCell class="hidden text-muted-foreground tabular-nums md:table-cell">
              {{ formatDate(key.created_at) }}
            </TableCell>
            <TableCell class="hidden text-muted-foreground tabular-nums md:table-cell">
              {{ key.last_used_at ? formatDateTime(key.last_used_at) : "Never" }}
            </TableCell>
            <TableCell class="text-right">
              <RowMenu :name="key.name"
                ><DropdownMenuItem variant="destructive" @select="askToRevoke(key)"
                  >Revoke</DropdownMenuItem
                ></RowMenu
              >
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </DataPanel>
  </ListState>

  <DataPanel title="Webhook signing secret" class="mt-5">
    <template #actions>
      <Button size="sm" variant="outline" @click="isSecretShown = !isSecretShown">{{
        isSecretShown ? "Hide" : "Show"
      }}</Button>
    </template>
    <code class="font-mono break-all select-all">{{
      (isSecretShown && signing?.secret) || "whsec_••••••••"
    }}</code>
  </DataPanel>

  <ConfirmDialog
    v-model:open="isRevoking"
    label="Revoke"
    :title="`Revoke ${keyToRevoke?.name}?`"
    text="Apps and agents that use this key lose access at once."
    @confirm="revoke(keyToRevoke!.id)"
  />
  <FormDialog
    v-model:open="isCreating"
    :title="createDialog.title"
    :action="createDialog.action"
    :disabled="isSaving || !scopes.length"
    @submit="submit()"
  >
    <template v-if="createdKey">
      <p>Copy the key now. You will not see it again.</p>
      <code class="font-mono break-all rounded-md border p-3">{{ createdKey }}</code>
    </template>
    <template v-else>
      <FormField v-model="name" label="Name" maxlength="100" required />
      <fieldset class="grid gap-3">
        <legend class="font-medium mb-2">Scopes</legend>
        <label v-for="(text, scope) in scopeTexts" :key="scope" class="flex gap-3 items-start">
          <input
            v-model="scopes"
            type="checkbox"
            :value="scope"
            class="mt-0.5 size-4 shrink-0 accent-primary"
          />
          <span
            ><span class="capitalize">{{ scope }}</span
            ><span class="block text-sm text-muted-foreground">{{ text }}</span></span
          >
        </label>
      </fieldset>
    </template>
  </FormDialog>
</template>
