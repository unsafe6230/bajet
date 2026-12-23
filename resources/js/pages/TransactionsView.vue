<script setup lang="ts">
import type { ContextMenuItem } from "@nuxt/ui";
import { useToast } from "@nuxt/ui/composables/useToast";
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";

import InlineSelectCell from "@/components/ledger/InlineSelectCell.vue";
import InlineTextCell from "@/components/ledger/InlineTextCell.vue";
import SwipeRow from "@/components/SwipeRow.vue";
import TransactionModal from "@/components/transactions/TransactionModal.vue";
import TransferModal from "@/components/transactions/TransferModal.vue";
import DataGrid from "@/components/ui/data-grid/DataGrid.vue";
import UndoButtons from "@/components/undo/UndoButtons.vue";
import { useShortcuts } from "@/composables/useShortcuts";
import { t } from "@/i18n/id";
import AppLayout from "@/layouts/AppLayout.vue";
import { accountKindLabelKey } from "@/lib/accounts";
import { useRouteBudgetId } from "@/lib/budgetRoute";
import type { Transaction } from "@/lib/contracts/ledger";
import type { DataGridColumn, DataGridRowClass } from "@/lib/data-grid/types";
import { currentMonth, shortDate } from "@/lib/dates";
import { icons } from "@/lib/icons";
import { formatAmountInput, formatMinor, formatMoney, minorFromWire, minorToWire, parseAmountInput } from "@/lib/money";
import { useBudgetsQuery } from "@/queries/budget";
import {
  type TransactionBody,
  useAccountsQuery,
  useCategoriesQuery,
  useCreateTransactionMutation,
  useDeleteTransactionMutation,
  usePayeesQuery,
  usePayeeMutation,
  useTransactionsQuery,
  useUpdateTransactionMutation,
} from "@/queries/ledger";

const route = useRoute();
const router = useRouter();
const toast = useToast();
const budgets = useBudgetsQuery();
const budgetId = useRouteBudgetId();
const accounts = useAccountsQuery(budgetId);
const categories = useCategoriesQuery(budgetId);
const payees = usePayeesQuery(budgetId);

const isWide = ref(true);
const wideQuery = window.matchMedia("(min-width: 1024px)");

function syncWide(): void {
  isWide.value = wideQuery.matches;
}

onMounted(() => {
  syncWide();
  wideQuery.addEventListener("change", syncWide);
});

onUnmounted(() => {
  wideQuery.removeEventListener("change", syncWide);
});

const ALL = "__all";

const accountFilter = ref(String(route.query.account ?? ALL));
const categoryFilter = ref(ALL);
const stateFilter = ref(ALL);
const search = ref("");
const page = ref(1);
const searchInput = ref<{ inputRef?: HTMLInputElement } | null>(null);

const selectedAccount = computed(
  () => (accounts.data.value?.items ?? []).find((account) => account.public_id === accountFilter.value) ?? null,
);

watch(
  () => route.query.account,
  (value) => {
    const next = String(value ?? ALL);
    if (next !== accountFilter.value) {
      accountFilter.value = next;
      page.value = 1;
    }
  },
);

watch(accountFilter, (value) => {
  page.value = 1;
  const queryAccount = String(route.query.account ?? ALL);
  if (queryAccount !== value) {
    void router.replace({ query: { ...route.query, account: value === ALL ? undefined : value } });
  }
});

const columns = computed<DataGridColumn<Transaction>[]>(() => {
  const list: DataGridColumn<Transaction>[] = [
    {
      id: "occurred_on",
      header: t("common.date"),
      getValue: (row) => shortDate(row.occurred_on),
      width: 112,
      minWidth: 96,
    },
    { id: "payee", header: t("transaction.payee"), getValue: payeeDisplay, minWidth: 160 },
    { id: "category", header: t("transaction.category"), getValue: categoryDisplay, minWidth: 160 },
  ];
  if (!selectedAccount.value) {
    list.push({ id: "account", header: t("transaction.account"), getValue: accountName, minWidth: 140 });
  }
  list.push(
    { id: "memo", header: t("transaction.memoColumn"), getValue: (row) => row.memo, minWidth: 140 },
    {
      id: "amount",
      header: t("common.amount"),
      align: "right",
      getValue: (row) => formatMoney(row.amount),
      width: 128,
      minWidth: 96,
    },
    {
      id: "outflow",
      header: t("transaction.outflowColumn"),
      align: "right",
      getValue: (row) => (isOutflow(row) ? absoluteAmount(row.amount) : ""),
      width: 128,
      minWidth: 96,
    },
    {
      id: "inflow",
      header: t("transaction.inflowColumn"),
      align: "right",
      getValue: (row) => (!isOutflow(row) ? absoluteAmount(row.amount) : ""),
      width: 128,
      minWidth: 96,
    },
    { id: "state", header: "", align: "center", width: 48, minWidth: 48, resizable: false },
    { id: "actions", header: "", width: 40, minWidth: 40, resizable: false },
  );
  return list;
});

