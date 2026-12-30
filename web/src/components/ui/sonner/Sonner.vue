<script lang="ts" setup>
import type { ToasterProps } from "vue-sonner"
import { cn } from "cn"
import { Toaster as Sonner } from "vue-sonner"

const props = defineProps<ToasterProps>()
</script>

<template>
  <Sonner
    :class="cn('toaster group', props.class)"
    :style="{
      '--normal-bg': 'oklch(var(--popover))',
      '--normal-text': 'oklch(var(--popover-foreground))',
      '--normal-border': 'oklch(var(--border))',
      '--border-radius': 'var(--radius)',
    }"
    v-bind="props"
  >
    <template #success-icon>
      <span class="i-lucide-circle-check size-4 text-good" aria-hidden="true" />
    </template>
    <template #info-icon>
      <span class="i-lucide-info size-4" aria-hidden="true" />
    </template>
    <template #warning-icon>
      <span class="i-lucide-triangle-alert size-4 text-warn" aria-hidden="true" />
    </template>
    <template #error-icon>
      <span class="i-lucide-octagon-x size-4 text-bad" aria-hidden="true" />
    </template>
    <template #loading-icon>
      <div>
        <span class="i-lucide-loader-circle size-4 animate-spin" aria-hidden="true" />
      </div>
    </template>
    <template #close-icon>
      <span class="i-lucide-x size-4" aria-hidden="true" />
    </template>
  </Sonner>
</template>
