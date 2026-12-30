<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import DataPanel from "@/components/data-panel.vue";
import JourneyEditor from "@/components/journeys/journey-editor.vue";
import JourneyTable from "@/components/journeys/journey-table.vue";
import ListState from "@/components/list-state.vue";
import PageHeader from "@/components/page-header.vue";
import { Button } from "@/components/ui/button";
import { useAction } from "@/composables/use-action";
import { useJourneys } from "@/composables/use-journeys";
import { useOrganization } from "@/composables/use-organization";
import { useSession } from "@/composables/use-session";
import type { Journey } from "@/lib/api";
import { api } from "@/lib/api";

const organization = useOrganization();
const route = useRoute();
const router = useRouter();
const { canWrite } = useSession();
const id = computed(() => String(route.params.id ?? ""));
const { data: journeys, isPending, error, refetch } = useJourneys(() => !id.value);
const { mutate: create, isPending: isCreating } = useAction(
  () =>
    api<Journey>("POST", "/journeys", {
      name: "Untitled journey",
      definition: { trigger: {}, steps: [], timezone: organization.value?.timezone },
    }),
  (journey) => router.push(`/journeys/${journey.id}`),
);
</script>

<template>
  <JourneyEditor v-if="id" :id="id" :key="id" />
  <template v-else>
    <PageHeader title="Journeys">
      <span class="text-[13px] text-muted-foreground">Last 30 days</span>
      <Button v-if="canWrite" :disabled="isCreating" @click="create()">Create journey</Button>
    </PageHeader>
    <ListState
      :pending="isPending"
      :error="error"
      :empty="!journeys?.length"
      text="No journeys yet"
      hint="A journey is a series of steps that contacts go through after an event, on a date or when they match a segment."
      @retry="refetch()"
    >
      <DataPanel flush>
        <JourneyTable :journeys="journeys ?? []" days="30" />
      </DataPanel>
    </ListState>
  </template>
</template>
