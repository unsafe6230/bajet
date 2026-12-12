<script setup lang="ts">
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { z } from "zod";

import { t } from "@/i18n/id";
import AuthLayout from "@/layouts/AuthLayout.vue";
import { RequestError } from "@/lib/http";
import { icons } from "@/lib/icons";
import { useSetupMutation } from "@/queries/auth";
import { currentMonth } from "@/router";

const schema = z.object({
  username: z.string().min(1, t("login.usernameRequired")),
  display_name: z.string().min(1, t("setup.displayNameRequired")),
  password: z.string().min(12, t("setup.passwordHint")),
  budget_name: z.string().min(1, t("setup.budgetNameRequired")),
});

const router = useRouter();
const setup = useSetupMutation();
const state = ref({ username: "", display_name: "", password: "", budget_name: "Rumah" });
const error = ref("");
const pending = computed(() => setup.isPending.value);

async function submit(): Promise<void> {
  error.value = "";
  try {
    await setup.mutateAsync(state.value);
    await router.push(`/budget/${currentMonth()}`);
  } catch (cause) {
    error.value = cause instanceof RequestError ? (cause.problem?.message ?? cause.message) : t("setup.failed");
  }
}
</script>

<template>
  <AuthLayout :title="t('setup.title')" :subtitle="t('setup.subtitle')">
    <UForm :schema="schema" :state="state" class="space-y-4" @submit="submit">
      <UAlert v-if="error" color="error" variant="subtle" :title="error" :icon="icons.error" />

      <UFormField :label="t('login.username')" name="username" required>
        <UInput v-model="state.username" autocomplete="username" class="w-full" />
      </UFormField>

      <UFormField :label="t('setup.displayName')" name="display_name" required>
        <UInput v-model="state.display_name" class="w-full" />
      </UFormField>

      <UFormField :label="t('login.password')" name="password" :hint="t('setup.passwordHint')" required>
        <UInput v-model="state.password" type="password" autocomplete="new-password" class="w-full" />
      </UFormField>

      <UFormField :label="t('setup.budgetName')" name="budget_name" required>
        <UInput v-model="state.budget_name" class="w-full" />
      </UFormField>

      <UButton type="submit" block :loading="pending" :label="pending ? t('setup.pending') : t('setup.submit')" />
    </UForm>
  </AuthLayout>
</template>
