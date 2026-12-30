import type { JourneyForm, Kind, StepForm } from "@/lib/journey-form";
import { newId, newStep } from "@/lib/journey-form";
import type { GroupRow } from "@/lib/segment";
import { findRows } from "@/lib/segment";

export type Placing =
  | { type: "new"; kind: Kind }
  | { type: "copy"; step: StepForm }
  | { type: "move"; step: StepForm };

interface Position {
  step: StepForm;
  list: string;
  index: number;
}

const maxSteps = 100;

function* walk(steps: StepForm[], list = ""): Generator<Position> {
  for (const [index, step] of steps.entries()) {
    yield { step, list, index };
    for (const path of step.paths) {
      yield* walk(path.steps, `${step.id}/${path.id}`);
    }
  }
}

export const allSteps = (steps: StepForm[]) => [...walk(steps)].map(({ step }) => step);

export const findStep = (form: JourneyForm, id: string) =>
  allSteps(form.steps).find((step) => step.id === id);

export const conditionsOf = (step: StepForm): GroupRow[] => [
  step.only,
  ...step.paths.map((path) => path.conditions),
];

function listOf(form: JourneyForm, list: string): StepForm[] {
  if (!list) {
    return form.steps;
  }

  const [stepId, pathId] = list.split("/");
  return findStep(form, stepId!)!.paths.find((path) => path.id === pathId)!.steps;
}

function parseSlot(slot: string) {
  const [list, index] = slot.split("@");
  return { list: list!, index: Number(index) };
}

export function removeStep(form: JourneyForm, id: string) {
  const { list, index } = [...walk(form.steps)].find(({ step }) => step.id === id)!;
  listOf(form, list).splice(index, 1);
}

function copyStep(original: StepForm): StepForm {
  const copy: StepForm = JSON.parse(JSON.stringify(original));
  const steps = allSteps([copy]);
  const newIds: Record<string, string> = {};
  for (const step of steps) {
    const id = newId(step.kind);
    newIds[step.id] = id;
    step.id = id;
  }

  const conditions = steps.flatMap(conditionsOf);
  for (const row of conditions.flatMap((group) => findRows(group, "message"))) {
    row.step = newIds[row.step] ?? row.step;
  }

  return copy;
}

function moveStep(form: JourneyForm, slot: string, step: StepForm) {
  const { list, index } = parseSlot(slot);
  const target = listOf(form, list);
  const from = target.findIndex((s) => s.id === step.id);
  const isMovedDown = from >= 0 && from < index;
  removeStep(form, step.id);
  target.splice(isMovedDown ? index - 1 : index, 0, step);
}

export function placeStep(form: JourneyForm, slot: string, item: Placing): string {
  if (item.type === "move") {
    moveStep(form, slot, item.step);
    return item.step.id;
  }

  const { list, index } = parseSlot(slot);
  const step = item.type === "new" ? newStep(item.kind) : copyStep(item.step);
  listOf(form, list).splice(index, 0, step);
  return step.id;
}

export function fits(form: JourneyForm, slot: string, item: Placing): boolean {
  const { list, index } = parseSlot(slot);
  const kind = item.type === "new" ? item.kind : item.step.kind;
  if (kind === "exit" && (!list || index < listOf(form, list).length)) {
    return false;
  }

  if (item.type !== "move") {
    const added = item.type === "copy" ? allSteps([item.step]).length : 1;
    return allSteps(form.steps).length + added <= maxSteps;
  }

  const from = listOf(form, list).findIndex((step) => step.id === item.step.id);
  const isSamePlace = from >= 0 && (index === from || index === from + 1);
  const [parent] = list.split("/");
  const isInsideItself = allSteps([item.step]).some((step) => step.id === parent);
  return !isSamePlace && !isInsideItself;
}
