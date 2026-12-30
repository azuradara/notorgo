import type { Field, Schema, Schemas } from "@/lib/schema";
import { schemaExample, schemaField, schemaFields } from "@/lib/schema";

interface Parameter {
  name: string;
  in: "path" | "query" | "header";
  required?: boolean;
  description?: string;
  schema: Schema;
}

type Content = Record<string, { schema: Schema }>;

interface Operation {
  operationId: string;
  summary: string;
  description?: string;
  tags: string[];
  security: { key: string[] }[];
  parameters?: Parameter[];
  requestBody?: { content: Content; required?: boolean };
  responses: Record<string, { content?: Content }>;
  "x-shown"?: Record<string, unknown>;
}

export interface Spec {
  tags: { name: string; description: string }[];
  paths: Record<string, Record<string, Operation>>;
  components: { schemas: Schemas };
}

export interface Endpoint {
  id: string;
  title: string;
  description: string;
  method: string;
  path: string;
  scopes: string[];
  parameters: { title: string; fields: Field[] }[];
  request: string;
  status: string;
  returns: Field[];
  response: string;
}

interface Section {
  slug: string;
  title: string;
  description: string;
  endpoints: Endpoint[];
}

const jsonType = "application/json";
const methodOrder = ["put", "post", "patch", "get", "delete"];
const parameterGroups = { path: "Path", query: "Query", header: "Headers" };

export function readSections(spec: Spec): Section[] {
  const { schemas } = spec.components;
  const operations = Object.entries(spec.paths).flatMap(([path, methods]) =>
    Object.entries(methods).map(([method, operation]) => ({ method, path, operation })),
  );
  return spec.tags.map((tag) => ({
    slug: tag.name.toLowerCase().replaceAll(" ", "-"),
    title: tag.name,
    description: tag.description,
    endpoints: operations
      .filter(({ operation }) => operation.tags[0] === tag.name)
      .toSorted((a, b) => rank(a.method, a.path) - rank(b.method, b.path))
      .map(({ method, path, operation }) =>
        endpoint(schemas, method.toUpperCase(), path, operation),
      ),
  }));
}

function rank(method: string, path: string) {
  const depth = path.split("/").length - 3;
  const isCreate = method === "post" && depth === 0;
  const byMethod = isCreate ? -1 : methodOrder.indexOf(method);
  const byItem = path.endsWith("}") ? 0.5 : 0;
  const byDepth = depth > 1 ? 10 : 0;
  return byDepth + byMethod + byItem;
}

function endpoint(schemas: Schemas, method: string, path: string, operation: Operation): Endpoint {
  const responses = Object.entries(operation.responses);
  const [status, success] = responses.find(([code]) => code.startsWith("2"))!;
  const returned = success.content?.[jsonType]?.schema;
  return {
    id: operation.operationId,
    title: operation.summary,
    description: operation.description ?? "",
    method,
    path,
    scopes: operation.security[0]!.key,
    parameters: parameters(schemas, operation),
    request: curl(schemas, method, path, operation),
    status,
    returns: returned ? schemaFields(schemas, returned) : [],
    response: returned ? response(schemas, returned, operation["x-shown"]) : "",
  };
}

function parameters(schemas: Schemas, operation: Operation) {
  const groups = Object.entries(parameterGroups).map(([kind, title]) => ({
    title,
    fields: (operation.parameters ?? [])
      .filter((parameter) => parameter.in === kind)
      .map((parameter) => parameterField(schemas, parameter)),
  }));
  const body = Object.values(operation.requestBody?.content ?? {})[0]?.schema;
  if (body) {
    groups.push({ title: "Body", fields: schemaFields(schemas, body) });
  }

  return groups.filter((group) => group.fields.length);
}

function parameterField(schemas: Schemas, { name, schema, required, description }: Parameter) {
  const described = description === undefined ? schema : { ...schema, description };
  return schemaField(schemas, name, described, !!required);
}

function curl(schemas: Schemas, method: string, path: string, operation: Operation) {
  const url = path.replaceAll(/\{(\w+)\}/g, (_, name: string) => {
    const parameter = operation.parameters!.find((p) => p.in === "path" && p.name === name)!;
    return encodeURIComponent(String(schemaExample(schemas, parameter.schema)));
  });
  const methodFlag = method === "GET" ? "" : `-X ${method} `;
  const lines = [`curl ${methodFlag}${location.origin}${url}`, `-H "Authorization: Bearer $KEY"`];

  const body = operation.requestBody?.content;
  if (body?.[jsonType]) {
    const example = schemaExample(schemas, body[jsonType].schema);
    lines.push(`-H "Content-Type: ${jsonType}"`, `-d '${shellJson(example)}'`);
  } else if (body) {
    lines.push(`-F "file=@logo.png"`);
  }

  return lines.join(" \\\n  ");
}

const shellJson = (value: unknown) =>
  JSON.stringify(value, null, 2)
    .replaceAll("'", String.raw`'\''`)
    .replaceAll("\n", "\n  ");

function response(schemas: Schemas, schema: Schema, shown?: Record<string, unknown>) {
  const example = schemaExample(schemas, schema) as object;
  return JSON.stringify({ ...example, ...shown }, null, 2);
}
