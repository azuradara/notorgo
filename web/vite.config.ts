import { fileURLToPath } from "node:url";
import vue from "@vitejs/plugin-vue";
import unocss from "unocss/vite";
import { defineConfig } from "vite-plus";

const ignorePatterns = ["src/components/ui/**"];

export default defineConfig({
  plugins: [vue(), unocss()],
  resolve: { alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) } },
  build: {
    cssTarget: ["chrome121", "edge121", "firefox121", "safari17"],
    rolldownOptions: { external: [/^shiki\/(langs|wasm|engine)/] },
  },
  server: {
    proxy: {
      "/v1": "http://localhost:8080",
      "/favicon.svg": "http://localhost:8080",
      "/openapi.json": "http://localhost:8080",
    },
  },
  fmt: { ignorePatterns },
  lint: {
    ignorePatterns,
    jsPlugins: [{ name: "vite-plus", specifier: "vite-plus/oxlint-plugin" }],
    rules: {
      "vite-plus/prefer-vite-plus-imports": "error",
      "unicorn/filename-case": ["error", { case: "kebabCase" }],
    },
    options: { typeAware: true, typeCheck: true },
  },
});
