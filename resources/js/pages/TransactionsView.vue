<script setup lang="ts">
import { useToast } from "@nuxt/ui/composables/useToast";
import { computed, ref } from "vue";

import TransactionModal from "@/components/transactions/TransactionModal.vue";
import TransferModal from "@/components/transactions/TransferModal.vue";
import { useShortcuts } from "@/composables/useShortcuts";
import { t } from "@/i18n/id";
import AppLayout from "@/layouts/AppLayout.vue";
import type { Transaction } from "@/lib/contracts/ledger";
import { currentMonth, shortDate } from "@/lib/dates";
import { icons } from "@/lib/icons";
import { formatMoney, minorFromWire } from "@/lib/money";
import { useBudgetsQuery } from "@/queries/budget";
import {
  useAccountsQuery,
  useCategoriesQuery,
  useCreateTransactionMutation,
  useDeleteTransactionMutation,
  usePayeesQuery,
  useTransactionsQuery,
  useUpdateTransactionMutation,
} from "@/queries/ledger";

interface TransactionColumn {
  id: string;
  header: string;
  accessorKey?: string;
  meta?: { class?: { th?: string; td?: string } };
}

interface MenuItem {
  label: string;
  icon: string;
  color?: "error";
  onSelect: () => void;
}

const columns: TransactionColumn[] = [
  { id: "occurred_on", header: t("common.date"), accessorKey: "occurred_on" },
  { id: "payee", header: t("transaction.payee") },
  { id: "category", header: t("transaction.category") },
  {
    id: "account",
    header: t("transaction.account"),
    meta: { class: { th: "hidden md:table-cell", td: "hidden md:table-cell" } },
  },
  { id: "amount", header: t("common.amount"), meta: { class: { th: "text-right", td: "text-right" } } },
  {
    id: "state",
    header: t("common.status"),
    meta: { class: { th: "hidden sm:table-cell", td: "hidden sm:table-cell" } },
  },
  { id: "actions", header: "" },
];

const toast = useToast();
const budgets = useBudgetsQuery();
const budgetId = computed(() => budgets.data.value?.items[0]?.public_id ?? "");
const accounts = useAccountsQuery(budgetId);
const categories = useCategoriesQuery(budgetId);
const payees = usePayeesQuery(budgetId);

const accountFilter = ref("");
const categoryFilter = ref("");
const stateFilter = ref("");
const search = ref("");
const page = ref(1);
const searchInput = ref<{ inputRef?: HTMLInputElement } | null>(null);

const filters = computed(() => ({
  account: accountFilter.value,
  category: categoryFilter.value,
  state: stateFilter.value,
  q: search.value,
  page: page.value,
}));

const transactions = useTransactionsQuery(budgetId, filters);
const create = useCreateTransactionMutation();
const update = useUpdateTransactionMutation();
const remove = useDeleteTransactionMutation();

const modalOpen = ref(false);
const transferOpen = ref(false);
const editing = ref<Transaction | null>(null);

const accountNames = computed(
  () => new Map((accounts.data.value?.items ?? []).map((account) => [account.public_id, account.name])),
);
const categoryNames = computed(
  () => new Map((categories.data.value?.items ?? []).map((category) => [category.public_id, category.name])),
);
const payeeNames = computed(
  () => new Map((payees.data.value?.items ?? []).map((payee) => [payee.public_id, payee.name])),
);

const items = computed(() => transactions.data.value?.items ?? []);
const pageInfo = computed(() => transactions.data.value?.page);
const totalPages = computed(() =>
  Math.max(1, Math.ceil((pageInfo.value?.total ?? 0) / (pageInfo.value?.per_page ?? 50))),
);
const activeMonth = computed(() => editing.value?.occurred_on.slice(0, 7) ?? currentMonth());

const accountOptions = computed(() => [
  { label: t("common.all"), value: "" },
  ...(accounts.data.value?.items ?? []).map((account) => ({ label: account.name, value: account.public_id })),
]);
const categoryOptions = computed(() => [
  { label: t("common.all"), value: "" },
  ...(categories.data.value?.items ?? []).map((category) => ({ label: category.name, value: category.public_id })),
]);
const stateOptions = computed(() => [
  { label: t("common.all"), value: "" },
  { label: t("transaction.stateUncleared"), value: "uncleared" },
  { label: t("transaction.stateCleared"), value: "cleared" },
  { label: t("transaction.stateReconciled"), value: "reconciled" },
]);

