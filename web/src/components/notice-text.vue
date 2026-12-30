<script setup lang="ts">
defineProps<{ warning?: boolean }>();
</script>

<template>
  <p
    role="alert"
    class="flex min-w-0 gap-2 rounded-md px-3 py-2 text-[13px]"
    :class="warning ? 'bg-warn/10 text-warn' : 'bg-bad/8 text-bad'"
  >
    <span
      class="mt-0.5 size-4 shrink-0"
      :class="warning ? 'i-lucide-triangle-alert' : 'i-lucide-circle-x'"
      aria-hidden="true"
    />
    <span class="min-w-0 break-words first-letter:uppercase"><slot /></span>
  </p>
</template>
