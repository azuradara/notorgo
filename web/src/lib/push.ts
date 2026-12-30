import type { Platform, PushContent } from "@/lib/api";

interface DataRow {
  name: string;
  value: string;
}

export interface PushForm {
  locale: string;
  title: string;
  body: string;
  image: string;
  link: string;
  data: DataRow[];
}

export const platforms: Record<Platform, { label: string; icon: string }> = {
  android: { label: "Android", icon: "i-simple-icons-android" },
  ios: { label: "iOS", icon: "i-simple-icons-apple" },
};

export const readData = (data: Record<string, string> = {}): DataRow[] =>
  Object.entries(data).map(([name, value]) => ({ name, value }));

export const writeData = (rows: DataRow[]) =>
  Object.fromEntries(rows.map((row) => [row.name.trim(), row.value]));

export const readContent = (locale: string, content?: PushContent): PushForm => ({
  locale,
  title: content?.title ?? "",
  body: content?.body ?? "",
  image: content?.image ?? "",
  link: content?.link ?? "",
  data: readData(content?.data),
});

export const writeContent = (form: PushForm): PushContent => ({
  title: form.title,
  body: form.body,
  image: form.image.trim(),
  link: form.link.trim(),
  data: writeData(form.data),
});
