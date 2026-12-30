import { ref } from "vue";

export const icon = ref("/favicon.svg");

export function reloadIcon() {
  icon.value = `/favicon.svg?${Date.now()}`;
  document.querySelector('link[type="image/svg+xml"]')?.setAttribute("href", icon.value);
}
