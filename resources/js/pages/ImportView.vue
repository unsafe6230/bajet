<script setup lang="ts">
import { useToast } from "@nuxt/ui/composables/useToast";
import { computed, ref } from "vue";
import { useRouter } from "vue-router";

import SwipeRow from "@/components/SwipeRow.vue";
import UndoButtons from "@/components/undo/UndoButtons.vue";
import { t } from "@/i18n/id";
import AppLayout from "@/layouts/AppLayout.vue";
import { useRouteBudgetId } from "@/lib/budgetRoute";
import type { ImportRecord } from "@/lib/contracts/imports";
import { shortDate } from "@/lib/dates";
import { isPlatformError } from "@/lib/http";
import { icons } from "@/lib/icons";
import { isDesktop, pickPdf, pickedPdfToFile } from "@/lib/platform";
import { useBudgetsQuery } from "@/queries/budget";
import {
  importErrorMessage,
  importStatusColor,
  importStatusLabel,
  useDeleteImportMutation,
  useImportsQuery,
  useRetryImportMutation,
  useUploadImportMutation,
} from "@/queries/imports";
import { useAccountsQuery } from "@/queries/ledger";

interface Column {
  id: string;
  header: string;
  meta?: { class?: { th?: string; td?: string } };
}

interface AccountOption {
  label: string;
  value: string;
}

const columns: Column[] = [
  { id: "created_at", header: t("common.date") },
  { id: "bank", header: t("import.bank") },
  {
    id: "account",
    header: t("transaction.account"),
    meta: { class: { th: "hidden md:table-cell", td: "hidden md:table-cell" } },
  },
  { id: "row_count", header: t("import.rows"), meta: { class: { th: "text-right", td: "text-right tabular-nums" } } },
  { id: "status", header: t("common.status") },
  { id: "actions", header: "" },
];

const router = useRouter();
const toast = useToast();
const budgets = useBudgetsQuery();
const budgetId = useRouteBudgetId();
const accounts = useAccountsQuery(budgetId);
const page = ref(1);
const imports = useImportsQuery(budgetId, page);
const upload = useUploadImportMutation(budgetId);
const retry = useRetryImportMutation(budgetId);
const remove = useDeleteImportMutation(budgetId);

const accountOptions = computed<AccountOption[]>(() =>
  (accounts.data.value?.items ?? []).map((account) => ({ label: account.name, value: account.public_id })),
);
const totalPages = computed(() => Math.max(1, Math.ceil((imports.data.value?.page.total ?? 0) / 50)));

const desktop = isDesktop();
const uploadOpen = ref(false);
const picking = ref(false);
const file = ref<File | null>(null);
const uploadAccount = ref("");
const uploadPassword = ref("");
const uploadError = ref("");

const retryOpen = ref(false);
const retryTarget = ref<ImportRecord | null>(null);
const AUTO_BANK = "auto";
const retryBank = ref(AUTO_BANK);
const retryPassword = ref("");

const deleteOpen = ref(false);
const deleteTarget = ref<ImportRecord | null>(null);

const bankOptions = computed(() => [
  { label: t("import.bankAuto"), value: AUTO_BANK },
  { label: "BCA", value: "bca" },
  { label: "BNI", value: "bni" },
  { label: "BRI", value: "bri" },
  { label: "Mandiri", value: "mandiri" },
  { label: "CIMB", value: "cimb" },
  { label: "Permata", value: "permata" },
  { label: "Danamon", value: "danamon" },
  { label: "Maybank", value: "maybank" },
  { label: "OCBC", value: "ocbc" },
  { label: "BJB", value: "bjb" },
  { label: "BPD DIY", value: "bpddiy" },
  { label: "BPR Kanti", value: "kanti" },
]);

function openUpload(): void {
  file.value = null;
  uploadAccount.value = accountOptions.value[0]?.value ?? "";
  uploadPassword.value = "";
  uploadError.value = "";
  uploadOpen.value = true;
}

async function choosePdf(): Promise<void> {
  uploadError.value = "";
  picking.value = true;
  try {
    const picked = await pickPdf();
    if (picked === null) {
      return;
    }
    file.value = await pickedPdfToFile(picked);
  } catch (cause) {
    uploadError.value =
      isPlatformError(cause) && cause.code === "file_too_large" ? t("import.errorTooLarge") : t("import.pickFailed");
  } finally {
    picking.value = false;
  }
}

