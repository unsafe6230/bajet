<script setup lang="ts">
import { computed, ref } from "vue";

import SwipeRow from "@/components/SwipeRow.vue";
import { t } from "@/i18n/id";
import { useActiveBudgetId, useActiveBudgetSummary } from "@/lib/activeBudget";
import type { Attachment } from "@/lib/contracts/imports";
import { shortDate } from "@/lib/dates";
import { icons } from "@/lib/icons";
import { useBudgetsQuery } from "@/queries/budget";
import { useAttachmentsQuery, useDeleteAttachmentsMutation } from "@/queries/imports";

interface Column {
  id: string;
  header: string;
  meta?: { class?: { th?: string; td?: string } };
}

const columns: Column[] = [
  { id: "filename", header: t("settings.attachmentName") },
  {
    id: "byte_size",
    header: t("settings.attachmentSize"),
    meta: { class: { th: "text-right", td: "text-right tabular-nums" } },
  },
  { id: "created_at", header: t("common.date") },
];

const budgets = useBudgetsQuery();
const budgetId = useActiveBudgetId(budgets);
const page = ref(1);
const attachments = useAttachmentsQuery(budgetId, page);
const remove = useDeleteAttachmentsMutation(budgetId);

const selection = ref<Record<string, boolean>>({});
const confirmOpen = ref(false);
const deleteAll = ref(false);

const items = computed(() => attachments.data.value?.items ?? []);
const totalPages = computed(() => Math.max(1, Math.ceil((attachments.data.value?.page.total ?? 0) / 50)));
const selected = computed(() => items.value.filter((item) => selection.value[item.public_id]));
const selectedSize = computed(() => selected.value.reduce((sum, item) => sum + item.byte_size, 0));
const allSize = computed(() => items.value.reduce((sum, item) => sum + item.byte_size, 0));

function getRowId(row: Attachment): string {
  return row.public_id;
}

function openDelete(ids: string[], all: boolean): void {
  if (!all && ids.length === 0) {
    return;
  }
  deleteAll.value = all;
  confirmOpen.value = true;
}

function submitDelete(): void {
  remove.mutate(
    { ids: deleteAll.value ? [] : selected.value.map((item) => item.public_id), all: deleteAll.value },
    {
      onSuccess: () => {
        confirmOpen.value = false;
        selection.value = {};
      },
    },
  );
}

function fileSize(bytes: number): string {
  if (bytes < 1024) {
    return `${bytes} B`;
  }
  if (bytes < 1024 * 1024) {
    return `${(bytes / 1024).toFixed(1)} KB`;
  }
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}
</script>

<template>
  <UCard>
    <template #header>
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h2 class="text-highlighted text-sm font-semibold">{{ t("settings.attachments") }}</h2>
        <div class="flex gap-2">
          <UButton
            color="error"
            variant="outline"
            size="xs"
            :icon="icons.delete"
            :label="t('settings.deleteSelected')"
            :disabled="selected.length === 0"
            @click="
              openDelete(
                selected.map((item) => item.public_id),
                false,
              )
            " />
          <UButton
            color="error"
            variant="outline"
            size="xs"
            :icon="icons.delete"
            :label="t('settings.deleteAll')"
            :disabled="items.length === 0"
            @click="openDelete([], true)" />
        </div>
      </div>
    </template>

    <div class="hidden lg:block">
      <UTable
        v-model:row-selection="selection"
        :get-row-id="getRowId"
        :data="items"
        :columns="columns"
        :empty="t('settings.attachmentsEmpty')">
        <template #filename-cell="{ row }">
          <span class="text-highlighted">{{ row.original.filename }}</span>
        </template>
        <template #byte_size-cell="{ row }">
          <span>{{ fileSize(row.original.byte_size) }}</span>
        </template>
        <template #created_at-cell="{ row }">
          <time :datetime="row.original.created_at">{{ shortDate(row.original.created_at.slice(0, 10)) }}</time>
        </template>
      </UTable>
    </div>

    <div class="lg:hidden">
      <UEmpty v-if="items.length === 0" :title="t('settings.attachmentsEmpty')" :icon="icons.empty" variant="naked" />
      <ul v-else class="divide-default divide-y">
        <li v-for="item in items" :key="item.public_id">
          <SwipeRow
            :trailing-label="t('common.delete')"
            :trailing-icon="icons.delete"
            trailing-color="error"
            @trailing="openDelete([item.public_id], false)">
            <div class="flex items-start gap-3 px-4 py-3">
              <UCheckbox
                :model-value="selection[item.public_id] === true"
                :aria-label="t('settings.attachmentName')"
                @update:model-value="
                  (value: boolean | 'indeterminate') => (selection = { ...selection, [item.public_id]: value === true })
                " />
              <div class="min-w-0 flex-1">
                <p class="text-highlighted truncate text-sm font-medium">{{ item.filename }}</p>
                <p class="text-muted text-xs">
                  {{ fileSize(item.byte_size) }} · {{ shortDate(item.created_at.slice(0, 10)) }}
                </p>
              </div>
            </div>
          </SwipeRow>
        </li>
      </ul>
    </div>

    <div class="mt-4 flex items-center justify-between">
      <p class="text-muted text-sm">{{ t("settings.attachmentsTotal") }} · {{ fileSize(allSize) }}</p>
      <UPagination v-model:page="page" :total="totalPages * 50" :items-per-page="50" />
    </div>
  </UCard>

  <UModal v-model:open="confirmOpen" :title="t('settings.deleteAttachmentsTitle')" :dismissible="false">
    <template #body>
      <p class="text-muted text-sm">
        {{
          deleteAll
            ? t("settings.deleteAllBody", { count: items.length, size: fileSize(allSize) })
            : t("settings.deleteSomeBody", { count: selected.length, size: fileSize(selectedSize) })
        }}
      </p>
    </template>
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="confirmOpen = false" />
        <UButton color="error" :label="t('common.delete')" :loading="remove.isPending.value" @click="submitDelete" />
      </div>
    </template>
  </UModal>
</template>
