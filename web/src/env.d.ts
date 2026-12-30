declare module "virtual:uno.css";

declare module "*.vue" {
  import type { Component } from "vue";
  const component: Component;
  export default component;
}

declare module "mjml-browser" {
  export default function mjml(source: string): Promise<{
    html: string;
    errors: { formattedMessage: string }[];
  }>;
}