function submitUpload(): void {
  uploadError.value = "";
  if (!file.value || uploadAccount.value === "") {
    uploadError.value = t("import.uploadMissing");
    return;
  }
  upload.mutate(
    { file: file.value, accountId: uploadAccount.value, password: uploadPassword.value },
    {
      onSuccess: () => {
        uploadOpen.value = false;
        toast.add({ title: t("import.uploaded"), duration: 4000 });
      },
      onError: (cause) => {
        uploadError.value = importErrorMessage(cause);
      },
    },
  );
}

function openRetry(item: ImportRecord): void {
  retryTarget.value = item;
  retryBank.value = item.bank ?? AUTO_BANK;
  retryPassword.value = "";
  retryOpen.value = true;
}

function submitRetry(): void {
  if (!retryTarget.value) {
    return;
  }
  retry.mutate(
    {
      id: retryTarget.value.public_id,
      bank: retryBank.value === AUTO_BANK ? "" : retryBank.value,
      password: retryPassword.value,
    },
    { onSuccess: () => (retryOpen.value = false) },
  );
}

function openDelete(item: ImportRecord): void {
  deleteTarget.value = item;
  deleteOpen.value = true;
}

function submitDelete(): void {
  if (!deleteTarget.value) {
    return;
  }
  remove.mutate(deleteTarget.value.public_id, { onSuccess: () => (deleteOpen.value = false) });
}

function open(item: ImportRecord): void {
  void router.push(`/${budgetId.value}/import/${item.public_id}`);
}

function bankName(item: ImportRecord): string {
  return item.bank ? item.bank.toUpperCase() : t("import.bankUnknown");
}
</script>

