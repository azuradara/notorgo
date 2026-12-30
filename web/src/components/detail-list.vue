<script setup lang="ts">
defineProps<{ rows: (readonly [string, string])[]; mono?: string[]; handles?: boolean }>();
</script>

<template>
  <dl class="grid grid-cols-[minmax(5rem,auto)_minmax(0,1fr)] gap-x-4 gap-y-2">
    <template v-for="([name, value], i) in rows" :key="i">
      <dt class="max-w-48 break-words text-muted-foreground">
        <span :class="{ 'font-mono': handles }">{{ name }}</span>
      </dt>
      <dd class="break-words" :class="mono?.includes(name) ? 'font-mono' : ''">
        {{ value }}
      </dd>
    </template>
  </dl>
</template>
