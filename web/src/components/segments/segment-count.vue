<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed } from "vue";
import { formatNumber } from "@/lib/format";
import type { CountQuery } from "@/lib/segment";
import { countQuery } from "@/lib/segment";

const props = defineProps<{ query: CountQuery }>();
const { data, error } = useQuery(computed(() => countQuery(props.query)));
const text = computed(() => {
  if (error.value) {
    return "No count";
  }

  return data.value === undefined ? "" : formatNumber(data.value);
});
</script>

<template>
  <span class="tabular-nums" :class="error ? 'text-bad' : ''" :title="error?.message">{{
    text
  }}</span>
</template>