<template>
  <AppLayout :title="t('import.title')" hide-navbar>
    <template #toolbar>
      <header class="bajet-page-header px-4 py-3 sm:px-5">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <h1 class="text-highlighted text-xl font-semibold">{{ t("import.title") }}</h1>
          <div class="flex items-center gap-2">
            <UndoButtons class="hidden lg:flex" />
            <UButton
              :icon="icons.import"
              :label="t('import.upload')"
              :disabled="accountOptions.length === 0"
              @click="openUpload" />
          </div>
        </div>
      </header>
    </template>

    <div class="space-y-3 py-3">
      <div class="hidden lg:block">
        <UTable
          :data="imports.data.value?.items ?? []"
          :columns="columns"
          :loading="imports.isPending.value"
          :empty="t('import.empty')">
          <template #created_at-cell="{ row }">
            <time :datetime="row.original.created_at">{{ shortDate(row.original.created_at.slice(0, 10)) }}</time>
          </template>
          <template #bank-cell="{ row }">
            <span class="text-highlighted">{{ bankName(row.original) }}</span>
          </template>
          <template #account-cell="{ row }">
            <span class="text-muted">{{ row.original.account_name ?? t("common.emptyValue") }}</span>
          </template>
          <template #row_count-cell="{ row }">
            <span>{{ row.original.row_count }}</span>
          </template>
          <template #status-cell="{ row }">
            <div class="flex items-center gap-2">
              <UBadge
                :color="importStatusColor(row.original.status)"
                variant="subtle"
                size="sm"
                :label="importStatusLabel(row.original.status)" />
              <UProgress v-if="row.original.status === 'parsing'" size="xs" class="w-16" />
            </div>
          </template>
          <template #actions-cell="{ row }">
            <div class="flex justify-end gap-1">
              <UButton
                color="neutral"
                variant="ghost"
                size="xs"
                :icon="icons.next"
                :label="t('import.open')"
                @click="open(row.original)" />
              <UButton
                v-if="row.original.status === 'failed'"
                color="neutral"
                variant="ghost"
                size="xs"
                :icon="icons.refresh"
                :label="t('import.retry')"
                @click="openRetry(row.original)" />
              <UButton
                color="error"
                variant="ghost"
                size="xs"
                :icon="icons.delete"
                :aria-label="t('common.delete')"
                @click="openDelete(row.original)" />
            </div>
          </template>
        </UTable>
      </div>

      <div class="lg:hidden">
        <UEmpty
          v-if="(imports.data.value?.items ?? []).length === 0 && !imports.isPending.value"
          :title="t('import.empty')"
          :icon="icons.empty" />
        <div v-else class="border-default divide-default divide-y border-y">
          <SwipeRow
            v-for="item in imports.data.value?.items ?? []"
            :key="item.public_id"
            :leading-label="t('import.open')"
            :leading-icon="icons.next"
            leading-color="primary"
            :trailing-label="t('common.delete')"
            :trailing-icon="icons.delete"
            trailing-color="error"
            @leading="open(item)"
            @trailing="openDelete(item)">
            <div class="space-y-1.5 px-4 py-3">
              <div class="flex items-start justify-between gap-3">
                <p class="text-highlighted min-w-0 truncate text-sm font-semibold">{{ bankName(item) }}</p>
                <UBadge
                  :color="importStatusColor(item.status)"
                  variant="subtle"
                  size="sm"
                  :label="importStatusLabel(item.status)" />
              </div>
              <p class="text-muted text-xs">
                {{ shortDate(item.created_at.slice(0, 10)) }} · {{ item.row_count }} {{ t("import.rows") }} ·
                {{ item.account_name ?? t("common.emptyValue") }}
              </p>
              <div class="flex flex-wrap items-center gap-1.5">
                <UProgress v-if="item.status === 'parsing'" size="xs" class="w-20" />
                <UButton
                  v-if="item.status === 'failed'"
                  color="neutral"
                  variant="ghost"
                  size="xs"
                  :icon="icons.refresh"
                  :label="t('import.retry')"
                  @click="openRetry(item)" />
                <UButton
                  color="neutral"
                  variant="ghost"
                  size="xs"
                  :icon="icons.next"
                  :label="t('import.open')"
                  @click="open(item)" />
              </div>
            </div>
          </SwipeRow>
        </div>
      </div>

      <div class="flex items-center justify-between">
        <p class="text-muted text-sm">{{ imports.data.value?.page.total ?? 0 }} {{ t("import.count") }}</p>
        <UPagination v-model:page="page" :total="totalPages * 50" :items-per-page="50" />
      </div>
    </div>

    <UModal v-model:open="uploadOpen" :title="t('import.uploadTitle')" :dismissible="false">
      <template #body>
        <UForm :state="{ file, account: uploadAccount, password: uploadPassword }" class="space-y-4">
          <UFormField :label="t('import.file')" required>
            <div v-if="desktop" class="flex items-center gap-3">
              <UButton
                :icon="icons.import"
                :label="t('import.choosePdf')"
                :loading="picking"
                color="neutral"
                variant="outline"
                @click="choosePdf" />
              <span class="text-muted min-w-0 truncate text-sm">{{ file?.name ?? t("import.fileHint") }}</span>
            </div>
            <UFileUpload
              v-else
              v-model="file"
              accept=".pdf,application/pdf"
              :label="t('import.fileHint')"
              :description="t('import.fileLimit')"
              class="w-full" />
          </UFormField>
          <UFormField :label="t('transaction.account')" required>
            <USelectMenu
              v-model="uploadAccount"
              :items="accountOptions"
              label-key="label"
              value-key="value"
              class="w-full" />
          </UFormField>
          <UFormField :label="t('import.password')">
            <UInput
              v-model="uploadPassword"
              type="password"
              autocomplete="off"
              :placeholder="t('import.passwordHint')"
              class="w-full" />
          </UFormField>
          <UAlert v-if="uploadError" color="error" variant="subtle" :icon="icons.error" :title="uploadError" />
        </UForm>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="uploadOpen = false" />
          <UButton
            :label="t('import.upload')"
            :loading="upload.isPending.value"
            :disabled="!file || uploadAccount === ''"
            @click="submitUpload" />
        </div>
      </template>
    </UModal>

    <UModal v-model:open="retryOpen" :title="t('import.retryTitle')" :dismissible="false">
      <template #body>
        <div class="space-y-4">
          <UFormField :label="t('import.bank')">
            <USelectMenu v-model="retryBank" :items="bankOptions" label-key="label" value-key="value" class="w-full" />
          </UFormField>
          <UFormField :label="t('import.password')">
            <UInput v-model="retryPassword" type="password" autocomplete="off" class="w-full" />
          </UFormField>
        </div>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="retryOpen = false" />
          <UButton :label="t('import.retry')" :loading="retry.isPending.value" @click="submitRetry" />
        </div>
      </template>
    </UModal>

    <UModal v-model:open="deleteOpen" :title="t('import.deleteTitle')" :dismissible="false">
      <template #body>
        <p class="text-muted text-sm">{{ t("import.deleteBody") }}</p>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="deleteOpen = false" />
          <UButton color="error" :label="t('common.delete')" :loading="remove.isPending.value" @click="submitDelete" />
        </div>
      </template>
    </UModal>
  </AppLayout>
</template>
