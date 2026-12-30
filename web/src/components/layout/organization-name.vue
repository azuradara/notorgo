<script setup lang="ts">
import { computed } from "vue";
import { useOrganization } from "@/composables/use-organization";
import { icon } from "@/lib/brand-icon";

const organization = useOrganization();
const name = computed(() => organization.value && (organization.value.name || "notorgo"));
</script>

<template>
  <span class="flex min-w-0 items-center gap-2 font-semibold tracking-tight">
    <img :src="icon" alt="notorgo" class="size-5 shrink-0" />
    <span class="truncate">{{ name }}</span>
  </span>
</template>
