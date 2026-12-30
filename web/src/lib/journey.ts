import { clamp } from "@vueuse/core";
import type { UtmTags } from "@/lib/api";
import type { JourneyForm, Kind, PathForm, StepForm } from "@/lib/journey-form";
import { elsePath, kinds, newPath, newStep, wholeNumber } from "@/lib/journey-form";
import { allSteps } from "@/lib/journey-steps";
import { pathLabel, titleOf } from "@/lib/journey-text";
import type { Condition, Filter } from "@/lib/segment";
import {
  newGroup,
  plain,
  readCondition,
  readFilter,
  writeCondition,
  writeFilter,
} from "@/lib/segment";

interface Path {
  id: string;
  name?: string;
  conditions?: Condition;
  percent?: number;
  steps?: Step[];
}

interface Duration {
  amount: number;
  unit: string;
}

export interface Send {
  template: string;
  topic?: string;
  data?: Record<string, unknown>;
  from?: string;
  reply_to?: string[];
  right_away?: boolean;
}

export interface Step {
  id: string;
  name?: string;
  only_if?: Condition;
  send?: Send;
  whatsapp?: Send;
  reply?: { text: string };
  push?: Send;
  wait?: Duration & { up_to?: number };
  window?: { days?: number[]; from?: string; to?: string };
  wait_until?: { paths: Path[]; max: Duration; else?: Step[] };
  branch?: { paths: Path[]; else?: Step[] };
  split?: { paths: Path[]; same?: boolean };
  update?: { attributes: Record<string, unknown> };
  membership?: { segment: string; action: string };
  webhook?: { url: string };
  exit?: Record<string, never>;
}

interface Trigger {
  event?: { name: string; where?: Filter[] };
  match?: { existing?: boolean };
  date?: { attribute: string; days?: number; time?: string; repeat?: string };
  conditions?: Condition;
}

export interface Definition {
  object?: string;
  trigger: Trigger;
  frequency?: { type?: string; days?: number };
  exit?: Condition;
  goal?: { conditions: Condition; after?: string; days?: number };
  timezone?: string;
  contact_timezone?: boolean;
  utm?: UtmTags;
  steps: Step[];
}

export const runStatuses: Record<string, string> = {
  active: "Inside",
  completed: "Finished",
  exited: "Left early",
  cancelled: "Removed",
};

const readConditions = (condition?: Condition) =>
  condition ? readCondition(condition) : newGroup();

function readValue(text: string): unknown {
  try {
    const value = JSON.parse(text);
    return value !== null && typeof value === "object" && !Array.isArray(value) ? text : value;
  } catch {
    return text;
  }
}

const showValue = (value: unknown) =>
  typeof value === "string" && readValue(value) === value ? value : JSON.stringify(value);

const readPath = (path: Path): PathForm => ({
  id: path.id,
  name: path.name ?? "",
  percent: String(path.percent ?? 0),
  conditions: readConditions(path.conditions),
  steps: (path.steps ?? []).map(readStep),
});

function readPaths(step: Step): PathForm[] {
  const routes = step.wait_until ?? step.branch;
  if (!routes) {
    return (step.split?.paths ?? []).map(readPath);
  }

  const rest = { ...newPath(), id: elsePath, steps: (routes.else ?? []).map(readStep) };
  return [...(routes.paths ?? []).map(readPath), rest];
}

function readStep(step: Step): StepForm {
  const kind = (Object.keys(kinds) as Kind[]).find((k) => step[k]) ?? "exit";
  const message = step.send ?? step.whatsapp ?? step.push;
  const wait = step.wait ?? step.wait_until?.max;
  return {
    ...newStep(kind),
    id: step.id,
    name: step.name ?? "",
    only: readConditions(step.only_if),
    ...(message && {
      message: { ...message, topic: message.topic ?? "", data: message.data ?? {} },
    }),
    text: step.reply?.text ?? "",
    ...(wait && { amount: String(wait.amount), unit: wait.unit }),
    upTo: String(step.wait?.up_to ?? ""),
    days: step.window?.days ?? [],
    from: step.window?.from ?? "",
    to: step.window?.to ?? "",
    same: !!step.split?.same,
    attributes: Object.entries(step.update?.attributes ?? {}).map(([name, value]) => ({
      name,
      value: showValue(value),
    })),
    segment: step.membership?.segment ?? "",
    action: step.membership?.action ?? "add",
    url: step.webhook?.url ?? "",
    paths: readPaths(step),
  };
}

function readTriggerType(trigger?: Trigger): JourneyForm["trigger"] {
  if (trigger?.event) {
    return "event";
  }

  if (trigger?.match) {
    return "match";
  }

  return trigger?.date ? "date" : "";
}

function readOffset(days: number): JourneyForm["offset"] {
  if (days === 0) {
    return "on";
  }

  return days < 0 ? "before" : "after";
}

export function readJourney(definition?: Definition): JourneyForm {
  const trigger = definition?.trigger;
  const { event, match, date } = trigger ?? {};
  const days = date?.days ?? 0;
  return {
    object: definition?.object ?? "",
    trigger: readTriggerType(trigger),
    event: event?.name ?? "",
    where: (event?.where ?? []).map((filter) => readFilter(filter)),
    existing: !!match?.existing,
    attribute: date?.attribute ?? "",
    offset: readOffset(days),
    offsetDays: String(Math.abs(days) || 7),
    time: date?.time ?? "09:00",
    repeat: date?.repeat || "once",
    conditions: readConditions(trigger?.conditions),
    frequency: definition?.frequency?.type || (match ? "once" : "always"),
    frequencyDays: String(definition?.frequency?.days ?? 30),
    exit: readConditions(definition?.exit),
    goal: readConditions(definition?.goal?.conditions),
    goalAfter: definition?.goal?.after || "sent",
    goalDays: String(definition?.goal?.days ?? 7),
    timezone: definition?.timezone || "UTC",
    contactTimezone: !!definition?.contact_timezone,
    utm: { ...definition?.utm },
    steps: (definition?.steps ?? []).map(readStep),
  };
}

