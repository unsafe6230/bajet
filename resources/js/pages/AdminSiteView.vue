<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed, reactive, ref, watch } from "vue";

import { t } from "@/i18n/id";
import PostLoginLayout from "@/layouts/PostLoginLayout.vue";
import { useActiveBudgetId } from "@/lib/activeBudget";
import { healthSchema } from "@/lib/contracts/health";
import type { ProviderID, SiteSettingsUpdate } from "@/lib/contracts/site";
import { RequestError, requestJson } from "@/lib/http";
import { icons } from "@/lib/icons";
import { useBudgetsQuery } from "@/queries/budget";
import { useAdminSiteSettingsQuery, useUpdateSiteSettingsMutation } from "@/queries/site";

interface ProviderForm {
  enabled: boolean;
  client_id: string;
  client_secret: string;
  issuer_url: string;
  scopes: string;
  team_id: string;
  key_id: string;
  private_key: string;
  has_client_secret: boolean;
  has_private_key: boolean;
  redirect_url: string;
}

function blankProvider(): ProviderForm {
  return {
    enabled: false,
    client_id: "",
    client_secret: "",
    issuer_url: "",
    scopes: "",
    team_id: "",
    key_id: "",
    private_key: "",
    has_client_secret: false,
    has_private_key: false,
    redirect_url: "",
  };
}

const budgets = useBudgetsQuery();
const activeBudget = useActiveBudgetId(budgets);
const settingsBase = computed(() => (activeBudget.value === "" ? "/" : `/${activeBudget.value}/settings`));
const health = useQuery({ queryKey: ["health"], queryFn: () => requestJson("/health", healthSchema) });
const settings = useAdminSiteSettingsQuery();
const update = useUpdateSiteSettingsMutation();
const pending = computed(() => update.isPending.value);
const saved = ref(false);
const saveError = ref("");

const form = reactive({
  public_registration: false,
  providers: { oidc: blankProvider(), google: blankProvider(), apple: blankProvider() } satisfies Record<
    ProviderID,
    ProviderForm
  >,
});

const providerCards = computed(() => [
  { id: "oidc" as const, title: t("admin.siteProviderOidc"), icon: icons.lock },
  { id: "google" as const, title: t("admin.siteProviderGoogle"), icon: icons.user },
  { id: "apple" as const, title: t("admin.siteProviderApple"), icon: icons.user },
]);

watch(
  () => settings.data.value,
  (data) => {
    if (!data) {
      return;
    }
    form.public_registration = data.public_registration;
    for (const id of ["oidc", "google", "apple"] as const) {
      const source = data.providers[id];
      form.providers[id] = {
        enabled: source.enabled,
        client_id: source.client_id,
        client_secret: "",
        issuer_url: source.issuer_url ?? "",
        scopes: source.scopes,
        team_id: source.team_id ?? "",
        key_id: source.key_id ?? "",
        private_key: "",
        has_client_secret: source.has_client_secret,
        has_private_key: source.has_private_key,
        redirect_url: source.redirect_url,
      };
    }
  },
  { immediate: true },
);

function updatePayload(): SiteSettingsUpdate {
  const providers: SiteSettingsUpdate["providers"] = {
    oidc: {
      enabled: form.providers.oidc.enabled,
      client_id: form.providers.oidc.client_id,
      client_secret: form.providers.oidc.client_secret || undefined,
      issuer_url: form.providers.oidc.issuer_url,
      scopes: form.providers.oidc.scopes,
    },
    google: {
      enabled: form.providers.google.enabled,
      client_id: form.providers.google.client_id,
      client_secret: form.providers.google.client_secret || undefined,
      scopes: form.providers.google.scopes,
    },
    apple: {
      enabled: form.providers.apple.enabled,
      client_id: form.providers.apple.client_id,
      team_id: form.providers.apple.team_id,
      key_id: form.providers.apple.key_id,
      private_key: form.providers.apple.private_key || undefined,
      scopes: form.providers.apple.scopes,
    },
  };
  return { public_registration: form.public_registration, providers };
}

function errorMessage(cause: unknown): string {
  return cause instanceof RequestError ? (cause.problem?.message ?? cause.message) : t("admin.siteSaveFailed");
}

async function save(): Promise<void> {
  saved.value = false;
  saveError.value = "";
  try {
    await update.mutateAsync(updatePayload());
    saved.value = true;
  } catch (cause) {
    saveError.value = errorMessage(cause);
  }
}
</script>

