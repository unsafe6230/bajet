<script setup lang="ts">
import { useToast } from "@nuxt/ui/composables/useToast";
import { computed, h, ref, resolveComponent, watch } from "vue";
import { useRoute, useRouter } from "vue-router";

import SwipeRow from "@/components/SwipeRow.vue";
import { t } from "@/i18n/id";
import AppLayout from "@/layouts/AppLayout.vue";
import { useRouteBudgetId } from "@/lib/budgetRoute";
import { importRowListSchema, type ImportRow } from "@/lib/contracts/imports";
import { shortDate } from "@/lib/dates";
import { requestJson } from "@/lib/http";
import { icons } from "@/lib/icons";
import { formatMoney } from "@/lib/money";
import { useBudgetsQuery } from "@/queries/budget";
import {
  importErrorMessage,
  importStatusColor,
  importStatusLabel,
  useCommitImportMutation,
  useImportQuery,
  useImportRowsQuery,
  useRetryImportMutation,
  useUpdateImportRowsMutation,
} from "@/queries/imports";
import { useCategoriesQuery } from "@/queries/ledger";

interface SelectTable {
  getIsAllPageRowsSelected: () => boolean;
  getIsSomePageRowsSelected: () => boolean;
  toggleAllPageRowsSelected: (value: boolean) => void;
}

interface SelectRow {
  getIsSelected: () => boolean;
  toggleSelected: (value: boolean) => void;
}

interface Column {
  id: string;
  header: string | ((context: { table: SelectTable }) => unknown);
  cell?: (context: { row: SelectRow }) => unknown;
  enableSorting?: boolean;
  enableHiding?: boolean;
  meta?: { class?: { th?: string; td?: string } };
}

const UCheckbox = resolveComponent("UCheckbox");

const route = useRoute();
const router = useRouter();
const toast = useToast();
const budgets = useBudgetsQuery();
const budgetId = useRouteBudgetId();
const importId = computed(() => String(route.params.id ?? ""));

const detail = useImportQuery(budgetId, importId);
const categories = useCategoriesQuery(budgetId);
const statusFilter = ref("all");
const duplicateOnly = ref(false);
const page = ref(1);
const rowsQuery = useImportRowsQuery(
  budgetId,
  importId,
  computed(() => ({
    status: statusFilter.value === "all" ? undefined : statusFilter.value,
    duplicate: duplicateOnly.value ? true : undefined,
    page: page.value,
  })),
);
const updateRows = useUpdateImportRowsMutation(budgetId);
const commit = useCommitImportMutation(budgetId);
const retry = useRetryImportMutation(budgetId);

const selection = ref<Record<string, boolean>>({});
const AUTO_BANK = "auto";
const NO_CATEGORY = "__none";

const retryBank = ref(AUTO_BANK);
const retryPassword = ref("");

const baseColumns: Column[] = [
  {
    id: "select",
    header: ({ table }: { table: SelectTable }) =>
      h(UCheckbox, {
        modelValue: table.getIsSomePageRowsSelected() ? "indeterminate" : table.getIsAllPageRowsSelected(),
        "onUpdate:modelValue": (value: boolean | "indeterminate") => table.toggleAllPageRowsSelected(!!value),
        "aria-label": t("import.selectAll"),
      }),
    cell: ({ row }: { row: SelectRow }) =>
      h(UCheckbox, {
        modelValue: row.getIsSelected(),
        "onUpdate:modelValue": (value: boolean | "indeterminate") => row.toggleSelected(!!value),
        "aria-label": t("import.selectRow"),
      }),
    enableSorting: false,
    enableHiding: false,
  },
  { id: "posted_at", header: t("common.date") },
  { id: "description", header: t("import.description") },
  { id: "amount", header: t("common.amount"), meta: { class: { th: "text-right", td: "text-right tabular-nums" } } },
  { id: "balance", header: t("import.balance"), meta: { class: { th: "text-right", td: "text-right tabular-nums" } } },
  { id: "category", header: t("transaction.category") },
  { id: "status", header: t("common.status") },
  { id: "duplicate", header: t("import.duplicate") },
  { id: "actions", header: "" },
];

const columns = computed(() => {
  const counts = detail.data.value?.counts;
  const withDuplicates = (counts?.duplicates ?? 0) > 0;
  return baseColumns.filter((column) => {
    if (column.id === "balance") {
      return !balanceHidden.value;
    }
    if (column.id === "duplicate") {
      return withDuplicates;
    }
    return true;
  });
});

