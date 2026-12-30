<script setup lang="ts">
import { keepPreviousData, useMutation, useQuery } from "@tanstack/vue-query";
import { refDebounced, useMediaQuery } from "@vueuse/core";
import { computed, defineAsyncComponent, markRaw, ref, useTemplateRef, watch } from "vue";
import { useRouter } from "vue-router";
import { toast } from "vue-sonner";
import ConfirmDialog from "@/components/confirm-dialog.vue";
import EditorHeader from "@/components/editor-header.vue";
import ListState from "@/components/list-state.vue";
import RowMenu from "@/components/row-menu.vue";
import SegmentedControl from "@/components/segmented-control.vue";
import EmailCheck from "@/components/templates/email-check.vue";
import FieldPicker from "@/components/templates/field-picker.vue";
import LanguageTabs from "@/components/templates/language-tabs.vue";
import LiquidReference from "@/components/templates/liquid-reference.vue";
import TemplateFields from "@/components/templates/template-fields.vue";
import TemplatePreview from "@/components/templates/template-preview.vue";
import TestDialog from "@/components/templates/test-dialog.vue";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { DropdownMenuItem } from "@/components/ui/dropdown-menu";
import { useAction } from "@/composables/use-action";
import { useAttributes } from "@/composables/use-names";
import { testData, useSample } from "@/composables/use-sample";
import { useSession } from "@/composables/use-session";
import { byLocale, useVersions } from "@/composables/use-versions";
import type { Content, Findings, Template } from "@/lib/api";
import { api } from "@/lib/api";
import { compile, starter } from "@/lib/design";
import { fieldNames } from "@/lib/field";

const CodeEditor = defineAsyncComponent(() => import("@/components/templates/code-editor.vue"));
const EmailBuilder = defineAsyncComponent(() => import("@/components/templates/email-builder.vue"));

type Version = Content & { locale: string; text: string };

const props = defineProps<{ name?: string; code?: boolean }>();
const router = useRouter();
const { canWrite, defaultLocale } = useSession();
const attributes = useAttributes();

const title = ref(props.name ?? "");
const { versions, selected, version, current, saved, load, add, drop } = useVersions<Version>([
  {
    locale: defaultLocale.value,
    subject: "",
    html: "",
    text: "",
    ...(!props.name && !props.code && { design: markRaw(starter()) }),
  },
]);

const {
  data: template,
  isPending,
  error,
  refetch,
} = useQuery({
  queryKey: ["templates", "email", () => props.name],
  queryFn: () => api<Template>("GET", `/templates/${props.name}`),
  enabled: () => !!props.name,
});

function readVersions({ locales }: Template): Version[] {
  return Object.entries(locales).map(([locale, { subject, html, text, design }]) => ({
    locale,
    subject,
    html,
    text: text ?? "",
    ...(design && { design: markRaw(design) }),
  }));
}

watch(template, (loaded) => loaded && load(readVersions(loaded)), { immediate: true });

const builder = useTemplateRef<{ flush: () => void }>("builder");
const openCount = ref(0);

function open(index: number) {
  builder.value?.flush();
  selected.value = index;
  openCount.value++;
}

function copy() {
  builder.value?.flush();
  add({ ...version.value, locale: "" });
  openCount.value++;
}

function remove() {
  drop();
  openCount.value++;
}

const fields = computed(() => fieldNames(attributes.value ?? []));
const picker = useTemplateRef<InstanceType<typeof FieldPicker>>("picker");
const pick = (tag?: string) => picker.value!.pick(tag);

const view = ref("edit");
const isWide = useMediaQuery("(min-width: 1280px)");
const isSplit = computed(() => !version.value.design && isWide.value);
const views = computed(() => ({
  edit: version.value.design ? "Design" : "HTML",
  text: "Plain text",
  ...(!isSplit.value && { preview: "Preview" }),
}));
const showsPreview = computed(() => {
  const isReadonlyDesign = !!version.value.design && !canWrite.value;
  return isSplit.value || view.value === "preview" || (isReadonlyDesign && view.value === "edit");
});
watch(isSplit, (value) => {
  if (value && view.value === "preview") {
    view.value = "edit";
  }
});

const { contact, event, events, data: sample } = useSample();
watch(contact, (picked) => {
  if (!picked?.locale) {
    return;
  }

  const { locale } = picked;
  const index = [locale, locale.split("-")[0], defaultLocale.value]
    .map((language) => versions.value.findIndex((v) => v.locale === language))
    .find((i) => i >= 0);
  if (index !== undefined && index !== selected.value) {
    open(index);
  }
});

const testJson = ref("{}");
const input = computed(() => {
  const { subject, ...content } = version.value;
  return JSON.stringify({
    ...content,
    subject: subject || " ",
    data: testJson.value,
    contact_id: contact.value?.id,
    event: sample.value,
  });
});
const settledInput = refDebounced(input, 400);
const { data: preview, error: previewError } = useQuery({
  queryKey: ["template-preview", settledInput],
  queryFn: async () =>
    api<Content>("POST", "/templates/preview", await requestOf(settledInput.value)),
  placeholderData: keepPreviousData,
  retry: false,
});

async function requestOf(source: string) {
  const { data: json, event: values, design, locale, ...content } = JSON.parse(source);
  return {
    ...content,
    data: testData(json, values),
    html: design ? await compile(design, locale) : content.html,
  };
}

