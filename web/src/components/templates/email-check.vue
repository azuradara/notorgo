<script setup lang="ts">
import { computed } from "vue";
import type { Findings } from "@/lib/api";

type State = Findings["links"][number]["state"];

const props = defineProps<{
  findings?: Findings;
  error?: Error | null;
  steps?: Record<string, string>;
  brief?: boolean;
}>();

const order: State[] = ["broken", "unknown", "working"];
const states = { broken: "Broken", unknown: "Not checked", working: "Working" };
const tones = { broken: "text-bad", unknown: "text-muted-foreground", working: "text-good" };

const linksIn = (state: State) => props.findings?.links.filter((l) => l.state === state) ?? [];
const links = computed(() => order.flatMap(linksIn));
const summary = computed(() => {
  const count = (state: State) => linksIn(state).length;
  return [
    `${count("working")} of ${links.value.length} links work`,
    count("unknown") && `${count("unknown")} not checked`,
  ]
    .filter(Boolean)
    .join(", ");
});
</script>

<template>
  <p v-if="error" role="alert" class="text-bad">{{ error.message }}</p>
  <p v-else-if="!findings" class="text-muted-foreground" aria-live="polite">Checking the links</p>
  <div v-else class="grid min-w-0 gap-3">
    <ul v-if="findings.issues.length" class="grid min-w-0 gap-2.5">
      <li v-for="(issue, i) in findings.issues" :key="i" class="flex min-w-0 gap-2.5">
        <span
          class="mt-0.5 size-4 shrink-0"
          :class="
            issue.level === 'error'
              ? 'i-lucide-circle-x text-bad'
              : 'i-lucide-triangle-alert text-warn'
          "
          role="img"
          :aria-label="issue.level === 'error' ? 'Error' : 'Warning'"
        />
        <div class="min-w-0 flex-1">
          <p class="break-words">{{ issue.text }}</p>
          <a
            v-if="issue.link"
            :href="issue.link"
            target="_blank"
            rel="noreferrer"
            class="text-link block truncate text-[13px]"
            >{{ issue.link }}</a
          >
          <p v-if="issue.step" class="truncate text-[13px] text-muted-foreground">
            {{ steps?.[issue.step] ?? issue.step }}
          </p>
        </div>
        <span v-if="issue.locales" class="shrink-0 text-[13px] text-muted-foreground">{{
          issue.locales.join(", ")
        }}</span>
      </li>
    </ul>
    <p v-else class="flex items-center gap-2.5">
      <span class="i-lucide-circle-check size-4 text-good" aria-hidden="true" />No problems
    </p>
    <details v-if="links.length && !brief" class="min-w-0">
      <summary class="cursor-pointer text-muted-foreground hover:text-foreground">
        {{ summary }}
      </summary>
      <ul class="mt-2 grid min-w-0 gap-1.5 text-[13px]">
        <li v-for="link in links" :key="link.url" class="flex min-w-0 items-baseline gap-3">
          <a :href="link.url" target="_blank" rel="noreferrer" class="text-link min-w-0 truncate">{{
            link.url
          }}</a>
          <span class="ml-auto shrink-0" :class="tones[link.state]">{{ states[link.state] }}</span>
        </li>
      </ul>
    </details>
  </div>
</template>
