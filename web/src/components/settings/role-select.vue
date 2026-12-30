<script setup lang="ts">
import OptionSelect from "@/components/option-select.vue";
import type { Role } from "@/lib/api";

const model = defineModel<Role>({ required: true });
</script>

<template>
  <OptionSelect
    v-model="model"
    label="Role"
    :options="{ admin: 'Admin', editor: 'Editor', viewer: 'Viewer' }"
    class="w-32"
  />
</template>
