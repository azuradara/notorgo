import type { PushContent } from "@/lib/api/templates";

export type Channel = "email" | "whatsapp" | "push";

type Status =
  | "scheduled"
  | "queued"
  | "sent"
  | "delivered"
  | "bounced"
  | "complained"
  | "failed"
  | "suppressed"
  | "cancelled";

export interface Message {
  id: string;
  channel: Channel;
  type: string;
  from: string;
  to: string[];
  cc: string[];
  bcc: string[];
  reply_to: string[];
  topic: string | null;
  broadcast_id: string | null;
  journey_id: string | null;
  subject: string;
  metadata: Record<string, string>;
  contact?: { id: string; email: string | null };
  status: Status;
  error: string | null;
  created_at: string;
  send_at: string | null;
  sent_at: string | null;
  delivered_at: string | null;
  opened_at: string | null;
  clicked_at: string | null;
}

export interface MessageDetail extends Message {
  html: string | null;
  text: string | null;
  push?: PushContent;
  headers: Record<string, string>;
  attachments: { filename: string; content_type: string; content_id: string; size: number }[];
  events: { type: string; recipient: string; detail: string; bot: boolean; occurred_at: string }[];
}

interface Results {
  sent: number;
  delivered: number;
  opened: number;
  clicked: number;
  bounced: number;
  complained: number;
  failed: number;
  suppressed: number;
}

export interface Stats extends Results {
  type: string;
  channel: Channel;
  total: number;
}

export interface MessageCounts extends Results {
  queued: number;
}

export interface Activity extends MessageCounts {
  at: string;
}

export interface Suppression {
  email?: string;
  phone?: string;
  reason: string;
  created_at: string;
}
