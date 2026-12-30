<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { toast } from "vue-sonner";
import ConfirmDialog from "@/components/confirm-dialog.vue";
import EditorHeader from "@/components/editor-header.vue";
import FormField from "@/components/form-field.vue";
import NoticeText from "@/components/notice-text.vue";
import OptionSelect from "@/components/option-select.vue";
import RowMenu from "@/components/row-menu.vue";
import LanguageTabs from "@/components/templates/language-tabs.vue";
import { Button } from "@/components/ui/button";
import { DropdownMenuItem } from "@/components/ui/dropdown-menu";
import { Label } from "@/components/ui/label";
import WhatsAppContent from "@/components/whatsapp/whatsapp-content.vue";
import WhatsAppPreview from "@/components/whatsapp/whatsapp-preview.vue";
import WhatsAppStatus from "@/components/whatsapp/whatsapp-status.vue";
import { useAction } from "@/composables/use-action";
import { useSession } from "@/composables/use-session";
import { useUnsaved } from "@/composables/use-unsaved";
import { byLocale } from "@/composables/use-versions";
import type { WhatsAppTemplate } from "@/lib/api";
import { api } from "@/lib/api";
import type { VersionForm } from "@/lib/whatsapp";
import { copyButton, readVersion, reasonLabel, writeVersion } from "@/lib/whatsapp";

const props = defineProps<{ name?: string; templates?: WhatsAppTemplate[] }>();
const router = useRouter();
const { canWrite, defaultLocale } = useSession();

const editableStatuses = ["", "APPROVED", "REJECTED", "PAUSED"];
const isLocked = (v: VersionForm) => !!v.problem || !editableStatuses.includes(v.status);
const hasFixedCategory = (v: VersionForm) => !["", "REJECTED"].includes(v.status);

const title = ref(props.name ?? "");
const versions = ref<VersionForm[]>([]);
const selected = ref(0);
const version = computed(() => versions.value[selected.value]!);
const deleting = ref(false);

const saved = ref<Record<string, string>>({});
const serialize = (v: VersionForm) => JSON.stringify([v.marketing, writeVersion(v)]);
const changed = computed(() =>
  versions.value.filter((v) => !isLocked(v) && saved.value[v.language] !== serialize(v)),
);

function load(templates: WhatsAppTemplate[]) {
  const language = version.value?.language;
  versions.value = templates.length
    ? templates.map(readVersion)
    : [{ ...readVersion(), language: defaultLocale.value.replace("-", "_") }];
  saved.value = Object.fromEntries(
    templates.map((template, i) => [template.language, serialize(versions.value[i]!)]),
  );
  const index = versions.value.findIndex((v) => v.language === language);
  selected.value = Math.max(index, 0);
}

load(props.templates ?? []);
watch(
  () => props.templates,
  (templates) => {
    if (templates && !changed.value.length) {
      load(templates);
    }
  },
);

const emptyContent = JSON.stringify(writeVersion(readVersion()));
useUnsaved(() => changed.value.some((v) => JSON.stringify(writeVersion(v)) !== emptyContent));

function setCategory(category: string) {
  for (const v of versions.value) {
    if (!hasFixedCategory(v)) {
      v.marketing = category === "marketing";
    }
  }
}

function addLanguage() {
  const { marketing, header, body, footer, buttons, examples } = version.value;
  versions.value.push({
    ...readVersion(),
    marketing,
    header: { ...header },
    body,
    footer,
    buttons: buttons.map(copyButton),
    examples: { ...examples },
  });
  selected.value = versions.value.length - 1;
}

function dropLanguage() {
  versions.value.splice(selected.value, 1);
  selected.value = 0;
}

async function submitVersion(v: VersionForm) {
  if (!v.language) {
    throw new Error("The language is missing");
  }

  const sent = serialize(v);
  const template = await api<WhatsAppTemplate>(
    "PUT",
    `/whatsapp/templates/${title.value}/${v.language}`,
    { marketing: v.marketing, ...writeVersion(v) },
  );
  v.status = template.status;
  v.reason = template.reason ?? "";
  saved.value[v.language] = sent;
}