function openNew(): void {
  editing.value = null;
  modalOpen.value = true;
}

function openEdit(transaction: Transaction): void {
  editing.value = transaction;
  modalOpen.value = true;
}

function duplicate(transaction: Transaction): void {
  create.mutate({
    budgetId: budgetId.value,
    month: transaction.occurred_on.slice(0, 7),
    body: {
      account_public_id: transaction.account_public_id,
      payee_public_id: transaction.payee_public_id ?? undefined,
      category_public_id: transaction.category_public_id ?? undefined,
      occurred_on: transaction.occurred_on,
      amount: transaction.amount,
      memo: transaction.memo,
      state: transaction.state,
      splits: transaction.splits?.map((split) => ({
        category_public_id: split.category_public_id,
        amount: split.amount,
        memo: split.memo,
      })),
    },
  });
}

function restore(transaction: Transaction): void {
  create.mutate({
    budgetId: budgetId.value,
    month: transaction.occurred_on.slice(0, 7),
    body: {
      account_public_id: transaction.account_public_id,
      payee_public_id: transaction.payee_public_id ?? undefined,
      category_public_id: transaction.category_public_id ?? undefined,
      occurred_on: transaction.occurred_on,
      amount: transaction.amount,
      memo: transaction.memo,
      state: transaction.state,
    },
  });
}

function destroy(transaction: Transaction): void {
  remove.mutate(
    { budgetId: budgetId.value, month: transaction.occurred_on.slice(0, 7), transactionId: transaction.public_id },
    {
      onSuccess: () => {
        toast.add({
          title: t("transaction.deleted"),
          duration: 5000,
          actions: [{ label: t("common.undo"), onClick: () => restore(transaction) }],
        });
      },
    },
  );
}

function toggleCleared(transaction: Transaction): void {
  update.mutate({
    budgetId: budgetId.value,
    month: transaction.occurred_on.slice(0, 7),
    transactionId: transaction.public_id,
    body: { state: transaction.state === "uncleared" ? "cleared" : "uncleared" },
  });
}

function stateLabel(state: Transaction["state"]): string {
  if (state === "reconciled") {
    return t("transaction.stateReconciled");
  }
  return state === "cleared" ? t("transaction.stateCleared") : t("transaction.stateUncleared");
}

function stateColor(state: Transaction["state"]): "success" | "warning" | "neutral" {
  if (state === "reconciled") {
    return "success";
  }
  return state === "cleared" ? "neutral" : "warning";
}

function rowMenu(transaction: Transaction): MenuItem[][] {
  return [
    [
      { label: t("common.edit"), icon: icons.edit, onSelect: () => openEdit(transaction) },
      { label: t("transaction.duplicate"), icon: icons.copy, onSelect: () => duplicate(transaction) },
      {
        label: transaction.state === "uncleared" ? t("transaction.markCleared") : t("transaction.markUncleared"),
        icon: icons.check,
        onSelect: () => toggleCleared(transaction),
      },
    ],
    [{ label: t("common.delete"), icon: icons.delete, color: "error", onSelect: () => destroy(transaction) }],
  ];
}

function payeeName(transaction: Transaction): string {
  const name = transaction.payee_public_id ? payeeNames.value.get(transaction.payee_public_id) : undefined;
  return name ?? t("common.emptyValue");
}

function isInflow(transaction: Transaction): boolean {
  return minorFromWire(transaction.amount) > 0;
}

function hasCategory(transaction: Transaction): boolean {
  return Boolean(transaction.category_public_id) || (transaction.splits?.length ?? 0) > 0;
}

function categoryName(transaction: Transaction): string {
  if ((transaction.splits?.length ?? 0) > 0) {
    return t("transaction.split");
  }
  const name = transaction.category_public_id ? categoryNames.value.get(transaction.category_public_id) : undefined;
  if (name) {
    return name;
  }
  return isInflow(transaction) ? t("transaction.unallocated") : t("common.emptyValue");
}

function accountName(transaction: Transaction): string {
  return accountNames.value.get(transaction.account_public_id) ?? "";
}

