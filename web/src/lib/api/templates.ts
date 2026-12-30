import type { TemplateContent } from "@templatical/types";

export interface Content {
  subject: string;
  html: string;
  text?: string;
  design?: TemplateContent;
}

export interface Template {
  name: string;
  locales: Record<string, Content>;
}

export interface TemplateSummary {
  name: string;
  locales: string[];
  built: boolean;
  updated_at: string;
}

export interface Image {
  id: string;
  url: string;
  filename: string;
  content_type: string;
  size: number;
  created_at: string;
}

export interface Findings {
  issues: {
    level: "error" | "warning";
    text: string;
    link?: string;
    locales?: string[];
    step?: string;
  }[];
  links: { url: string; state: "working" | "broken" | "unknown"; status?: number }[];
}

export interface WhatsAppButton {
  type: "url" | "phone" | "reply" | "form";
  text: string;
  url?: string;
  phone?: string;
  form?: { id: string; screen?: string; endpoint?: boolean };
}

export interface WhatsAppContent {
  header?: {
    type: "text" | "image" | "video" | "document";
    text?: string;
    handle?: string;
    url?: string;
  };
  body: string;
  footer?: string;
  buttons?: WhatsAppButton[];
  examples?: Record<string, string>;
}

export interface WhatsAppTemplate {
  name: string;
  language: string;
  marketing: boolean;
  status: string;
  text: string;
  variables: string[];
  problem?: string;
  reason?: string;
  content?: WhatsAppContent;
}

export interface PushContent {
  title: string;
  body: string;
  image?: string;
  link?: string;
  data?: Record<string, string>;
}

export interface PushTemplate {
  name: string;
  locales: Record<string, PushContent>;
  updated_at: string;
}