async function compileVersion({ locale, ...content }: Version) {
  const { design } = content;
  const compiled = design ? { ...content, html: await compile(design, locale) } : content;
  return [locale, compiled] as const;
}

const compileAll = async () => byLocale(await Promise.all(versions.value.map(compileVersion)));

const showsReference = ref(false);
const testing = ref(false);
const checking = ref(false);
const deleting = ref(false);

async function sendTest(to: string[]) {
  builder.value?.flush();
  return api("POST", "/messages/test", { ...(await requestOf(input.value)), to });
}

const {
  mutate: check,
  data: findings,
  error: checkError,
} = useMutation({
  mutationFn: async () => {
    builder.value?.flush();
    checking.value = true;
    return api<Findings>("POST", "/templates/check", { locales: await compileAll() });
  },
});
const { mutate: save, isPending: isSaving } = useAction(
  async () => {
    builder.value?.flush();
    const sent = current.value;
    await api("PUT", `/templates/${title.value}`, { locales: await compileAll() });
    return sent;
  },
  (sent) => {
    saved.value = sent;
    toast.success("Template saved");
    void router.replace(`/templates/email/${title.value}`);
  },
);
const { mutate: destroy } = useAction(
  () => api("DELETE", `/templates/${props.name}`),
  () => {
    saved.value = current.value;
    void router.push("/templates/email");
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
      :title="name ?? 'Create template'"
      :handle="!!name"
      :back="{ to: '/templates/email', label: 'Email templates' }"
    >
      <template #actions>
        <Button type="button" variant="outline" size="sm" @click="check()">Check</Button>
        <Button v-if="canWrite" type="button" variant="outline" size="sm" @click="testing = true"
          >Send test</Button
        >
        <Button v-if="canWrite" type="submit" size="sm" :disabled="isSaving">Save</Button>
        <RowMenu v-if="canWrite && name" :name="name">
          <DropdownMenuItem variant="destructive" @select="deleting = true"
            >Delete</DropdownMenuItem
          >
        </RowMenu>
      </template>
    </EditorHeader>
    <ListState
      :pending="!!name && isPending"
      :error="error"
      :empty="false"
      text=""
      @retry="refetch()"
    >
      <div class="flex min-h-0 flex-1 flex-col bg-background">
        <div class="flex min-h-12 shrink-0 flex-wrap items-center gap-2 border-b px-3 py-2">
          <LanguageTabs
            :model-value="selected"
            :languages="versions.map((v) => v.locale)"
            @update:model-value="open"
            @add="copy()"
          />
          <div class="ml-auto flex flex-wrap items-center gap-2">
            <Button type="button" variant="ghost" size="sm" @click="showsReference = true"
              >Liquid reference</Button
            >
            <SegmentedControl v-model="view" label="View" :options="views" />
          </div>
        </div>
        <TemplateFields
          v-model="version"
          v-model:title="title"
          :saved="!!name"
          :can-remove="versions.length > 1"
          :pick="pick"
          @remove="remove()"
        />
        <div
          class="grid min-h-130 flex-1 md:min-h-0"
          :class="isSplit ? 'grid-cols-2 divide-x' : 'grid-cols-1'"
        >
          <EmailBuilder
            v-if="version.design && canWrite && attributes"
            v-show="view === 'edit'"
            :key="openCount"
            ref="builder"
            v-model="version.design"
            :locale="version.locale"
            :fields="fields"
            :pick="pick"
          />
          <CodeEditor
            v-else-if="!version.design"
            v-show="view === 'edit'"
            :key="`html-${openCount}`"
            v-model="version.html"
            label="HTML"
            lang="liquid"
            :readonly="!canWrite"
            class="min-h-0 min-w-0"
          />
          <textarea
            v-show="view === 'text'"
            v-model="version.text"
            aria-label="Plain text"
            dir="auto"
            :disabled="!canWrite"
            placeholder="Made from the HTML when it is empty"
            class="min-h-0 w-full resize-none bg-transparent p-4 outline-none placeholder:text-muted-foreground/60"
          />
          <TemplatePreview
            v-if="showsPreview"
            v-model:contact="contact"
            v-model:event="event"
            v-model:data="testJson"
            :content="preview"
            :error="previewError"
            :events="events"
          />
        </div>
      </div>
    </ListState>
  </form>
  <LiquidReference v-model:open="showsReference" :contact="contact" :samples="events" />
  <FieldPicker ref="picker" :fields="fields" />
  <ConfirmDialog
    v-model:open="deleting"
    label="Delete"
    title="Delete this template?"
    text="Messages that use it will be refused, and a scheduled broadcast that uses it will fail."
    @confirm="destroy()"
  />
  <Dialog v-model:open="checking">
    <DialogContent :aria-describedby="undefined">
      <DialogHeader><DialogTitle>Email check</DialogTitle></DialogHeader>
      <EmailCheck :findings="findings" :error="checkError" class="max-h-[60dvh] overflow-y-auto" />
    </DialogContent>
  </Dialog>
  <TestDialog
    v-model:open="testing"
    v-model:contact="contact"
    v-model:event="event"
    :events="events"
    :send="sendTest"
  />
</template>
