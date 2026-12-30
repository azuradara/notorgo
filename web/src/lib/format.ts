const numberFormat = new Intl.NumberFormat();
const compactFormat = new Intl.NumberFormat(undefined, { notation: "compact" });
const percentFormat = new Intl.NumberFormat(undefined, {
  style: "percent",
  maximumFractionDigits: 1,
});
const smallPercentFormat = new Intl.NumberFormat(undefined, {
  style: "percent",
  maximumFractionDigits: 2,
});
const sizeFormat = new Intl.NumberFormat(undefined, {
  style: "unit",
  unit: "byte",
  notation: "compact",
  unitDisplay: "narrow",
});

export const formatNumber = (value: number) => numberFormat.format(value);
export const formatCompact = (value: number) => compactFormat.format(value);
export const formatSize = (value: number) => sizeFormat.format(value);

export function formatRate(part: number, total: number) {
  if (!total) {
    return "";
  }

  const rate = part / total;
  return rate < 0.01 ? smallPercentFormat.format(rate) : percentFormat.format(rate);
}

const dateTimeFormat = new Intl.DateTimeFormat(undefined, {
  dateStyle: "medium",
  timeStyle: "medium",
});
const dateFormat = new Intl.DateTimeFormat(undefined, { dateStyle: "medium" });
const shortDateFormat = new Intl.DateTimeFormat(undefined, { day: "numeric", month: "short" });
const relativeFormat = new Intl.RelativeTimeFormat(undefined, { style: "narrow", numeric: "auto" });

export const formatDateTime = (value: string) => dateTimeFormat.format(new Date(value));
export const formatDate = (value: string) => dateFormat.format(new Date(value));

export const formatDay = (value: string) =>
  new Date(value).toLocaleDateString(undefined, {
    weekday: "short",
    day: "numeric",
    month: "short",
  });

export const formatDayTime = (value: string) =>
  new Date(value).toLocaleString(undefined, {
    weekday: "short",
    day: "numeric",
    month: "short",
    hour: "numeric",
    minute: "2-digit",
  });

export const formatTime = (value: string | Date) =>
  new Date(value).toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" });

const relativeUnits = [
  ["second", 60],
  ["minute", 60],
  ["hour", 24],
  ["day", 7],
] as const;

export function formatAgo(value: string, now: Date) {
  const at = new Date(value);
  let distance = (at.getTime() - now.getTime()) / 1000;
  for (const [unit, size] of relativeUnits) {
    if (Math.abs(distance) < size) {
      return relativeFormat.format(Math.trunc(distance), unit);
    }

    distance /= size;
  }

  const isThisYear = at.getFullYear() === now.getFullYear();
  return (isThisYear ? shortDateFormat : dateFormat).format(at);
}

export const capitalize = (value: string) => value.charAt(0).toUpperCase() + value.slice(1);

const formatValue = (value: unknown) => (typeof value === "string" ? value : JSON.stringify(value));

export const valueRows = (data: Record<string, unknown> = {}) =>
  Object.entries(data).map(([name, value]) => [name, formatValue(value)] as const);

export const summarize = (data: Record<string, unknown>) =>
  valueRows(data)
    .map(([name, value]) => `\`${name}\`: ${value}`)
    .join(", ");

export const contactLink = (id: string) => `/contacts/${encodeURIComponent(id)}`;

export function contactName({ name, first_name, last_name }: Record<string, unknown>) {
  const parts = name ? [name] : [first_name, last_name];
  return parts.filter((part) => typeof part === "string").join(" ");
}

export const objectLink = ({ type, id }: { type: string; id: string }) =>
  `/objects/${type}/${encodeURIComponent(id)}`;

export const objectName = ({
  id,
  attributes,
}: {
  id: string;
  attributes: Record<string, unknown>;
}) => (attributes.name ? formatValue(attributes.name) : id);

export function recipientOf(message: {
  channel: string;
  to: string[];
  contact?: { email: string | null };
}) {
  const email = message.channel === "push" && message.contact?.email;
  return email || message.to[0];
}

export const rate = (value: number, of: number) => (of ? value / of : undefined);