<template>
  <PostLoginLayout>
    <header class="flex min-w-0 items-start gap-2">
      <UButton to="/admin" :icon="icons.previous" color="neutral" variant="ghost" :aria-label="t('admin.back')" />
      <div class="min-w-0">
        <h1 class="text-highlighted text-xl font-semibold">{{ t("admin.siteTitle") }}</h1>
        <p class="text-muted mt-1 text-sm">{{ t("admin.siteSubtitle") }}</p>
      </div>
    </header>

    <UAlert v-if="saveError" class="mt-4" color="error" variant="subtle" :title="saveError" :icon="icons.error" />
    <UAlert
      v-else-if="saved"
      class="mt-4"
      color="success"
      variant="subtle"
      :title="t('admin.siteSaved')"
      :icon="icons.check" />

    <div class="mt-5 space-y-4">
      <UCard>
        <template #header>
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h2 class="text-highlighted text-sm font-semibold">{{ t("admin.siteRegistrationTitle") }}</h2>
            <UBadge color="neutral" variant="subtle" :label="t('admin.siteOAuthTitle')" />
          </div>
        </template>
        <div class="space-y-4">
          <UFormField :label="t('admin.sitePublicRegistration')" :hint="t('admin.sitePublicRegistrationHint')">
            <USwitch v-model="form.public_registration" />
          </UFormField>

          <USeparator />

          <div class="grid gap-4 lg:grid-cols-3">
            <UCard v-for="provider in providerCards" :key="provider.id" variant="subtle">
              <template #header>
                <div class="flex items-center justify-between gap-2">
                  <span class="text-highlighted flex items-center gap-2 text-sm font-semibold">
                    <UIcon :name="provider.icon" class="text-primary size-4" />
                    {{ provider.title }}
                  </span>
                  <USwitch v-model="form.providers[provider.id].enabled" :aria-label="provider.title" />
                </div>
              </template>

              <div class="space-y-3">
                <UFormField :label="t('admin.siteClientId')">
                  <UInput v-model="form.providers[provider.id].client_id" class="w-full" />
                </UFormField>

                <UFormField v-if="provider.id === 'oidc'" :label="t('admin.siteIssuerUrl')">
                  <UInput v-model="form.providers[provider.id].issuer_url" class="w-full" />
                </UFormField>

                <template v-if="provider.id !== 'apple'">
                  <UFormField :label="t('admin.siteClientSecret')">
                    <UInput
                      v-model="form.providers[provider.id].client_secret"
                      type="password"
                      class="w-full"
                      :placeholder="form.providers[provider.id].has_client_secret ? t('admin.siteSecretStored') : ''" />
                  </UFormField>
                </template>

                <template v-if="provider.id === 'apple'">
                  <UFormField :label="t('admin.siteTeamId')">
                    <UInput v-model="form.providers.apple.team_id" class="w-full" />
                  </UFormField>
                  <UFormField :label="t('admin.siteKeyId')">
                    <UInput v-model="form.providers.apple.key_id" class="w-full" />
                  </UFormField>
                  <UFormField :label="t('admin.sitePrivateKey')">
                    <UTextarea
                      v-model="form.providers.apple.private_key"
                      :rows="4"
                      class="w-full"
                      :placeholder="form.providers.apple.has_private_key ? t('admin.siteSecretStored') : ''" />
                  </UFormField>
                </template>

                <UFormField :label="t('admin.siteScopes')">
                  <UInput v-model="form.providers[provider.id].scopes" class="w-full" />
                </UFormField>

                <UFormField :label="t('admin.siteRedirectUrl')">
                  <UInput
                    :model-value="form.providers[provider.id].redirect_url"
                    readonly
                    class="w-full font-mono text-xs" />
                </UFormField>
              </div>
            </UCard>
          </div>
        </div>
        <template #footer>
          <div class="flex justify-end">
            <UButton
              :icon="icons.save"
              :loading="pending"
              :label="pending ? t('admin.siteSaving') : t('admin.siteSave')"
              @click="save" />
          </div>
        </template>
      </UCard>

      <div class="grid gap-3 sm:grid-cols-2">
        <UCard>
          <template #header>
            <h2 class="text-highlighted text-sm font-semibold">{{ t("admin.siteInfoTitle") }}</h2>
          </template>
          <dl class="space-y-3 text-sm">
            <div class="flex items-center justify-between gap-3">
              <dt class="text-muted">{{ t("admin.siteAppName") }}</dt>
              <dd class="text-highlighted font-medium">{{ t("app.name") }}</dd>
            </div>
            <div class="flex items-center justify-between gap-3">
              <dt class="text-muted">{{ t("admin.siteVersion") }}</dt>
              <dd class="text-highlighted font-medium">{{ health.data.value?.version ?? t("common.emptyValue") }}</dd>
            </div>
            <div class="flex items-center justify-between gap-3">
              <dt class="text-muted">{{ t("admin.siteDatabase") }}</dt>
              <dd class="text-highlighted font-medium">SQLite</dd>
            </div>
          </dl>
        </UCard>

        <UCard>
          <template #header>
            <h2 class="text-highlighted text-sm font-semibold">{{ t("admin.siteLinksTitle") }}</h2>
          </template>
          <div class="flex flex-col gap-2">
            <UButton
              :to="`${settingsBase}/preferences`"
              color="neutral"
              variant="outline"
              block
              :icon="icons.preferences"
              :label="t('settings.preferences')"
              class="justify-start" />
            <UButton
              :to="`${settingsBase}/devices`"
              color="neutral"
              variant="outline"
              block
              :icon="icons.device"
              :label="t('settings.devices')"
              class="justify-start" />
            <UButton
              :to="`${settingsBase}/backup`"
              color="neutral"
              variant="outline"
              block
              :icon="icons.backup"
              :label="t('settings.backup')"
              class="justify-start" />
          </div>
        </UCard>
      </div>
    </div>
  </PostLoginLayout>
</template>
