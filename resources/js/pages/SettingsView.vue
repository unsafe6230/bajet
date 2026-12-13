<script setup lang="ts">
import { computed } from "vue";

import ActivitySection from "@/components/settings/ActivitySection.vue";
import AttachmentsSection from "@/components/settings/AttachmentsSection.vue";
import CategoriesSection from "@/components/settings/CategoriesSection.vue";
import DevicesSection from "@/components/settings/DevicesSection.vue";
import MembersSection from "@/components/settings/MembersSection.vue";
import TargetsSection from "@/components/settings/TargetsSection.vue";
import { t } from "@/i18n/id";
import AppLayout from "@/layouts/AppLayout.vue";
import { budgetSummarySchema, monthListSchema } from "@/lib/contracts/budget";
import { accountListSchema, categoryListSchema, transactionListSchema } from "@/lib/contracts/ledger";
import { currentMonth } from "@/lib/dates";
import { requestJson } from "@/lib/http";
import { icons } from "@/lib/icons";
import { preferences, savePreferences, type Theme } from "@/lib/preferences";
import { shortcutDefinitions } from "@/lib/shortcuts";
import { useBudgetsQuery } from "@/queries/budget";

const props = defineProps<{ tab: string }>();

const tabItems = computed(() => [
  { label: t("settings.categories"), icon: icons.budget, to: "/settings/categories" },
  { label: t("settings.targets"), icon: icons.target, to: "/settings/targets" },
  { label: t("settings.members"), icon: icons.user, to: "/settings/members" },
  { label: t("settings.devices"), icon: icons.device, to: "/settings/devices" },
  { label: t("settings.attachments"), icon: icons.import, to: "/settings/attachments" },
  { label: t("settings.activity"), icon: icons.transactions, to: "/settings/activity" },
  { label: t("settings.backup"), icon: icons.backup, to: "/settings/backup" },
  { label: t("settings.preferences"), icon: icons.preferences, to: "/settings/preferences" },
]);

const budgets = useBudgetsQuery();
const budgetId = computed(() => budgets.data.value?.items[0]?.public_id ?? "");

const themeOptions = computed(() => [
  { label: t("settings.themeSystem"), value: "system" },
  { label: t("settings.themeLight"), value: "light" },
  { label: t("settings.themeDark"), value: "dark" },
]);

const shortcuts = computed({
  get: () => preferences.value.shortcuts,
  set: (value: boolean) => savePreferences({ ...preferences.value, shortcuts: value }),
});

const theme = computed({
  get: () => preferences.value.theme,
  set: (value: Theme) => savePreferences({ ...preferences.value, theme: value }),
});

function download(filename: string, content: string, type: string): void {
  const blob = new Blob([content], { type });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  link.click();
  URL.revokeObjectURL(url);
}

async function exportJson(): Promise<void> {
  if (!budgetId.value) {
    return;
  }
  const id = budgetId.value;
  const [budget, accounts, categories, transactions, months] = await Promise.all([
    requestJson(`/api/v1/budgets/${id}`, budgetSummarySchema),
    requestJson(`/api/v1/budgets/${id}/accounts?per_page=200`, accountListSchema),
    requestJson(`/api/v1/budgets/${id}/categories?per_page=200`, categoryListSchema),
    requestJson(`/api/v1/budgets/${id}/transactions?per_page=200`, transactionListSchema),
    requestJson(`/api/v1/budgets/${id}/months`, monthListSchema),
  ]);
  download(
    `bajet-${currentMonth()}.json`,
    JSON.stringify({ budget, accounts, categories, transactions, months }, null, 2),
    "application/json",
  );
}

async function exportCsv(): Promise<void> {
  if (!budgetId.value) {
    return;
  }
  const transactions = await requestJson(
    `/api/v1/budgets/${budgetId.value}/transactions?per_page=200`,
    transactionListSchema,
  );
  const header = "tanggal,rekening,pos,penerima,nominal,status,catatan";
  const rows = transactions.items.map((entry) =>
    [
      entry.occurred_on,
      entry.account_public_id,
      entry.category_public_id ?? "",
      entry.payee_public_id ?? "",
      entry.amount,
      entry.state,
      entry.memo,
    ]
      .map((value) => `"${String(value).replace(/"/g, '""')}"`)
      .join(","),
  );
  download("bajet-transaksi.csv", [header, ...rows].join("\n"), "text/csv");
}
</script>

<template>
  <AppLayout :title="t('settings.title')">
    <div class="grid gap-4 p-4 lg:grid-cols-[16rem_minmax(0,1fr)]">
      <UNavigationMenu :items="tabItems" orientation="vertical" class="w-full" />

      <div class="min-w-0">
        <CategoriesSection v-if="props.tab === 'categories'" />
        <TargetsSection v-else-if="props.tab === 'targets'" />
        <MembersSection v-else-if="props.tab === 'members'" />
        <DevicesSection v-else-if="props.tab === 'devices'" />
        <AttachmentsSection v-else-if="props.tab === 'attachments'" />
        <ActivitySection v-else-if="props.tab === 'activity'" />

        <UCard v-else-if="props.tab === 'backup'">
          <template #header>
            <h2 class="text-highlighted text-sm font-semibold">{{ t("settings.backup") }}</h2>
          </template>
          <p class="text-muted text-sm">{{ t("settings.backupHelp") }}</p>
          <p class="text-muted mt-1 text-xs">{{ t("settings.backupNote") }}</p>
          <div class="mt-4 flex flex-wrap gap-2">
            <UButton
              color="neutral"
              variant="outline"
              :icon="icons.copy"
              :label="t('settings.exportJson')"
              @click="exportJson" />
            <UButton
              color="neutral"
              variant="outline"
              :icon="icons.import"
              :label="t('settings.exportCsv')"
              @click="exportCsv" />
          </div>
        </UCard>

        <UCard v-else>
          <template #header>
            <h2 class="text-highlighted text-sm font-semibold">{{ t("settings.preferences") }}</h2>
          </template>
          <div class="space-y-6">
            <USwitch v-model="shortcuts" :label="t('settings.shortcuts')" :icon="icons.keyboard" />
            <UFormField :label="t('settings.theme')">
              <USelectMenu v-model="theme" :items="themeOptions" label-key="label" value-key="value" class="w-56" />
            </UFormField>
            <div>
              <h3 class="text-muted mb-2 text-xs font-medium">{{ t("settings.shortcuts") }}</h3>
              <ul class="space-y-2">
                <li
                  v-for="entry in shortcutDefinitions"
                  :key="entry.id"
                  class="flex items-center justify-between gap-3 text-sm">
                  <span class="text-default">{{ t(entry.labelKey) }}</span>
                  <UKbd :value="entry.key" />
                </li>
              </ul>
            </div>
          </div>
        </UCard>
      </div>
    </div>
  </AppLayout>
</template>
