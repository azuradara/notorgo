import { useMutation, useQueryClient } from "@tanstack/vue-query";
import { toast } from "vue-sonner";

export function useAction<Input = void, Result = unknown>(
  run: (input: Input) => Promise<Result>,
  done?: (result: Result, input: Input) => void,
) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: run,
    onSuccess: async (result, input) => {
      done?.(result, input);
      await client.invalidateQueries();
    },
    onError: (e) => toast.error(e.message),
  });
}
