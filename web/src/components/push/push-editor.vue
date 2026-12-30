<script setup lang="ts">
import { keepPreviousData, useQuery } from "@tanstack/vue-query";
import { refDebounced } from "@vueuse/core";
import { computed, ref, useId, watch } from "vue";
import { useRouter } from "vue-router";
import { toast } from "vue-sonner";
import ConfirmDialog from "@/components/confirm-dialog.vue";
import DataFields from "@/components/data-fields.vue";
import EditorHeader from "@/components/editor-header.vue";
import FormField from "@/components/form-field.vue";
import PushPreview from "@/components/push/push-preview.vue";
import RowMenu from "@/components/row-menu.vue";
import LanguageTabs from "@/components/templates/language-tabs.vue";
import LiquidReference from "@/components/templates/liquid-reference.vue";
import TemplatePreview from "@/components/templates/template-preview.vue";
import TestDialog from "@/components/templates/test-dialog.vue";
import { Button } from "@/components/ui/button";
import { DropdownMenuItem } from "@/components/ui/dropdown-menu";
import { Label } from "@/components/ui/label";
import { useAction } from "@/composables/use-action";
import { testData, useSample } from "@/composables/use-sample";
import { useSession } from "@/composables/use-session";
import { byLocale, useVersions } from "@/composables/use-versions";
import type { PushContent, PushTemplate } from "@/lib/api";
import { api } from "@/lib/api";
import type { PushForm } from "@/lib/push";
import { readContent, writeContent } from "@/lib/push";

const props = defineProps<{ template?: PushTemplate }>();
const router = useRouter();
const id = useId();
const { canWrite, defaultLocale } = useSession();

function readForms(template?: PushTemplate): PushForm[] {
  if (!template) {
    return [readContent(defaultLocale.value)];
  }

  return Object.entries(template.locales).map(([locale, content]) => readContent(locale, content));
}

const name = ref(props.template?.name ?? "");
const { versions, selected, version, current, saved, load, add, drop } = useVersions(
  readForms(props.template),
);
watch(
  () => props.template,
  (template) => template && load(readForms(template)),
);

function copy() {
  const data = version.value.data.map((row) => ({ ...row }));
  add({ ...version.value, locale: "", data });
}

const { contact, event, events, data: sample } = useSample();
const otherData = ref("{}");
const input = computed(() =>
  JSON.stringify({
    content: writeContent(version.value),
    contact_id: contact.value?.id ?? null,
    event: sample.value,
    json: otherData.value,
  }),
);
const settledInput = refDebounced(input, 400);
const { data: preview, error } = useQuery({
  queryKey: ["push-preview", settledInput],
  queryFn: () => api<PushContent>("POST", "/push/preview", requestOf(settledInput.value)),
  enabled: () => !!version.value.title && !!version.value.body,
  placeholderData: keepPreviousData,
  retry: false,
});

function requestOf(source: string) {
  const { content, contact_id, event: values, json } = JSON.parse(source);
  return { content, contact_id, data: testData(json, values) };
}

const testing = ref(false);
const showsReference = ref(false);
const deleting = ref(false);
const { mutate: save, isPending } = useAction(
  async () => {
    const sent = current.value;
    await api("PUT", `/push/templates/${name.value}`, {
      locales: byLocale(versions.value.map((v) => [v.locale, writeContent(v)])),
    });
    return sent;
  },
  (sent) => {
    saved.value = sent;
    toast.success("Template saved");
    void router.replace(`/templates/push/${name.value}`);
  },
);
const { mutate: remove } = useAction(
  () => api("DELETE", `/push/templates/${props.template!.name}`),
  () => {
    saved.value = current.value;
    void router.push("/templates/push");
  },
);
</script>

