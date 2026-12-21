<script setup lang="ts">
import { computed, ref } from "vue";

import SwipeRow from "@/components/SwipeRow.vue";
import { t } from "@/i18n/id";
import { icons } from "@/lib/icons";
import { formatAmountInput, formatMoney, minorFromWire, parseAmountInput } from "@/lib/money";
import { useBudgetsQuery, useDeleteTargetMutation, useTargetMutation, useTargetsQuery } from "@/queries/budget";
import { useCategoriesQuery } from "@/queries/ledger";

interface Column {
  id: string;
  header: string;
  meta?: { class?: { th?: string; td?: string } };
}

const columns: Column[] = [
  { id: "category", header: t("settings.targetCategory") },
  { id: "cadence", header: t("settings.targetCadence") },
  { id: "behavior", header: t("settings.targetBehavior") },
  { id: "amount", header: t("settings.targetAmount"), meta: { class: { th: "text-right", td: "text-right" } } },
  { id: "actions", header: "" },
];

const budgets = useBudgetsQuery();
const budgetId = computed(() => budgets.data.value?.items[0]?.public_id ?? "");
const categoriesQuery = useCategoriesQuery(budgetId);
const targetsQuery = useTargetsQuery(budgetId);

const saveTarget = useTargetMutation();
const removeTarget = useDeleteTargetMutation();

const categoryOptions = computed(() =>
  (categoriesQuery.data.value?.items ?? []).map((category) => ({ label: category.name, value: category.public_id })),
);
const cadenceOptions = computed(() => [
  { label: t("budget.cadenceMonthly"), value: "monthly" },
  { label: t("budget.cadenceWeekly"), value: "weekly" },
  { label: t("budget.cadenceYearly"), value: "yearly" },
  { label: t("budget.cadenceCustom"), value: "custom" },
  { label: t("budget.cadenceByDate"), value: "by_date" },
]);
const behaviorOptions = computed(() => [
  { label: t("budget.behaviorSetAside"), value: "set_aside" },
  { label: t("budget.behaviorRefill"), value: "refill" },
  { label: t("budget.behaviorHaveBalance"), value: "have_balance" },
]);

const open = ref(false);
const state = ref({ categoryId: "", cadence: "monthly", behavior: "set_aside", amount: "" });

function openTarget(categoryId?: string, cadence?: string, behavior?: string, amount?: string): void {
  state.value = {
    categoryId: categoryId ?? categoryOptions.value[0]?.value ?? "",
    cadence: cadence ?? "monthly",
    behavior: behavior ?? "set_aside",
    amount: amount ? formatAmountInput(minorFromWire(amount)) : "",
  };
  open.value = true;
}

function submit(): void {
  const parsed = parseAmountInput(state.value.amount);
  if (parsed === null || parsed <= 0 || state.value.categoryId === "") {
    return;
  }
  saveTarget.mutate(
    {
      budgetId: budgetId.value,
      categoryId: state.value.categoryId,
      cadence: state.value.cadence,
      behavior: state.value.behavior,
      amountMinor: parsed,
    },
    { onSuccess: () => (open.value = false) },
  );
}

function categoryName(categoryId: string): string {
  return (
    (categoriesQuery.data.value?.items ?? []).find((category) => category.public_id === categoryId)?.name ?? categoryId
  );
}

function cadenceLabel(value: string): string {
  return cadenceOptions.value.find((entry) => entry.value === value)?.label ?? value;
}

function behaviorLabel(value: string): string {
  return behaviorOptions.value.find((entry) => entry.value === value)?.label ?? value;
}
</script>

