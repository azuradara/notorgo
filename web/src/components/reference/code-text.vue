<script setup lang="ts">
import { computed } from "vue";

const props = defineProps<{ text: string }>();
const parts = computed(() => props.text.split(/[`']([\w{][^`']*)[`']/));
</script>

<template>
  <span
    ><template v-for="(part, i) in parts" :key="i"
      ><code v-if="i % 2" class="font-mono text-foreground">{{ part }}</code
      ><template v-else>{{ part }}</template></template
    ></span
  >
</template>
