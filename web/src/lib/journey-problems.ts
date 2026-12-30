import type { JourneyForm, StepForm } from "@/lib/journey-form";
import { elsePath, sendsMessage, wholeNumber } from "@/lib/journey-form";
import { arrange } from "@/lib/journey-layout";
import { allSteps, conditionsOf } from "@/lib/journey-steps";
import { titleOf } from "@/lib/journey-text";
import type { GroupRow } from "@/lib/segment";
import { findRows, isComplete, isCompleteFilter } from "@/lib/segment";

export interface Problem {
  id: string;
  title: string;
  text: string;
}

const incomplete = "A condition is incomplete";
const waitTooLong = "A wait lasts from 1 minute to 365 days";
const contactFields = ["id", "email", "phone", "locale", "created_at"];
const minutesIn: Record<string, number> = { minutes: 1, hours: 60, days: 1440, weeks: 10080 };

const isWhole = (text: string, min: number, max: number) =>
  /^\d+$/.test(text) && Number(text) >= min && Number(text) <= max;

function conditionsProblem(group: GroupRow, missing = ""): string {
  if (!group.rows.length) {
    return missing;
  }

  return isComplete(group) ? "" : incomplete;
}

function objectProblem(form: JourneyForm, groups: GroupRow[]): string {
  const isOther = groups
    .flatMap((group) => findRows(group, "object"))
    .some((row) => row.current && row.type !== form.object);
  return isOther ? "A condition is about an object that the journey does not run for" : "";
}

export function triggerProblem(form: JourneyForm): string {
  if (!form.trigger) {
    return "Choose what starts the journey";
  }

  if (form.trigger === "event" && !form.event) {
    return "The event is missing";
  }

  if (form.trigger === "date" && !form.attribute) {
    return "The date attribute is missing";
  }

  if (form.trigger === "date" && form.offset !== "on" && !isWhole(form.offsetDays, 1, 365)) {
    return "The days are a number from 1 to 365";
  }

  if (form.trigger === "event" && !form.where.every(isCompleteFilter)) {
    return incomplete;
  }

  if (
    form.trigger !== "date" &&
    form.frequency === "interval" &&
    !isWhole(form.frequencyDays, 1, 3650)
  ) {
    return "The days between two entries are missing";
  }

  const missing = form.trigger === "match" ? "The conditions are missing" : "";
  return conditionsProblem(form.conditions, missing) || objectProblem(form, [form.conditions]);
}

function waitProblem({ kind, amount, upTo, unit }: StepForm): string {
  const longest = Math.floor((365 * 1440) / minutesIn[unit]!);
  if (!isWhole(amount, 1, longest)) {
    return waitTooLong;
  }

  if (kind !== "wait" || !upTo) {
    return "";
  }

  if (!isWhole(upTo, 1, longest)) {
    return waitTooLong;
  }

  return Number(upTo) <= Number(amount) ? "The longest time is too short" : "";
}

function splitProblem({ paths }: StepForm): string {
  const total = paths.reduce((sum, path) => sum + wholeNumber(path.percent), 0);
  return total === 100 ? "" : `The paths add up to ${total}%`;
}

function attributesProblem({ attributes }: StepForm): string {
  const names = attributes.map((attribute) => attribute.name);
  if (!names.length || names.includes("")) {
    return "The attribute is missing";
  }

  if (new Set(names).size < names.length) {
    return "An attribute is listed twice";
  }

  if (names.some((name) => contactFields.includes(name))) {
    return "id, email, phone, locale and created_at cannot be changed";
  }

  return "";
}

function urlProblem(text: string): string {
  if (!text) {
    return "The URL is missing";
  }

  const url = URL.parse(text);
  if (url?.protocol !== "https:") {
    return "The URL does not start with https://";
  }

  return url.username || url.password ? "The URL has a username or a password" : "";
}

function actionProblem(step: StepForm): string {
  switch (step.kind) {
    case "send":
    case "whatsapp":
    case "push":
      return step.message.template ? "" : "The template is missing";
    case "reply":
      return step.text.trim() ? "" : "The text is missing";
    case "wait":
    case "wait_until":
      return waitProblem(step);
    case "window":
      return step.to && (step.from || "00:00") >= step.to ? "The end is before the start" : "";
    case "split":
      return splitProblem(step);
    case "update":
      return attributesProblem(step);
    case "membership":
      return step.segment ? "" : "The segment is missing";
    case "webhook":
      return urlProblem(step.url.trim());
    case "branch":
    case "exit":
      return "";
  }
}

function pathsProblem(step: StepForm): string {
  if (step.kind === "split") {
    return "";
  }

  for (const path of step.paths.filter((p) => p.id !== elsePath)) {
    const problem = conditionsProblem(path.conditions, "The conditions of a path are missing");
    if (problem) {
      return problem;
    }
  }

  return "";
}

function lostMessageProblem(form: JourneyForm, step: StepForm): string {
  const messages = new Set(
    allSteps(form.steps)
      .filter(sendsMessage)
      .map((s) => s.id),
  );
  const isLost = conditionsOf(step)
    .flatMap((group) => findRows(group, "message"))
    .some((row) => row.step && !messages.has(row.step));
  return isLost ? "A condition uses a message that was deleted" : "";
}

export function stepProblem(form: JourneyForm, step: StepForm): string {
  return (
    actionProblem(step) ||
    pathsProblem(step) ||
    conditionsProblem(step.only) ||
    lostMessageProblem(form, step) ||
    objectProblem(form, conditionsOf(step))
  );
}

function isTimezone(name: string): boolean {
  try {
    new Intl.DateTimeFormat(undefined, { timeZone: name });
    return true;
  } catch {
    return false;
  }
}

function settingsProblem(form: JourneyForm): string {
  if (!isTimezone(form.timezone)) {
    return "The timezone is unknown";
  }

  if (conditionsProblem(form.exit) || conditionsProblem(form.goal)) {
    return "The goal or the exit conditions are incomplete";
  }

  if (form.goal.rows.length && !isWhole(form.goalDays, 1, 90)) {
    return "The goal needs a number of days from 1 to 90";
  }

  return objectProblem(form, [form.goal, form.exit]);
}

export function findProblems(form: JourneyForm): Problem[] {
  const { unreached } = arrange(form, false);
  const steps = allSteps(form.steps).map((step) => ({
    id: step.id,
    title: titleOf(step),
    text: unreached.has(step.id)
      ? "No contact gets here, since every path before it has an exit"
      : stepProblem(form, step),
  }));
  return [
    { id: "trigger", title: "Trigger", text: triggerProblem(form) },
    { id: "add", title: "Steps", text: steps.length ? "" : "The journey has no steps" },
    ...steps,
    { id: "settings", title: "Settings", text: settingsProblem(form) },
  ].filter((problem) => problem.text);
}
