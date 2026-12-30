<script setup lang="ts">
import { computed } from "vue";
import CodeExample from "@/components/code-example.vue";
import CodeText from "@/components/reference/code-text.vue";
import FieldList from "@/components/reference/field-list.vue";
import type { Endpoint } from "@/lib/openapi";

const props = defineProps<{ endpoint: Endpoint }>();
const scopes = computed(() => {
  const names = props.endpoint.scopes.map((scope) => `\`${scope}\``);
  return `${names.length > 1 ? "Scopes" : "Scope"}: ${names.join(" and ")}`;
});
</script>

<template>
  <section
    :id="endpoint.id"
    class="grid scroll-mt-28 gap-x-10 gap-y-5 border-t py-8 first-of-type:border-t-0 first-of-type:pt-0 md:scroll-mt-14 lg:scroll-mt-0 xl:grid-cols-2"
  >
    <div class="min-w-0">
      <h3 class="text-base font-semibold">{{ endpoint.title }}</h3>
      <p class="mt-1 font-mono text-[13px] break-all">
        <span class="text-muted-foreground">{{ endpoint.method }}</span> {{ endpoint.path }}
      </p>
      <p v-if="endpoint.description" class="mt-3"><CodeText :text="endpoint.description" /></p>
      <p class="mt-3 text-[13px] text-muted-foreground">
        <CodeText :text="scopes" />
      </p>
      <div v-for="g in endpoint.parameters" :key="g.title" class="mt-5">
        <h4 class="border-b pb-2 text-[13px] font-medium">{{ g.title }}</h4>
        <FieldList :fields="g.fields" />
      </div>
      <details v-if="endpoint.returns.length" class="group mt-5">
        <summary
          class="flex cursor-pointer list-none items-center gap-1 border-b pb-2 text-[13px] font-medium outline-none focus-visible:ring-2 focus-visible:ring-ring [&::-webkit-details-marker]:hidden"
        >
          Response fields
          <span
            class="i-lucide-chevron-right size-3.5 text-muted-foreground transition-transform group-open:rotate-90"
            aria-hidden="true"
          />
        </summary>
        <FieldList :fields="endpoint.returns" returned />
      </details>
    </div>
    <div class="grid min-w-0 content-start gap-4 self-start xl:sticky xl:top-6">
      <CodeExample :code="endpoint.request" />
      <CodeExample
        v-if="endpoint.response"
        :code="endpoint.response"
        :title="`Response ${endpoint.status}`"
        lang="json"
      />
      <p v-else class="text-[13px] text-muted-foreground">
        The response has the status {{ endpoint.status }} and no body.
      </p>
    </div>
  </section>
</template>
