<script setup lang="ts">
import { computed, ref } from "vue";

import SwipeRow from "@/components/SwipeRow.vue";
import { t } from "@/i18n/id";
import type { BackupFile } from "@/lib/contracts/backup";
import { icons } from "@/lib/icons";
import {
  useBackupStatusQuery,
  useCreateBackupMutation,
  useDeleteBackupMutation,
  usePruneBackupsMutation,
} from "@/queries/backup";

interface Column {
  id: string;
  header: string;
  meta?: { class?: { th?: string; td?: string } };
}

const columns: Column[] = [
  { id: "filename", header: t("settings.backupName") },
  {
    id: "size_bytes",
    header: t("settings.backupSize"),
    meta: { class: { th: "hidden text-right sm:table-cell", td: "hidden text-right tabular-nums sm:table-cell" } },
  },
  {
    id: "created_at",
    header: t("common.date"),
    meta: { class: { th: "hidden md:table-cell", td: "hidden md:table-cell" } },
  },
  { id: "actions", header: "" },
];

const status = useBackupStatusQuery();
const createBackup = useCreateBackupMutation();
const pruneBackups = usePruneBackupsMutation();
const deleteBackup = useDeleteBackupMutation();
const keep = ref(5);
const confirmFilename = ref("");
const deleteOpen = computed({
  get: () => confirmFilename.value !== "",
  set: (open: boolean) => {
    if (!open) {
      confirmFilename.value = "";
    }
  },
});

const backups = computed<BackupFile[]>(() => status.data.value?.backups ?? []);
const running = computed(() => status.data.value?.running === true || createBackup.isPending.value);

