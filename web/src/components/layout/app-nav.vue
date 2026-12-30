<script setup lang="ts">
import { computed } from "vue";
import NavLink from "@/components/layout/nav-link.vue";
import { useActiveBroadcast } from "@/composables/use-broadcasts";
import { useObjectTypes } from "@/composables/use-names";
import { useSession } from "@/composables/use-session";
import { reference, settings, withObjects } from "@/lib/nav";

const { isAdmin } = useSession();
const progress = useActiveBroadcast();
const types = useObjectTypes();
const sections = computed(() => withObjects(types.value));
</script>

<template>
  <nav class="flex min-h-0 flex-1 flex-col gap-5 overflow-y-auto" aria-label="Main">
    <div v-for="section in sections" :key="section.links[0]!.to" class="grid gap-px">
      <h2 v-if="section.title" class="mb-1 px-2 text-xs text-muted-foreground">
        {{ section.title }}
      </h2>
      <NavLink v-for="link in section.links" :key="link.to" :link="link">
        <span
          v-if="link.to === '/broadcasts' && progress"
          class="ml-auto text-xs font-normal tabular-nums text-muted-foreground"
          title="A broadcast is sending"
          >{{ progress }}</span
        >
      </NavLink>
    </div>
    <div class="mt-auto grid gap-px">
      <NavLink :link="reference" />
      <NavLink v-if="isAdmin" :link="settings" />
    </div>
  </nav>
</template>
