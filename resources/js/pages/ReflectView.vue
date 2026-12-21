<script setup lang="ts">
import type { ChartData } from "@nuxt/ui";
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";

import UndoButtons from "@/components/undo/UndoButtons.vue";
import { t } from "@/i18n/id";
import AppLayout from "@/layouts/AppLayout.vue";
import { useBudgetSummary } from "@/lib/activeBudget";
import { useRouteBudgetId } from "@/lib/budgetRoute";
import { currentMonth, isValidMonth, monthLabel, monthName, shiftMonth } from "@/lib/dates";
import { icons } from "@/lib/icons";
import { formatMinor, formatMinorShort, minorFromWire } from "@/lib/money";
import { sortBreakdown, spendingByCategory, spendingByGroup, totalSpending as calculateSpending } from "@/lib/reflect";
import { useBudgetsQuery, useMonthQuery, useReflectTrendQuery } from "@/queries/budget";

type BreakdownMode = "groups" | "categories";

const palette = [
  "var(--ui-chart-1)",
  "var(--ui-chart-2)",
  "var(--ui-chart-3)",
  "var(--ui-chart-4)",
  "var(--ui-chart-5)",
  "var(--ui-chart-6)",
];

const route = useRoute();
const router = useRouter();
const budgets = useBudgetsQuery();
const budgetId = useRouteBudgetId();
const activeBudget = useBudgetSummary(budgets, budgetId);
const firstMonth = computed(() => activeBudget.value?.first_month ?? "");

const requestedMonth = computed(() => {
  const value = typeof route.query.month === "string" ? route.query.month : "";
  return isValidMonth(value) ? value : "";
});

const month = computed(() => requestedMonth.value || currentMonth());

const view = useMonthQuery(budgetId, month);
const mode = ref<BreakdownMode>("groups");

const modeItems = computed(() => [
  { label: t("reflect.groups"), value: "groups" },
  { label: t("reflect.categories"), value: "categories" },
]);

const modeLabel = computed(() => (mode.value === "groups" ? t("reflect.listGroups") : t("reflect.listCategories")));

function goMonth(delta: number): void {
  void router.replace({ query: { ...route.query, month: shiftMonth(month.value, delta) } });
}

function goToMonth(value: string): void {
  void router.replace({ query: { ...route.query, month: value } });
}

const monthMenuItems = computed(() => {
  const [yearPart, monthPart] = month.value.split("-");
  const year = Number(yearPart);
  const months = Array.from({ length: 12 }, (_, index) => {
    const value = `${yearPart}-${String(index + 1).padStart(2, "0")}`;
    return {
      label: monthName(value),
      icon: value === month.value ? icons.check : undefined,
      onSelect: () => goToMonth(value),
    };
  });
  return [
    months,
    [
      { label: String(year - 1), icon: icons.previous, onSelect: () => goToMonth(`${year - 1}-${monthPart}`) },
      { label: String(year + 1), icon: icons.next, onSelect: () => goToMonth(`${year + 1}-${monthPart}`) },
    ],
    [{ label: t("budget.monthThis"), icon: icons.calendar, onSelect: () => goToMonth(currentMonth()) }],
  ];
});

const groupBreakdown = computed(() => spendingByGroup(view.data.value));
const categoryBreakdown = computed(() => spendingByCategory(view.data.value));
const totalSpending = computed(() => calculateSpending(view.data.value));
const income = computed(() => minorFromWire(view.data.value?.income_minor ?? "0.00"));
const netCashFlow = computed(() => income.value - totalSpending.value);
const savingsRate = computed(() => (income.value > 0 ? Math.round((netCashFlow.value / income.value) * 100) : null));

const trendMonths = computed(() => Array.from({ length: 12 }, (_, index) => shiftMonth(month.value, index - 11)));
const fetchableMonths = computed(() =>
  trendMonths.value.filter((value) => firstMonth.value === "" || value >= firstMonth.value),
);
const trend = useReflectTrendQuery(budgetId, fetchableMonths);
const averageSpending = computed(() => {
  const points = trend.data.value ?? [];
  return points.length > 0 ? Math.round(points.reduce((sum, point) => sum + point.spending, 0) / points.length) : 0;
});

function shortMonth(value: string): string {
  const [year] = value.split("-");
  return `${monthName(value).slice(0, 3)} ${year?.slice(2) ?? ""}`.trim();
}

