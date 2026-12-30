<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { refDebounced } from "@vueuse/core";
import { computed, reactive, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import ChannelIcon from "@/components/channel-icon.vue";
import CodeExample from "@/components/code-example.vue";
import DataPanel from "@/components/data-panel.vue";
import ListState from "@/components/list-state.vue";
import MessagePanel from "@/components/messages/message-panel.vue";
import MessageTrail from "@/components/messages/message-trail.vue";
import OptionSelect from "@/components/option-select.vue";
import PageButtons from "@/components/page-buttons.vue";
import PageHeader from "@/components/page-header.vue";
import RowLink from "@/components/row-link.vue";
import SearchInput from "@/components/search-input.vue";
import SegmentedControl from "@/components/segmented-control.vue";
import TimeAgo from "@/components/time-ago.vue";
import { Button } from "@/components/ui/button";
import { Table, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { useNeighbors } from "@/composables/use-neighbors";
import { usePages } from "@/composables/use-pages";
import type { Message, Stats } from "@/lib/api";
import { api } from "@/lib/api";
import { channelNames } from "@/lib/channels";
import { sendExample } from "@/lib/example";
import { contactLink, recipientOf } from "@/lib/format";

const channels = { all: "All channels", ...channelNames };
const statuses = {
  all: "All statuses",
  scheduled: "Scheduled",
  queued: "Queued",
  sent: "Sent",
  delivered: "Delivered",
  bounced: "Bounced",
  complained: "Complained",
  failed: "Failed",
  suppressed: "Suppressed",
  cancelled: "Cancelled",
};
const sources = {
  all: "All",
  api: "API",
  broadcast: "Broadcasts",
  journey: "Journeys",
  test: "Tests",
};
const noSender = { broadcast: "", journey: "", contact: "" };
const noFilters = { channel: "all", type: "all", status: "all", source: "all", ...noSender };

const route = useRoute();
const router = useRouter();
const selected = computed(() => String(route.params.id ?? ""));
const fromQuery = (key: string) => String(route.query[key] ?? "");

const search = ref(fromQuery("recipient") || fromQuery("metadata"));
const typed = refDebounced(search, 300);
const isMetadata = computed(() => /^[\w-]+:/.test(typed.value));
const filters = reactive({
  channel: fromQuery("channel") || "all",
  type: fromQuery("type") || "all",
  status: fromQuery("status") || "all",
  source: fromQuery("source") || "all",
  broadcast: fromQuery("broadcast"),
  journey: fromQuery("journey"),
  contact: fromQuery("contact"),
});
const active = computed(() => {
  const chosen = Object.entries(filters).filter(([, value]) => value && value !== "all");
  return {
    recipient: isMetadata.value ? undefined : typed.value.trim() || undefined,
    metadata: isMetadata.value ? typed.value : undefined,
    ...Object.fromEntries(chosen),
  };
});
const isFiltered = computed(() => Object.values(active.value).some(Boolean));
const sender = computed(() => {
  if (filters.broadcast) {
    return { label: "broadcast", to: `/broadcasts/${filters.broadcast}` };
  }

  if (filters.journey) {
    return { label: "journey", to: `/journeys/${filters.journey}` };
  }

  if (filters.contact) {
    return { label: "contact", to: contactLink(filters.contact) };
  }

  return undefined;
});

const {
  rows: messages,
  isPending,
  error,
  refetch,
  pager,
} = usePages(
  () => "/messages",
  (message: Message) => message.id,
  { params: () => active.value, poll: true },
);
const { previous, next } = useNeighbors(
  () => messages.value,
  () => selected.value,
);

const { data: stats } = useQuery({
  queryKey: ["stats", "90"],
  queryFn: () => api<{ data: Stats[] }>("GET", "/messages/stats?days=90"),
});
const types = computed(() => {
  const names = new Set((stats.value?.data ?? []).map(({ type }) => type));
  names.add(filters.type);
  names.delete("all");
  names.delete("");
  return {
    all: "All types",
    ...Object.fromEntries([...names].sort().map((name) => [name, name])),
  };
});

const toggleLink = (id: string) => ({
  path: id === selected.value ? "/messages" : `/messages/${id}`,
  query: route.query,
});
const toggle = (id: string) => router.push(toggleLink(id));
const close = () => router.push({ path: "/messages", query: route.query });
const otherRecipients = ({ to, cc, bcc }: Message) => to.length + cc.length + bcc.length - 1;

function reset() {
  search.value = "";
  Object.assign(filters, noFilters);
}

watch(active, (query) => router.replace({ path: route.path, query }));
</script>

<template>
  <div class="transition-[padding] duration-250 ease-out" :class="selected ? 'xl:pr-130' : ''">
    <PageHeader title="Messages">
      <SegmentedControl
        v-if="!filters.broadcast && !filters.journey"
        v-model="filters.source"
        label="Source"
        :options="sources"
      />
    </PageHeader>
    <div class="mb-3 flex flex-wrap gap-2">
      <SearchInput
        v-model="search"
        label="Email address, phone number or metadata"
        placeholder="Email address, phone number or metadata, e.g. order_id:1042"
        class="min-w-60 flex-1"
      />
      <OptionSelect v-model="filters.channel" label="Channel" :options="channels" />
      <OptionSelect v-model="filters.type" label="Type" :options="types" handles />
      <OptionSelect v-model="filters.status" label="Status" :options="statuses" />
    </div>

    <p v-if="sender" class="mb-3 flex items-center gap-3 rounded-md bg-muted py-1 pl-3 pr-1">
      <span
        >Messages of one
        <RouterLink :to="sender.to" class="text-link">{{ sender.label }}</RouterLink></span
      >
      <Button
        variant="ghost"
        size="icon-sm"
        aria-label="Show all messages"
        class="ml-auto"
        @click="Object.assign(filters, noSender)"
        ><span class="i-lucide-x size-4" aria-hidden="true"
      /></Button>
    </p>

    <ListState
      :pending="isPending"
      :error="error"
      :empty="!messages.length"
      :text="isFiltered ? 'No messages found' : 'No messages yet'"
      :hint="isFiltered ? undefined : 'Create an API key and send your first message.'"
      @retry="refetch()"
    >
      <template #empty>
        <Button v-if="isFiltered" variant="outline" size="sm" @click="reset()"
          >Clear filters</Button
        >
        <CodeExample v-else :code="sendExample()" />
      </template>
      <DataPanel flush>
        <Table class="table-fixed">
          <TableHeader>
            <TableRow>
              <TableHead class="w-24 sm:w-42">Status</TableHead>
              <TableHead>Recipient</TableHead>
              <TableHead class="hidden sm:table-cell">Subject</TableHead>
              <TableHead
                class="hidden w-56 lg:table-cell xl:w-68"
                :class="selected ? 'xl:hidden' : ''"
                >Type</TableHead
              >
              <TableHead class="w-28 text-right">Created</TableHead>
            </TableRow>
          </TableHeader>
          <TransitionGroup
            :key="pager.page"
            tag="tbody"
            name="row"
            class="[&_tr:last-child]:border-0"
          >
            <TableRow
              v-for="message in messages"
              :key="message.id"
              class="cursor-pointer"
              :data-state="message.id === selected ? 'selected' : undefined"
              data-opens="Message"
              @click="toggle(message.id)"
            >
              <TableCell><MessageTrail :message="message" aligned /></TableCell>
              <TableCell class="truncate">
                <ChannelIcon :channel="message.channel" class="mr-2 align-[-3px]" />
                <RowLink :to="toggleLink(message.id)">{{ recipientOf(message) }}</RowLink
                ><span v-if="otherRecipients(message)" class="ml-1 text-muted-foreground"
                  >+{{ otherRecipients(message) }}</span
                >
              </TableCell>
              <TableCell class="hidden truncate sm:table-cell"
                ><bdi :class="{ 'font-mono': message.subject === message.type }">{{
                  message.subject
                }}</bdi></TableCell
              >
              <TableCell
                class="hidden truncate text-muted-foreground lg:table-cell"
                :class="selected ? 'xl:hidden' : ''"
                ><span class="font-mono">{{ message.type }}</span></TableCell
              >
              <TableCell class="text-right"><TimeAgo :at="message.created_at" /></TableCell>
            </TableRow>
          </TransitionGroup>
        </Table>
        <template #footer><PageButtons :pager="pager" /></template
      ></DataPanel>
    </ListState>
  </div>

  <MessagePanel :id="selected" :previous="previous" :next="next" @close="close()" @go="toggle" />
</template>
