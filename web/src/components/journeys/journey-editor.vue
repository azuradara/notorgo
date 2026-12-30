<script setup lang="ts">
import { useEventListener, useLocalStorage } from "@vueuse/core";
import { computed, defineAsyncComponent, ref, useTemplateRef, watch } from "vue";
import { useRouter } from "vue-router";
import { toast } from "vue-sonner";
import ConfirmDialog from "@/components/confirm-dialog.vue";
import EditorHeader from "@/components/editor-header.vue";
import JourneyBlocks from "@/components/journeys/journey-blocks.vue";
import JourneyProblemList from "@/components/journeys/journey-problem-list.vue";
import JourneyPublishDialog from "@/components/journeys/journey-publish-dialog.vue";
import JourneySaveStatus from "@/components/journeys/journey-save-status.vue";
import JourneySettings from "@/components/journeys/journey-settings.vue";
import JourneyStep from "@/components/journeys/journey-step.vue";
import JourneyStopDialog from "@/components/journeys/journey-stop-dialog.vue";
import JourneyToolbar from "@/components/journeys/journey-toolbar.vue";
import JourneyTotals from "@/components/journeys/journey-totals.vue";
import JourneyTrigger from "@/components/journeys/journey-trigger.vue";
import { useJourneyDraft } from "@/components/journeys/use-journey-draft";
import ListState from "@/components/list-state.vue";
import StatusBadge from "@/components/status-badge.vue";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Input } from "@/components/ui/input";
import { useAction } from "@/composables/use-action";
import { useSession } from "@/composables/use-session";
import type { Journey } from "@/lib/api";
import { api } from "@/lib/api";
import type { StepForm } from "@/lib/journey-form";
import { kinds, sendsMessage } from "@/lib/journey-form";
import { findProblems } from "@/lib/journey-problems";
import type { Placing } from "@/lib/journey-steps";
import { allSteps, findStep, placeStep, removeStep } from "@/lib/journey-steps";
import { summary, titleOf } from "@/lib/journey-text";
import type { JourneyScope } from "@/lib/segment";
import { plain } from "@/lib/segment";

const JourneyCanvas = defineAsyncComponent(
  () => import("@/components/journeys/journey-canvas.vue"),
);

const props = defineProps<{ id: string }>();
const router = useRouter();
const { canWrite } = useSession();
const draft = useJourneyDraft(props.id);
const { journey, isPending, error, name, form, unsaved, failure, conflict, canUndo, canRedo } =
  draft;

const report = computed(() => (journey.value?.version ? journey.value : undefined));
const unpublished = computed(() => !unsaved.value && !!journey.value?.changed);
const problems = computed(() => findProblems(form.value));
const scope = computed<JourneyScope>(() => ({
  messages: Object.fromEntries(
    allSteps(form.value.steps)
      .filter(sendsMessage)
      .map((s) => [s.id, s.name || plain(summary(s)) || kinds[s.kind]]),
  ),
  hasEvent: form.value.trigger === "event",
  object: form.value.object,
}));

const selected = ref("add");
const canvas = useTemplateRef<{ show: (id: string) => Promise<void> }>("canvas");
const step = computed(() => findStep(form.value, selected.value.split("/")[0]!));
const nestedSteps = computed(() => (step.value ? allSteps([step.value]).length - 1 : 0));
const panel = computed(() =>
  selected.value === "add" && !canWrite.value ? "settings" : selected.value,
);

function open(id: string) {
  selected.value = id;
  void canvas.value?.show(id);
}

watch(step, (found) => {
  if (!found && !["add", "settings", "trigger", "review"].includes(selected.value)) {
    selected.value = "add";
  }
});
watch(selected, () => window.getSelection()?.removeAllRanges());

const placing = ref<Placing | null>(null);
const copied = useLocalStorage<StepForm | null>("notorgo-step", null, {
  serializer: { read: (value) => JSON.parse(value), write: (value) => JSON.stringify(value) },
});
const deletingStep = ref(false);

function place(slot: string, item: Placing) {
  placing.value = null;
  open(placeStep(form.value, slot, item));
}

function copy() {
  copied.value = JSON.parse(JSON.stringify(step.value));
  toast.success("Step copied");
}

function remove() {
  if (nestedSteps.value) {
    deletingStep.value = true;
  } else {
    removeStep(form.value, step.value!.id);
  }
}

