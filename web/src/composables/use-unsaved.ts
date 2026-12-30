import { useEventListener } from "@vueuse/core";
import { onBeforeRouteLeave, onBeforeRouteUpdate } from "vue-router";

export function useUnsaved(changed: () => boolean, kept = false) {
  const leave = () => !changed() || window.confirm("Leave without saving your changes?");
  onBeforeRouteLeave(leave);
  onBeforeRouteUpdate(() => kept || leave());
  useEventListener(window, "beforeunload", (e) => changed() && e.preventDefault());
}
