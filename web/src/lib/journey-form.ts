import type { Channel, UtmTags } from "@/lib/api";
import type { Send, Step } from "@/lib/journey";
import type { FilterRow, GroupRow } from "@/lib/segment";
import { newGroup } from "@/lib/segment";

export type Kind = Exclude<keyof Step, "id" | "name" | "only_if">;

export interface PathForm {
  id: string;
  name: string;
  percent: string;
  conditions: GroupRow;
  steps: StepForm[];
}

export interface StepForm {
  id: string;
  kind: Kind;
  name: string;
  only: GroupRow;
  message: Send & { topic: string; data: Record<string, unknown> };
  text: string;
  amount: string;
  upTo: string;
  unit: string;
  days: number[];
  from: string;
  to: string;
  same: boolean;
  attributes: { name: string; value: string }[];
  segment: string;
  action: string;
  url: string;
  paths: PathForm[];
}

export interface JourneyForm {
  object: string;
  trigger: "" | "event" | "match" | "date";
  event: string;
  where: FilterRow[];
  existing: boolean;
  attribute: string;
  offset: "on" | "before" | "after";
  offsetDays: string;
  time: string;
  repeat: string;
  conditions: GroupRow;
  frequency: string;
  frequencyDays: string;
  exit: GroupRow;
  goal: GroupRow;
  goalAfter: string;
  goalDays: string;
  timezone: string;
  contactTimezone: boolean;
  utm: UtmTags;
  steps: StepForm[];
}

export const kinds: Record<Kind, string> = {
  send: "Send email",
  whatsapp: "Send WhatsApp message",
  reply: "Reply on WhatsApp",
  push: "Send push notification",
  wait: "Wait",
  window: "Wait for a day or time",
  wait_until: "Wait for conditions",
  branch: "Branch",
  split: "Random split",
  exit: "Exit",
  update: "Update contact",
  membership: "Add or remove from segment",
  webhook: "Send webhook",
};

export const stepChannels: Partial<Record<Kind, Channel>> = {
  send: "email",
  whatsapp: "whatsapp",
  reply: "whatsapp",
  push: "push",
};

export const kindGroups: Record<string, Kind[]> = {
  Messages: Object.keys(stepChannels) as Kind[],
  Time: ["wait", "window", "wait_until"],
  Paths: ["branch", "split", "exit"],
  Data: ["update", "membership", "webhook"],
};

export const triggers: Record<Exclude<JourneyForm["trigger"], "">, [string, string]> = {
  event: ["Event", "Your app sends an event, e.g. order_paid."],
  match: ["Contact matches", "A contact starts to match attributes, segments, events or messages."],
  date: ["Date", "A date arrives, e.g. a birthday or the end of a trial."],
};

export const units: Record<string, string> = {
  minutes: "minutes",
  hours: "hours",
  days: "days",
  weeks: "weeks",
};

export const weekdays = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"];

export const elsePath = "else";

export const sendsMessage = (step: StepForm) => step.kind in stepChannels;

export const wholeNumber = (text: string) => Math.trunc(Number(text)) || 0;

export const newId = (prefix: string) => `${prefix}_${Math.random().toString(36).slice(2, 8)}`;

export const newPath = (): PathForm => ({
  id: newId("path"),
  name: "",
  percent: "0",
  conditions: newGroup(),
  steps: [],
});

function newPaths(kind: Kind): PathForm[] {
  switch (kind) {
    case "split":
      return [
        { ...newPath(), percent: "50" },
        { ...newPath(), percent: "50" },
      ];
    case "branch":
    case "wait_until":
      return [newPath(), { ...newPath(), id: elsePath }];
    default:
      return [];
  }
}

export function newStep(kind: Kind): StepForm {
  const isWindow = kind === "window";
  return {
    id: newId(kind),
    kind,
    name: "",
    only: newGroup(),
    message: { template: "", topic: "", data: {} },
    text: "",
    amount: "1",
    upTo: "",
    unit: "days",
    days: isWindow ? [1, 2, 3, 4, 5] : [],
    from: isWindow ? "09:00" : "",
    to: isWindow ? "17:00" : "",
    same: false,
    attributes: kind === "update" ? [{ name: "", value: "" }] : [],
    segment: "",
    action: "add",
    url: "",
    paths: newPaths(kind),
  };
}