const filters = computed(() => ({
  account: accountFilter.value === ALL ? "" : accountFilter.value,
  category: categoryFilter.value === ALL ? "" : categoryFilter.value,
  state: stateFilter.value === ALL ? "" : stateFilter.value,
  q: search.value,
  page: page.value,
}));

const transactions = useTransactionsQuery(budgetId, filters);
const create = useCreateTransactionMutation();
const update = useUpdateTransactionMutation();
const remove = useDeleteTransactionMutation();
const createPayee = usePayeeMutation();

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
  { label: t("common.all"), value: ALL },
  ...(accounts.data.value?.items ?? []).map((account) => ({ label: account.name, value: account.public_id })),
]);
const categoryOptions = computed(() => [
  { label: t("common.all"), value: ALL },
  ...(categories.data.value?.items ?? []).map((category) => ({ label: category.name, value: category.public_id })),
]);
const stateOptions = computed(() => [
  { label: t("common.all"), value: ALL },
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
  if (transaction.state === "reconciled") {
    return;
  }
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

function rowMenu(transaction: Transaction): ContextMenuItem[][] {
  return [
    [
      { label: t("transaction.editFull"), icon: icons.edit, onSelect: () => openEdit(transaction) },
      { label: t("transaction.duplicate"), icon: icons.copy, onSelect: () => duplicate(transaction) },
      ...(transaction.state === "reconciled"
        ? []
        : [
            {
              label: transaction.state === "uncleared" ? t("transaction.markCleared") : t("transaction.markUncleared"),
              icon: icons.check,
              onSelect: () => toggleCleared(transaction),
            },
          ]),
    ],
    [{ label: t("common.delete"), icon: icons.delete, color: "error", onSelect: () => destroy(transaction) }],
  ];
}

const inlineAccountItems = computed(() =>
  (accounts.data.value?.items ?? []).map((account) => ({ label: account.name, value: account.public_id })),
);
const inlineCategoryItems = computed(() =>
  (categories.data.value?.items ?? []).map((category) => ({ label: category.name, value: category.public_id })),
);
const inlinePayeeItems = computed(() =>
  (payees.data.value?.items ?? []).map((payee) => ({ label: payee.name, value: payee.public_id })),
);

function patchTransaction(transaction: Transaction, body: Partial<TransactionBody>, monthAfter?: string): void {
  update.mutate({
    budgetId: budgetId.value,
    month: transaction.occurred_on.slice(0, 7),
    monthAfter,
    transactionId: transaction.public_id,
    body,
  });
}

function patchDate(transaction: Transaction, value: string): void {
  if (value !== "" && value !== transaction.occurred_on) {
    patchTransaction(transaction, { occurred_on: value }, value.slice(0, 7));
  }
}

function patchPayee(transaction: Transaction, value: string): void {
  if (value !== "" && value !== transaction.payee_public_id) {
    patchTransaction(transaction, { payee_public_id: value });
  }
}

async function createInlinePayee(transaction: Transaction, name: string): Promise<void> {
  const trimmed = name.trim();
  if (trimmed === "") {
    return;
  }
  try {
    const payee = await createPayee.mutateAsync({ budgetId: budgetId.value, name: trimmed });
    patchTransaction(transaction, { payee_public_id: payee.public_id });
  } catch {
    toast.add({ title: t("common.error"), color: "error", duration: 5000 });
  }
}

function patchCategory(transaction: Transaction, value: string): void {
  if (value !== "" && value !== transaction.category_public_id) {
    patchTransaction(transaction, { category_public_id: value });
  }
}

function patchAccount(transaction: Transaction, value: string): void {
  if (value !== "" && value !== transaction.account_public_id) {
    patchTransaction(transaction, { account_public_id: value });
  }
}

function patchMemo(transaction: Transaction, value: string): void {
  if (value !== transaction.memo) {
    patchTransaction(transaction, { memo: value });
  }
}

function amountInput(transaction: Transaction): string {
  return formatAmountInput(Math.abs(minorFromWire(transaction.amount)));
}

function patchAmount(transaction: Transaction, value: string): void {
  const parsed = parseAmountInput(value);
  if (parsed === null || parsed === 0) {
    return;
  }
  const absolute = Math.abs(parsed);
  const signed = minorFromWire(transaction.amount) < 0 ? -absolute : absolute;
  if (signed !== minorFromWire(transaction.amount)) {
    patchTransaction(transaction, { amount: minorToWire(signed) });
  }
}

function patchSignedAmount(transaction: Transaction, value: string, direction: "outflow" | "inflow"): void {
  const parsed = parseAmountInput(value);
  if (parsed === null || parsed === 0) {
    return;
  }
  const absolute = Math.abs(parsed);
  const signed = direction === "outflow" ? -absolute : absolute;
  if (signed !== minorFromWire(transaction.amount)) {
    patchTransaction(transaction, { amount: minorToWire(signed) });
  }
}

function isTransfer(transaction: Transaction): boolean {
  return transaction.transfer_group_id !== null;
}

function isSplit(transaction: Transaction): boolean {
  return (transaction.splits?.length ?? 0) > 0;
}

function rowIsLabel(transaction: Transaction): string {
  return `#${transaction.public_id}`;
}

const contextTransaction = ref<Transaction | null>(null);
const contextMenuItems = computed<ContextMenuItem[][]>(() =>
  contextTransaction.value ? rowMenu(contextTransaction.value) : [],
);

function captureTransactionContext(event: MouseEvent): void {
  const rowElement = (event.target as HTMLElement | null)?.closest<HTMLElement>("[data-row-id]");
  const rowId = rowElement?.dataset.rowId;
  if (!rowId) {
    return;
  }
  contextTransaction.value = items.value.find((transaction) => transaction.public_id === rowId) ?? null;
}

function rowId(transaction: Transaction): string {
  return transaction.public_id;
}

function transactionCellClass(_row: Transaction, column: DataGridColumn<Transaction>): DataGridRowClass {
  if (column.align === "right" || column.id === "occurred_on" || column.id === "state" || column.id === "actions") {
    return "whitespace-nowrap";
  }
  return "";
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

function payeeDisplay(transaction: Transaction): string {
  return isTransfer(transaction) ? t("transaction.transfer") : payeeName(transaction);
}

function categoryDisplay(transaction: Transaction): string {
  return categoryName(transaction);
}

function accountKindLabel(kind: string): string {
  const key = accountKindLabelKey(kind);
  return key ? t(key) : kind;
}

function absoluteAmount(value: string): string {
  return formatMinor(Math.abs(minorFromWire(value)));
}

function isOutflow(transaction: Transaction): boolean {
  return minorFromWire(transaction.amount) < 0;
}

function stateIcon(state: Transaction["state"]): string {
  if (state === "reconciled") {
    return icons.lock;
  }
  return state === "cleared" ? icons.cleared : icons.uncleared;
}

function stateToggleLabel(transaction: Transaction): string {
  if (transaction.state === "reconciled") {
    return t("transaction.stateReconciled");
  }
  return transaction.state === "uncleared" ? t("transaction.markCleared") : t("transaction.markUncleared");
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
  <AppLayout :title="t('transaction.title')" hide-navbar fill>
    <template #toolbar>
      <header class="bajet-page-header px-4 py-3 sm:px-5">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0">
            <h1 class="text-highlighted truncate text-xl font-semibold">
              {{ selectedAccount ? selectedAccount.name : t("transaction.title") }}
            </h1>
            <p v-if="selectedAccount" class="text-muted mt-1 text-sm">
              {{ accountKindLabel(selectedAccount.kind) }} ·
              {{ t("transaction.accountSummary", { amount: formatMoney(selectedAccount.balance) }) }}
            </p>
            <p v-else class="text-muted mt-1 text-sm">{{ t("transaction.allAccounts") }}</p>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <UndoButtons class="hidden lg:flex" />
            <UButton
              color="neutral"
              variant="outline"
              :icon="icons.move"
              :label="t('transaction.transfer')"
              @click="transferOpen = true" />
            <UButton :icon="icons.add" :label="t('transaction.add')" @click="openNew" />
          </div>
        </div>
      </header>
    </template>

    <div class="space-y-0 py-0 lg:flex lg:min-h-0 lg:flex-1 lg:flex-col">
      <div class="flex flex-wrap items-center gap-2.5 px-4 py-3 lg:shrink-0">
        <UInput
          ref="searchInput"
          v-model="search"
          :icon="icons.search"
          :placeholder="t('transaction.searchPlaceholder')"
          :aria-label="t('common.search')"
          class="w-56" />
        <UFieldGroup>
          <UBadge color="neutral" variant="soft" :label="t('transaction.filterAccount')" />
          <USelectMenu
            v-model="accountFilter"
            :items="accountOptions"
            label-key="label"
            value-key="value"
            :aria-label="t('transaction.filterAccount')"
            class="w-44" />
        </UFieldGroup>
        <UFieldGroup>
          <UBadge color="neutral" variant="subtle" :label="t('transaction.filterCategory')" />
          <USelectMenu
            v-model="categoryFilter"
            :items="categoryOptions"
            label-key="label"
            value-key="value"
            search-input
            variant="outline"
            :aria-label="t('transaction.filterCategory')"
            class="w-44" />
        </UFieldGroup>
        <UFieldGroup>
          <UBadge color="neutral" variant="subtle" :label="t('transaction.filterState')" />
          <USelectMenu
            v-model="stateFilter"
            :items="stateOptions"
            label-key="label"
            value-key="value"
            variant="outline"
            :aria-label="t('transaction.filterState')"
            class="w-40" />
        </UFieldGroup>
      </div>

      <UContextMenu v-if="isWide" :items="contextMenuItems" :ui="{ content: 'w-52' }">
        <div class="lg:flex lg:min-h-0 lg:flex-1 lg:flex-col" @contextmenu.capture="captureTransactionContext">
          <DataGrid
            fill
            class="lg:min-h-0 lg:flex-1"
            :rows="items"
            :columns="columns"
            :get-row-id="rowId"
            :loading="transactions.isPending.value"
            :empty-text="t('transaction.none')"
            :aria-label="t('transaction.title')"
            grid-id="transactions"
            sticky-header
            selection-mode="range"
            :default-column-layout="{ hidden: ['amount'] }"
            :cell-class="transactionCellClass">
            <template #cell-occurred_on="{ row }">
              <InlineTextCell
                :display="shortDate(row.occurred_on)"
                :value="row.occurred_on"
                :label="t('common.date')"
                type="date"
                tone="muted"
                double-click
                @save="(value: string) => patchDate(row, value)" />
            </template>

            <template #cell-payee="{ row }">
              <InlineSelectCell
                :display="payeeDisplay(row)"
                :value="row.payee_public_id ?? ''"
                :label="t('transaction.payee')"
                :items="inlinePayeeItems"
                :placeholder="t('transaction.payeePlaceholder')"
                :disabled="isTransfer(row)"
                :create-item="!isTransfer(row)"
                double-click
                @save="(value: string) => patchPayee(row, value)"
                @create="(name: string) => createInlinePayee(row, name)" />
            </template>

            <template #cell-category="{ row }">
              <div class="flex flex-wrap items-center gap-1">
                <InlineSelectCell
                  :display="categoryDisplay(row)"
                  :value="row.category_public_id ?? ''"
                  :label="t('transaction.category')"
                  :items="inlineCategoryItems"
                  :placeholder="t('transaction.category')"
                  :disabled="isTransfer(row) || isSplit(row)"
                  double-click
                  @save="(value: string) => patchCategory(row, value)" />
                <UBadge
                  v-if="isInflow(row) && !hasCategory(row)"
                  color="success"
                  variant="subtle"
                  size="sm"
                  :label="t('transaction.inflow')" />
              </div>
            </template>

            <template #cell-account="{ row }">
              <InlineSelectCell
                :display="accountName(row)"
                :value="row.account_public_id"
                :label="t('transaction.account')"
                :items="inlineAccountItems"
                :disabled="isTransfer(row)"
                double-click
                @save="(value: string) => patchAccount(row, value)" />
            </template>

            <template #cell-memo="{ row }">
              <InlineTextCell
                :display="row.memo || t('common.emptyValue')"
                :value="row.memo"
                :label="t('transaction.memoColumn')"
                tone="muted"
                double-click
                @save="(value: string) => patchMemo(row, value)" />
            </template>

            <template #cell-amount="{ row }">
              <InlineTextCell
                :display="formatMoney(row.amount)"
                :value="amountInput(row)"
                :label="t('common.amount')"
                type="decimal"
                align="right"
                :tone="isOutflow(row) ? 'default' : 'inflow'"
                double-click
                @save="(value: string) => patchAmount(row, value)" />
            </template>

            <template #cell-outflow="{ row }">
              <InlineTextCell
                :display="isOutflow(row) ? absoluteAmount(row.amount) : ''"
                :value="isOutflow(row) ? amountInput(row) : ''"
                :label="t('transaction.outflowColumn')"
                type="decimal"
                align="right"
                :disabled="isSplit(row)"
                double-click
                @save="(value: string) => patchSignedAmount(row, value, 'outflow')" />
            </template>

            <template #cell-inflow="{ row }">
              <InlineTextCell
                :display="!isOutflow(row) ? absoluteAmount(row.amount) : ''"
                :value="!isOutflow(row) ? amountInput(row) : ''"
                :label="t('transaction.inflowColumn')"
                type="decimal"
                align="right"
                tone="inflow"
                :disabled="isSplit(row)"
                double-click
                @save="(value: string) => patchSignedAmount(row, value, 'inflow')" />
            </template>

            <template #cell-state="{ row }">
              <UTooltip :text="stateLabel(row.state)">
                <UButton
                  :icon="stateIcon(row.state)"
                  :aria-label="stateToggleLabel(row)"
                  color="neutral"
                  :variant="row.state === 'uncleared' ? 'ghost' : 'soft'"
                  :disabled="row.state === 'reconciled'"
                  size="xs"
                  @click="toggleCleared(row)" />
              </UTooltip>
            </template>

            <template #cell-actions="{ row }">
              <UDropdownMenu :items="rowMenu(row)" :content="{ align: 'end' }">
                <UButton
                  :icon="icons.more"
                  color="neutral"
                  variant="ghost"
                  size="xs"
                  :aria-label="t('common.actions')" />
              </UDropdownMenu>
            </template>
          </DataGrid>
        </div>
      </UContextMenu>

      <div v-else class="border-default divide-default divide-y border-y">
        <UEmpty
          v-if="items.length === 0 && !transactions.isPending.value"
          :title="t('transaction.none')"
          :icon="icons.empty" />
        <SwipeRow
          v-for="transaction in items"
          :key="transaction.public_id"
          :leading-label="
            transaction.state === 'reconciled'
              ? undefined
              : transaction.state === 'uncleared'
                ? t('transaction.actionClear')
                : t('transaction.actionUnclear')
          "
          :leading-icon="transaction.state === 'reconciled' ? undefined : stateIcon(transaction.state)"
          :leading-color="transaction.state === 'uncleared' ? 'success' : 'neutral'"
          :trailing-label="t('common.delete')"
          :trailing-icon="icons.delete"
          trailing-color="error"
          @leading="toggleCleared(transaction)"
          @trailing="destroy(transaction)">
          <div class="flex items-start gap-2 px-4 py-3">
            <UButton
              color="neutral"
              variant="ghost"
              block
              class="h-auto min-w-0 flex-1 flex-col items-stretch justify-start gap-0 p-0 text-left whitespace-normal"
              @click="openEdit(transaction)">
              <div class="flex w-full items-baseline justify-between gap-3">
                <span class="text-highlighted min-w-0 truncate text-sm font-semibold">
                  {{ payeeDisplay(transaction) }}
                </span>
                <span
                  class="shrink-0 text-sm font-semibold tabular-nums"
                  :class="isOutflow(transaction) ? 'text-highlighted' : 'text-success'">
                  {{ formatMoney(transaction.amount) }}
                </span>
              </div>
              <div class="text-muted mt-1 flex w-full flex-wrap items-center gap-x-2 gap-y-0.5 text-xs">
                <span class="shrink-0">{{ shortDate(transaction.occurred_on) }}</span>
                <span aria-hidden="true">·</span>
                <span class="truncate">{{ categoryDisplay(transaction) }}</span>
                <span aria-hidden="true">·</span>
                <span class="truncate">{{ accountName(transaction) }}</span>
              </div>
              <p v-if="transaction.memo" class="text-muted mt-0.5 w-full truncate text-xs">
                {{ transaction.memo }}
              </p>
            </UButton>
            <div class="flex shrink-0 items-center gap-1">
              <UButton
                :icon="stateIcon(transaction.state)"
                :aria-label="stateToggleLabel(transaction)"
                color="neutral"
                :variant="transaction.state === 'uncleared' ? 'ghost' : 'soft'"
                :disabled="transaction.state === 'reconciled'"
                size="sm"
                @click="toggleCleared(transaction)" />
              <UDropdownMenu :items="rowMenu(transaction)" :content="{ align: 'end' }">
                <UButton
                  :icon="icons.more"
                  color="neutral"
                  variant="ghost"
                  size="sm"
                  :aria-label="t('common.actions')" />
              </UDropdownMenu>
            </div>
          </div>
        </SwipeRow>
      </div>

      <div class="flex flex-wrap items-center justify-between gap-3 px-4 py-3 lg:shrink-0">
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
