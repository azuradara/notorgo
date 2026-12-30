<script setup lang="ts">
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";

defineProps<{ name: string; large?: boolean }>();
</script>

<template>
  <DropdownMenu>
    <DropdownMenuTrigger as-child>
      <Button
        type="button"
        variant="ghost"
        :size="large ? 'icon-sm' : 'icon-xs'"
        :class="large && '-mr-1.5'"
        :aria-label="`Actions for ${name}`"
        ><span class="i-lucide-ellipsis size-4" aria-hidden="true"
      /></Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end"><slot /></DropdownMenuContent>
  </DropdownMenu>
</template>
