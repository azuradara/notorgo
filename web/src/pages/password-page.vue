<script setup lang="ts">
import { useMutation } from "@tanstack/vue-query";
import { ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import FormField from "@/components/form-field.vue";
import AuthForm from "@/components/layout/auth-form.vue";
import { useSession } from "@/composables/use-session";
import type { Visitor } from "@/lib/api";
import { api } from "@/lib/api";

const { user } = useSession();
const route = useRoute();
const router = useRouter();
const password = ref("");

const { mutate, isPending, error } = useMutation({
  mutationFn: () =>
    api<Visitor>("POST", "/password-links/redeem", {
      token: route.hash.slice(1),
      password: password.value,
    }),
  onSuccess: (visitor) => {
    user.value = visitor;
    return router.replace("/");
  },
});
</script>

<template>
  <AuthForm
    title="Set your password"
    action="Set password"
    :pending="isPending"
    :error="error?.message"
    @submit="mutate()"
  >
    <FormField
      v-model="password"
      label="New password"
      type="password"
      autocomplete="new-password"
      hint="At least 12 characters"
      minlength="12"
      maxlength="128"
      required
      autofocus
    />
    <template #footer>
      <RouterLink
        to="/forgot-password"
        class="text-sm text-muted-foreground hover:text-foreground underline underline-offset-4 justify-self-start"
      >
        Get a new link
      </RouterLink>
    </template>
  </AuthForm>
</template>
