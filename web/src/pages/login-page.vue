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
const email = ref("");
const password = ref("");

const { mutate, isPending, error } = useMutation({
  mutationFn: () =>
    api<Visitor>("POST", "/session", { email: email.value, password: password.value }),
  onSuccess: (visitor) => {
    user.value = visitor;
    const next = String(route.query.next ?? "");
    return router.push(next.startsWith("/") ? next : "/");
  },
});
</script>

<template>
  <AuthForm
    title="Log in"
    action="Log in"
    :pending="isPending"
    :error="error?.message"
    @submit="mutate()"
  >
    <FormField
      v-model="email"
      label="Email"
      type="email"
      autocomplete="username"
      required
      autofocus
    />
    <FormField
      v-model="password"
      label="Password"
      type="password"
      autocomplete="current-password"
      required
    />
    <template #footer>
      <RouterLink
        to="/forgot-password"
        class="text-sm text-muted-foreground hover:text-foreground underline underline-offset-4 justify-self-start"
      >
        Forgot password
      </RouterLink>
    </template>
  </AuthForm>
</template>
