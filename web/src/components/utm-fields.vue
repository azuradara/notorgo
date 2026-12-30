<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed } from "vue";
import FormField from "@/components/form-field.vue";
import type { Settings, UtmTags } from "@/lib/api";
import { api } from "@/lib/api";

defineProps<{ campaign: string }>();
const model = defineModel<UtmTags>({ required: true });
const { data: defaults } = useQuery({
  queryKey: ["utm"],
  queryFn: () => api<Settings["utm"]>("GET", "/utm"),
});
const enabledByDefault = computed(() => defaults.value?.enabled ?? false);
const enabled = computed({
  get: () => model.value.enabled ?? enabledByDefault.value,
  set: (value) => set("enabled", value === enabledByDefault.value ? undefined : value),
});

function set<K extends keyof UtmTags>(key: K, value: UtmTags[K]) {
  model.value = { ...model.value, [key]: value };
}
</script>

<template>
  <div class="grid gap-3">
    <label class="flex items-center gap-2">
      <input v-model="enabled" type="checkbox" class="size-4 shrink-0 accent-primary" />
      Add UTM tags to links
    </label>
    <div v-if="enabled" class="grid gap-3 sm:grid-cols-3">
      <FormField
        :model-value="model.source ?? ''"
        label="Source"
        maxlength="100"
        :placeholder="defaults?.source"
        @update:model-value="set('source', $event || undefined)"
      />
      <FormField
        :model-value="model.medium ?? ''"
        label="Medium"
        maxlength="100"
        :placeholder="defaults?.medium"
        @update:model-value="set('medium', $event || undefined)"
      />
      <FormField
        :model-value="model.campaign ?? ''"
        label="Campaign"
        maxlength="100"
        :placeholder="campaign"
        @update:model-value="set('campaign', $event || undefined)"
      />
    </div>
  </div>
</template>