useShortcuts({
  search: () => searchInput.value?.inputRef?.focus(),
  add: openNew,
  escape: () => {
    modalOpen.value = false;
    transferOpen.value = false;
  },
});
</script>

<template>
  <AppLayout :title="t('transaction.title')">
    <template #toolbar>
      <UDashboardToolbar class="flex-wrap">
        <template #left>
          <div class="flex flex-wrap items-center gap-2">
            <UInput
              ref="searchInput"
              v-model="search"
              :icon="icons.search"
              :placeholder="t('transaction.searchPlaceholder')"
              :aria-label="t('common.search')"
              class="w-56" />
            <USelectMenu
              v-model="accountFilter"
              :items="accountOptions"
              label-key="label"
              value-key="value"
              :aria-label="t('transaction.filterAccount')"
              class="w-40" />
            <USelectMenu
              v-model="categoryFilter"
              :items="categoryOptions"
              label-key="label"
              value-key="value"
              search-input
              :aria-label="t('transaction.filterCategory')"
              class="w-40" />
            <USelectMenu
              v-model="stateFilter"
              :items="stateOptions"
              label-key="label"
              value-key="value"
              :aria-label="t('transaction.filterState')"
              class="w-36" />
          </div>
        </template>
        <template #right>
          <UButton
            color="neutral"
            variant="outline"
            :icon="icons.move"
            :label="t('transaction.transfer')"
            @click="transferOpen = true" />
          <UButton :icon="icons.add" :label="t('common.add')" @click="openNew" />
        </template>
      </UDashboardToolbar>
    </template>

    <div class="space-y-4 p-4">
      <div class="overflow-x-auto">
        <UTable :data="items" :columns="columns" :loading="transactions.isPending.value" :empty="t('transaction.none')">
          <template #occurred_on-cell="{ row }">
            <time :datetime="row.original.occurred_on">{{ shortDate(row.original.occurred_on) }}</time>
          </template>

          <template #payee-cell="{ row }">
            <span class="text-default">{{ payeeName(row.original) }}</span>
          </template>

          <template #category-cell="{ row }">
            <div class="flex flex-wrap items-center gap-1">
              <span class="text-muted">{{ categoryName(row.original) }}</span>
              <UBadge
                v-if="isInflow(row.original) && !hasCategory(row.original)"
                color="success"
                variant="subtle"
                size="sm"
                :label="t('transaction.inflow')" />
            </div>
          </template>

          <template #account-cell="{ row }">
            <span class="text-muted">{{ accountName(row.original) }}</span>
          </template>

          <template #amount-cell="{ row }">
            <span
              class="tabular-nums"
              :class="row.original.amount.startsWith('-') ? 'text-highlighted' : 'text-success'">
              {{ formatMoney(row.original.amount) }}
            </span>
          </template>

          <template #state-cell="{ row }">
            <UBadge
              :color="stateColor(row.original.state)"
              variant="subtle"
              size="sm"
              :label="stateLabel(row.original.state)" />
          </template>

          <template #actions-cell="{ row }">
            <UDropdownMenu :items="rowMenu(row.original)" :content="{ align: 'end' }">
              <UButton :icon="icons.more" color="neutral" variant="ghost" size="xs" :aria-label="t('common.actions')" />
            </UDropdownMenu>
          </template>
        </UTable>
      </div>

      <div class="flex items-center justify-between">
        <p class="text-muted text-sm">
          {{ t("transaction.page", { page: pageInfo?.page ?? 1 }) }} · {{ pageInfo?.total ?? 0 }}
        </p>
        <UPagination
          v-model:page="page"
          :total="totalPages * (pageInfo?.per_page ?? 50)"
          :items-per-page="pageInfo?.per_page ?? 50" />
      </div>
    </div>

    <TransactionModal
      :open="modalOpen"
      :budget-id="budgetId"
      :month="activeMonth"
      :accounts="accounts.data.value?.items ?? []"
      :categories="categories.data.value?.items ?? []"
      :payees="payees.data.value?.items ?? []"
      :transaction="editing"
      @close="modalOpen = false"
      @saved="editing = null" />
    <TransferModal
      :open="transferOpen"
      :budget-id="budgetId"
      :month="currentMonth()"
      :accounts="accounts.data.value?.items ?? []"
      :categories="categories.data.value?.items ?? []"
      @close="transferOpen = false" />
  </AppLayout>
</template>
