<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import DataPanel from "@/components/data-panel.vue";
import ImportDetail from "@/components/imports/import-detail.vue";
import ImportUpload from "@/components/imports/import-upload.vue";
import ListState from "@/components/list-state.vue";
import StatusBadge from "@/components/status-badge.vue";
import PageButtons from "@/components/page-buttons.vue";
import PageHeader from "@/components/page-header.vue";
import RowLink from "@/components/row-link.vue";
import TimeAgo from "@/components/time-ago.vue";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { usePages } from "@/composables/use-pages";
import { useSession } from "@/composables/use-session";
import type { Import } from "@/lib/api";
import { formatNumber } from "@/lib/format";

const route = useRoute();
const router = useRouter();
const { canWrite } = useSession();
const id = computed(() => String(route.params.id ?? ""));
const { rows, isPending, error, refetch, pager } = usePages(
  () => "/imports",
  (item: Import) => item.id,
  { poll: true, enabled: () => !id.value },
);
</script>

<template>
  <ImportDetail v-if="id" :id="id" :key="id" />
  <template v-else>
    <PageHeader title="Imports" :back="{ to: '/contacts', label: 'Contacts' }">
      <ImportUpload v-if="canWrite" />
    </PageHeader>
    <ListState
      :pending="isPending"
      :error="error"
      :empty="!rows.length"
      text="No imports yet"
      hint="Upload a CSV file with the ID of each contact, up to 50 MB."
      @retry="refetch()"
    >
      <DataPanel flush>
        <Table class="table-fixed">
          <TableHeader>
            <TableRow>
              <TableHead>File</TableHead>
              <TableHead class="w-28">Status</TableHead>
              <TableHead class="hidden w-24 text-right md:table-cell">Updated</TableHead>
              <TableHead class="hidden w-24 text-right md:table-cell">Created</TableHead>
              <TableHead class="hidden w-24 text-right md:table-cell">Refused</TableHead>
              <TableHead class="hidden w-28 text-right sm:table-cell">Uploaded</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow
              v-for="item in rows"
              :key="item.id"
              class="cursor-pointer"
              @click="router.push(`/imports/${item.id}`)"
            >
              <TableCell class="truncate font-medium"
                ><RowLink :to="`/imports/${item.id}`">{{ item.filename }}</RowLink></TableCell
              >
              <TableCell><StatusBadge :status="item.status" /></TableCell>
              <TableCell
                v-for="count in ['updated', 'created', 'refused'] as const"
                :key="count"
                class="hidden text-right tabular-nums md:table-cell"
                >{{ item.finished_at ? formatNumber(item[count]) : "" }}</TableCell
              >
              <TableCell class="hidden text-right sm:table-cell"
                ><TimeAgo :at="item.created_at"
              /></TableCell>
            </TableRow>
          </TableBody>
        </Table>
        <template #footer><PageButtons :pager="pager" /></template>
      </DataPanel>
    </ListState>
  </template>
</template>
