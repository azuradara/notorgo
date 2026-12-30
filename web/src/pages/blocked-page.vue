<script setup lang="ts">
import { refDebounced } from "@vueuse/core";
import { computed, ref, watch } from "vue";
import { toast } from "vue-sonner";
import ConfirmDialog from "@/components/confirm-dialog.vue";
import DataPanel from "@/components/data-panel.vue";
import FormDialog from "@/components/form-dialog.vue";
import FormField from "@/components/form-field.vue";
import ListState from "@/components/list-state.vue";
import OptionSelect from "@/components/option-select.vue";
import PageButtons from "@/components/page-buttons.vue";
import PageHeader from "@/components/page-header.vue";
import RowMenu from "@/components/row-menu.vue";
import SearchInput from "@/components/search-input.vue";
import SegmentedControl from "@/components/segmented-control.vue";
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
import { usePages } from "@/composables/use-pages";
import { useSession } from "@/composables/use-session";
import type { Channel, Suppression } from "@/lib/api";
import { api } from "@/lib/api";
import { addressNames, channels } from "@/lib/channels";
import { formatDate } from "@/lib/format";

const reasons: Record<string, string> = {
  bounced: "Bounced",
  complained: "Reported as spam",
  manual: "Added by hand",
  unsubscribed: "Opted out of marketing",
};
const addressOf = (row: Suppression) => row.email ?? row.phone ?? "";

const { canWrite } = useSession();
const channel = ref<Channel>("email");
const search = ref("");
const typed = refDebounced(search, 300);
const reason = ref("all");
const addressType = computed(() => channels[channel.value].address!);
const reasonOptions = computed(() => ({
  all: "All reasons",
  ...Object.fromEntries(addressType.value.reasons.map((key) => [key, reasons[key]!])),
}));
const isFiltered = computed(() => !!typed.value || reason.value !== "all");

const isAdding = ref(false);
const address = ref("");
const isUnblocking = ref(false);
const addressToUnblock = ref("");

const { rows, isPending, error, refetch, pager } = usePages(() => "/suppressions", addressOf, {
  params: () => ({
    channel: channel.value,
    reason: reason.value === "all" ? undefined : reason.value,
    search: typed.value.trim() || undefined,
  }),
});

const { mutate: add, isPending: isSaving } = useAction(
  () => api("POST", "/suppressions", { email: address.value }),
  () => {
    isAdding.value = false;
    toast.success("Recipient blocked");
  },
);
const { mutate: remove } = useAction(
  (blocked: string) => api("DELETE", `/suppressions/${encodeURIComponent(blocked)}`),
  () => toast.success("Recipient unblocked"),
);

function askToUnblock(blocked: string) {
  addressToUnblock.value = blocked;
  isUnblocking.value = true;
}

watch(channel, () => (reason.value = "all"));
watch(isAdding, () => (address.value = ""));
</script>

<template>
  <PageHeader title="Blocked recipients">
    <SegmentedControl v-model="channel" label="Channel" :options="addressNames" />
    <Button v-if="canWrite" @click="isAdding = true"> Block recipient </Button>
  </PageHeader>
  <div class="mb-3 flex flex-wrap gap-2">
    <SearchInput v-model="search" :label="addressType.label" class="min-w-60 flex-1" />
    <OptionSelect v-model="reason" label="Reason" :options="reasonOptions" />
  </div>
  <ListState
    :pending="isPending"
    :error="error"
    :empty="!rows.length"
    :text="isFiltered ? 'No recipients found' : 'No blocked recipients'"
    :hint="isFiltered ? undefined : addressType.blocked"
    @retry="refetch()"
  >
    <DataPanel flush>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>{{ addressType.label }}</TableHead>
            <TableHead class="hidden sm:table-cell">Reason</TableHead>
            <TableHead class="hidden sm:table-cell">Blocked on</TableHead>
            <TableHead v-if="canWrite" class="w-14" />
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="row in rows" :key="addressOf(row)">
            <TableCell class="max-sm:w-full max-sm:max-w-0 max-sm:truncate">
              <RouterLink
                :to="{ path: '/messages', query: { recipient: addressOf(row) } }"
                class="text-link"
              >
                {{ addressOf(row) }}
              </RouterLink>
            </TableCell>
            <TableCell class="hidden sm:table-cell">{{
              reasons[row.reason] ?? row.reason
            }}</TableCell>
            <TableCell class="hidden text-muted-foreground tabular-nums sm:table-cell">
              {{ formatDate(row.created_at) }}
            </TableCell>
            <TableCell v-if="canWrite" class="text-right">
              <RowMenu :name="addressOf(row)"
                ><DropdownMenuItem @select="askToUnblock(addressOf(row))"
                  >Unblock</DropdownMenuItem
                ></RowMenu
              >
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <template #footer><PageButtons :pager="pager" /></template
    ></DataPanel>
  </ListState>

  <ConfirmDialog
    v-model:open="isUnblocking"
    safe
    label="Unblock"
    :title="`Unblock ${addressToUnblock}?`"
    text="Messages to this address will be sent again."
    @confirm="remove(addressToUnblock)"
  />
  <FormDialog
    v-model:open="isAdding"
    title="Block recipient"
    action="Block recipient"
    :disabled="isSaving"
    class="sm:max-w-sm"
    @submit="add()"
  >
    <FormField
      v-model="address"
      :label="addressType.label"
      :type="addressType.type"
      :placeholder="addressType.placeholder"
      hint="Transactional messages are blocked too."
      required
    />
  </FormDialog>
</template>
