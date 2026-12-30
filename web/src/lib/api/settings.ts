export interface Organization {
  name: string;
  address: string;
  timezone: string;
  domains: string[];
}

interface Stream {
  mailer_id: number | null;
  whatsapp_id: number | null;
  push_id: number | null;
  from: string;
}

export interface Settings {
  organization: Organization;
  transactional: Stream;
  marketing: Stream;
  brand: { logo_url: string; dark_logo_url: string; color: string };
  utm: { enabled: boolean; source: string; medium: string };
  broadcast_share: number;
  marketing_gap_hours: number;
  body_days: number;
  message_days: number;
}

export interface Bucket {
  name: string;
  region: string;
  endpoint: string;
  path_style: boolean;
  access_key_id: string;
  public_url: string;
}

export interface Mailer {
  id: number;
  name: string;
  ses?: { region: string; access_key_id?: string; configuration_set?: string; topic_arn?: string };
  smtp?: { host: string; port: number; username?: string; encryption: string };
  per_second: number | null;
  daily: number | null;
}

export interface MailerStatus {
  per_second: number;
  quotas: { daily: number; sent: number; account: boolean }[];
  sandbox: boolean;
  paused: boolean;
  events: "connected" | "pending" | "missing" | "unknown" | "unavailable";
  opens: boolean;
  clicks: boolean;
  tracking_domain?: string;
}

export interface WhatsAppNumber {
  id: number;
  name: string;
  phone: string;
  phone_number_id: string;
  account_id: string;
  app_id: string;
  unknown_reply: string;
}

export interface WhatsAppStatus {
  quality: string;
  limit: string;
  reached: number;
  marketing: string;
}

export interface PushApp {
  id: number;
  project_id: string;
  sound: string;
  data: Record<string, string>;
  devices: number;
}
