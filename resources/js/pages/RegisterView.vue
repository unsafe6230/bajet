<script setup lang="ts">
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { z } from "zod";

import { t } from "@/i18n/id";
import AuthLayout from "@/layouts/AuthLayout.vue";
import { RequestError } from "@/lib/http";
import { icons } from "@/lib/icons";
import { resetSession } from "@/lib/session";
import { useRegisterMutation } from "@/queries/auth";

const schema = z.object({
  username: z.string().min(1, t("register.usernameRequired")),
  display_name: z.string().min(1, t("register.displayNameRequired")),
  password: z.string().min(1, t("register.passwordRequired")),
});

const router = useRouter();
const register = useRegisterMutation();
const state = ref({ username: "", display_name: "", password: "" });
const error = ref("");
const pending = computed(() => register.isPending.value);

function reason(cause: unknown, fallback: string): string {
  return cause instanceof RequestError ? (cause.problem?.message ?? cause.message) : fallback;
}

async function submit(): Promise<void> {
  error.value = "";
  try {
    await register.mutateAsync(state.value);
    resetSession();
    await router.push("/");
  } catch (cause) {
    error.value = reason(cause, t("register.failed"));
  }
}
</script>

<template>
  <AuthLayout :title="t('register.title')" :subtitle="t('register.subtitle')">
    <UForm :schema="schema" :state="state" class="space-y-4" @submit="submit">
      <UAlert v-if="error" color="error" variant="subtle" :title="error" :icon="icons.error" />

      <UFormField :label="t('login.username')" name="username" required>
        <UInput v-model="state.username" autocomplete="username" class="w-full" />
      </UFormField>

      <UFormField :label="t('register.displayName')" name="display_name" required>
        <UInput v-model="state.display_name" autocomplete="name" class="w-full" />
      </UFormField>

      <UFormField :label="t('login.password')" name="password" required>
        <UInput v-model="state.password" type="password" autocomplete="new-password" class="w-full" />
      </UFormField>

      <UButton type="submit" block :loading="pending" :label="pending ? t('register.pending') : t('register.submit')" />
    </UForm>

    <USeparator class="my-4" />
    <p class="text-muted text-center text-sm">
      {{ t("register.haveAccount") }}
      <UButton to="/login" variant="link" color="primary" :label="t('register.login')" class="px-1" />
    </p>
  </AuthLayout>
</template>
