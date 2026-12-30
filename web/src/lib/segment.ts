import { api } from "@/lib/api";

export interface Filter {
  name: string;
  operator: string;
  value?: unknown;
}

export interface Condition {
  and?: Condition[];
  or?: Condition[];
  not?: Condition;
  attribute?: Filter;
  event?: {
    name: string;
    at_least?: number;
    at_most?: number;
    in_last_days?: number;
    where?: Filter[];
    since_start?: boolean;
    same?: string[];
  };
  segment?: string;
  message?: { did: string; type?: string; step?: string; in_last_days?: number };
  device?: { platform?: string; in_last_days?: number };
  relationship?: Filter;
  object?: {
    type: string;
    at_least?: number;
    at_most?: number;
    current?: boolean;
    conditions?: Condition;
  };
}

export interface JourneyScope {
  messages: Record<string, string>;
  hasEvent: boolean;
  object: string;
  alwaysSinceStart?: boolean;
}

export interface FilterRow {
  name: string;
  operator: string;
  value: string;
}

export interface EventRow {
  kind: "event";
  name: string;
  did: "did" | "did not";
  atLeast: string;
  atMost: string;
  days: string;
  where: FilterRow[];
  sinceStart: boolean;
  same: string;
}

interface SegmentRow {
  kind: "segment";
  is: "in" | "not in";
  name: string;
}

export interface MessageRow {
  kind: "message";
  did: string;
  type: string;
  step: string;
  days: string;
}

interface DeviceRow {
  kind: "device";
  is: "has" | "has not";
  platform: string;
  days: string;
}

export interface ObjectRow {
  kind: "object";
  is: "has" | "has not";
  type: string;
  current: boolean;
  atLeast: string;
  atMost: string;
  group: GroupRow;
}

export interface GroupRow {
  kind: "group";
  match: string;
  rows: Row[];
}

export type Row =
  | (FilterRow & { kind: "attribute" })
  | (FilterRow & { kind: "relationship" })
  | ObjectRow
  | EventRow
  | SegmentRow
  | MessageRow
  | DeviceRow
  | GroupRow;

export const operators: Record<string, string> = {
  eq: "is",
  "not eq": "is not",
  gt: "is greater than",
  gte: "is at least",
  lt: "is less than",
  lte: "is at most",
  in: "is one of",
  "not in": "is not one of",
  contains: "contains",
  "not contains": "does not contain",
  exists: "has a value",
  "not exists": "has no value",
  before: "is before",
  after: "is on or after",
  "not before": "is not before",
  "not after": "is not on or after",
  in_last_days: "is in the last days",
  "not in_last_days": "is not in the last days",
  in_next_days: "is in the next days",
  "not in_next_days": "is not in the next days",
  more_than_days_ago: "is older than days",
  "not more_than_days_ago": "is not older than days",
  "not gt": "is not greater than",
  "not gte": "is not at least",
  "not lt": "is not less than",
  "not lte": "is not at most",
};

export const messageActivities: Record<string, string> = {
  opened: "Opened",
  "not opened": "Did not open",
  clicked: "Clicked",
  "not clicked": "Did not click",
  delivered: "Got",
  "not delivered": "Did not get",
  sent: "Was sent",
  "not sent": "Was not sent",
};

export const platforms: Record<string, string> = {
  any: "any device",
  android: "Android",
  ios: "iOS",
};

export const matches: Record<string, string> = {
  and: "All of these match",
  or: "At least one of these matches",
  "not or": "None of these match",
  "not and": "Not all of these match",
};

export const isDate = (operator: string) => /before$|after$/.test(operator);
export const inDays = (operator: string) => operator.includes("days");

export const newFilter = (): FilterRow => ({ name: "", operator: "eq", value: "" });

export const newGroup = (): GroupRow => ({ kind: "group", match: "and", rows: [] });

export const newEvent = (sinceStart = false): EventRow => ({
  kind: "event",
  name: "",
  did: "did",
  atLeast: "1",
  atMost: "",
  days: "",
  where: [],
  sinceStart,
  same: "",
});

export const newObject = (type: string, current = false): ObjectRow => ({
  kind: "object",
  is: "has",
  type,
  current,
  atLeast: "1",
  atMost: "",
  group: newGroup(),
});

function parseValue(text: string): unknown {
  try {
    const value = JSON.parse(text);
    return typeof value === "object" ? text : value;
  } catch {
    return text;
  }
}

function showValue(value: unknown): string {
  return typeof value === "string" && parseValue(value) === value ? value : JSON.stringify(value);
}

function splitList(text: string): string[] {
  return text
    .split(",")
    .map((item) => item.trim())
    .filter(Boolean);
}

function parseList(text: string): unknown[] {
  try {
    return JSON.parse(`[${text}]`);
  } catch {
    return splitList(text).map(parseValue);
  }
}