const balanceHidden = computed(() => {
  const counts = detail.data.value?.counts;
  if (!counts || counts.total === 0) {
    return false;
  }
  return counts.null_balance / counts.total >= 0.8;
});

const accountContext = computed(() => {
  const item = detail.data.value;
  if (!item) {
    return "";
  }
  const name = item.account_name?.trim() ?? "";
  const bank = item.bank?.trim() ?? "";
  if (name !== "" && name.toLowerCase() !== bank.toLowerCase()) {
    return name;
  }
  const number = item.account_number?.trim() ?? "";
  return number.length > 4 ? number.slice(-4) : number;
});

const bulkItems = computed(() => [
  {
    label: t("import.acceptSelected"),
    icon: icons.check,
    disabled: readOnly.value || selectedCount.value === 0,
    onSelect: () => patchRows(selectedRows(), "accepted"),
  },
  {
    label: t("import.skipSelected"),
    icon: icons.close,
    disabled: readOnly.value || selectedCount.value === 0,
    onSelect: () => patchRows(selectedRows(), "skipped"),
  },
  { label: t("import.acceptAll"), icon: icons.check, disabled: readOnly.value, onSelect: () => void acceptAll() },
  {
    label: t("import.skipDuplicates"),
    icon: icons.close,
    disabled: readOnly.value,
    onSelect: () => void skipDuplicates(),
  },
]);

watch([statusFilter, duplicateOnly], () => {
  page.value = 1;
});

const statusOptions = computed(() => [
  { label: t("common.all"), value: "all" },
  { label: t("import.rowPending"), value: "pending" },
  { label: t("import.rowAccepted"), value: "accepted" },
  { label: t("import.rowSkipped"), value: "skipped" },
]);

const categoryOptions = computed(() => [
  { label: t("import.categoryNone"), value: NO_CATEGORY },
  ...(categories.data.value?.items ?? []).map((category) => ({ label: category.name, value: category.public_id })),
]);

const rows = computed(() => rowsQuery.data.value?.items ?? []);
const totalPages = computed(() => Math.max(1, Math.ceil((rowsQuery.data.value?.page.total ?? 0) / 100)));
const committed = computed(() => detail.data.value?.status === "committed");
const readOnly = computed(() => committed.value || detail.data.value?.status === "parsing");
const selectedLines = computed(() =>
  Object.entries(selection.value)
    .filter(([, checked]) => checked)
    .map(([line]) => Number(line)),
);
const selectedCount = computed(() => selectedLines.value.length);

function getRowId(row: ImportRow): string {
  return String(row.line_no);
}

function isSelected(row: ImportRow): boolean {
  return selection.value[getRowId(row)] === true;
}

function toggleRow(row: ImportRow, value: boolean): void {
  selection.value = { ...selection.value, [getRowId(row)]: value };
}

function selectedRows(): ImportRow[] {
  return rows.value.filter((row) => selectedLines.value.includes(row.line_no));
}

function patchRows(entries: ImportRow[], status: string): void {
  if (entries.length === 0) {
    return;
  }
  updateRows.mutate(
    {
      id: importId.value,
      rows: entries.map((row) => ({
        line_no: row.line_no,
        status,
        category_id: row.category_id ?? row.suggested_category_id ?? null,
      })),
    },
    { onSuccess: () => (selection.value = {}) },
  );
}

async function fetchAll(status?: string, duplicate?: boolean): Promise<ImportRow[]> {
  const collected: ImportRow[] = [];
  let current = 1;
  for (;;) {
    const params = new URLSearchParams({ page: String(current), per_page: "200" });
    if (status) {
      params.set("status", status);
    }
    if (duplicate !== undefined) {
      params.set("duplicate", String(duplicate));
    }
    const pageData = await requestJson(
      `/api/v1/imports/${importId.value}/rows?${params.toString()}`,
      importRowListSchema,
    );
    collected.push(...pageData.items);
    if (!pageData.page.has_next) {
      return collected;
    }
    current += 1;
  }
}

async function acceptAll(): Promise<void> {
  const pending = await fetchAll("pending");
  patchRows(pending, "accepted");
}

async function skipDuplicates(): Promise<void> {
  const duplicates = await fetchAll(undefined, true);
  patchRows(duplicates, "skipped");
}

function setCategory(row: ImportRow, value: string): void {
  updateRows.mutate({
    id: importId.value,
    rows: [{ line_no: row.line_no, status: row.status, category_id: value === NO_CATEGORY ? null : value }],
  });
}

function submitCommit(): void {
  commit.mutate({ id: importId.value, commitPending: false });
}

