import type { ObjectRef } from "@/lib/api/objects";

export interface EventName {
  name: string;
  fields: string[];
  last_occurred_at: string;
}

export interface EventActivity {
  at: string;
  events: Record<string, number>;
}

export interface ContactEvent {
  name: string;
  data: Record<string, unknown>;
  object: ObjectRef | null;
  occurred_at: string;
}

export interface LoggedEvent extends ContactEvent {
  id: number;
  contact: { id: string; email: string | null };
  received_at: string;
}