function cancel() {
  if (placing.value) {
    placing.value = null;
  } else {
    selected.value = "add";
  }
}

const ignoresShortcuts =
  "input, textarea, select, [role=dialog], [role=alertdialog], [role=menu], [role=listbox]";

useEventListener(document, "keydown", (e) => {
  if (!canWrite.value || (e.target as HTMLElement).closest(ignoresShortcuts)) {
    return;
  }

  const hasSelectedText = !!window.getSelection()?.toString();
  const actions: Record<string, () => void> = {
    "mod+z": draft.undo,
    "mod+shift+z": draft.redo,
    "mod+y": draft.redo,
    escape: cancel,
    ...(copied.value && {
      "mod+v": () => (placing.value = { type: "copy", step: copied.value! }),
    }),
    ...(step.value && { delete: remove, backspace: remove }),
    ...(step.value && !hasSelectedText && { "mod+c": copy }),
  };
  const modifiers = `${e.metaKey || e.ctrlKey ? "mod+" : ""}${e.shiftKey ? "shift+" : ""}`;
  const action = actions[modifiers + e.key.toLowerCase()];
  if (action) {
    e.preventDefault();
    action();
  }
});

const publishing = ref(false);
const stopping = ref(false);
const discarding = ref(false);
const deleting = ref(false);

function review() {
  if (problems.value.length) {
    selected.value = "review";
  } else {
    publishing.value = true;
  }
}

function showFailedStep(e: Error): Error {
  const id = /^Step (\w+)/.exec(e.message)?.[1];
  const failed = id && findStep(form.value, id);
  if (!failed) {
    return e;
  }

  open(id);
  return new Error(e.message.replace(`Step ${id}`, titleOf(failed)));
}

const { mutate: publish, isPending: isPublishing } = useAction(
  async () => {
    await draft.flush();
    if (unsaved.value) {
      throw new Error(failure.value);
    }

    try {
      await draft.publish();
    } catch (e) {
      publishing.value = false;
      throw showFailedStep(e as Error);
    }
  },
  () => {
    publishing.value = false;
    toast.success("Journey published");
  },
);
const { mutate: stop } = useAction(
  (removeContacts: boolean) =>
    api("POST", `/journeys/${props.id}/stop`, { cancel_runs: removeContacts }),
  () => {
    stopping.value = false;
  },
);
const { mutate: discard } = useAction(draft.discard, (published) => {
  discarding.value = false;
  draft.restore(published);
});
const { mutate: duplicate } = useAction(
  () => {
    const body = JSON.parse(draft.current.value);
    return api<Journey>("POST", "/journeys", {
      ...body,
      name: `${body.name.slice(0, 95)} copy`,
    });
  },
  (created) => router.push(`/journeys/${created.id}`),
);
const { mutate: destroy } = useAction(
  () => api("DELETE", `/journeys/${props.id}`),
  () => {
    draft.markSaved();
    void router.push("/journeys");
  },
);
</script>

