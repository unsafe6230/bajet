<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed } from "vue";

import { t } from "@/i18n/id";
import PostLoginLayout from "@/layouts/PostLoginLayout.vue";
import { useActiveBudgetId } from "@/lib/activeBudget";
import { healthSchema } from "@/lib/contracts/health";
import { requestJson } from "@/lib/http";
import { icons } from "@/lib/icons";
import { useBudgetsQuery } from "@/queries/budget";

const budgets = useBudgetsQuery();
const activeBudget = useActiveBudgetId(budgets);
const settingsBase = computed(() =>
  activeBudget.value === "" ? "/budgets" : `/budgets/${activeBudget.value}/settings`,
);
const health = useQuery({ queryKey: ["health"], queryFn: () => requestJson("/health", healthSchema) });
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

    <div class="mt-5 grid gap-3 sm:grid-cols-2">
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
  </PostLoginLayout>
</template>