function showFilterValue(operator: string, value: unknown): string {
  if (value === undefined || value === null) {
    return "";
  }

  if (operator === "contains") {
    return value as string;
  }

  if (!Array.isArray(value)) {
    return showValue(value);
  }

  if (value.some((item) => String(item).includes(","))) {
    return JSON.stringify(value).slice(1, -1);
  }

  return value.map(showValue).join(", ");
}

export function readFilter({ name, operator, value }: Filter, not = ""): FilterRow {
  return { name, operator: not + operator, value: showFilterValue(operator, value) };
}

function readObject(object: NonNullable<Condition["object"]>, negative: boolean): ObjectRow {
  return {
    kind: "object",
    is: negative ? "has not" : "has",
    type: object.type,
    current: !!object.current,
    atLeast: String(object.at_least ?? 1),
    atMost: String(object.at_most ?? ""),
    group: object.conditions ? readCondition(object.conditions) : newGroup(),
  };
}

function readEvent(event: NonNullable<Condition["event"]>, negative: boolean): EventRow {
  return {
    kind: "event",
    name: event.name,
    did: negative ? "did not" : "did",
    atLeast: String(event.at_least ?? 1),
    atMost: String(event.at_most ?? ""),
    days: String(event.in_last_days ?? ""),
    where: (event.where ?? []).map((filter) => readFilter(filter)),
    sinceStart: !!event.since_start,
    same: (event.same ?? []).join(", "),
  };
}

function readRow(condition: Condition, negative = false): Row {
  if (condition.not) {
    return readRow(condition.not, !negative);
  }

  const not = negative ? "not " : "";
  const { attribute, relationship, object, event, segment, message, device } = condition;
  if (attribute) {
    return { kind: "attribute", ...readFilter(attribute, not) };
  }

  if (relationship) {
    return { kind: "relationship", ...readFilter(relationship, not) };
  }

  if (object) {
    return readObject(object, negative);
  }

  if (event) {
    return readEvent(event, negative);
  }

  if (segment) {
    return { kind: "segment", is: negative ? "not in" : "in", name: segment };
  }

  if (message) {
    return {
      kind: "message",
      did: not + message.did,
      type: message.type ?? "",
      step: message.step ?? "",
      days: String(message.in_last_days ?? ""),
    };
  }

  if (device) {
    return {
      kind: "device",
      is: negative ? "has not" : "has",
      platform: device.platform ?? "any",
      days: String(device.in_last_days ?? ""),
    };
  }

  return {
    kind: "group",
    match: not + (condition.or ? "or" : "and"),
    rows: (condition.and ?? condition.or ?? []).map((item) => readRow(item)),
  };
}

export function readCondition(condition: Condition): GroupRow {
  const row = readRow(condition);
  return row.kind === "group" ? row : { ...newGroup(), rows: [row] };
}

export function fromQuery(filter: unknown): GroupRow {
  try {
    return readCondition(JSON.parse(String(filter)));
  } catch {
    return newGroup();
  }
}

function splitNot(text: string): [boolean, string] {
  return text.startsWith("not ") ? [true, text.slice(4)] : [false, text];
}

function negateIf(negative: boolean, condition: Condition): Condition {
  return negative ? { not: condition } : condition;
}

export function writeFilter({ name, operator, value }: FilterRow): Filter {
  switch (operator) {
    case "exists":
      return { name, operator };
    case "contains":
    case "before":
    case "after":
      return { name, operator, value };
    case "in":
      return { name, operator, value: parseList(value) };
  }

  if (inDays(operator)) {
    return { name, operator, value: Number(value) };
  }

  return { name, operator, value: parseValue(value) };
}

const writeCounts = (row: EventRow | ObjectRow) => ({
  ...(Number(row.atLeast) > 1 && { at_least: Number(row.atLeast) }),
  ...(row.atMost && { at_most: Number(row.atMost) }),
});

const writeDays = (days: string) => days && { in_last_days: Number(days) };

function writeObject(row: ObjectRow): Condition {
  const conditions = writeCondition(row.group);
  return {
    object: {
      type: row.type,
      ...(row.current ? { current: true } : writeCounts(row)),
      ...(conditions && { conditions }),
    },
  };
}

function writeEvent(row: EventRow): Condition {
  const same = splitList(row.same);
  return {
    event: {
      name: row.name,
      ...writeCounts(row),
      ...writeDays(row.days),
      ...(row.where.length && { where: row.where.map(writeFilter) }),
      ...(row.sinceStart && { since_start: true }),
      ...(same.length && { same }),
    },
  };
}

function writeMessage(row: MessageRow, did: string): Condition {
  return {
    message: {
      did,
      ...(row.type && { type: row.type }),
      ...(row.step && { step: row.step }),
      ...writeDays(row.days),
    },
  };
}

function writeDevice(row: DeviceRow): Condition {
  return {
    device: {
      ...(row.platform !== "any" && { platform: row.platform }),
      ...writeDays(row.days),
    },
  };
}

