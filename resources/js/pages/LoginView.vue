<script setup lang="ts">
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { z } from "zod";

import { t } from "@/i18n/id";
import AuthLayout from "@/layouts/AuthLayout.vue";
import { RequestError } from "@/lib/http";
import { icons } from "@/lib/icons";
import { isDesktop } from "@/lib/platform";
import { resetSession } from "@/lib/session";
import { loginWithPasskey, passkeySupported } from "@/lib/webauthn";
import { useLoginMutation } from "@/queries/auth";
import { usePublicAuthProvidersQuery } from "@/queries/site";

const schema = z.object({
  username: z.string().min(1, t("login.usernameRequired")),
  password: z.string().min(1, t("login.passwordRequired")),
});

const router = useRouter();
const route = useRoute();
const login = useLoginMutation();
const authProviders = usePublicAuthProvidersQuery();
const state = ref({ username: "", password: "" });
const error = ref("");
const canUsePasskey = computed(() => passkeySupported());
const pending = computed(() => login.isPending.value);
const providerItems = computed(() => (isDesktop() ? [] : (authProviders.data.value?.providers ?? [])));
const registrationOpen = computed(() => authProviders.data.value?.public_registration ?? false);
const oauthError = computed(() => {
  const code = route.query.oauth_error;
  return typeof code === "string" ? oauthErrorText(code) : "";
});

function providerLabel(id: string): string {
  if (id === "google") {
    return t("login.providerGoogle");
  }
  if (id === "apple") {
    return t("login.providerApple");
  }
  return t("login.providerOidc");
}

function oauthErrorText(code: string): string {
  switch (code) {
    case "registration_closed":
      return t("login.oauthRegistrationClosed");
    case "account_inactive":
      return t("login.oauthAccountInactive");
    case "provider_unavailable":
      return t("login.oauthProviderUnavailable");
    case "invalid_state":
      return t("login.oauthInvalidState");
    default:
      return t("login.oauthFailed");
  }
}

function startProvider(id: string): void {
  window.location.href = `/api/v1/auth/oauth/${id}`;
}

async function afterLogin(): Promise<void> {
  resetSession();
  await router.push("/");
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
      <UAlert
        v-if="error || oauthError"
        color="error"
        variant="subtle"
        :title="error || oauthError"
        :icon="icons.error" />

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

    <template v-if="providerItems.length > 0">
      <USeparator :label="t('login.or')" class="my-4" />
      <div class="space-y-2">
        <UButton
          v-for="provider in providerItems"
          :key="provider.id"
          color="neutral"
          variant="outline"
          block
          :icon="icons.user"
          :label="providerLabel(provider.id)"
          @click="startProvider(provider.id)" />
      </div>
    </template>

    <template v-if="registrationOpen">
      <USeparator class="my-4" />
      <p class="text-muted text-center text-sm">
        {{ t("login.noAccount") }}
        <UButton to="/register" variant="link" color="primary" :label="t('login.register')" class="px-1" />
      </p>
    </template>
  </AuthLayout>
</template>
