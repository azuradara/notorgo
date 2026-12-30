import { createSharedComposable, useIntervalFn, useNow } from "@vueuse/core";

export const useClock = createSharedComposable(() =>
  useNow({ scheduler: (tick) => useIntervalFn(tick, 1000) }),
);
