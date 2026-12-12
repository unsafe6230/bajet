<script setup lang="ts">
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { z } from "zod";

import { t } from "@/i18n/id";
import AuthLayout from "@/layouts/AuthLayout.vue";
import { RequestError } from "@/lib/http";
import { icons } from "@/lib/icons";
import { resetSession } from "@/lib/session";
import { loginWithPasskey, passkeySupported } from "@/lib/webauthn";
import { useLoginMutation } from "@/queries/auth";
import { currentMonth } from "@/router";

const schema = z.object({
  username: z.string().min(1, t("login.usernameRequired")),
  password: z.string().min(1, t("login.passwordRequired")),
});

const router = useRouter();
const login = useLoginMutation();
const state = ref({ username: "", password: "" });
const error = ref("");
const canUsePasskey = computed(() => passkeySupported());
const pending = computed(() => login.isPending.value);

async function afterLogin(): Promise<void> {
  resetSession();
  await router.push(`/budget/${currentMonth()}`);
}

function reason(cause: unknown, fallback: string): string {
  return cause instanceof RequestError ? (cause.problem?.message ?? cause.message) : fallback;
}

async function submit(): Promise<void> {
  error.value = "";
  try {
    await login.mutateAsync({ username: state.value.username, password: state.value.password });
    await afterLogin();
  } catch (cause) {
    error.value = reason(cause, t("login.failed"));
  }
}

async function withPasskey(): Promise<void> {
  error.value = "";
  try {
    await loginWithPasskey();
    await afterLogin();
  } catch (cause) {
    error.value = reason(cause, t("login.passkeyFailed"));
  }
}
</script>

<template>
  <AuthLayout :title="t('login.title')" :subtitle="t('login.subtitle')">
    <UForm :schema="schema" :state="state" class="space-y-4" @submit="submit">
      <UAlert v-if="error" color="error" variant="subtle" :title="error" :icon="icons.error" />

      <UFormField :label="t('login.username')" name="username" required>
        <UInput v-model="state.username" autocomplete="username" class="w-full" />
      </UFormField>

      <UFormField :label="t('login.password')" name="password" required>
        <UInput v-model="state.password" type="password" autocomplete="current-password" class="w-full" />
      </UFormField>

      <UButton type="submit" block :loading="pending" :label="pending ? t('login.pending') : t('login.submit')" />
    </UForm>

    <template v-if="canUsePasskey">
      <USeparator class="my-4" />
      <UButton
        color="neutral"
        variant="outline"
        block
        :icon="icons.passkey"
        :label="t('login.passkey')"
        @click="withPasskey" />
    </template>
  </AuthLayout>
</template>
