<script setup lang="ts" generic="T extends { at: string }">
import { clamp, useElementSize } from "@vueuse/core";
import { computed, ref, useTemplateRef } from "vue";
import { formatCompact, formatDay, formatDayTime, formatTime } from "@/lib/format";

const props = defineProps<{
  rows: T[];
  bars: (row: T) => { color: string; value: number }[];
  hours: number;
  label: string;
  height: number;
}>();
const hovered = defineModel<number>("hovered", { required: true });
const isInside = ref(false);
const plot = useTemplateRef<HTMLElement>("plot");
const { width } = useElementSize(plot);

const roundSteps = [1, 1.2, 1.6, 2, 3, 4, 5, 6, 8, 10];
const labelWidth = 90;
const lastLabelWidth = 60;

const columns = computed(() =>
  props.rows.map((row) => {
    let from = 0;
    return props.bars(row).map((bar) => {
      const stacked = { ...bar, from };
      from += bar.value;
      return stacked;
    });
  }),
);
const top = computed(() => {
  const max = Math.max(4, ...columns.value.flat().map((bar) => bar.from + bar.value));
  const unit = 10 ** Math.floor(Math.log10(max));
  return roundSteps
    .map((step) => Math.round(step * unit))
    .find((value) => value >= max && value % 2 === 0)!;
});
const ticks = computed(() => {
  const parts = props.height > 100 ? [1, 0.5, 0] : [1, 0];
  return parts.map((part) => ({ part, label: formatCompact(top.value * part) }));
});

const isHourly = computed(() => props.hours < 24);
const isOneDay = computed(() => isHourly.value && props.rows.length <= 30);
const marks = computed(() => {
  const count = props.rows.length;
  const starts = [...props.rows.keys()].filter(
    (i) => !isHourly.value || isOneDay.value || new Date(props.rows[i]!.at).getHours() === 0,
  );
  const maxMarks = Math.max(1, Math.min(7, Math.floor(width.value / labelWidth)));
  const every = Math.ceil(starts.length / maxMarks);
  return starts
    .filter((_, position) => position % every === 0)
    .filter((i) => (1 - i / count) * width.value > lastLabelWidth)
    .map((i) => {
      const { at } = props.rows[i]!;
      return {
        left: `${(i / count) * 100}%`,
        label: isOneDay.value ? formatTime(at) : formatDay(at),
      };
    });
});

const gap = computed(() => {
  const quarter = Math.floor(width.value / props.rows.length / 4);
  return `${Math.max(0, Math.min(3, quarter))}px`;
});

const shown = computed(() => (isInside.value ? props.rows[hovered.value] : undefined));
const tooltipPosition = computed(() => {
  const place = ((hovered.value + 0.5) / props.rows.length) * 100;
  return place > 50
    ? { right: `calc(${100 - place}% + 14px)` }
    : { left: `calc(${place}% + 14px)` };
});

function periodEnd(at: string) {
  const start = new Date(at);
  const period = Math.floor(start.getHours() / props.hours);
  return new Date(start.setHours((period + 1) * props.hours, 0));
}

function show(index: number) {
  hovered.value = clamp(index, 0, props.rows.length - 1);
  isInside.value = true;
}

function move(e: PointerEvent) {
  const box = (e.currentTarget as HTMLElement).getBoundingClientRect();
  show(Math.floor(((e.clientX - box.left) / box.width) * props.rows.length));
}

function step(by: number) {
  const from = hovered.value < 0 ? props.rows.length : hovered.value;
  show(from + by);
}

function leave() {
  hovered.value = -1;
  isInside.value = false;
}
</script>

<template>
  <div class="grid grid-cols-[2.5rem_minmax(0,1fr)]">
    <div
      class="relative col-start-1 text-xs tabular-nums text-muted-foreground"
      :style="{ height: `${height}px` }"
      aria-hidden="true"
    >
      <span
        v-for="t in ticks"
        :key="t.part"
        class="absolute right-3 -translate-y-1/2"
        :style="{ top: `${(1 - t.part) * 100}%` }"
        >{{ t.label }}</span
      >
    </div>
    <div
      class="relative rounded-sm outline-none focus-visible:ring-2 focus-visible:ring-ring"
      :style="{ height: `${height}px` }"
      ref="plot"
      role="img"
      tabindex="0"
      :aria-label="`${label} over time`"
      @pointermove="move"
      @pointerleave="leave()"
      @blur="leave()"
      @keydown.left.prevent="step(-1)"
      @keydown.right.prevent="step(1)"
    >
      <span
        v-for="t in ticks"
        :key="t.part"
        class="absolute inset-x-0 border-t"
        :style="{ top: `${(1 - t.part) * 100}%` }"
      />
      <div class="absolute inset-0 flex" :style="{ gap }">
        <span
          v-for="(r, i) in rows"
          :key="r.at"
          class="relative h-full min-w-0 flex-1 transition-opacity duration-150"
          :class="hovered >= 0 && hovered !== i ? 'opacity-40' : ''"
        >
          <span
            v-for="b in columns[i]"
            :key="b.color"
            class="chart-bar absolute inset-x-0 mx-auto max-w-8"
            :class="[b.color, (b.value / top) * height > 5 && 'border-t border-background']"
            :style="{
              bottom: `${(b.from / top) * 100}%`,
              height: `${(b.value / top) * 100}%`,
              transitionDelay: `${(i / rows.length) * 200}ms`,
            }"
          />
        </span>
      </div>
      <div
        v-if="shown"
        :class="width < 560 ? 'w-48' : 'w-66'"
        class="pointer-events-none absolute top-0 z-10 rounded-lg border bg-popover p-3 text-[13px] shadow-md"
        :style="tooltipPosition"
        aria-live="polite"
      >
        <p class="mb-2 font-medium">
          {{ isHourly ? formatDayTime(shown.at) : formatDay(shown.at)
          }}<template v-if="isHourly && hours > 1">
            to {{ formatTime(periodEnd(shown.at)) }}</template
          >
        </p>
        <slot :row="shown" />
      </div>
    </div>
    <div class="relative col-start-2 mt-2 h-4 text-xs text-muted-foreground" aria-hidden="true">
      <span
        v-for="m in marks"
        :key="m.left"
        class="absolute whitespace-nowrap"
        :style="{ left: m.left }"
        >{{ m.label }}</span
      >
    </div>
  </div>
</template>

<style scoped>
.chart-bar {
  transition: height 600ms cubic-bezier(0.23, 1, 0.32, 1);

  @starting-style {
    height: 0 !important;
  }
}
</style>
