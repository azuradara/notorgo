import type { Channel } from "@/lib/api";

export interface Step {
  key: "sent" | "delivered" | "opened" | "clicked";
  label: string;
  color: string;
  of?: "sent" | "delivered";
  line?: string;
}

interface ChannelDefinition {
  label: string;
  noun: string;
  icon: string;
  color: string;
  bar: string;
  templates: string;
  steps: Step[];
  problems: Partial<Record<"bounced" | "complained" | "failed" | "suppressed", string>>;
  limits?: { key: "bounced" | "complained"; label: string; limit: number; color: string }[];
  address?: {
    label: string;
    type: string;
    placeholder?: string;
    blocked: string;
    reasons: string[];
  };
}

export interface Rate {
  key: Step["key"] | "failed";
  label: string;
  of?: Step["of"];
  only?: Channel[];
}

const sent: Step = { key: "sent", label: "Sent", color: "bg-reach-0" };
const steps: Step[] = [
  sent,
  { key: "delivered", label: "Delivered", color: "bg-reach-1", of: "sent" },
  {
    key: "opened",
    label: "Opened",
    color: "bg-reach-2",
    of: "delivered",
    line: "text-reach-2",
  },
  {
    key: "clicked",
    label: "Clicked",
    color: "bg-reach-3",
    of: "delivered",
    line: "text-reach-3",
  },
];

const problems = { failed: "Failed", suppressed: "Suppressed" };

export const channels: Record<Channel, ChannelDefinition> = {
  email: {
    label: "Email",
    noun: "email",
    icon: "i-lucide-mail",
    color: "text-muted-foreground",
    bar: "bg-event-5",
    templates: "/templates",
    steps,
    problems: { bounced: "Bounced", complained: "Reported as spam", ...problems },
    limits: [
      { key: "bounced", label: "Bounced", limit: 0.05, color: "bg-bad" },
      { key: "complained", label: "Spam", limit: 0.001, color: "bg-complained" },
    ],
    address: {
      label: "Email",
      type: "email",
      blocked: "An address is blocked after a permanent bounce or a spam report.",
      reasons: ["bounced", "complained", "manual"],
    },
  },
  whatsapp: {
    label: "WhatsApp",
    noun: "WhatsApp",
    icon: "i-simple-icons-whatsapp",
    color: "text-whatsapp",
    bar: "bg-event-1",
    templates: "/whatsapp/templates",
    steps,
    problems,
    address: {
      label: "Phone",
      type: "tel",
      placeholder: "+212600000000",
      blocked:
        "A contact who stops marketing on WhatsApp is listed here and still gets transactional messages.",
      reasons: ["unsubscribed", "manual"],
    },
  },
  push: {
    label: "Push",
    noun: "push",
    icon: "i-lucide-bell",
    color: "text-muted-foreground",
    bar: "bg-event-2",
    templates: "/push/templates",
    steps: [sent],
    problems,
  },
};

export const channelKeys = Object.keys(channels) as Channel[];

const labelsOf = (keys: Channel[]) =>
  Object.fromEntries(keys.map((key) => [key, channels[key].label]));

export const channelNames = labelsOf(channelKeys);
export const addressNames = labelsOf(channelKeys.filter((key) => channels[key].address));

export const isTracked = (channel: Channel) => channels[channel].steps.length > 1;

export const barsOf = (channel: Channel) =>
  isTracked(channel) ? channels[channel].steps.slice(1) : [{ ...sent, color: "bg-reach-1" }];

export function ratesOf(channel?: Channel): Rate[] {
  if (channel && !isTracked(channel)) {
    return [
      { key: "sent", label: "Sent" },
      { key: "failed", label: "Failed" },
    ];
  }

  const only = channelKeys.filter(isTracked);
  return steps.slice(1).map(({ key, label, of }) => ({ key, label, of, only }));
}
