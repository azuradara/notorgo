<script setup lang="ts">
import type { RouteLocationRaw } from "vue-router";

defineProps<{ to: RouteLocationRaw }>();
</script>

<template>
  <RouterLink :to="to" class="outline-none focus-visible:underline" @click.stop
    ><slot
  /></RouterLink>
</template>
