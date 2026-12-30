<script setup lang="ts">
import { useTitle } from "@vueuse/core";
import { Button } from "@/components/ui/button";

const props = defineProps<{ title: string; action: string; pending?: boolean; error?: string }>();
defineEmits<{ submit: [] }>();
useTitle(() => `${props.title} · Notorgo`);
</script>

<template>
  <main class="grid min-h-dvh grid-rows-[1fr_auto_1.4fr] justify-items-center bg-canvas p-4">
    <form
      class="row-start-2 grid w-full max-w-sm gap-5 rounded-xl border bg-background p-7"
      @submit.prevent="$emit('submit')"
    >
      <div class="grid gap-1">
        <span class="text-muted-foreground">notorgo</span>
        <h1 class="text-xl font-semibold tracking-tight">
          {{ title }}
        </h1>
      </div>
      <slot />
      <p v-if="error" role="alert" class="text-bad">
        {{ error }}
      </p>
      <Button type="submit" :disabled="pending">
        {{ action }}
      </Button>
      <slot name="footer" />
    </form>
  </main>
</template>