function submitRetry(): void {
  retry.mutate(
    { id: importId.value, bank: retryBank.value === AUTO_BANK ? "" : retryBank.value, password: retryPassword.value },
    { onSuccess: () => toast.add({ title: t("import.retryStarted"), duration: 4000 }) },
  );
}

function statusColor(status: string): "warning" | "success" | "neutral" {
  if (status === "accepted") {
    return "success";
  }
  return status === "pending" ? "warning" : "neutral";
}

function duplicateTooltip(row: ImportRow): string {
  const date = row.duplicate_posted_at ? shortDate(row.duplicate_posted_at) : t("common.emptyValue");
  const amount = row.duplicate_amount ? formatMoney(row.duplicate_amount) : t("common.emptyValue");
  return t("import.duplicateTooltip", { date, amount });
}

function statusLabel(status: string): string {
  if (status === "accepted") {
    return t("import.rowAccepted");
  }
  if (status === "skipped") {
    return t("import.rowSkipped");
  }
  return t("import.rowPending");
}

function back(): void {
  void router.push(`/budgets/${budgetId.value}/import`);
}
</script>

<template>
  <AppLayout :title="t('import.detailTitle')">
    <template #toolbar>
      <UDashboardToolbar>
        <template #left>
          <UButton color="neutral" variant="ghost" :icon="icons.previous" :label="t('import.back')" @click="back" />
        </template>
        <template #right>
          <UButton
            color="primary"
            :label="t('common.save')"
            :icon="icons.save"
            :loading="commit.isPending.value"
            :disabled="readOnly || detail.data.value?.counts.accepted === 0"
            @click="submitCommit" />
        </template>
      </UDashboardToolbar>
    </template>

    <div class="space-y-3 py-3">
      <UCard v-if="detail.data.value">
        <template #header>
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <h2 class="text-highlighted text-base font-semibold">
                {{ detail.data.value.bank ? detail.data.value.bank.toUpperCase() : t("import.bankUnknown") }}
                <template v-if="accountContext"> · {{ accountContext }}</template>
              </h2>
              <p class="text-muted text-xs">
                {{
                  detail.data.value.period_start ? shortDate(detail.data.value.period_start) : t("common.emptyValue")
                }}
                – {{ detail.data.value.period_end ? shortDate(detail.data.value.period_end) : t("common.emptyValue") }}
              </p>
            </div>
            <UBadge
              :color="importStatusColor(detail.data.value.status)"
              variant="subtle"
              :label="importStatusLabel(detail.data.value.status)" />
          </div>
        </template>
        <dl class="grid grid-cols-2 gap-3 text-sm sm:grid-cols-4">
          <div>
            <dt class="text-muted text-xs">{{ t("import.opening") }}</dt>
            <dd class="tabular-nums">
              {{ detail.data.value.opening ? formatMoney(detail.data.value.opening) : t("common.emptyValue") }}
            </dd>
          </div>
          <div>
            <dt class="text-muted text-xs">{{ t("import.closing") }}</dt>
            <dd class="tabular-nums">
              {{ detail.data.value.closing ? formatMoney(detail.data.value.closing) : t("common.emptyValue") }}
            </dd>
          </div>
          <div>
            <dt class="text-muted text-xs">{{ t("import.difference") }}</dt>
            <dd class="tabular-nums">
              {{ detail.data.value.difference ? formatMoney(detail.data.value.difference) : t("common.emptyValue") }}
            </dd>
          </div>
          <div>
            <dt class="text-muted text-xs">{{ t("import.rows") }}</dt>
            <dd class="tabular-nums">{{ detail.data.value.counts.total }}</dd>
          </div>
        </dl>
        <p v-if="balanceHidden" class="text-muted mt-3 text-xs">{{ t("import.balanceSummaryOnly") }}</p>
      </UCard>

      <UAlert
        v-if="detail.data.value?.status === 'failed'"
        color="error"
        variant="subtle"
        :icon="icons.error"
        :title="t('import.failedTitle')"
        :description="detail.data.value.error_code ?? t('common.error')">
        <template #actions>
          <div class="flex flex-wrap items-end gap-2">
            <USelectMenu
              v-model="retryBank"
              :items="[
                { label: t('import.bankAuto'), value: AUTO_BANK },
                { label: 'BCA', value: 'bca' },
                { label: 'BNI', value: 'bni' },
                { label: 'BRI', value: 'bri' },
                { label: 'Mandiri', value: 'mandiri' },
                { label: 'CIMB', value: 'cimb' },
                { label: 'Permata', value: 'permata' },
                { label: 'Danamon', value: 'danamon' },
                { label: 'Maybank', value: 'maybank' },
                { label: 'OCBC', value: 'ocbc' },
                { label: 'BJB', value: 'bjb' },
                { label: 'BPD DIY', value: 'bpddiy' },
                { label: 'BPR Kanti', value: 'kanti' },
              ]"
              label-key="label"
              value-key="value"
              class="w-40" />
            <UInput
              v-model="retryPassword"
              type="password"
              autocomplete="off"
              :placeholder="t('import.password')"
              class="w-40" />
            <UButton
              :label="t('import.retry')"
              :icon="icons.refresh"
              :loading="retry.isPending.value"
              @click="submitRetry" />
          </div>
        </template>
      </UAlert>

      <div class="flex flex-wrap items-center gap-2">
        <USelectMenu
          v-model="statusFilter"
          :items="statusOptions"
          :search-input="false"
          label-key="label"
          value-key="value"
          class="w-40" />
        <USwitch v-model="duplicateOnly" :label="t('import.duplicateOnly')" />
        <UDropdownMenu :items="bulkItems" :content="{ align: 'start' }">
          <UButton
            color="neutral"
            variant="outline"
            size="sm"
            :label="t('import.bulkActions')"
            :trailing-icon="icons.chevronDown"
            :disabled="readOnly" />
        </UDropdownMenu>
      </div>

      <div class="hidden overflow-x-auto lg:block">
        <UTable
          v-model:row-selection="selection"
          :get-row-id="getRowId"
          :data="rows"
          :columns="columns"
          :loading="rowsQuery.isPending.value"
          :empty="t('import.rowsEmpty')">
          <template #posted_at-cell="{ row }">
            <time :datetime="row.original.posted_at">{{ shortDate(row.original.posted_at) }}</time>
          </template>
          <template #description-cell="{ row }">
            <UTooltip :text="row.original.description">
              <div class="max-w-xs min-w-0">
                <p class="text-highlighted truncate">{{ row.original.payee || t("common.emptyValue") }}</p>
                <p class="text-muted truncate text-xs">{{ row.original.description }}</p>
              </div>
            </UTooltip>
          </template>
          <template #amount-cell="{ row }">
            <span :class="row.original.amount.startsWith('-') ? 'text-highlighted' : 'text-success'">
              {{ formatMoney(row.original.amount) }}
            </span>
          </template>
          <template #balance-cell="{ row }">
            <span>{{
              row.original.balance_after ? formatMoney(row.original.balance_after) : t("common.emptyValue")
            }}</span>
          </template>
          <template #category-cell="{ row }">
            <USelectMenu
              :model-value="row.original.category_id ?? NO_CATEGORY"
              :items="categoryOptions"
              label-key="label"
              value-key="value"
              search-input
              :disabled="readOnly"
              class="w-36"
              @update:model-value="(value: string) => setCategory(row.original, value)" />
            <p v-if="row.original.suggested_category_id && !row.original.category_id" class="text-muted mt-1 text-xs">
              {{ t("import.suggested") }}
            </p>
          </template>
          <template #status-cell="{ row }">
            <UBadge
              :color="statusColor(row.original.status)"
              variant="subtle"
              size="sm"
              :label="statusLabel(row.original.status)" />
          </template>
          <template #duplicate-cell="{ row }">
            <UTooltip v-if="row.original.duplicate_of_transaction_id" :text="duplicateTooltip(row.original)">
              <RouterLink :to="`/budgets/${budgetId}/transactions`">
                <UBadge color="warning" variant="subtle" size="sm" :label="t('import.duplicate')" />
              </RouterLink>
            </UTooltip>
          </template>
          <template #actions-cell="{ row }">
            <div class="flex justify-end gap-1">
              <UButton
                :icon="icons.check"
                color="success"
                variant="ghost"
                size="xs"
                :disabled="readOnly"
                :aria-label="t('import.rowAccepted')"
                @click="patchRows([row.original], 'accepted')" />
              <UButton
                :icon="icons.close"
                color="neutral"
                variant="ghost"
                size="xs"
                :disabled="readOnly"
                :aria-label="t('import.rowSkipped')"
                @click="patchRows([row.original], 'skipped')" />
              <UButton
                :icon="icons.undo"
                color="neutral"
                variant="ghost"
                size="xs"
                :disabled="readOnly"
                :aria-label="t('import.rowPending')"
                @click="patchRows([row.original], 'pending')" />
            </div>
          </template>
        </UTable>
      </div>

      <div class="lg:hidden">
        <UEmpty
          v-if="rows.length === 0 && !rowsQuery.isPending.value"
          :title="t('import.rowsEmpty')"
          :icon="icons.empty" />
        <div v-else class="border-default divide-default divide-y border-y">
          <SwipeRow
            v-for="row in rows"
            :key="row.line_no"
            :leading-label="readOnly ? undefined : t('import.actionAccept')"
            :leading-icon="icons.check"
            leading-color="success"
            :trailing-label="readOnly ? undefined : t('import.actionSkip')"
            :trailing-icon="icons.close"
            trailing-color="neutral"
            :disabled="readOnly"
            @leading="patchRows([row], 'accepted')"
            @trailing="patchRows([row], 'skipped')">
            <div class="space-y-2 px-4 py-3">
              <div class="flex items-start gap-3">
                <UCheckbox
                  :model-value="isSelected(row)"
                  :disabled="readOnly"
                  :aria-label="t('import.selectRow')"
                  @update:model-value="(value: boolean | 'indeterminate') => toggleRow(row, value === true)" />
                <div class="min-w-0 flex-1">
                  <div class="flex items-start justify-between gap-3">
                    <div class="min-w-0">
                      <p class="text-highlighted truncate text-sm font-semibold">
                        {{ row.payee || t("common.emptyValue") }}
                      </p>
                      <p class="text-muted truncate text-xs">{{ row.description }}</p>
                    </div>
                    <span
                      class="shrink-0 text-sm font-semibold tabular-nums"
                      :class="row.amount.startsWith('-') ? 'text-highlighted' : 'text-success'">
                      {{ formatMoney(row.amount) }}
                    </span>
                  </div>
                  <div class="text-muted mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
                    <time :datetime="row.posted_at">{{ shortDate(row.posted_at) }}</time>
                    <span v-if="row.balance_after" aria-hidden="true">·</span>
                    <span v-if="row.balance_after" class="tabular-nums">{{ formatMoney(row.balance_after) }}</span>
                    <UBadge
                      :color="statusColor(row.status)"
                      variant="subtle"
                      size="sm"
                      :label="statusLabel(row.status)" />
                    <UTooltip v-if="row.duplicate_of_transaction_id" :text="duplicateTooltip(row)">
                      <UBadge color="warning" variant="subtle" size="sm" :label="t('import.duplicate')" />
                    </UTooltip>
                  </div>
                </div>
              </div>
              <div class="flex flex-wrap items-end justify-between gap-2 pl-7">
                <div class="min-w-0 flex-1">
                  <USelectMenu
                    :model-value="row.category_id ?? NO_CATEGORY"
                    :items="categoryOptions"
                    label-key="label"
                    value-key="value"
                    search-input
                    :disabled="readOnly"
                    size="sm"
                    class="w-full max-w-56"
                    @update:model-value="(value: string) => setCategory(row, value)" />
                  <p v-if="row.suggested_category_id && !row.category_id" class="text-muted mt-1 text-xs">
                    {{ t("import.suggested") }}
                  </p>
                </div>
                <div class="flex shrink-0 items-center gap-1">
                  <UButton
                    :icon="icons.check"
                    color="success"
                    variant="ghost"
                    size="sm"
                    :disabled="readOnly"
                    :aria-label="t('import.rowAccepted')"
                    @click="patchRows([row], 'accepted')" />
                  <UButton
                    :icon="icons.close"
                    color="neutral"
                    variant="ghost"
                    size="sm"
                    :disabled="readOnly"
                    :aria-label="t('import.rowSkipped')"
                    @click="patchRows([row], 'skipped')" />
                  <UButton
                    :icon="icons.undo"
                    color="neutral"
                    variant="ghost"
                    size="sm"
                    :disabled="readOnly"
                    :aria-label="t('import.rowPending')"
                    @click="patchRows([row], 'pending')" />
                </div>
              </div>
            </div>
          </SwipeRow>
        </div>
      </div>

      <div class="flex items-center justify-between px-4">
        <p class="text-muted text-sm">{{ selectedLines.length }} {{ t("import.selected") }}</p>
        <UPagination v-model:page="page" :total="totalPages * 100" :items-per-page="100" />
      </div>

      <UAlert
        v-if="detail.data.value?.status === 'committed'"
        color="success"
        variant="subtle"
        :icon="icons.check"
        :title="t('import.committedTitle')" />
    </div>
  </AppLayout>
</template>