function writeGroup(row: GroupRow): Condition | undefined {
  const [negative, match] = splitNot(row.match);
  const conditions = row.rows.map(writeCondition).filter((condition) => condition !== undefined);
  if (!conditions.length) {
    return undefined;
  }

  return negateIf(negative, conditions.length === 1 ? conditions[0]! : { [match]: conditions });
}

export function writeCondition(row: Row): Condition | undefined {
  switch (row.kind) {
    case "attribute":
    case "relationship": {
      const [negative, operator] = splitNot(row.operator);
      return negateIf(negative, { [row.kind]: writeFilter({ ...row, operator }) });
    }
    case "object":
      return negateIf(row.is === "has not", writeObject(row));
    case "event":
      return negateIf(row.did === "did not", writeEvent(row));
    case "segment":
      return row.name ? negateIf(row.is === "not in", { segment: row.name }) : undefined;
    case "message": {
      const [negative, did] = splitNot(row.did);
      return negateIf(negative, writeMessage(row, did));
    }
    case "device":
      return negateIf(row.is === "has not", writeDevice(row));
    case "group":
      return writeGroup(row);
  }
}

export const code = (name: string) => name && `\`${name}\``;
export const plain = (text: string) => text.replaceAll("`", "");

function describeFilter({ name, operator, value }: FilterRow): string {
  if (inDays(operator)) {
    return `${code(name)} ${operators[operator]!.replace("days", `${value} days`)}`;
  }

  return `${code(name)} ${operators[operator]} ${value}`.trim();
}

export const describeWhere = (filters: FilterRow[]) =>
  filters.length && `where ${filters.map(describeFilter).join(" and ")}`;

function describeObject(row: ObjectRow): string {
  if (row.current) {
    return `${row.is === "has" ? "" : "not "}this ${code(row.type)} where ${describeCondition(row.group)}`;
  }

  return [
    row.is === "has" ? "has" : "has no",
    Number(row.atLeast) > 1 && `at least ${row.atLeast}`,
    row.atMost && `at most ${row.atMost}`,
    code(row.type),
    row.group.rows.length && `where ${describeCondition(row.group)}`,
  ]
    .filter(Boolean)
    .join(" ");
}

function describeEvent(row: EventRow): string {
  return [
    row.did,
    code(row.name),
    Number(row.atLeast) > 1 && `at least ${row.atLeast} times`,
    row.atMost && `at most ${row.atMost} times`,
    row.days && `in the last ${row.days} days`,
    describeWhere(row.where),
  ]
    .filter(Boolean)
    .join(" ");
}

function describeMessage(row: MessageRow): string {
  return [
    messageActivities[row.did]!.toLowerCase(),
    code(row.type) || (row.step ? "the message" : "any message"),
    row.days && `in the last ${row.days} days`,
  ]
    .filter(Boolean)
    .join(" ");
}

function describeDevice(row: DeviceRow): string {
  return [
    `${row.is === "has" ? "has" : "does not have"} the app on ${platforms[row.platform]}`,
    row.days && `opened in the last ${row.days} days`,
  ]
    .filter(Boolean)
    .join(", ");
}

function describeGroup(group: GroupRow): string {
  const [negative, match] = splitNot(group.match);
  const text = group.rows
    .map((row) =>
      row.kind === "group" && row.rows.length > 1
        ? `(${describeCondition(row)})`
        : describeCondition(row),
    )
    .join(` ${match} `);
  return negative ? `not (${text})` : text;
}

export function describeCondition(row: Row): string {
  switch (row.kind) {
    case "attribute":
    case "relationship":
      return describeFilter(row);
    case "object":
      return describeObject(row);
    case "event":
      return describeEvent(row);
    case "segment":
      return `${row.is} ${code(row.name)}`;
    case "message":
      return describeMessage(row);
    case "device":
      return describeDevice(row);
    case "group":
      return describeGroup(row);
  }
}

export const isCompleteFilter = ({ name, operator, value }: FilterRow) =>
  !!name && (!!value || operator.endsWith("exists"));

export function isComplete(row: Row): boolean {
  switch (row.kind) {
    case "attribute":
    case "relationship":
      return isCompleteFilter(row);
    case "object":
      return (!row.current || !!row.group.rows.length) && isComplete(row.group);
    case "event":
      return !!row.name && row.where.every(isCompleteFilter);
    case "segment":
      return !!row.name;
    case "message":
    case "device":
      return true;
    case "group":
      return row.rows.every(isComplete);
  }
}

export function findRows<K extends Row["kind"]>(row: Row, kind: K): Extract<Row, { kind: K }>[] {
  if (row.kind === kind) {
    return [row as Extract<Row, { kind: K }>];
  }

  return row.kind === "group" ? row.rows.flatMap((child) => findRows(child, kind)) : [];
}

export interface CountQuery {
  search?: string;
  conditions?: Condition;
}

export const countQuery = (body: CountQuery) => ({
  queryKey: ["segment-count", body],
  queryFn: async () => (await api<{ count: number }>("POST", "/segments/preview", body)).count,
  staleTime: 300000,
  retry: false,
});
