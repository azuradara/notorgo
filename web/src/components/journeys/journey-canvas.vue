<script setup lang="ts">
import type { Node, VueFlowInstance } from "@xyflow/vue";
import { Background, Controls, VueFlow } from "@xyflow/vue";
import "@xyflow/vue/dist/base.css";
import { clamp, usePreferredReducedMotion } from "@vueuse/core";
import { computed, nextTick, shallowRef, useTemplateRef } from "vue";
import HandleText from "@/components/handle-text.vue";
import JourneyCard from "@/components/journeys/journey-card.vue";
import JourneyIcon from "@/components/journeys/journey-icon.vue";
import JourneySlot from "@/components/journeys/journey-slot.vue";
import type { JourneyReport, StepCounts } from "@/lib/api";
import { formatNumber } from "@/lib/format";
import type { JourneyForm, StepForm } from "@/lib/journey-form";
import { triggers } from "@/lib/journey-form";
import type { LayoutItem } from "@/lib/journey-layout";
import { arrange } from "@/lib/journey-layout";
import { stepProblem, triggerProblem } from "@/lib/journey-problems";
import type { Placing } from "@/lib/journey-steps";
import { pathLabel, titleOf, triggerSummary } from "@/lib/journey-text";
import { plain } from "@/lib/segment";

type CanvasNode = Node<LayoutItem, LayoutItem["type"] | "lines">;

const props = defineProps<{
  form: JourneyForm;
  report?: JourneyReport;
  copied: StepForm | null;
  editable: boolean;
}>();
const selected = defineModel<string>("selected", { required: true });
const placing = defineModel<Placing | null>("placing", { required: true });
const emit = defineEmits<{ place: [slot: string, item: Placing] }>();

const cardClass =
  "pointer-events-auto nopan size-full rounded-md border bg-background px-3 py-2 text-left grid content-start gap-0.5 text-[13px]/5 outline-none transition-[border-color,box-shadow] duration-150 hover:border-ring focus-visible:border-ring aria-pressed:border-foreground aria-pressed:shadow-sm";
const scrollEdge = 56;
const scrollSpeed = 16;
const toolbarHeight = 72;

const root = useTemplateRef<HTMLElement>("root");
const flow = shallowRef<VueFlowInstance>();
const motion = usePreferredReducedMotion();

const layout = computed(() => arrange(props.form, !!props.report));
const nodes = computed<CanvasNode[]>(() => {
  const { items, width, height } = layout.value;
  const lines = {
    id: "lines",
    type: "lines",
    position: { x: -width / 2, y: 0 },
    width,
    height,
    zIndex: -1,
  } as CanvasNode;
  return [
    lines,
    ...items.map((item) => ({
      id: `${item.type}:${item.id}`,
      type: item.type,
      position: { x: item.x, y: item.y },
      width: item.width,
      height: item.height,
      data: item,
    })),
  ];
});
const selectedStep = computed(() => selected.value.split("/")[0]!);
const problem = computed(() => triggerProblem(props.form));
const startText = computed(() => {
  const { trigger } = props.form;
  return trigger ? `Starts with: ${triggers[trigger][0].toLowerCase()}` : "Trigger";
});

const problemOf = (step: StepForm) =>
  layout.value.unreached.has(step.id) ? "No contact gets here" : stepProblem(props.form, step);

function countsOf(id: string): StepCounts | undefined {
  return (
    props.report && (props.report.steps[id] ?? { entered: 0, waiting: 0, errors: 0, skipped: 0 })
  );
}

function startMove(e: DragEvent, step: StepForm) {
  e.dataTransfer!.effectAllowed = "move";
  e.dataTransfer!.setData("text/plain", titleOf(step));
  placing.value = { type: "move", step };
}

function start(instance: VueFlowInstance) {
  flow.value = instance;
  const { clientWidth } = root.value!;
  const zoom = clamp((clientWidth - 48) / layout.value.width, 0.8, 1);
  void instance.setViewport({ x: clientWidth / 2, y: 32, zoom });
}

function panSpeed(toStart: number, toEnd: number): number {
  if (toStart < scrollEdge) {
    return scrollSpeed;
  }

  return toEnd < scrollEdge ? -scrollSpeed : 0;
}

function panAtEdge(e: DragEvent) {
  const box = (e.currentTarget as HTMLElement).getBoundingClientRect();
  const x = panSpeed(e.clientX - box.left, box.right - e.clientX);
  const y = panSpeed(e.clientY - box.top, box.bottom - e.clientY);
  if (placing.value && (x || y)) {
    flow.value?.panBy({ x, y });
  }
}

async function show(id: string) {
  await nextTick();
  const item = layout.value.items.find((i) => i.id === id);
  if (!item || !flow.value) {
    return;
  }

  const { x, y, zoom } = flow.value.getViewport();
  const { clientWidth, clientHeight } = root.value!;
  const left = item.x * zoom + x;
  const top = item.y * zoom + y;
  const right = left + item.width * zoom;
  const bottom = top + item.height * zoom;
  if (left < 0 || top < 0 || right > clientWidth || bottom > clientHeight - toolbarHeight) {
    await flow.value.setCenter(item.x + item.width / 2, item.y + item.height / 2, {
      zoom,
      duration: motion.value === "reduce" ? 0 : 200,
    });
  }
}

