export interface Schema {
  $ref?: string;
  type?: string | string[];
  description?: string;
  format?: string;
  enum?: string[];
  default?: string | number | boolean;
  examples?: unknown[];
  pattern?: string;
  minLength?: number;
  maxLength?: number;
  minimum?: number;
  maximum?: number;
  minItems?: number;
  maxItems?: number;
  minProperties?: number;
  required?: string[];
  properties?: Record<string, Schema>;
  additionalProperties?: boolean | Schema;
  items?: Schema;
  oneOf?: Schema[];
  "x-order"?: string[];
}

export type Schemas = Record<string, Schema>;

export interface Field {
  name: string;
  type: string;
  required: boolean;
  description: string;
  limits: string[];
  options: string[];
  fields: Field[];
}

interface Parent {
  ref: string;
  name: string;
}

const patterns: Record<string, string> = {
  "^[a-z0-9_]+$": "lowercase letters, digits and _",
  "^([01][0-9]|2[0-3]):[0-5][0-9]$": "a time like 09:00",
};

const formatExamples: Record<string, string> = {
  "date-time": "2026-01-31T09:00:00Z",
  uuid: "019b1c1e-7d2a-7c1e-9b51-2f6f0c9d3a10",
};

export function schemaFields(schemas: Schemas, raw: Schema, parents: Parent[] = []): Field[] {
  const schema = resolve(schemas, raw);
  return properties(schema)
    .map(([name, property]) => {
      const required = !!schema.required?.includes(name);
      return schemaField(schemas, name, property, required, parents);
    })
    .toSorted((a, b) => Number(b.required) - Number(a.required));
}

export function schemaField(
  schemas: Schemas,
  name: string,
  raw: Schema,
  required: boolean,
  parents: Parent[] = [],
): Field {
  const schema = resolve(schemas, raw);
  const nested = nestedSchema(schema) ?? raw;
  const repeated = parents.find((parent) => parent.ref === nested.$ref);
  const description = [sentence(schema.description ?? "")];
  if (repeated) {
    description.push(`The fields are the same as in \`${repeated.name}\`.`);
  }

  const path = nested.$ref ? [...parents, { ref: nested.$ref, name }] : parents;
  return {
    name,
    type: typeName(schemas, schema),
    required,
    description: description.filter(Boolean).join(" "),
    limits: limits(schema),
    options: schema.enum ?? [],
    fields: repeated ? [] : schemaFields(schemas, nested, path),
  };
}

export function schemaExample(schemas: Schemas, raw: Schema): unknown {
  const schema = resolve(schemas, raw);
  if (schema.examples?.length) {
    return schema.examples[0];
  }

  if (schema.enum) {
    return schema.enum[0];
  }

  if (schema.default !== undefined) {
    return schema.default;
  }

  const types = typesOf(schema);
  if (types.includes("null")) {
    return null;
  }

  if (types.includes("array")) {
    return schema.items?.$ref ? [schemaExample(schemas, schema.items)] : [];
  }

  if (types.includes("object")) {
    return objectExample(schemas, schema);
  }

  if (types.includes("integer") || types.includes("number")) {
    return schema.minimum ?? 0;
  }

  if (types.includes("boolean")) {
    return false;
  }

  return formatExamples[schema.format ?? ""] ?? "";
}

function objectExample(schemas: Schemas, schema: Schema) {
  const { additionalProperties, required } = schema;
  if (typeof additionalProperties === "object" && additionalProperties.$ref) {
    return { en: schemaExample(schemas, additionalProperties) };
  }

  const shown = properties(schema).filter(
    ([name, property]) => required?.includes(name) || resolve(schemas, property).examples?.length,
  );
  return Object.fromEntries(
    shown.map(([name, property]) => [name, schemaExample(schemas, property)]),
  );
}

function resolve(schemas: Schemas, schema: Schema): Schema {
  if (!schema.$ref) {
    return schema;
  }

  return { ...schemas[schema.$ref.split("/").pop()!], ...schema };
}

function properties(schema: Schema) {
  const names = schema["x-order"] ?? Object.keys(schema.properties ?? {});
  return names.map((name) => [name, schema.properties![name]!] as const);
}

function nestedSchema({ items, additionalProperties }: Schema) {
  if (items) {
    return items;
  }

  const hasSchema =
    typeof additionalProperties === "object" &&
    (additionalProperties.$ref || additionalProperties.type);
  return hasSchema ? additionalProperties : undefined;
}

const sentence = (text: string) => (/[^.]$/.test(text) ? `${text}.` : text);

const typesOf = (schema: Schema) => [schema.type ?? []].flat();

function typeName(schemas: Schemas, schema: Schema): string {
  const nameOf = (raw: Schema) => typeName(schemas, resolve(schemas, raw));
  if (schema.oneOf) {
    return schema.oneOf.map(nameOf).join(" or ");
  }

  if (schema.format === "binary") {
    return "file";
  }

  const names = typesOf(schema).map((type) => {
    if (type === "array" && schema.items) {
      return `array of ${nameOf(schema.items)}s`;
    }

    return type === "string" && schema.format === "date-time" ? "time" : type;
  });
  return names.join(" or ") || "any";
}

function limits(schema: Schema) {
  const { minimum, maximum, minItems, maxItems, maxLength, pattern = "" } = schema;
  return [
    range(undefined, maxLength, " characters"),
    range(minimum, maximum, ""),
    range(minItems, maxItems, " items"),
    patterns[pattern],
    schema.default === undefined ? undefined : `${schema.default} by default`,
  ].filter((limit) => limit !== undefined);
}

function range(min: number | undefined, max: number | undefined, unit: string) {
  if (max === undefined) {
    return min ? `at least ${min}${unit}` : undefined;
  }

  const most = `${max.toLocaleString("en")}${unit}`;
  return min ? `${min} to ${most}` : `up to ${most}`;
}
