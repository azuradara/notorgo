<script setup lang="ts">
import { useMutation } from "@tanstack/vue-query";
import { ref } from "vue";
import FormField from "@/components/form-field.vue";
import AuthForm from "@/components/layout/auth-form.vue";
import { api } from "@/lib/api";

const email = ref("");
const { mutate, isPending, isSuccess, error } = useMutation({
  mutationFn: () => api("POST", "/password-links", { email: email.value }),
});
</script>

<template>
  <AuthForm
    title="Reset your password"
    action="Send link"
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
    <p v-if="isSuccess" role="status" class="text-sm">
      If this address has an account, you will get an email with a link that works for one hour.
    </p>
    <template #footer>
      <RouterLink
        to="/login"
        class="text-sm text-muted-foreground hover:text-foreground underline underline-offset-4 justify-self-start"
      >
        Log in
      </RouterLink>
    </template>
  </AuthForm>
</template>
