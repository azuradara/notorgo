import type { Settings } from "@/lib/api";

export type SettingsForm = ReturnType<typeof readSettings>;

export const none = "none";

export const streams = [
  {
    key: "transactional",
    title: "Transactional",
    text: "Messages without a topic",
    placeholder: "Acme <hello@acme.test>",
  },
  {
    key: "marketing",
    title: "Marketing",
    text: "Messages with a topic",
    placeholder: "Acme <news@acme.test>",
  },
] as const;

export const readSettings = (settings: Settings) => ({
  transactional: readStream(settings.transactional),
  marketing: readStream(settings.marketing),
  organization: {
    ...settings.organization,
    domains: settings.organization.domains.join(", "),
  },
  brand: { ...settings.brand },
  utm: { ...settings.utm },
  broadcastShare: String(settings.broadcast_share),
  marketingGapHours: String(settings.marketing_gap_hours),
  bodyDays: String(settings.body_days),
  messageDays: String(settings.message_days),
});

export const writeSettings = (form: SettingsForm): Settings => ({
  transactional: writeStream(form.transactional),
  marketing: writeStream(form.marketing),
  organization: {
    ...form.organization,
    domains: form.organization.domains
      .split(",")
      .map((domain) => domain.trim())
      .filter(Boolean),
  },
  brand: form.brand,
  utm: form.utm,
  broadcast_share: Number(form.broadcastShare),
  marketing_gap_hours: Number(form.marketingGapHours),
  body_days: Number(form.bodyDays),
  message_days: Number(form.messageDays),
});

function readStream(stream: Settings["marketing"]) {
  return {
    mailer: String(stream.mailer_id ?? ""),
    number: String(stream.whatsapp_id ?? none),
    app: String(stream.push_id ?? none),
    from: stream.from,
  };
}

function writeStream({ mailer, number, app, from }: ReturnType<typeof readStream>) {
  return {
    mailer_id: mailer ? Number(mailer) : null,
    whatsapp_id: number === none ? null : Number(number),
    push_id: app === none ? null : Number(app),
    from: from.trim(),
  };
}
