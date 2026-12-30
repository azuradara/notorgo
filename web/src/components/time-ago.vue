<script setup lang="ts">
import { useClock } from "@/composables/use-clock";
import { formatAgo, formatDateTime } from "@/lib/format";

defineProps<{ at: string }>();
const now = useClock();
</script>

<template>
  <time
    :datetime="at"
    :title="formatDateTime(at)"
    class="tabular-nums whitespace-nowrap text-muted-foreground"
    >{{ formatAgo(at, now) }}</time
  >
</template>
