import { formatNumber } from "@/lib/format";
import type { JourneyForm, PathForm, StepForm } from "@/lib/journey-form";
import { elsePath, kinds, weekdays } from "@/lib/journey-form";
import { code, describeCondition, describeWhere } from "@/lib/segment";

export const titleOf = (step: StepForm) => step.name || kinds[step.kind];

export const pathLetter = (index: number) => String.fromCharCode(65 + index);

export function countContacts(count: number, one: string, many: string): string {
  if (count === 1) {
    return `One contact ${one}`;
  }

  return `${count ? formatNumber(count) : "No"} contacts ${many}`;
}

const formatDuration = (amount: string, unit: string) =>
  `${amount || "?"} ${amount === "1" ? unit.slice(0, -1) : unit}`;

function elseLabel(step: StepForm): string {
  if (step.kind === "wait_until") {
    return `After ${formatDuration(step.amount, step.unit)}`;
  }

  return step.paths.length === 2 ? "No" : "Everyone else";
}

export function pathLabel(step: StepForm, path: PathForm): string {
  if (path.id === elsePath) {
    return elseLabel(step);
  }

  const index = step.paths.indexOf(path);
  if (step.kind === "split") {
    return `${path.name || `Path ${pathLetter(index)}`}, ${path.percent || 0}%`;
  }

  if (path.name) {
    return path.name;
  }

  if (step.kind === "branch" && step.paths.length === 2) {
    return "Yes";
  }

  return describeCondition(path.conditions) || `Path ${index + 1}`;
}

function windowSummary({ days, from, to }: StepForm): string {
  const isEveryDay = !days.length || days.length >= 7;
  return [
    isEveryDay ? "Every day" : days.map((day) => weekdays[day - 1]).join(", "),
    (from || to) && `${from || "00:00"} to ${to || "24:00"}`,
  ]
    .filter(Boolean)
    .join(", ");
}

export function summary(step: StepForm): string {
  switch (step.kind) {
    case "send":
    case "whatsapp":
    case "push":
      return code(step.message.template);
    case "reply":
      return step.text;
    case "wait":
      return step.upTo
        ? `${step.amount} to ${formatDuration(step.upTo, step.unit)}, at random`
        : formatDuration(step.amount, step.unit);
    case "window":
      return windowSummary(step);
    case "wait_until":
      return `Up to ${formatDuration(step.amount, step.unit)}`;
    case "branch":
      return step.paths.length === 2
        ? describeCondition(step.paths[0]!.conditions)
        : `${step.paths.length - 1} conditions`;
    case "split":
      return step.paths.map((path) => `${path.percent || 0}%`).join(" / ");
    case "exit":
      return "";
    case "update":
      return step.attributes.map((attribute) => code(attribute.name)).join(", ");
    case "membership":
      return (
        step.segment &&
        `${step.action === "remove" ? "Remove from" : "Add to"} ${code(step.segment)}`
      );
    case "webhook":
      return URL.parse(step.url)?.host ?? "";
  }
}

function eventSummary(form: JourneyForm): string {
  const conditions = describeCondition(form.conditions);
  return [code(form.event), describeWhere(form.where), conditions && `if ${conditions}`]
    .filter(Boolean)
    .join(" ");
}

function dateSummary(form: JourneyForm): string {
  return [
    form.offset === "on" ? "On" : `${formatDuration(form.offsetDays, "days")} ${form.offset}`,
    code(form.attribute),
    form.repeat !== "once" && (form.repeat === "yearly" ? "every year" : "every month"),
    `at ${form.time}`,
  ]
    .filter(Boolean)
    .join(" ");
}

export function triggerSummary(form: JourneyForm): string {
  switch (form.trigger) {
    case "":
      return "";
    case "event":
      return eventSummary(form);
    case "match":
      return describeCondition(form.conditions);
    case "date":
      return dateSummary(form);
  }
}
