<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { ref, watch } from "vue";
import { toast } from "vue-sonner";
import ConfirmDialog from "@/components/confirm-dialog.vue";
import DataPanel from "@/components/data-panel.vue";
import FormDialog from "@/components/form-dialog.vue";
import FormField from "@/components/form-field.vue";
import ListState from "@/components/list-state.vue";
import StatusBadge from "@/components/status-badge.vue";
import RowMenu from "@/components/row-menu.vue";
import RoleSelect from "@/components/settings/role-select.vue";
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
import { useSession } from "@/composables/use-session";
import { useSort } from "@/composables/use-sort";
import type { Role, User } from "@/lib/api";
import { api } from "@/lib/api";
import { formatDateTime } from "@/lib/format";

const { user: me } = useSession();
const { data, isPending, error, refetch } = useQuery({
  queryKey: ["users"],
  queryFn: () => api<{ data: User[] }>("GET", "/users"),
});
const { sort, sorted } = useSort(() => data.value?.data ?? [], {
  email: (user) => user.email,
  role: (user) => user.role,
  login: (user) => user.last_login_at,
});

const isInviting = ref(false);
const email = ref("");
const role = ref<Role>("viewer");
const { mutate: invite, isPending: isSending } = useAction(
  () => api("POST", "/users", { email: email.value, role: role.value }),
  () => {
    isInviting.value = false;
    toast.success("Invite sent");
  },
);

const { mutate: setRole } = useAction(
  (input: { id: number; role: Role }) =>
    api<User>("PATCH", `/users/${input.id}`, { role: input.role }),
  (user) => {
    if (user.id === me.value?.id) {
      window.location.assign("/messages");
    }
  },
);
const { mutate: sendLink } = useAction(
  (user: User) => api("POST", `/users/${user.id}/password-link`),
  (_, user) => toast.success(user.invited ? "Invite sent" : "Password link sent"),
);

const isRemoving = ref(false);
const userToRemove = ref<User>();
const { mutate: remove } = useAction(
  (id: number) => api("DELETE", `/users/${id}`),
  () => toast.success("User removed"),
);

function askToRemove(user: User) {
  userToRemove.value = user;
  isRemoving.value = true;
}

watch(isInviting, () => {
  email.value = "";
  role.value = "viewer";
});
</script>

<template>
  <ListState
    :pending="isPending"
    :error="error"
    :empty="!data?.data.length"
    text="No users"
    @retry="refetch()"
  >
    <DataPanel title="Users" flush>
      <template #actions
        ><Button size="sm" @click="isInviting = true"> Invite user </Button></template
      >
      <Table>
        <TableHeader class="max-sm:hidden">
          <TableRow>
            <SortHead v-model="sort" name="email">Email</SortHead>
            <SortHead v-model="sort" name="role">Role</SortHead>
            <SortHead v-model="sort" name="login" newest class="hidden md:table-cell"
              >Last login</SortHead
            >
            <TableHead class="w-14" />
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow
            v-for="user in sorted"
            :key="user.id"
            class="max-sm:grid max-sm:grid-cols-[minmax(0,1fr)_auto] max-sm:items-center max-sm:py-1"
          >
            <TableCell class="max-sm:h-auto max-sm:truncate">
              {{ user.email }}<StatusBadge v-if="user.invited" status="invited" class="ml-2" />
            </TableCell>
            <TableCell class="max-sm:row-start-2 max-sm:h-auto max-sm:pl-4"
              ><RoleSelect
                :model-value="user.role"
                @update:model-value="(role) => setRole({ id: user.id, role })"
            /></TableCell>
            <TableCell class="hidden text-muted-foreground tabular-nums md:table-cell">
              {{ user.last_login_at ? formatDateTime(user.last_login_at) : "Never" }}
            </TableCell>
            <TableCell class="text-right max-sm:h-auto">
              <RowMenu :name="user.email">
                <DropdownMenuItem @select="sendLink(user)">{{
                  user.invited ? "Send invite again" : "Send password link"
                }}</DropdownMenuItem>
                <DropdownMenuItem
                  v-if="user.id !== me?.id"
                  variant="destructive"
                  @select="askToRemove(user)"
                  >Remove</DropdownMenuItem
                >
              </RowMenu>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </DataPanel>
  </ListState>

  <ConfirmDialog
    v-model:open="isRemoving"
    label="Remove"
    :title="`Remove ${userToRemove?.email}?`"
    text="This user is logged out at once and loses access."
    @confirm="remove(userToRemove!.id)"
  />
  <FormDialog
    v-model:open="isInviting"
    title="Invite user"
    action="Send invite"
    :disabled="isSending"
    class="sm:max-w-sm"
    @submit="invite()"
  >
    <FormField v-model="email" label="Email" type="email" required />
    <div class="grid gap-2">
      <span class="text-sm font-medium">Role</span>
      <RoleSelect v-model="role" />
      <p class="text-sm text-muted-foreground">
        Viewers read everything. Editors can also send, cancel and block. Admins can also manage
        users and API keys.
      </p>
    </div>
  </FormDialog>
</template>