<template>
  <ListState
    :pending="isPending"
    :error="journey ? null : error"
    :empty="false"
    text=""
    @retry="draft.refetch()"
  >
    <div data-wide class="-m-4 md:-mx-8 md:-my-6 flex flex-col lg:h-dvh">
      <EditorHeader :title="name" :back="{ to: '/journeys', label: 'Journeys' }">
        <h1 class="sr-only">{{ name }}</h1>
        <Input
          v-model="name"
          :disabled="!canWrite"
          aria-label="Name"
          maxlength="100"
          class="field-sizing-content w-auto min-w-32 max-w-80 border-transparent shadow-none bg-transparent dark:bg-transparent px-2 -ml-2 font-semibold hover:border-input disabled:opacity-100"
        />
        <StatusBadge v-if="journey!.status !== 'active'" :status="journey!.status" />
        <JourneySaveStatus
          :editable="canWrite"
          :failure="failure"
          :conflict="conflict"
          :unsaved="unsaved"
          :unpublished="unpublished"
          @reload="draft.reload()"
          @retry="draft.flush()"
          @discard="discarding = true"
        />
        <template #actions>
          <template v-if="canWrite">
            <Button
              variant="ghost"
              size="icon"
              aria-label="Undo"
              title="Undo"
              :disabled="!canUndo"
              @click="draft.undo()"
              ><span class="i-lucide-undo-2 size-4" aria-hidden="true"
            /></Button>
            <Button
              variant="ghost"
              size="icon"
              aria-label="Redo"
              title="Redo"
              :disabled="!canRedo"
              @click="draft.redo()"
              ><span class="i-lucide-redo-2 size-4" aria-hidden="true"
            /></Button>
          </template>
          <Button
            v-if="canWrite && problems.length && form.steps.length"
            variant="outline"
            size="sm"
            @click="selected = 'review'"
            ><span class="i-lucide-circle-x size-4 text-bad" aria-hidden="true" />{{
              problems.length === 1 ? "1 problem" : `${problems.length} problems`
            }}</Button
          >
          <Button variant="outline" size="sm" @click="selected = 'settings'">Settings</Button>
          <Button
            v-if="canWrite && (journey!.status !== 'active' || journey!.changed || unsaved)"
            size="sm"
            @click="review()"
            >Publish</Button
          >
          <DropdownMenu v-if="canWrite">
            <DropdownMenuTrigger as-child>
              <Button variant="ghost" size="icon" aria-label="More actions"
                ><span class="i-lucide-ellipsis size-4" aria-hidden="true"
              /></Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem @select="duplicate()">Duplicate</DropdownMenuItem>
              <DropdownMenuItem v-if="journey!.status === 'active'" @select="stopping = true"
                >Stop</DropdownMenuItem
              >
              <DropdownMenuItem
                v-if="!journey!.version"
                variant="destructive"
                @select="deleting = true"
                >Delete</DropdownMenuItem
              >
            </DropdownMenuContent>
          </DropdownMenu>
        </template>
      </EditorHeader>
      <JourneyTotals v-if="report" :report="report" />
      <div class="flex-1 min-h-0 grid lg:grid-cols-[minmax(0,1fr)_400px]">
        <div class="relative bg-canvas h-[60dvh] lg:h-auto min-h-0">
          <JourneyCanvas
            ref="canvas"
            v-model:selected="selected"
            v-model:placing="placing"
            :form="form"
            :report="report"
            :copied="copied"
            :editable="canWrite"
            @place="place"
          />
          <JourneyToolbar
            v-if="canWrite && (placing || step)"
            v-model:placing="placing"
            :form="form"
            @copy="copy()"
            @move="placing = { type: 'move', step: step! }"
            @remove="remove()"
          />
        </div>
        <aside
          class="border-t lg:border-t-0 lg:border-l lg:overflow-y-auto min-w-0"
          aria-label="Details"
        >
          <fieldset :disabled="!canWrite" class="grid gap-6 content-start min-w-0 p-4">
            <JourneyStep
              v-if="step"
              :key="step.id"
              :model-value="step"
              :scope="scope"
              :selected="selected"
              :journey="id"
              :trigger="form.trigger === 'event' ? form.event : ''"
              :campaign="name"
              :utm="form.utm"
              :counts="report?.steps[step.id]"
            />
            <JourneyTrigger v-else-if="panel === 'trigger'" v-model="form" />
            <JourneySettings v-else-if="panel === 'settings'" v-model="form" :scope="scope" />
            <JourneyProblemList v-else-if="panel === 'review'" :problems="problems" @open="open" />
            <JourneyBlocks v-else v-model:placing="placing" />
          </fieldset>
        </aside>
      </div>
    </div>
  </ListState>

  <JourneyPublishDialog
    :id="id"
    v-model:open="publishing"
    :form="form"
    :is-active="journey?.status === 'active'"
    :inside="report?.runs.active ?? 0"
    :messages="scope.messages"
    :is-publishing="isPublishing"
    :flush="draft.flush"
    @publish="publish()"
  />
  <JourneyStopDialog v-model:open="stopping" :inside="report?.runs.active ?? 0" @stop="stop" />
  <ConfirmDialog
    v-model:open="deleting"
    label="Delete"
    title="Delete this journey?"
    text="The templates and topics are kept."
    @confirm="destroy()"
  />
  <ConfirmDialog
    v-model:open="discarding"
    label="Discard changes"
    title="Discard the changes?"
    text="The journey goes back to the published version. The name is kept."
    @confirm="discard()"
  />
  <ConfirmDialog
    v-if="step"
    v-model:open="deletingStep"
    label="Delete"
    title="Delete this step?"
    :text="
      nestedSteps === 1
        ? 'The step in its paths is deleted too.'
        : `The ${nestedSteps} steps in its paths are deleted too.`
    "
    @confirm="removeStep(form, step.id)"
  />
</template>