<template>
  <form
    data-wide
    class="-m-4 flex flex-col md:-mx-8 md:-my-6 md:h-dvh md:min-h-160"
    @submit.prevent="save()"
  >
    <EditorHeader
      :title="template?.name ?? 'Create push template'"
      :handle="!!template"
      :back="{ to: '/templates/push', label: 'Push templates' }"
    >
      <template v-if="canWrite" #actions>
        <Button type="button" variant="outline" size="sm" @click="testing = true">Send test</Button>
        <Button type="submit" size="sm" :disabled="isPending">Save</Button>
        <RowMenu v-if="template" :name="template.name">
          <DropdownMenuItem variant="destructive" @select="deleting = true"
            >Delete</DropdownMenuItem
          >
        </RowMenu>
      </template>
    </EditorHeader>
    <div class="flex min-h-0 flex-1 flex-col bg-background">
      <div class="flex min-h-12 shrink-0 flex-wrap items-center gap-2 border-b px-3 py-2">
        <LanguageTabs v-model="selected" :languages="versions.map((v) => v.locale)" @add="copy()" />
        <Button
          type="button"
          variant="ghost"
          size="sm"
          class="ml-auto"
          @click="showsReference = true"
          >Liquid reference</Button
        >
      </div>
      <div class="grid min-h-0 flex-1 md:grid-cols-2 md:divide-x">
        <div class="overflow-y-auto p-5">
          <fieldset
            :key="selected"
            :disabled="!canWrite"
            class="mx-auto grid max-w-xl min-w-0 gap-5"
          >
            <div class="grid gap-5 sm:grid-cols-2">
              <FormField
                v-if="!template"
                v-model="name"
                label="Name"
                class="font-mono"
                placeholder="order_shipped"
                pattern="[a-z0-9_]+"
                title="Lowercase letters, digits and underscores"
                maxlength="100"
                autocapitalize="off"
                spellcheck="false"
                required
              />
              <div class="flex items-end gap-2">
                <FormField
                  v-model="version.locale"
                  label="Language"
                  placeholder="fr"
                  autocapitalize="off"
                  spellcheck="false"
                  required
                />
                <Button
                  v-if="versions.length > 1"
                  type="button"
                  variant="ghost"
                  size="icon"
                  aria-label="Remove language"
                  @click="drop()"
                  ><span class="i-lucide-x size-4" aria-hidden="true"
                /></Button>
              </div>
            </div>
            <FormField v-model="version.title" label="Title" maxlength="500" dir="auto" required />
            <div class="grid gap-2">
              <Label :for="id">Body</Label>
              <textarea
                :id="id"
                v-model="version.body"
                class="field-sizing-content min-h-24 w-full rounded-md border bg-transparent px-3 py-2 outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:opacity-50"
                maxlength="2000"
                dir="auto"
                required
              />
            </div>
            <FormField
              v-model="version.link"
              label="Link"
              placeholder="https://acme.com/orders/{{ order_id }}"
              maxlength="2048"
            />
            <FormField
              v-model="version.image"
              label="Image URL"
              placeholder="https://acme.com/shipped.png"
              maxlength="2048"
            />
            <DataFields v-model="version.data" label="Data" />
          </fieldset>
        </div>
        <TemplatePreview
          v-model:contact="contact"
          v-model:event="event"
          v-model:data="otherData"
          :error="error"
          :events="events"
        >
          <div class="min-h-0 flex-1 overflow-y-auto bg-canvas p-6">
            <PushPreview v-if="preview" :content="preview" />
          </div>
        </TemplatePreview>
      </div>
    </div>
  </form>
  <LiquidReference v-model:open="showsReference" :contact="contact" :samples="events" />
  <TestDialog
    v-model:open="testing"
    v-model:contact="contact"
    v-model:event="event"
    :events="events"
    push
    :send="() => api('POST', '/push/test', requestOf(input))"
  />
  <ConfirmDialog
    v-model:open="deleting"
    label="Delete"
    title="Delete this template?"
    text="Messages that use it will be refused."
    @confirm="remove()"
  />
</template>
