import type { Channel } from "@/lib/api/messages";
import type { Condition } from "@/lib/segment";

export interface Contact {
  id: string;
  email: string | null;
  phone: string | null;
  locale: string | null;
  attributes: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

export interface ContactActivity {
  at: string;
  created: number;
}

export interface Topic {
  name: string;
  default: "subscribed" | "unsubscribed";
  locales: Record<string, { title: string; description?: string }>;
}

export interface Subscriptions {
  channel: Channel;
  unsubscribed_at: string | null;
  topics: { topic: string; subscribed: boolean }[];
}

export type Platform = "android" | "ios";

export interface Device {
  token: string;
  project_id: string;
  platform: Platform;
  app_version: string;
  seen_at: string;
}

export interface Segment {
  name: string;
  conditions?: Condition;
}
