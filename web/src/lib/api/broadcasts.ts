import type { Channel, MessageCounts } from "@/lib/api/messages";
import type { PushContent } from "@/lib/api/templates";

export interface UtmTags {
  enabled?: boolean;
  source?: string;
  medium?: string;
  campaign?: string;
  content?: string;
}

export interface Broadcast {
  id: string;
  name: string;
  channel: Channel;
  segment: string;
  topic: string;
  template: string;
  data: Record<string, unknown>;
  from: string;
  reply_to: string[];
  utm: UtmTags;
  status: "draft" | "scheduled" | "sending" | "paused" | "sent" | "cancelled" | "failed";
  error: string | null;
  recipients: number | null;
  created_at: string;
  send_at: string | null;
  started_at: string | null;
  finished_at: string | null;
}

export interface BroadcastReport extends Broadcast {
  stats: MessageCounts;
}

export interface BroadcastPreview {
  recipients: number;
  contact_id: string;
  email?: string;
  phone?: string;
  push?: PushContent;
  subject: string;
  html: string;
  text?: string;
}
