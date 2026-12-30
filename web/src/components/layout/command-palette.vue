<script setup lang="ts">
import { keepPreviousData, useQuery } from "@tanstack/vue-query";
import { onKeyStroke, refDebounced } from "@vueuse/core";
import {
  DialogContent,
  DialogOverlay,
  DialogPortal,
  DialogRoot,
  DialogTitle,
  ListboxContent,
  ListboxFilter,
  ListboxGroup,
  ListboxGroupLabel,
  ListboxItem,
  ListboxRoot,
} from "reka-ui";
import { computed, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { useBroadcasts } from "@/composables/use-broadcasts";
import { useAllTemplates, useObjectTypes, useSegments } from "@/composables/use-names";
import { useSession } from "@/composables/use-session";
import type { Contact, Journey, Page } from "@/lib/api";
import { api, query } from "@/lib/api";
import { channelKeys, channels } from "@/lib/channels";
import { contactLink } from "@/lib/format";
import type { Link } from "@/lib/nav";
import { reference, settings, tabs, withObjects } from "@/lib/nav";

interface Group {
  title: string;
  links: Link[];
}

const open = defineModel<boolean>("open", { required: true });
const router = useRouter();
const { isAdmin, canWrite } = useSession();
const text = ref("");
const typed = refDebounced(text, 200);
const contactSearch = computed(() => typed.value.trim());
const canSearchContacts = computed(() => contactSearch.value.length > 1);

const templates = useAllTemplates();
const segments = useSegments();
const objectTypes = useObjectTypes();
const { data: broadcasts } = useBroadcasts();
const { data: journeys } = useQuery({
  queryKey: ["journeys", "latest"],
  queryFn: () => api<Page<Journey>>("GET", "/journeys?limit=50"),
  enabled: open,
  staleTime: 30000,
});
const { data: contacts } = useQuery({
  queryKey: ["contacts", "search", typed],
  queryFn: () =>
    api<Page<Contact>>("GET", `/contacts?${query({ search: contactSearch.value, limit: 5 })}`),
  enabled: () => open.value && canSearchContacts.value,
  placeholderData: keepPreviousData,
});

const pages = computed<Link[]>(() => {
  const links = withObjects(objectTypes.value).flatMap((section) => section.links);
  const settingsLinks = tabs
    .flatMap((group) => group.links)
    .map((tab) => ({ ...settings, to: tab.to, label: `Settings: ${tab.label}` }));
  return [...links, reference, ...(isAdmin.value ? settingsLinks : [])];
});
const createLinks: Link[] = [
  { to: "/broadcasts?create=1", label: "Create broadcast", icon: "i-lucide-plus" },
  ...channelKeys.map((channel) => ({
    to: `/templates/${channel}/new-template`,
    label: `Create ${channels[channel].noun} template`,
    icon: "i-lucide-plus",
  })),
  { to: "/segments/new-segment", label: "Create segment", icon: "i-lucide-plus" },
];

const broadcastGroup = computed(() => {
  const links = broadcasts.value?.data.map(({ id, name }) => ({
    to: `/broadcasts/${id}`,
    label: name,
  }));
  return groupOf("Broadcasts", "i-lucide-megaphone", links);
});
const journeyGroup = computed(() => {
  const links = journeys.value?.data.map(({ id, name }) => ({
    to: `/journeys/${id}`,
    label: name,
  }));
  return groupOf("Journeys", "i-lucide-route", links);
});
const templateGroups = computed(() =>
  channelKeys.map((channel) => {
    const { label, icon } = channels[channel];
    const links = templates[channel].value?.map((name) => ({
      to: `/templates/${channel}/${name}`,
      label: name,
      handle: true,
    }));
    return groupOf(
      `${label} templates`,
      channel === "email" ? "i-lucide-layout-template" : icon,
      links,
    );
  }),
);
const segmentGroup = computed(() => {
  const links = segments.value?.map((name) => ({
    to: `/segments/${name}`,
    label: name,
    handle: true,
  }));
  return groupOf("Segments", "i-lucide-filter", links);
});
const contactGroup = computed<Group>(() => {
  const found = canSearchContacts.value ? (contacts.value?.data ?? []) : [];
  const links = found.map((contact) => ({
    to: contactLink(contact.id),
    label: contact.email ?? contact.id,
    icon: "i-lucide-contact",
  }));
  return { title: "Contacts", links };
});

const groups = computed(() => {
  const all: Group[] = [
    { title: "Pages", links: matching(pages.value) },
    { title: "Create", links: canWrite.value ? matching(createLinks) : [] },
  ];
  if (text.value.trim()) {
    all.push(
      broadcastGroup.value,
      journeyGroup.value,
      ...templateGroups.value,
      segmentGroup.value,
      contactGroup.value,
    );
  }

  return all.filter((group) => group.links.length);
});

function matching(links: Link[]) {
  const words = text.value.toLowerCase().split(/\s+/).filter(Boolean);
  return links.filter(({ label }) => words.every((word) => label.toLowerCase().includes(word)));
}

function groupOf(title: string, icon: string, links: Omit<Link, "icon">[] = []): Group {
  return { title, links: matching(links.map((link) => ({ ...link, icon }))).slice(0, 5) };
}

function go(to: string) {
  open.value = false;
  void router.push(to);
}

onKeyStroke("k", (e) => {
  if (e.metaKey || e.ctrlKey) {
    e.preventDefault();
    open.value = !open.value;
  }
});
watch(open, () => (text.value = ""));
</script>

<template>
  <DialogRoot v-model:open="open">
    <DialogPortal>
      <DialogOverlay class="fixed inset-0 z-50 bg-black/25 dark:bg-black/50" />
      <DialogContent
        :aria-describedby="undefined"
        class="fixed left-1/2 top-[14vh] z-50 w-[calc(100%-2rem)] max-w-xl -translate-x-1/2 overflow-hidden rounded-xl border bg-popover shadow-xl outline-none"
      >
        <DialogTitle class="sr-only">Search</DialogTitle>
        <ListboxRoot highlight-on-hover>
          <div class="flex items-center gap-3 border-b px-4">
            <span class="i-lucide-search size-4 text-muted-foreground" aria-hidden="true" />
            <ListboxFilter
              v-model="text"
              auto-focus
              placeholder="Page, contact, broadcast, journey or template"
              class="h-12 min-w-0 flex-1 bg-transparent text-[15px] outline-none placeholder:text-muted-foreground"
            />
          </div>
          <ListboxContent class="max-h-[52vh] overflow-y-auto p-2">
            <p v-if="!groups.length" class="py-8 text-center text-muted-foreground">
              No results. Contacts are found by the start of the email address or ID.
            </p>
            <ListboxGroup v-for="group in groups" :key="group.title" class="not-first:mt-2">
              <ListboxGroupLabel class="px-2 py-1 text-xs text-muted-foreground">{{
                group.title
              }}</ListboxGroupLabel>
              <ListboxItem
                v-for="link in group.links"
                :key="link.to"
                :value="link.to"
                class="flex h-9 cursor-pointer items-center gap-3 rounded-md px-2 outline-none data-[highlighted]:bg-accent"
                @select="go(link.to)"
              >
                <span :class="link.icon" class="size-4 text-muted-foreground" aria-hidden="true" />
                <span class="truncate" :class="{ 'font-mono': link.handle }">{{ link.label }}</span>
              </ListboxItem>
            </ListboxGroup>
          </ListboxContent>
        </ListboxRoot>
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>
