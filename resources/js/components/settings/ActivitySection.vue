<script setup lang="ts">
import { computed, ref } from "vue";

import { t } from "@/i18n/id";
import type { AuditEvent } from "@/lib/contracts/settings";
import { relativeTime } from "@/lib/dates";
import { useAuditQuery } from "@/queries/ledger";

interface Column {
  id: string;
  header: string;
}

const columns: Column[] = [
  { id: "created_at", header: t("settings.activityTime") },
  { id: "action", header: t("settings.activityAction") },
  { id: "actor", header: t("settings.activityActor") },
  { id: "device", header: t("settings.activityDevice") },
  { id: "ip", header: t("settings.activityIp") },
];

const ALL_ACTIONS = "__all";

const action = ref(ALL_ACTIONS);
const page = ref(1);
const audit = useAuditQuery(
  computed(() => (action.value === ALL_ACTIONS ? "" : action.value)),
  page,
);

const actionOptions = computed(() => [
  { label: t("common.all"), value: ALL_ACTIONS },
  { label: t("settings.actionAuthLogin"), value: "auth.login" },
  { label: t("settings.actionAuthLoginFailed"), value: "auth.login_failed" },
  { label: t("settings.actionDevicePaired"), value: "device.paired" },
  { label: t("settings.actionDeviceRotated"), value: "device.rotated" },
  { label: t("settings.actionDeviceRevoked"), value: "device.revoked" },
  { label: t("settings.actionImportCommitted"), value: "import.committed" },
  { label: t("settings.actionImportFailed"), value: "import.failed" },
  { label: t("settings.actionMemberAdded"), value: "budget.member_added" },
  { label: t("settings.actionMemberRemoved"), value: "budget.member_removed" },
]);

const total = computed(() => audit.data.value?.page.total ?? 0);

function actionLabel(value: string): string {
  return actionOptions.value.find((entry) => entry.value === value)?.label ?? value;
}

function changed(value: string): void {
  action.value = value || ALL_ACTIONS;
  page.value = 1;
}

function actor(event: AuditEvent): string {
  return event.actor || t("common.emptyValue");
}

function device(event: AuditEvent): string {
  return event.device || t("common.emptyValue");
}
</script>

<template>
  <UCard>
    <template #header>
      <div class="flex flex-wrap items-center justify-between gap-3">
        <h2 class="text-highlighted text-sm font-semibold">{{ t("settings.activity") }}</h2>
        <USelectMenu
          :model-value="action"
          :items="actionOptions"
          label-key="label"
          value-key="value"
          class="w-56"
          :aria-label="t('settings.activityFilter')"
          @update:model-value="changed" />
      </div>
    </template>

    <div class="overflow-x-auto">
      <UTable :data="audit.data.value?.items ?? []" :columns="columns" :empty="t('settings.activityEmpty')">
        <template #created_at-cell="{ row }">
          <time :datetime="row.original.created_at">{{ relativeTime(row.original.created_at) }}</time>
        </template>
        <template #action-cell="{ row }">
          <UBadge color="neutral" variant="subtle" :label="actionLabel(row.original.action)" />
        </template>
        <template #actor-cell="{ row }">
          <span class="text-default">{{ actor(row.original) }}</span>
        </template>
        <template #device-cell="{ row }">
          <span class="text-muted">{{ device(row.original) }}</span>
        </template>
        <template #ip-cell="{ row }">
          <span class="text-muted font-mono text-xs">{{ row.original.ip || t("common.emptyValue") }}</span>
        </template>
      </UTable>
    </div>

    <div v-if="total > 0" class="mt-4 flex justify-end">
      <UPagination v-model:page="page" :total="total" :items-per-page="25" />
    </div>
  </UCard>
</template>
