import type { MessageCounts } from "@/lib/api/messages";
import type { ObjectRef } from "@/lib/api/objects";
import type { Definition } from "@/lib/journey";

export interface Journey {
  id: string;
  name: string;
  status: "draft" | "active" | "stopped";
  definition: Definition;
  version: number | null;
  changed: boolean;
  created_at: string;
  updated_at: string;
  published_at: string | null;
}

export interface JourneyTrend {
  id: string;
  entries: number[];
  active: number;
  converted: number;
  sent: number;
  delivered: number;
  opened: number;
  clicked: number;
}

export interface StepCounts {
  entered: number;
  waiting: number;
  errors: number;
  skipped: number;
  paths?: Record<string, number>;
  messages?: MessageCounts;
}

export interface JourneyReport extends Journey {
  runs: Record<"entered" | "active" | "completed" | "exited" | "cancelled" | "converted", number>;
  steps: Record<string, StepCounts>;
}

export interface JourneyRun {
  id: string;
  journey_id: string;
  contact_id: string;
  email: string | null;
  object: ObjectRef | null;
  object_name: string;
  version: number;
  status: "active" | "completed" | "exited" | "cancelled";
  step: string | null;
  wake_at: string | null;
  entered_at: string;
  converted_at: string | null;
  finished_at: string | null;
  exit_reason: "conditions" | "relationship" | null;
}

export interface ContactRun extends JourneyRun {
  journey_name: string;
  step_name: string;
}

export interface JourneyRunDetail extends JourneyRun {
  event: Record<string, unknown>;
  steps: {
    step: string;
    name: string;
    outcome: string | null;
    entered_at: string;
    left_at: string | null;
    error: string | null;
    message_id: string | null;
    message_status: string | null;
  }[];
}
