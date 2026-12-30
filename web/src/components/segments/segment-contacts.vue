<script setup lang="ts">
import { useRouter } from "vue-router";
import ConfirmButton from "@/components/confirm-button.vue";
import ContactBrowser from "@/components/contacts/contact-browser.vue";
import ContactPicker from "@/components/contacts/contact-picker.vue";
import PageHeader from "@/components/page-header.vue";
import RowMenu from "@/components/row-menu.vue";
import { DropdownMenuItem } from "@/components/ui/dropdown-menu";
import { useAction } from "@/composables/use-action";
import { useSession } from "@/composables/use-session";
import type { Contact } from "@/lib/api";
import { api } from "@/lib/api";

const props = defineProps<{ name: string }>();
const router = useRouter();
const { canWrite } = useSession();
const path = `/segments/${props.name}`;
const pathOf = (contact: Contact) => `${path}/contacts/${encodeURIComponent(contact.id)}`;
const { mutate: add } = useAction((contact: Contact) => api("PUT", pathOf(contact)));
const { mutate: drop } = useAction((contact: Contact) => api("DELETE", pathOf(contact)));
const { mutate: remove } = useAction(
  () => api("DELETE", path),
  () => router.push("/segments"),
);
</script>

<template>
  <PageHeader :title="name" handle :back="{ to: '/segments', label: 'Segments' }">
    <div v-if="canWrite" class="w-72 max-w-full">
      <ContactPicker
        :model-value="null"
        aria-label="Add a contact"
        placeholder="Add a contact"
        @update:model-value="$event && add($event)"
      />
    </div>
    <ConfirmButton
      v-if="canWrite"
      label="Delete"
      title="Delete this segment?"
      text="Its contacts are kept. A scheduled broadcast that uses it will fail."
      @confirm="remove()"
    />
  </PageHeader>
  <ContactBrowser :segment="name">
    <template v-if="canWrite" #actions="{ contact }"
      ><RowMenu :name="contact.email ?? contact.id"
        ><DropdownMenuItem @select="drop(contact)">Remove</DropdownMenuItem></RowMenu
      ></template
    >
  </ContactBrowser>
</template>
