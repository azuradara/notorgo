<script setup lang="ts">
import { computed } from "vue";

const props = defineProps<{ text: string }>();
const parts = computed(() => props.text.split("`"));
</script>

<template>
  <span
    ><template v-for="(part, i) in parts" :key="i"
      ><span v-if="i % 2" class="font-mono text-foreground">{{ part }}</span
      ><template v-else>{{ part }}</template></template
    ></span
  >
</template>
