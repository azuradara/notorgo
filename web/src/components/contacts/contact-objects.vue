<script setup lang="ts">
import DataPanel from "@/components/data-panel.vue";
import HandleText from "@/components/handle-text.vue";
import PageButtons from "@/components/page-buttons.vue";
import { usePages } from "@/composables/use-pages";
import type { ObjectType, RelatedObject } from "@/lib/api";
import { objectLink, objectName, summarize } from "@/lib/format";

const props = defineProps<{ id: string; type: ObjectType }>();
const { rows, pager } = usePages(
  () => `/contacts/${encodeURIComponent(props.id)}/objects/${props.type.name}`,
  (row: RelatedObject) => row.id,
  { limit: 10 },
);
</script>

<template>
  <DataPanel v-if="rows.length" :title="type.label">
    <ul class="grid gap-2">
      <li v-for="object in rows" :key="object.id" class="min-w-0">
        <RouterLink :to="objectLink(object)" class="text-link break-words">{{
          objectName(object)
        }}</RouterLink>
        <p class="truncate text-[13px] text-muted-foreground">
          <HandleText :text="summarize(object.relationship)" />
        </p>
      </li>
    </ul>
    <template #footer><PageButtons :pager="pager" /></template>
  </DataPanel>
</template>