const cashFlowData = computed<ChartData[]>(() => {
  const points = new Map((trend.data.value ?? []).map((point) => [point.month, point]));
  return trendMonths.value.map((value) => ({
    month: shortMonth(value),
    income: points.get(value)?.income ?? 0,
    spending: points.get(value)?.spending ?? 0,
  }));
});
const cashFlowCategories = computed(() => [
  { key: "income", label: t("reflect.income"), color: "var(--ui-chart-1)" },
  { key: "spending", label: t("reflect.spending"), color: "var(--ui-chart-5)" },
]);

const stats = computed(() => [
  { key: "income", label: t("reflect.income"), value: formatMinor(income.value), tone: "text-highlighted" },
  { key: "spending", label: t("reflect.spending"), value: formatMinor(totalSpending.value), tone: "text-highlighted" },
  {
    key: "net",
    label: t("reflect.netCashFlow"),
    value: formatMinor(netCashFlow.value),
    tone: netCashFlow.value < 0 ? "text-error" : "text-success",
  },
  {
    key: "savings",
    label: t("reflect.savingsRate"),
    value: savingsRate.value === null ? t("common.emptyValue") : t("reflect.percent", { percent: savingsRate.value }),
    tone: (savingsRate.value ?? 0) < 0 ? "text-error" : "text-highlighted",
  },
]);

function sliceColor(index: number): string {
  const base = palette[index % palette.length] ?? palette[0] ?? "";
  const round = Math.floor(index / palette.length);
  return round > 0 ? `color-mix(in oklab, ${base} ${Math.round(100 * 0.65 ** round)}%, var(--ui-bg))` : base;
}

const rows = computed(() => {
  const source = mode.value === "groups" ? groupBreakdown.value : categoryBreakdown.value;
  return sortBreakdown(source).map((item, index) => ({
    ...item,
    color: sliceColor(index),
    percent: totalSpending.value > 0 ? Math.round((item.amount / totalSpending.value) * 100) : 0,
  }));
});

const chartData = computed<ChartData[]>(() => rows.value.map((row) => ({ name: row.name, value: row.amount })));
const chartCategories = computed(() => [{ key: "value", label: t("reflect.spendingShort") }]);

function formatChartValue(value: number): string {
  return formatMinor(Math.round(value));
}

function formatShortChartValue(value: number): string {
  return formatMinorShort(Math.round(value), {
    thousand: t("money.shortThousand"),
    million: t("money.shortMillion"),
    billion: t("money.shortBillion"),
    trillion: t("money.shortTrillion"),
  });
}

function cashFlowSeriesLabel(category: string): string {
  return category === "income" ? t("reflect.income") : t("reflect.spending");
}

function cashFlowSeriesColor(category: string): string {
  return category === "income" ? "var(--ui-chart-1)" : "var(--ui-chart-5)";
}
</script>

