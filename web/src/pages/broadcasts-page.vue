<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import BroadcastDetail from "@/components/broadcasts/broadcast-detail.vue";
import BroadcastForm from "@/components/broadcasts/broadcast-form.vue";
import BroadcastRow from "@/components/broadcasts/broadcast-row.vue";
import ChannelTabs from "@/components/channel-tabs.vue";
import DataPanel from "@/components/data-panel.vue";
import ListState from "@/components/list-state.vue";
import PageButtons from "@/components/page-buttons.vue";
import PageHeader from "@/components/page-header.vue";
import SortHead from "@/components/sort-head.vue";
import { Button } from "@/components/ui/button";
import { Table, TableBody, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { usePages } from "@/composables/use-pages";
import { useSession } from "@/composables/use-session";
import type { Sort } from "@/composables/use-sort";
import type { Broadcast } from "@/lib/api";
import { channelKeys, channelNames, ratesOf } from "@/lib/channels";

const route = useRoute();
const router = useRouter();
const { canWrite } = useSession();
const id = computed(() => String(route.params.id ?? ""));
const isCreating = ref(false);

const channel = computed(() => channelKeys.find((key) => key === route.query.channel));
const rates = computed(() => ratesOf(channel.value));
const sort = ref<Sort>();
const { rows, isPending, error, refetch, pager } = usePages(
  () => "/broadcasts",
  (broadcast: Broadcast) => broadcast.id,
  {
    params: () => ({
      channel: channel.value,
      sort: sort.value?.key,
      order: sort.value?.up ? "asc" : undefined,
    }),
    poll: () => !sort.value,
    enabled: () => !id.value,
  },
);

const tabLink = (key: string) => ({
  path: "/broadcasts",
  query: key === "all" ? {} : { channel: key },
});
const open = (created: string) => router.push(`/broadcasts/${created}`);

watch(channel, () => {
  const isOnEveryTab = ["name", "contacts", "send_at"].includes(sort.value?.key ?? "");
  if (!isOnEveryTab) {
    sort.value = undefined;
  }
});
watch(
  () => route.query.create,
  (create) => {
    if (create) {
      isCreating.value = true;
      void router.replace("/broadcasts");
    }
  },
  { immediate: true },
);
</script>

<template>
  <BroadcastDetail v-if="id" :id="id" :key="id" />
  <template v-else>
    <PageHeader title="Broadcasts">
      <Button v-if="canWrite" @click="isCreating = true">Create broadcast</Button>
    </PageHeader>
    <ChannelTabs
      :options="{ all: 'All', ...channelNames }"
      :current="channel ?? 'all'"
      :to="tabLink"
    />
    <ListState
      :pending="isPending"
      :error="error"
      :empty="!rows.length"
      :text="channel ? `No ${channelNames[channel]} broadcasts yet` : 'No broadcasts yet'"
      hint="A broadcast is one template sent to every contact in a segment."
      @retry="refetch()"
    >
      <DataPanel flush>
        <Table class="table-fixed">
          <TableHeader>
            <TableRow>
              <SortHead v-model="sort" name="name">Name</SortHead>
              <TableHead class="hidden w-32 md:table-cell">Status</TableHead>
              <TableHead class="hidden w-52 xl:table-cell">Results</TableHead>
              <SortHead v-model="sort" name="contacts" end class="hidden w-28 lg:table-cell"
                >Contacts</SortHead
              >
              <SortHead
                v-for="rate in rates"
                :key="rate.key"
                v-model="sort"
                :name="rate.key"
                end
                class="w-24"
                :class="rate.key === 'delivered' ? 'hidden w-27 sm:table-cell' : ''"
                >{{ rate.label }}</SortHead
              >
              <SortHead v-model="sort" name="send_at" end class="hidden w-28 sm:table-cell"
                >Send time</SortHead
              >
            </TableRow>
          </TableHeader>
          <TableBody>
            <BroadcastRow
              v-for="broadcast in rows"
              :key="broadcast.id"
              :broadcast="broadcast"
              :rates="rates"
            />
          </TableBody>
        </Table>
        <template #footer><PageButtons :pager="pager" /></template
      ></DataPanel>
    </ListState>
  </template>
  <BroadcastForm v-model:open="isCreating" @saved="open" />
</template>