function formatBytes(bytes: number): string {
  if (bytes < 1024) {
    return `${bytes} B`;
  }
  if (bytes < 1024 * 1024) {
    return `${(bytes / 1024).toFixed(1)} KB`;
  }
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

function dateLabel(value: string): string {
  const parsed = new Date(value);
  if (Number.isNaN(parsed.getTime())) {
    return value;
  }
  return parsed.toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" });
}

function downloadUrl(filename: string): string {
  return `/api/v1/backup/${encodeURIComponent(filename)}`;
}

function create(): void {
  createBackup.mutate();
}

function prune(): void {
  pruneBackups.mutate(keep.value);
}

function download(filename: string): void {
  window.location.assign(downloadUrl(filename));
}

function confirmDelete(filename: string): void {
  confirmFilename.value = filename;
}

function submitDelete(): void {
  if (!confirmFilename.value) {
    return;
  }
  deleteBackup.mutate(confirmFilename.value, {
    onSuccess: () => {
      confirmFilename.value = "";
    },
  });
}
</script>

<template>
  <UCard>
    <template #header>
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h2 class="text-highlighted text-sm font-semibold">{{ t("settings.backup") }}</h2>
        <div class="flex flex-wrap gap-2">
          <UButton
            color="neutral"
            variant="outline"
            :icon="icons.import"
            :label="t('settings.exportCsv')"
            tag="a"
            href="/api/v1/export?format=csv" />
          <UButton
            color="neutral"
            variant="outline"
            :icon="icons.copy"
            :label="t('settings.exportJson')"
            tag="a"
            href="/api/v1/export?format=json" />
        </div>
      </div>
    </template>

    <dl class="grid gap-3 text-sm sm:grid-cols-3">
      <div>
        <dt class="text-muted text-xs">{{ t("settings.backupDatabase") }}</dt>
        <dd class="text-highlighted tabular-nums">{{ formatBytes(status.data.value?.database_bytes ?? 0) }}</dd>
      </div>
      <div>
        <dt class="text-muted text-xs">{{ t("settings.backupAttachments") }}</dt>
        <dd class="text-highlighted tabular-nums">
          {{ status.data.value?.attachment_count ?? 0 }} · {{ formatBytes(status.data.value?.attachment_bytes ?? 0) }}
        </dd>
      </div>
      <div>
        <dt class="text-muted text-xs">{{ t("settings.backupSchema") }}</dt>
        <dd class="text-highlighted tabular-nums">{{ status.data.value?.schema_version ?? "—" }}</dd>
      </div>
    </dl>

    <div class="mt-4 flex flex-wrap items-center gap-2">
      <UButton
        :icon="icons.backup"
        :label="t('settings.backupNow')"
        :loading="createBackup.isPending.value"
        :disabled="running"
        @click="create" />
      <UBadge v-if="running" color="info" variant="subtle" :label="t('settings.backupRunning')" />
      <span v-if="status.data.value?.last_backup_at" class="text-muted text-xs">
        {{ t("settings.backupLast") }}: {{ dateLabel(status.data.value.last_backup_at) }}
      </span>
    </div>

    <div class="mt-4 hidden lg:block">
      <UTable :data="backups" :columns="columns" :empty="t('settings.backupEmpty')">
        <template #filename-cell="{ row }">
          <span class="text-highlighted block max-w-48 truncate sm:max-w-64">{{ row.original.filename }}</span>
        </template>
        <template #size_bytes-cell="{ row }">
          <span>{{ formatBytes(row.original.size_bytes) }}</span>
        </template>
        <template #created_at-cell="{ row }">
          <time :datetime="row.original.created_at">{{ dateLabel(row.original.created_at) }}</time>
        </template>
        <template #actions-cell="{ row }">
          <div class="flex justify-end gap-1">
            <UButton
              size="xs"
              color="neutral"
              variant="ghost"
              :icon="icons.down"
              :aria-label="t('settings.backupDownload')"
              tag="a"
              :href="downloadUrl(row.original.filename)"
              :download="row.original.filename" />
            <UButton
              size="xs"
              color="error"
              variant="ghost"
              :icon="icons.delete"
              :aria-label="t('settings.backupDelete')"
              @click="confirmDelete(row.original.filename)" />
          </div>
        </template>
      </UTable>
    </div>

    <div class="mt-4 lg:hidden">
      <UEmpty v-if="backups.length === 0" :title="t('settings.backupEmpty')" :icon="icons.empty" variant="naked" />
      <div v-else class="divide-default border-default divide-y border-y">
        <SwipeRow
          v-for="backup in backups"
          :key="backup.filename"
          :leading-label="t('settings.backupDownload')"
          :leading-icon="icons.down"
          leading-color="primary"
          :trailing-label="t('settings.backupDelete')"
          :trailing-icon="icons.delete"
          trailing-color="error"
          @leading="download(backup.filename)"
          @trailing="confirmDelete(backup.filename)">
          <div class="space-y-0.5 px-4 py-3">
            <p class="text-highlighted truncate text-sm font-medium">{{ backup.filename }}</p>
            <p class="text-muted text-xs">{{ formatBytes(backup.size_bytes) }} · {{ dateLabel(backup.created_at) }}</p>
          </div>
        </SwipeRow>
      </div>
    </div>

    <div class="mt-4 flex flex-wrap items-end gap-2">
      <UFormField :label="t('settings.backupKeep')" class="w-48">
        <UInputNumber v-model="keep" :min="1" :max="100" />
      </UFormField>
      <UButton
        color="neutral"
        variant="outline"
        :icon="icons.delete"
        :label="t('settings.backupPrune')"
        :loading="pruneBackups.isPending.value"
        :disabled="backups.length === 0"
        @click="prune" />
    </div>
  </UCard>

  <UModal v-model:open="deleteOpen" :title="t('settings.backupDeleteTitle')" :dismissible="false">
    <template #body>
      <p class="text-muted text-sm">{{ t("settings.backupDeleteBody", { name: confirmFilename }) }}</p>
    </template>
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="confirmFilename = ''" />
        <UButton
          color="error"
          :label="t('common.delete')"
          :loading="deleteBackup.isPending.value"
          @click="submitDelete" />
      </div>
    </template>
  </UModal>
</template>
