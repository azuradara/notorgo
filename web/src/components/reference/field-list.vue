<script setup lang="ts">
import CodeText from "@/components/reference/code-text.vue";
import type { Field } from "@/lib/schema";

const props = defineProps<{ fields: Field[]; returned?: boolean }>();

function details({ type, limits, required }: Field) {
  const parts = [type, ...limits];
  if (required && !props.returned) {
    parts.push("required");
  }

  return parts.join(", ");
}

const optionList = ({ options }: Field) => options.map((option) => `\`${option}\``).join(", ");
</script>

<template>
  <ul class="divide-y">
    <li v-for="f in fields" :key="f.name" class="grid gap-1 py-2.5">
      <div class="flex flex-wrap items-baseline gap-x-2 text-[13px]">
        <code class="font-mono font-medium break-all">{{ f.name }}</code>
        <span class="text-muted-foreground">{{ details(f) }}</span>
      </div>
      <p v-if="f.description" class="text-[13px] text-muted-foreground">
        <CodeText :text="f.description" />
      </p>
      <p v-if="f.options.length" class="text-[13px] text-muted-foreground">
        <CodeText :text="optionList(f)" />
      </p>
      <details v-if="f.fields.length" class="group/fields">
        <summary
          class="inline-flex cursor-pointer list-none items-center gap-1 rounded-sm text-[13px] text-foreground/75 outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring [&::-webkit-details-marker]:hidden"
        >
          <span
            class="i-lucide-chevron-right size-3.5 transition-transform group-open/fields:rotate-90"
            aria-hidden="true"
          />{{ f.fields.length === 1 ? "1 field" : `${f.fields.length} fields` }}
        </summary>
        <FieldList :fields="f.fields" :returned="returned" class="mt-1 ml-[6.5px] border-l pl-4" />
      </details>
    </li>
  </ul>
</template>
