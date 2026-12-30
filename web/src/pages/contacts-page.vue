<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import CodeExample from "@/components/code-example.vue";
import ContactBrowser from "@/components/contacts/contact-browser.vue";
import ContactDetail from "@/components/contacts/contact-detail.vue";
import PageHeader from "@/components/page-header.vue";
import { Button } from "@/components/ui/button";
import { contactExample } from "@/lib/example";

const route = useRoute();
const id = computed(() => String(route.params.id ?? ""));
</script>

<template>
  <ContactDetail v-if="id" :id="id" :key="id" />
  <template v-else>
    <PageHeader title="Contacts"
      ><Button as-child variant="outline"
        ><RouterLink to="/imports">Import</RouterLink></Button
      ></PageHeader
    >
    <ContactBrowser
      ><template #empty><CodeExample :code="contactExample()" /></template
    ></ContactBrowser>
  </template>
</template>
