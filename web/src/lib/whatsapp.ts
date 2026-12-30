import type { WhatsAppButton, WhatsAppContent, WhatsAppTemplate } from "@/lib/api";
import { capitalize } from "@/lib/format";

export type ButtonForm = WhatsAppButton & { example: string };

export interface HeaderForm {
  type: string;
  text: string;
  handle: string;
  url: string;
}

export interface VersionForm {
  marketing: boolean;
  language: string;
  status: string;
  reason: string;
  problem: string;
  header: HeaderForm;
  body: string;
  footer: string;
  buttons: ButtonForm[];
  examples: Record<string, string>;
}

const statuses: Record<string, string> = {
  PENDING: "In review",
  IN_APPEAL: "In appeal",
  LIMIT_EXCEEDED: "Limit reached",
  PENDING_DELETION: "Being deleted",
};

const reasons: Record<string, string> = {
  ABUSIVE_CONTENT: "Abusive content",
  INCORRECT_CATEGORY: "Wrong category",
  INVALID_FORMAT: "Invalid format",
  PROMOTIONAL: "Promotional content in a utility template",
  SCAM: "Reported as a scam",
  TAG_CONTENT_MISMATCH: "The content does not match the category or the language",
};

export const labelOf = (value: string) => capitalize(value.toLowerCase().replaceAll("_", " "));
export const statusLabel = (status: string) => statuses[status] ?? labelOf(status);
export const reasonLabel = (reason: string) => reasons[reason] ?? labelOf(reason);

export function readLimit(limit: string) {
  const [, count, thousands] = /(\d+)(K?)/.exec(limit) ?? [];
  return count ? Number(count) * (thousands ? 1000 : 1) : undefined;
}

export const headerTypes = {
  none: "None",
  text: "Text",
  image: "Image",
  video: "Video",
  document: "Document",
};

export const accepts: Record<string, string> = {
  image: "image/png,image/jpeg",
  video: "video/mp4",
  document: "application/pdf",
};

export function variables(text: string) {
  const names = [...text.matchAll(/\{\{\s*(\w+)\s*\}\}/g)].map((match) => match[1]!);
  return [...new Set(names)];
}

export const headerKey = (name: string) => (/^\d+$/.test(name) ? "header" : name);

export const copyButton = <T extends WhatsAppButton>(button: T): T => ({
  ...button,
  ...(button.form && { form: { ...button.form } }),
});

export function readVersion(template?: WhatsAppTemplate): VersionForm {
  const { header, body = "", footer = "", buttons = [], examples = {} } = template?.content ?? {};
  return {
    marketing: template?.marketing ?? false,
    language: template?.language ?? "",
    status: template?.status ?? "",
    reason: template?.reason ?? "",
    problem: template?.problem ?? "",
    header: {
      type: header?.type ?? "none",
      text: header?.text ?? "",
      handle: "",
      url: header?.url ?? "",
    },
    body,
    footer,
    buttons: buttons.map((button, i) => ({
      ...copyButton(button),
      example: examples[`button_${i + 1}`] ?? "",
    })),
    examples: Object.fromEntries(
      Object.entries(examples).filter(([name]) => !/^button_\d+$/.test(name)),
    ),
  };
}

export function sampleNames({ header, body }: VersionForm) {
  const inHeader = header.type === "text" ? variables(header.text).map(headerKey) : [];
  return [...new Set([...inHeader, ...variables(body)])];
}

function writeHeader({ type, text, handle }: HeaderForm): WhatsAppContent["header"] {
  switch (type) {
    case "none":
      return undefined;
    case "text":
      return { type, text };
    default:
      return { type: type as "image", ...(handle && { handle }) };
  }
}

const writeButton = ({ type, text, url, phone, form }: ButtonForm): WhatsAppButton => ({
  type,
  text,
  ...(type === "url" && { url }),
  ...(type === "phone" && { phone }),
  ...(type === "form" && { form }),
});

function writeExamples(version: VersionForm) {
  const examples: Record<string, string> = {};
  for (const name of sampleNames(version)) {
    examples[name] = version.examples[name] ?? "";
  }

  for (const [i, button] of version.buttons.entries()) {
    if (variables(button.url ?? "").length) {
      examples[`button_${i + 1}`] = button.example;
    }
  }

  return examples;
}

export function writeVersion(version: VersionForm): WhatsAppContent {
  const header = writeHeader(version.header);
  return {
    ...(header && { header }),
    body: version.body,
    footer: version.footer || undefined,
    buttons: version.buttons.map(writeButton),
    examples: writeExamples(version),
  };
}

export const fillText = (text: string, value: (name: string) => string | undefined) =>
  text.replace(/\{\{\s*(\w+)\s*\}\}/g, (tag, name: string) => value(name) || tag);

const marks: Record<string, string> = {
  "*": "font-semibold",
  _: "italic",
  "~": "line-through",
  "`": "font-mono",
};

export function formatParts(text: string) {
  const parts = text.split(/(\*[^*\n]+\*|_[^_\n]+_|~[^~\n]+~|```[^`]+```)/);
  return parts.map((part, i) => {
    const isMarked = i % 2 === 1;
    return isMarked
      ? { text: part.replace(/^(```|.)([^]*)\1$/, "$2"), style: marks[part[0]!] }
      : { text: part, style: undefined };
  });
}