defineExpose({ show });
</script>

<template>
  <div ref="root" class="size-full" @dragover="panAtEdge">
    <VueFlow
      class="journey-canvas"
      :nodes="nodes"
      :nodes-draggable="false"
      :nodes-connectable="false"
      :nodes-focusable="false"
      :elements-selectable="false"
      :delete-key-code="null"
      :min-zoom="0.1"
      :max-zoom="1.25"
      :fit-view-options="{ maxZoom: 1, padding: '24px' }"
      :pro-options="{ hideAttribution: true }"
      pan-on-scroll
      @init="start"
      @pane-click="selected = 'add'"
    >
      <Background :gap="20" :size="1.5" color="oklch(var(--border))" />
      <template #node-lines>
        <svg
          class="block overflow-visible pointer-events-none"
          :width="layout.width"
          :height="layout.height"
          :viewBox="`${-layout.width / 2} 0 ${layout.width} ${layout.height}`"
          fill="none"
          stroke="currentColor"
          aria-hidden="true"
        >
          <path :d="layout.lines" class="text-ring" />
        </svg>
      </template>

      <template #node-trigger>
        <button
          type="button"
          :class="cardClass"
          :aria-pressed="selected === 'trigger'"
          @click.stop="selected = 'trigger'"
        >
          <span class="flex items-center gap-2">
            <JourneyIcon />
            <span class="font-medium truncate">{{ startText }}</span>
          </span>
          <span
            class="truncate"
            :class="problem ? 'text-bad' : 'text-muted-foreground'"
            :title="plain(triggerSummary(form))"
            ><HandleText :text="problem || triggerSummary(form)"
          /></span>
          <span v-if="report" class="text-muted-foreground tabular-nums"
            >{{ formatNumber(report.runs.entered) }} entered</span
          >
        </button>
      </template>

      <template #node-step="{ data }">
        <button
          type="button"
          :class="[
            cardClass,
            {
              'justify-items-center': data.step!.kind === 'exit',
              'opacity-50': placing?.type === 'move' && placing.step.id === data.id,
            },
          ]"
          :aria-pressed="selectedStep === data.id"
          :draggable="editable"
          @click.stop="selected = data.id"
          @dragstart="startMove($event, data.step!)"
          @dragend="placing = null"
        >
          <span v-if="data.step!.kind === 'exit'" class="flex items-center gap-2 h-full">
            <JourneyIcon kind="exit" />
            <span :class="{ 'text-bad': problemOf(data.step!) }">Exit</span>
          </span>
          <JourneyCard
            v-else
            :step="data.step!"
            :problem="problemOf(data.step!)"
            :counts="countsOf(data.id)"
          />
        </button>
      </template>

      <template #node-path="{ data }">
        <span class="grid place-items-center size-full">
          <button
            type="button"
            class="pointer-events-auto nopan max-w-full flex items-center gap-1.5 rounded-full border bg-background px-2.5 h-6 text-[13px] outline-none hover:border-ring focus-visible:border-ring"
            :class="{ 'border-foreground': selected === data.id }"
            :title="plain(pathLabel(data.step!, data.path!))"
            @click.stop="selected = data.id"
          >
            <span class="truncate first-letter:uppercase"
              ><HandleText :text="pathLabel(data.step!, data.path!)"
            /></span>
            <span v-if="report" class="text-muted-foreground tabular-nums">{{
              formatNumber(report.steps[data.step!.id]?.paths?.[data.path!.id] ?? 0)
            }}</span>
          </button>
        </span>
      </template>

      <template #node-slot="{ data }">
        <JourneySlot
          :id="data.id"
          :form="form"
          :placing="placing"
          :copied="copied"
          :editable="editable"
          @place="emit('place', data.id, $event)"
        />
      </template>

      <template #node-end>
        <span class="grid place-items-center size-full text-sm text-muted-foreground">End</span>
      </template>
      <Controls :show-interactive="false" />
    </VueFlow>
  </div>
</template>

<style>
.journey-canvas.vue-flow {
  overflow: clip;
}

.journey-canvas {
  --xy-background-color: oklch(var(--sidebar));
  --xy-controls-button-background-color: oklch(var(--background));
  --xy-controls-button-background-color-hover: oklch(var(--accent));
  --xy-controls-button-color: oklch(var(--foreground));
  --xy-controls-button-color-hover: oklch(var(--foreground));
  --xy-controls-button-border-color: oklch(var(--border));
  --xy-attribution-background-color: transparent;
}

.journey-canvas .vue-flow__controls {
  margin: 12px;
  overflow: hidden;
  border: 1px solid oklch(var(--border));
  border-radius: 8px;
  background: oklch(var(--background));
  box-shadow: none;
}
</style>
