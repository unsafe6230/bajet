<script setup lang="ts">
import { computed, ref } from "vue";

import { t } from "@/i18n/id";
import { shortDate } from "@/lib/dates";
import { icons } from "@/lib/icons";
import { useCreateDeviceMutation, useDevicesQuery, useRevokeDeviceMutation } from "@/queries/ledger";

interface Column {
  id: string;
  header: string;
}

const columns: Column[] = [
  { id: "name", header: t("settings.deviceName") },
  { id: "platform", header: t("account.kind") },
  { id: "created_at", header: t("common.date") },
  { id: "actions", header: "" },
];

const devices = useDevicesQuery();
const createDevice = useCreateDeviceMutation();
const revokeDevice = useRevokeDeviceMutation();

const createOpen = ref(false);
const deviceName = ref("");
const devicePlatform = ref("desktop");
const createdToken = ref("");

const platformOptions = computed(() => [
  { label: t("settings.deviceDesktop"), value: "desktop" },
  { label: t("settings.deviceAndroid"), value: "android" },
  { label: t("settings.deviceIos"), value: "ios" },
  { label: t("settings.deviceCli"), value: "cli" },
]);

function openCreate(): void {
  deviceName.value = "";
  devicePlatform.value = "desktop";
  createdToken.value = "";
  createOpen.value = true;
}

function submitCreate(): void {
  if (deviceName.value.trim() === "") {
    return;
  }
  createDevice.mutate(
    { name: deviceName.value.trim(), platform: devicePlatform.value },
    { onSuccess: (data) => (createdToken.value = data.token) },
  );
}

function platformLabel(value: string): string {
  return platformOptions.value.find((entry) => entry.value === value)?.label ?? value;
}
</script>

<template>
  <UCard>
    <template #header>
      <div class="flex items-center justify-between">
        <h2 class="text-highlighted text-sm font-semibold">{{ t("settings.devices") }}</h2>
        <UButton :icon="icons.add" :label="t('settings.createToken')" size="xs" @click="openCreate" />
      </div>
    </template>

    <UTable :data="devices.data.value?.items ?? []" :columns="columns" :empty="t('common.empty')">
      <template #name-cell="{ row }">
        <span class="text-highlighted">{{ row.original.name }}</span>
      </template>
      <template #platform-cell="{ row }">
        <span class="text-muted text-xs">{{ platformLabel(row.original.platform) }}</span>
      </template>
      <template #created_at-cell="{ row }">
        <time :datetime="row.original.created_at">{{ shortDate(row.original.created_at.slice(0, 10)) }}</time>
      </template>
      <template #actions-cell="{ row }">
        <div class="flex justify-end">
          <UButton
            :icon="icons.delete"
            color="error"
            variant="ghost"
            size="xs"
            :aria-label="`${t('settings.revoke')} ${row.original.name}`"
            @click="revokeDevice.mutate(row.original.public_id)" />
        </div>
      </template>
    </UTable>
  </UCard>

  <UModal v-model:open="createOpen" :title="t('settings.createToken')" :dismissible="false">
    <template #body>
      <div class="space-y-4">
        <UFormField :label="t('settings.deviceName')" required>
          <UInput v-model="deviceName" autofocus class="w-full" />
        </UFormField>
        <UFormField :label="t('account.kind')">
          <USelectMenu
            v-model="devicePlatform"
            :items="platformOptions"
            label-key="label"
            value-key="value"
            class="w-full" />
        </UFormField>
        <UAlert
          v-if="createdToken"
          color="success"
          variant="subtle"
          :icon="icons.check"
          :title="t('settings.tokenOnce', { token: createdToken })" />
      </div>
    </template>
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton color="neutral" variant="ghost" :label="t('common.close')" @click="createOpen = false" />
        <UButton :label="t('settings.createToken')" :loading="createDevice.isPending.value" @click="submitCreate" />
      </div>
    </template>
  </UModal>
</template>
