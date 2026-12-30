import type { MergeTag, TemplateContent } from "@templatical/types";
import { capitalize } from "@/lib/format";

export interface Field {
  name: string;
  fallback: string;
}

export const links: Record<string, string> = {
  unsubscribe_url: "Unsubscribe link",
  preferences_url: "Preferences link",
};

export function fieldNames(attributes: string[]) {
  const names = ["email", "id", "phone", "locale", ...attributes].filter((name) =>
    /^[\w-]+$/.test(name),
  );
  return [
    ...new Set(names.map((name) => `contact.${name}`)),
    "organization.name",
    "organization.address",
    ...Object.keys(links),
  ];
}

const fieldPattern =
  /^\{\{-?\s*(?<name>[\w.-]+?)\s*(?:\|\s*default:\s*(?<quote>['"])(?<fallback>.*?)\k<quote>\s*)?-?\}\}$/;

export function readField(tag = ""): Field {
  const { name = "", fallback = "" } = fieldPattern.exec(tag)?.groups ?? {};
  return { name, fallback };
}

function writeField({ name, fallback }: Field) {
  if (!fallback) {
    return `{{ ${name} }}`;
  }

  return `{{ ${name} | default: '${fallback.replaceAll("'", "’")}' }}`;
}

export function fieldLabel(name: string) {
  const words = name.replace(/^contact\./, "").replaceAll(/[._]/g, " ");
  return links[name] ?? capitalize(words);
}

export const fieldTag = (field: Field): MergeTag => ({
  label: fieldLabel(field.name),
  value: writeField(field),
});

export function fieldTags(names: string[], design: TemplateContent) {
  const usedTags = new Set(JSON.stringify(design).match(/\{\{.+?\}\}/g));
  const tagsWithFallback = [...usedTags].flatMap((value) => {
    const { name, fallback } = readField(value);
    return fallback && names.includes(name) ? [{ label: fieldLabel(name), value }] : [];
  });
  return [...names.map((name) => fieldTag({ name, fallback: "" })), ...tagsWithFallback];
}
