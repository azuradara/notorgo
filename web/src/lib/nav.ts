import type { ObjectType } from "@/lib/api";
import { channelNames } from "@/lib/channels";

export interface Link {
  to: string;
  label: string;
  icon: string;
  handle?: boolean;
}

const sections: { title?: string; links: Link[] }[] = [
  { links: [{ to: "/", label: "Overview", icon: "i-lucide-chart-no-axes-column" }] },
  {
    title: "Send",
    links: [
      { to: "/broadcasts", label: "Broadcasts", icon: "i-lucide-megaphone" },
      { to: "/journeys", label: "Journeys", icon: "i-lucide-route" },
      { to: "/templates", label: "Templates", icon: "i-lucide-layout-template" },
    ],
  },
  {
    title: "Audience",
    links: [
      { to: "/contacts", label: "Contacts", icon: "i-lucide-contact" },
      { to: "/segments", label: "Segments", icon: "i-lucide-filter" },
      { to: "/topics", label: "Topics", icon: "i-lucide-list-checks" },
      { to: "/blocked", label: "Blocked recipients", icon: "i-lucide-shield-ban" },
    ],
  },
  {
    title: "Activity",
    links: [
      { to: "/messages", label: "Messages", icon: "i-lucide-send" },
      { to: "/events", label: "Events", icon: "i-lucide-activity" },
    ],
  },
];

export function withObjects(types: ObjectType[] = []) {
  const objects = types.map((type) => ({
    to: `/objects/${type.name}`,
    label: type.label,
    icon: `i-lucide-${type.icon}`,
  }));
  return sections.map((section) => {
    if (section.title !== "Audience") {
      return section;
    }

    const [contacts, ...rest] = section.links;
    return { ...section, links: [contacts!, ...objects, ...rest] };
  });
}

export const reference: Link = {
  to: "/reference",
  label: "API reference",
  icon: "i-lucide-code-xml",
};

export const settings: Link = { to: "/settings", label: "Settings", icon: "i-lucide-settings" };

export const tabs = [
  {
    title: "Workspace",
    links: [
      { to: "/settings/general", label: "General" },
      { to: "/settings/branding", label: "Branding" },
      { to: "/settings/objects", label: "Object types" },
      { to: "/settings/users", label: "Users" },
      { to: "/settings/keys", label: "API keys" },
    ],
  },
  {
    title: "Channels",
    links: Object.entries(channelNames).map(([key, label]) => ({ to: `/settings/${key}`, label })),
  },
];