const { mutate: submit, isPending } = useAction(
  async () => {
    byLocale(versions.value.map((v) => [v.language, v]));
    for (const v of changed.value) {
      selected.value = versions.value.indexOf(v);
      await submitVersion(v);
    }
  },
  () => {
    toast.success("Template submitted");
    void router.replace(`/templates/whatsapp/${title.value}`);
  },
);
const { mutate: remove } = useAction(
  () => api("DELETE", `/whatsapp/templates/${props.name}/${version.value.language}`),
  () => {
    toast.success("Template deleted");
    if (versions.value.length > 1) {
      dropLanguage();
    } else {
      saved.value[version.value.language] = serialize(version.value);
      void router.push("/templates/whatsapp");
    }
  },
);
</script>

<template>
  <form
    data-wide
    class="-m-4 flex flex-col md:-mx-8 md:-my-6 md:h-dvh md:min-h-160"
    @submit.prevent="submit()"
  >
    <EditorHeader
      :title="name ?? 'Create WhatsApp template'"
      :handle="!!name"
      :back="{ to: '/templates/whatsapp', label: 'WhatsApp templates' }"
    >
      <template v-if="canWrite" #actions>
        <Button type="submit" size="sm" :disabled="isPending || !changed.length"
          >Submit for review</Button
        >
        <RowMenu v-if="version.status" :name="title">
          <DropdownMenuItem variant="destructive" @select="deleting = true"
            >Delete {{ version.language }}</DropdownMenuItem
          >
        </RowMenu>
      </template>
    </EditorHeader>
    <div class="flex min-h-0 flex-1 flex-col bg-background">
      <LanguageTabs
        v-slot="{ index }"
        v-model="selected"
        :languages="versions.map((v) => v.language)"
        class="min-h-12 shrink-0 border-b px-3 py-2"
        @add="addLanguage()"
      >
        <WhatsAppStatus v-if="versions[index]!.status" :status="versions[index]!.status" />
      </LanguageTabs>
      <div class="grid min-h-0 flex-1 md:grid-cols-2 md:divide-x">
        <div class="overflow-y-auto p-5">
          <div class="mx-auto grid max-w-xl gap-5">
            <NoticeText v-if="version.problem">{{ version.problem }}</NoticeText>
            <NoticeText v-else-if="version.status === 'REJECTED'"
              >Meta rejected this template<template v-if="version.reason"
                >: {{ reasonLabel(version.reason) }}</template
              ></NoticeText
            >
            <NoticeText v-else-if="isLocked(version)" warning>{{
              version.status === "PENDING"
                ? "Meta is reviewing this template. You can edit it after the review."
                : "This template cannot be edited in its current status."
            }}</NoticeText>
            <div class="grid gap-5 sm:grid-cols-2">
              <FormField
                v-if="!name"
                v-model="title"
                label="Name"
                class="font-mono"
                placeholder="order_shipped"
                pattern="[a-z0-9_]+"
                title="Lowercase letters, digits and underscores"
                maxlength="512"
                autocapitalize="off"
                spellcheck="false"
                :disabled="versions.some((v) => v.status)"
                required
              />
              <div class="grid content-start gap-2">
                <Label>Category</Label>
                <OptionSelect
                  :model-value="version.marketing ? 'marketing' : 'utility'"
                  class="w-full"
                  label="Category"
                  :options="{ utility: 'Utility', marketing: 'Marketing' }"
                  :disabled="!canWrite || hasFixedCategory(version)"
                  @update:model-value="setCategory"
                />
              </div>
              <div v-if="!version.status" class="flex items-end gap-2">
                <FormField
                  v-model="version.language"
                  label="Language"
                  placeholder="fr"
                  pattern="[a-z]{2,3}(_[A-Z]{2})?"
                  title="Meta language code, e.g. en or en_US"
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
                  @click="dropLanguage()"
                  ><span class="i-lucide-x size-4" aria-hidden="true"
                /></Button>
              </div>
            </div>
            <WhatsAppContent
              v-if="!version.problem"
              :key="selected"
              v-model="version"
              :disabled="!canWrite || isLocked(version)"
            />
            <p v-else class="whitespace-pre-wrap" dir="auto">
              {{ templates?.find((t) => t.language === version.language)?.text }}
            </p>
          </div>
        </div>
        <WhatsAppPreview v-if="!version.problem" :version="version" />
      </div>
    </div>
  </form>
  <ConfirmDialog
    v-model:open="deleting"
    label="Delete"
    :title="`Delete ${title} in ${version.language}?`"
    text="Messages that use it are refused. Meta blocks the name of an approved template for 30 days after it is deleted."
    @confirm="remove()"
  />
</template>
