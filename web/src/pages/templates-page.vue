<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed, defineAsyncComponent } from "vue";
import { useRoute } from "vue-router";
import ListState from "@/components/list-state.vue";
import SearchInput from "@/components/search-input.vue";
import TemplateCard from "@/components/templates/template-card.vue";
import TemplatesHeader from "@/components/templates/templates-header.vue";
import { Button } from "@/components/ui/button";
import { useSearch } from "@/composables/use-search";
import type { TemplateSummary } from "@/lib/api";
import { api } from "@/lib/api";

const TemplateEditor = defineAsyncComponent(
  () => import("@/components/templates/template-editor.vue"),
);
const newDesign = "new-template";
const newHtml = "new-html";
const route = useRoute();
const name = computed(() => String(route.params.name ?? ""));
const { data, isPending, error, refetch } = useQuery({
  queryKey: ["templates"],
  queryFn: () => api<{ data: TemplateSummary[] }>("GET", "/templates"),
  enabled: () => !name.value,
});
const templates = computed(() => data.value?.data ?? []);
const { search, found } = useSearch(
  () => templates.value,
  (template) => [template.name],
);
</script>

<template>
  <TemplateEditor
    v-if="name"
    :key="name"
    :name="name === newDesign || name === newHtml ? undefined : name"
    :code="name === newHtml"
  />
  <template v-else>
    <TemplatesHeader channel="email">
      <Button variant="outline" as-child>
        <RouterLink :to="`/templates/email/${newHtml}`">Create from HTML</RouterLink>
      </Button>
    </TemplatesHeader>
    <SearchInput v-model="search" label="Name" class="mb-3" />
    <ListState
      :pending="isPending"
      :error="error"
      :empty="!found.length"
      :text="templates.length ? 'Nothing found' : 'No email templates yet'"
      :hint="
        templates.length ? undefined : 'Templates are used in broadcasts, journeys and the API.'
      "
      @retry="refetch()"
    >
      <div class="grid gap-x-5 gap-y-8 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
        <TemplateCard v-for="template in found" :key="template.name" :template="template" />
      </div>
    </ListState>
  </template>
</template>
