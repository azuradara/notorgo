import type { Preset } from "unocss";
import { defineConfig, presetIcons, presetWebFonts, presetWind4 } from "unocss";
import presetAnimations from "unocss-preset-animations";
import { presetShadcn } from "unocss-preset-shadcn";
import { icons } from "./src/lib/object-icons";

const states = ["good", "warn", "bad", "delivered", "complained", "failed"];
const names = [...states, "reach-0", "reach-1", "reach-2", "reach-3", "trend", "track"];
const events = Array.from({ length: 17 }, (_, n) => `event-${n}`);

export default defineConfig({
  presets: [
    presetWind4({ preflights: { reset: true } }),
    presetIcons({ extraProperties: { display: "inline-block", "flex-shrink": "0" } }),
    presetWebFonts({
      provider: "none",
      fonts: { sans: ["Allo", "Almarai"], mono: ["Paper Mono Variable", "Almarai"] },
    }),
    presetAnimations(),
    presetShadcn({ color: "neutral", darkSelector: ":root.dark" }, { componentLibrary: "reka" }),
  ] as Preset[],
  theme: {
    colors: {
      ...Object.fromEntries([...names, ...events].map((s) => [s, `var(--${s})`])),
      canvas: { DEFAULT: "oklch(var(--canvas))" },
      whatsapp: "#1fa855",
    },
    ease: { out: "cubic-bezier(0.23, 1, 0.32, 1)" },
  },
  shortcuts: {
    press: "transition-[transform,background-color,color] duration-150 ease-out active:scale-97",
    "text-link":
      "underline decoration-foreground/25 underline-offset-4 transition-colors hover:decoration-foreground outline-none focus-visible:decoration-foreground",
  },
  safelist: [...events.map((s) => `bg-${s}`), ...icons.map((i) => `i-lucide-${i}`)],
  content: { pipeline: { include: [/\.vue($|\?)/, "src/**/*.ts"] } },
});