<template>
  <AppLayout :title="t('reflect.title')" hide-navbar>
    <template #toolbar>
      <header class="bajet-page-header px-4 py-3 sm:px-5">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h1 class="text-highlighted text-xl font-semibold">{{ t("reflect.title") }}</h1>
          </div>
          <div class="flex items-center gap-2">
            <UndoButtons class="hidden lg:flex" />
            <UFieldGroup>
              <UButton
                :icon="icons.previous"
                color="neutral"
                variant="outline"
                :aria-label="t('budget.monthPrev')"
                @click="goMonth(-1)" />
              <UDropdownMenu :items="monthMenuItems" :content="{ align: 'start' }">
                <UButton
                  color="neutral"
                  variant="ghost"
                  :label="monthLabel(month)"
                  :trailing-icon="icons.chevronDown"
                  :aria-label="t('budget.pickMonth')" />
              </UDropdownMenu>
              <UButton
                :icon="icons.next"
                color="neutral"
                variant="outline"
                :aria-label="t('budget.monthNext')"
                @click="goMonth(1)" />
            </UFieldGroup>
          </div>
        </div>
      </header>
    </template>

    <div class="space-y-3 py-3">
      <div class="grid grid-cols-2 gap-3 px-4 sm:px-5 xl:grid-cols-4">
        <UCard v-for="stat in stats" :key="stat.key">
          <p class="text-muted text-xs font-medium">{{ stat.label }}</p>
          <p class="mt-1 text-xl font-semibold tabular-nums" :class="stat.tone">{{ stat.value }}</p>
        </UCard>
      </div>

      <div class="grid gap-3 px-4 sm:px-5 lg:grid-cols-[minmax(0,1fr)_360px]">
        <UCard>
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div>
              <p class="text-muted text-xs font-medium">{{ t("reflect.totalSpending") }}</p>
              <p class="text-highlighted mt-1 text-2xl font-semibold tabular-nums">
                {{ formatMinor(totalSpending) }}
              </p>
            </div>
            <UTabs v-model="mode" :items="modeItems" :content="false" size="sm" :aria-label="t('reflect.modeAria')" />
          </div>

          <UChart
            v-if="rows.length > 0"
            type="donut"
            :data="chartData"
            index="name"
            :categories="chartCategories"
            :colors="palette"
            :height="340"
            :thickness="36"
            :legend="false"
            :format="formatChartValue"
            :aria-label="t('reflect.chartAria')"
            class="mt-4">
            <template #center>
              <span class="text-muted text-xs font-medium">{{ t("reflect.totalSpending") }}</span>
              <span class="text-highlighted text-lg font-semibold tabular-nums">
                {{ formatMinor(totalSpending) }}
              </span>
            </template>
          </UChart>
          <UEmpty
            v-else-if="!view.isPending.value"
            :title="t('reflect.empty')"
            :description="t('reflect.emptyHint')"
            :icon="icons.reflect"
            variant="naked" />
        </UCard>

        <UCard class="flex h-[456px] flex-col" :ui="{ body: 'flex min-h-0 flex-1 flex-col p-4 sm:p-6' }">
          <div class="flex shrink-0 items-center justify-between gap-2">
            <p class="text-muted text-xs font-semibold uppercase">{{ modeLabel }}</p>
            <p class="text-muted text-xs font-semibold uppercase">{{ t("reflect.totalSpending") }}</p>
          </div>

          <ul v-if="rows.length > 0" class="mt-4 min-h-0 flex-1 space-y-4 overflow-y-auto pr-1">
            <li v-for="row in rows" :key="row.id" class="space-y-1.5">
              <div class="flex items-baseline justify-between gap-3">
                <span class="text-default min-w-0 truncate text-sm font-medium">{{ row.name }}</span>
                <span class="text-highlighted shrink-0 text-sm tabular-nums">{{ formatMinor(row.amount) }}</span>
              </div>
              <div class="flex items-center gap-2">
                <div class="bg-elevated h-2 min-w-0 flex-1 overflow-hidden rounded-full">
                  <div class="h-full rounded-full" :style="{ width: `${row.percent}%`, backgroundColor: row.color }" />
                </div>
                <span class="text-muted w-9 shrink-0 text-right text-xs tabular-nums">
                  {{ t("reflect.percent", { percent: row.percent }) }}
                </span>
              </div>
            </li>
          </ul>
          <UEmpty v-else :title="t('reflect.empty')" :icon="icons.empty" size="sm" variant="naked" />
        </UCard>
      </div>

      <div class="px-4 sm:px-5">
        <UCard>
          <div class="flex flex-wrap items-start justify-between gap-2">
            <div>
              <p class="text-highlighted text-sm font-semibold">{{ t("reflect.cashFlowTitle") }}</p>
              <p class="text-muted mt-1 text-xs">
                {{ t("reflect.avgSpending", { amount: formatMinor(averageSpending) }) }}
              </p>
            </div>
            <p class="text-muted text-xs">{{ t("reflect.lastMonths", { count: trendMonths.length }) }}</p>
          </div>

          <UChart
            v-if="cashFlowData.length > 0"
            type="bar"
            :data="cashFlowData"
            index="month"
            :categories="cashFlowCategories"
            :height="260"
            :format="formatShortChartValue"
            :aria-label="t('reflect.cashFlowAria')"
            class="mt-4">
            <template #tooltip="{ title, points }">
              <p class="text-highlighted font-medium">{{ title }}</p>
              <div v-for="point in points" :key="point.datum.category" class="text-muted flex items-center gap-1.5">
                <span
                  class="size-2 shrink-0 rounded-full"
                  :style="{ backgroundColor: cashFlowSeriesColor(point.datum.category) }" />
                <span class="truncate">{{ cashFlowSeriesLabel(point.datum.category) }}</span>
                <span class="text-highlighted ms-auto ps-4 font-medium tabular-nums">
                  {{ formatMinor(Math.round(point.datum.value)) }}
                </span>
              </div>
            </template>
          </UChart>
          <UEmpty
            v-else-if="!trend.isPending.value"
            :title="t('reflect.cashFlowEmpty')"
            :icon="icons.reflect"
            size="sm"
            variant="naked" />
        </UCard>
      </div>
    </div>
  </AppLayout>
</template>