<template>
  <UCard>
    <template #header>
      <div class="flex items-center justify-between">
        <h2 class="text-highlighted text-sm font-semibold">{{ t("settings.targets") }}</h2>
        <UButton :icon="icons.add" :label="t('settings.targetSave')" size="xs" @click="openTarget()" />
      </div>
    </template>

    <div class="hidden lg:block">
      <UTable :data="targetsQuery.data.value?.items ?? []" :columns="columns" :empty="t('common.empty')">
        <template #category-cell="{ row }">
          <span class="text-highlighted">{{ categoryName(row.original.category_id) }}</span>
        </template>
        <template #cadence-cell="{ row }">
          <span class="text-muted text-xs">{{ cadenceLabel(row.original.cadence) }}</span>
        </template>
        <template #behavior-cell="{ row }">
          <span class="text-muted text-xs">{{ behaviorLabel(row.original.behavior) }}</span>
        </template>
        <template #amount-cell="{ row }">
          <span class="tabular-nums">{{ formatMoney(row.original.amount_minor) }}</span>
        </template>
        <template #actions-cell="{ row }">
          <div class="flex justify-end gap-1">
            <UButton
              :icon="icons.edit"
              color="neutral"
              variant="ghost"
              size="xs"
              :aria-label="t('common.edit')"
              @click="
                openTarget(
                  row.original.category_id,
                  row.original.cadence,
                  row.original.behavior,
                  row.original.amount_minor,
                )
              " />
            <UButton
              :icon="icons.delete"
              color="error"
              variant="ghost"
              size="xs"
              :aria-label="t('settings.targetDelete')"
              @click="removeTarget.mutate({ budgetId, categoryId: row.original.category_id })" />
          </div>
        </template>
      </UTable>
    </div>
    <div class="lg:hidden">
      <UEmpty
        v-if="(targetsQuery.data.value?.items ?? []).length === 0"
        :title="t('common.empty')"
        :icon="icons.empty"
        variant="naked" />
      <ul v-else class="divide-default divide-y">
        <li v-for="target in targetsQuery.data.value?.items ?? []" :key="target.category_id">
          <SwipeRow
            :leading-label="t('common.edit')"
            :leading-icon="icons.edit"
            leading-color="neutral"
            :trailing-label="t('common.delete')"
            :trailing-icon="icons.delete"
            trailing-color="error"
            @leading="openTarget(target.category_id, target.cadence, target.behavior, target.amount_minor)"
            @trailing="removeTarget.mutate({ budgetId, categoryId: target.category_id })">
            <div class="space-y-1 px-4 py-3">
              <div class="flex items-start justify-between gap-3">
                <p class="text-highlighted min-w-0 truncate text-sm font-semibold">
                  {{ categoryName(target.category_id) }}
                </p>
                <span class="shrink-0 text-sm font-semibold tabular-nums">
                  {{ formatMoney(target.amount_minor) }}
                </span>
              </div>
              <div class="flex flex-wrap items-center gap-1.5">
                <UBadge color="neutral" variant="subtle" size="sm" :label="cadenceLabel(target.cadence)" />
                <UBadge color="neutral" variant="subtle" size="sm" :label="behaviorLabel(target.behavior)" />
              </div>
            </div>
          </SwipeRow>
        </li>
      </ul>
    </div>
  </UCard>

  <UModal v-model:open="open" :title="t('settings.targets')" :dismissible="false">
    <template #body>
      <div class="space-y-4">
        <UFormField :label="t('settings.targetCategory')" required>
          <USelectMenu
            v-model="state.categoryId"
            :items="categoryOptions"
            label-key="label"
            value-key="value"
            search-input
            class="w-full" />
        </UFormField>
        <UFormField :label="t('settings.targetCadence')">
          <USelectMenu
            v-model="state.cadence"
            :items="cadenceOptions"
            label-key="label"
            value-key="value"
            class="w-full" />
        </UFormField>
        <UFormField :label="t('settings.targetBehavior')">
          <USelectMenu
            v-model="state.behavior"
            :items="behaviorOptions"
            label-key="label"
            value-key="value"
            class="w-full" />
        </UFormField>
        <UFormField :label="t('settings.targetAmount')" required>
          <UInput v-model="state.amount" inputmode="decimal" class="w-full text-right tabular-nums" />
        </UFormField>
      </div>
    </template>
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="open = false" />
        <UButton :label="t('common.save')" :loading="saveTarget.isPending.value" @click="submit" />
      </div>
    </template>
  </UModal>
</template>
