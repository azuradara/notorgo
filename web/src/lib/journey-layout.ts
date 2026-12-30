import type { JourneyForm, PathForm, StepForm } from "@/lib/journey-form";
import { sendsMessage } from "@/lib/journey-form";

export type LayoutItem = {
  type: "trigger" | "step" | "slot" | "path" | "end";
  id: string;
  x: number;
  y: number;
  width: number;
  height: number;
  step?: StepForm;
  path?: PathForm;
};

interface End {
  bottom: number;
  isOpen: boolean;
}

const cardWidth = 288;
const exitWidth = 96;
const gap = 48;
const pillHeight = 24;
const bendHeight = 32;
const radius = 8;

function stepHeight(step: StepForm, withCounts: boolean): number {
  if (step.kind === "exit") {
    return 36;
  }

  const height = step.kind === "send" ? 76 : 62;
  if (!withCounts) {
    return height;
  }

  return height + (sendsMessage(step) ? 30 : 20);
}

const pathsWidth = (step: StepForm) =>
  step.paths.reduce((sum, path) => sum + widthOf(path.steps) + gap, -gap);

function widthOf(steps: StepForm[]): number {
  return Math.max(cardWidth, ...steps.map(pathsWidth));
}

function bend(x: number, y: number, toX: number, toY: number, middle: number): string {
  if (x === toX) {
    return `M${x},${y}V${toY}`;
  }

  const side = Math.sign(toX - x) * radius;
  return [
    `M${x},${y}V${middle - radius}`,
    `Q${x},${middle} ${x + side},${middle}`,
    `H${toX - side}`,
    `Q${toX},${middle} ${toX},${middle + radius}`,
    `V${toY}`,
  ].join("");
}

export function arrange(form: JourneyForm, withCounts: boolean) {
  const items: LayoutItem[] = [];
  const unreached = new Set<string>();
  let lines = "";

  function addCentered(item: LayoutItem) {
    items.push({ ...item, x: item.x - item.width / 2 });
  }

  function addSlot(list: string, index: number, x: number, y: number) {
    lines += `M${x},${y}V${y + gap}`;
    addCentered({ type: "slot", id: `${list}@${index}`, x, y, width: cardWidth, height: gap });
  }

  function drawSteps(steps: StepForm[], list: string, x: number, top: number): End {
    let y = top;
    let isOpen = true;
    for (const [index, step] of steps.entries()) {
      if (isOpen) {
        addSlot(list, index, x, y);
      } else {
        unreached.add(step.id);
      }

      y += gap;
      const isExit = step.kind === "exit";
      const width = isExit ? exitWidth : cardWidth;
      const height = stepHeight(step, withCounts);
      addCentered({ type: "step", id: step.id, x, y, width, height, step });
      y += height;
      isOpen = !isExit;
      if (step.paths.length) {
        const end = drawPaths(step, x, y);
        y = end.bottom;
        isOpen = end.isOpen;
      }
    }

    if (isOpen) {
      addSlot(list, steps.length, x, y);
      y += gap;
    }

    return { bottom: y, isOpen };
  }

  function drawPaths(step: StepForm, x: number, top: number): End {
    const pillTop = top + bendHeight;
    let left = x - pathsWidth(step) / 2;
    const ends = step.paths.map((path) => {
      const id = `${step.id}/${path.id}`;
      const width = widthOf(path.steps);
      const center = left + width / 2;
      left += width + gap;
      lines += bend(x, top, center, pillTop, top + bendHeight / 2);
      addCentered({
        type: "path",
        id,
        x: center,
        y: pillTop,
        width: cardWidth,
        height: pillHeight,
        step,
        path,
      });
      return { center, ...drawSteps(path.steps, id, center, pillTop + pillHeight) };
    });

    const bottom = Math.max(...ends.map((end) => end.bottom)) + bendHeight;
    const openEnds = ends.filter((end) => end.isOpen);
    for (const end of openEnds) {
      lines += bend(end.center, end.bottom, x, bottom, bottom - bendHeight / 2);
    }

    return { bottom, isOpen: openEnds.length > 0 };
  }

  const triggerHeight = withCounts ? 84 : 64;
  addCentered({
    type: "trigger",
    id: "trigger",
    x: 0,
    y: 0,
    width: cardWidth,
    height: triggerHeight,
  });
  const { bottom, isOpen } = drawSteps(form.steps, "", 0, triggerHeight);
  const endHeight = 28;
  if (isOpen) {
    addCentered({ type: "end", id: "end", x: 0, y: bottom, width: 96, height: endHeight });
  }

  return { items, lines, unreached, width: widthOf(form.steps), height: bottom + endHeight };
}