function writeMessage({ topic, data, ...rest }: StepForm["message"]): Send {
  return {
    ...rest,
    ...(topic && { topic }),
    ...(Object.keys(data).length && { data }),
  };
}

const writeDuration = (step: StepForm): Duration => ({
  amount: wholeNumber(step.amount),
  unit: step.unit,
});

function writePaths(step: StepForm): Path[] {
  const isSplit = step.kind === "split";
  return step.paths
    .filter((path) => path.id !== elsePath)
    .map((path) => {
      const conditions = isSplit ? undefined : writeCondition(path.conditions);
      return {
        id: path.id,
        ...(path.name && { name: path.name }),
        ...(isSplit && { percent: clamp(wholeNumber(path.percent), 0, 100) }),
        ...(conditions && { conditions }),
        ...(path.steps.length && { steps: path.steps.map(writeStep) }),
      };
    });
}

function writeRoutes(step: StepForm) {
  const rest = step.paths.find((path) => path.id === elsePath)?.steps ?? [];
  return {
    paths: writePaths(step),
    ...(rest.length && { else: rest.map(writeStep) }),
  };
}

function writeAction(step: StepForm): Step[Kind] {
  switch (step.kind) {
    case "send":
    case "whatsapp":
    case "push":
      return writeMessage(step.message);
    case "reply":
      return { text: step.text };
    case "wait":
      return { ...writeDuration(step), ...(step.upTo && { up_to: wholeNumber(step.upTo) }) };
    case "window":
      return {
        ...(step.days.length && { days: step.days }),
        ...(step.from && { from: step.from }),
        ...(step.to && { to: step.to }),
      };
    case "wait_until":
      return { ...writeRoutes(step), max: writeDuration(step) };
    case "branch":
      return writeRoutes(step);
    case "split":
      return { paths: writePaths(step), ...(step.same && { same: true }) };
    case "exit":
      return {};
    case "update":
      return {
        attributes: Object.fromEntries(
          step.attributes
            .filter(({ name }) => name)
            .map(({ name, value }) => [name, readValue(value)]),
        ),
      };
    case "membership":
      return { segment: step.segment, action: step.action };
    case "webhook":
      return { url: step.url.trim() };
  }
}

function writeStep(step: StepForm): Step {
  const onlyIf = writeCondition(step.only);
  return {
    id: step.id,
    ...(step.name && { name: step.name }),
    ...(onlyIf && { only_if: onlyIf }),
    [step.kind]: writeAction(step),
  };
}

function writeDate(form: JourneyForm): Trigger["date"] {
  const days = wholeNumber(form.offsetDays);
  return {
    attribute: form.attribute,
    ...(form.offset !== "on" && { days: form.offset === "before" ? -days : days }),
    time: form.time || "09:00",
    repeat: form.repeat,
  };
}

function writeTrigger(form: JourneyForm): Trigger {
  const conditions = writeCondition(form.conditions);
  return {
    ...(form.trigger === "event" && {
      event: {
        name: form.event,
        ...(form.where.length && { where: form.where.map(writeFilter) }),
      },
    }),
    ...(form.trigger === "match" && { match: form.existing ? { existing: true } : {} }),
    ...(form.trigger === "date" && { date: writeDate(form) }),
    ...(conditions && { conditions }),
  };
}

function writeFrequency(form: JourneyForm): Definition["frequency"] {
  const days = form.frequency === "interval" ? wholeNumber(form.frequencyDays) : 0;
  return { type: form.frequency, ...(days > 0 && { days }) };
}

function writeGoal(form: JourneyForm): Definition["goal"] {
  const conditions = writeCondition(form.goal);
  return (
    conditions && {
      conditions,
      ...(form.goalAfter !== "sent" && { after: form.goalAfter }),
      days: clamp(wholeNumber(form.goalDays), 1, 90),
    }
  );
}

export function writeJourney(form: JourneyForm): Definition {
  const hasFrequency = form.trigger === "event" || form.trigger === "match";
  const hasUtm = Object.values(form.utm).some((value) => value !== undefined);
  const exit = writeCondition(form.exit);
  const goal = writeGoal(form);
  return {
    ...(form.object && { object: form.object }),
    trigger: writeTrigger(form),
    ...(hasFrequency && { frequency: writeFrequency(form) }),
    ...(exit && { exit }),
    ...(goal && { goal }),
    ...(form.timezone !== "UTC" && { timezone: form.timezone }),
    ...(form.contactTimezone && { contact_timezone: true }),
    ...(hasUtm && { utm: form.utm }),
    steps: form.steps.map(writeStep),
  };
}

export function stepTitles(definition?: Definition): Record<string, string> {
  const steps = allSteps((definition?.steps ?? []).map(readStep));
  return Object.fromEntries(
    steps.flatMap((step) => [
      [step.id, titleOf(step)],
      ...step.paths.map((path) => [`${step.id}/${path.id}`, plain(pathLabel(step, path))]),
    ]),
  );
}
