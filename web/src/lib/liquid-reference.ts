import type { Contact, EventName, ObjectType, Organization } from "@/lib/api";
import { fieldNames, links } from "@/lib/field";

export type Samples = Record<string, Record<string, unknown>>;

interface Item {
  code: string;
  text?: string;
}

interface Group {
  title: string;
  where?: string;
  items: Item[];
}

const requestData: Group = {
  title: "Data of the API request",
  where: "Transactional",
  items: [
    { code: "{{ total }}", text: '"data": { "total": 12 }' },
    { code: "{{ order.total }}", text: '"data": { "order": { "total": 12 } }' },
  ],
};

const syntax: Group = {
  title: "Syntax",
  items: [
    { text: "Fallback", code: '{{ contact.first_name | default: "there" }}' },
    { text: "Condition", code: '{% if contact.plan == "pro" %}…{% else %}…{% endif %}' },
    { text: "Loop", code: "{% for item in event.items %}{{ item.name }}{% endfor %}" },
    { text: "Date", code: '{{ "now" | date: "%d/%m/%Y" }}' },
    { text: "Rounded number", code: "{{ event.total | round: 2 }}" },
    { text: "Capital letter", code: "{{ contact.first_name | capitalize }}" },
    { text: "Shortened text", code: "{{ contact.first_name | truncate: 20 }}" },
    { text: "Joined list", code: '{{ event.items | map: "name" | join: ", " }}' },
  ],
};

export function liquidReference(
  attributes: string[],
  events: EventName[],
  types: ObjectType[],
  organization?: Organization,
  contact?: Contact | null,
  samples?: Samples,
): Group[] {
  const values = fieldValues(organization, contact);
  const fieldItems = (matches: (name: string) => boolean) =>
    fieldNames(attributes)
      .filter(matches)
      .map((name) => ({ code: `{{ ${name} }}`, text: printValue(values[name]) }));

  const groups: Group[] = [
    {
      title: "Contact",
      where: "Broadcasts and journeys",
      items: fieldItems((name) => name.startsWith("contact.")),
    },
    ...events.map((event) => eventGroup(event, samples?.[event.name])),
    ...types.map(objectGroup),
    { title: "Organization", items: fieldItems((name) => name.startsWith("organization.")) },
    { title: "Links", items: fieldItems((name) => name in links) },
    requestData,
    syntax,
  ];
  return groups.filter((group) => group.items.length);
}

function fieldValues(organization?: Organization, contact?: Contact | null) {
  const values: Record<string, unknown> = {
    "organization.name": organization?.name,
    "organization.address": organization?.address,
    ...links,
  };
  for (const [name, value] of Object.entries({ ...contact?.attributes, ...contact })) {
    values[`contact.${name}`] = value;
  }

  return values;
}

function printValue(value: unknown) {
  if (value === undefined || value === null) {
    return "";
  }

  return typeof value === "string" ? value : JSON.stringify(value);
}

const eventGroup = (event: EventName, sample?: Record<string, unknown>): Group => ({
  title: `Event ${event.name}`,
  where: "Journeys",
  items: event.fields.map((field) => ({
    code: `{{ event.${field} }}`,
    text: printValue(sample?.[field]),
  })),
});

const objectGroup = (type: ObjectType): Group => ({
  title: type.label,
  where: `Journeys for each ${type.name}`,
  items: [
    ...["id", ...type.attributes].map((name) => ({ code: `{{ ${type.name}.${name} }}` })),
    ...type.relationship_attributes.map((name) => ({ code: `{{ relationship.${name} }}` })),
  ],
});
