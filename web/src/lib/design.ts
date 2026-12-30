import type { Block, TemplateContent } from "@templatical/types";
import {
  createDefaultTemplateContent,
  createParagraphBlock,
  createTitleBlock,
  isRtlLanguageTag,
} from "@templatical/types";
import { v4 } from "uuid";

if (!("randomUUID" in crypto)) {
  Object.assign(crypto, {
    randomUUID: () => v4({ random: crypto.getRandomValues(new Uint8Array(16)) }),
  });
}

const mirrored = { left: "right", right: "left" };

const mirror = (blocks: Block[]): Block[] =>
  JSON.parse(JSON.stringify(blocks), (key, value) =>
    key === "textAlign" ? (mirrored[value as keyof typeof mirrored] ?? value) : value,
  );

export function localize({ blocks, settings }: TemplateContent, locale: string): TemplateContent {
  const next = locale || "en";
  const turned = isRtlLanguageTag(settings.locale) !== isRtlLanguageTag(next);
  return {
    blocks: turned ? mirror(blocks) : blocks,
    settings: { ...settings, locale: next },
  };
}

export async function compile(design: TemplateContent, locale: string) {
  const [{ renderToMjml }, { default: mjml }] = await Promise.all([
    import("@templatical/renderer"),
    import("mjml-browser"),
  ]);
  const { html, errors } = await mjml(await renderToMjml(localize(design, locale)));
  if (errors.length) {
    throw new Error(errors[0]!.formattedMessage);
  }

  return html;
}

export function starter(): TemplateContent {
  return {
    ...createDefaultTemplateContent(),
    blocks: [
      createTitleBlock({ content: "<p>Title</p>" }),
      createParagraphBlock({ content: "<p>Text</p>" }),
      createParagraphBlock({
        content:
          '<p style="text-align: center">{{ organization.address }}<br><a href="{{ unsubscribe_url }}">Unsubscribe</a> or <a href="{{ preferences_url }}">manage preferences</a></p>',
      }),
    ],
  };
}
