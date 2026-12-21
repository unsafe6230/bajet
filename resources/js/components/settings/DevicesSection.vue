<script setup lang="ts">
import { useToast } from "@nuxt/ui/composables/useToast";
import { computed, onUnmounted, ref } from "vue";

import SwipeRow from "@/components/SwipeRow.vue";
import { t } from "@/i18n/id";
import type { Device, Pairing } from "@/lib/contracts/settings";
import { relativeTime } from "@/lib/dates";
import { icons } from "@/lib/icons";
import {
  useCancelPairingMutation,
  useCreatePairingMutation,
  useDevicesQuery,
  usePairingsQuery,
  useRevokeDeviceMutation,
  useRotateDeviceMutation,
} from "@/queries/ledger";

interface Column {
  id: string;
  header: string;
  meta?: { class?: { th?: string; td?: string } };
}

const columns: Column[] = [
  { id: "label", header: t("settings.deviceName") },
  { id: "platform", header: t("settings.pairingPlatform") },
  {
    id: "scopes",
    header: t("settings.scopes"),
    meta: { class: { th: "hidden md:table-cell", td: "hidden md:table-cell" } },
  },
  { id: "last_used_at", header: t("settings.lastUsed") },
  { id: "actions", header: "" },
];

const toast = useToast();
const devices = useDevicesQuery();
const activeDevices = computed(() => (devices.data.value?.items ?? []).filter((device) => device.revoked_at === null));
const pairings = usePairingsQuery();
const createPairing = useCreatePairingMutation();
const cancelPairing = useCancelPairingMutation();
const rotateDevice = useRotateDeviceMutation();
const revokeDevice = useRevokeDeviceMutation();

const connectOpen = ref(false);
const platform = ref("desktop");
const label = ref("");
const created = ref<{ code: string; expires_at: string } | null>(null);
const secondsLeft = ref(0);
let timer: ReturnType<typeof setInterval> | undefined;

const tokenOpen = ref(false);
const rotatedToken = ref("");
const rotatedName = ref("");
const revokeOpen = ref(false);
const revokeTarget = ref<Device | null>(null);

const platformOptions = computed(() => [
  { label: t("settings.deviceDesktop"), value: "desktop" },
  { label: t("settings.deviceMobile"), value: "mobile" },
  { label: t("settings.deviceWeb"), value: "web" },
  { label: t("settings.deviceCli"), value: "cli" },
]);

const progress = computed(() => Math.round((secondsLeft.value / 300) * 100));

function platformLabel(value: string): string {
  return platformOptions.value.find((entry) => entry.value === value)?.label ?? value;
}

function scopeLabel(scope: string): string {
  if (scope === "budget:write") {
    return t("settings.scopeWrite");
  }
  if (scope === "import:write") {
    return t("settings.scopeImport");
  }
  return t("settings.scopeRead");
}

function lastUsed(value: string | null): string {
  return value ? relativeTime(value) : t("settings.neverUsed");
}

function stopTimer(): void {
  if (timer !== undefined) {
    clearInterval(timer);
    timer = undefined;
  }
}

function startTimer(expiresAt: string): void {
  stopTimer();
  const expires = new Date(expiresAt).getTime();
  const tick = (): void => {
    secondsLeft.value = Math.max(0, Math.ceil((expires - Date.now()) / 1000));
    if (secondsLeft.value === 0) {
      stopTimer();
    }
  };
  tick();
  timer = setInterval(tick, 1000);
}

onUnmounted(stopTimer);

function openConnect(): void {
  platform.value = "desktop";
  label.value = "";
  created.value = null;
  secondsLeft.value = 0;
  stopTimer();
  connectOpen.value = true;
}

function submitConnect(): void {
  if (label.value.trim() === "") {
    return;
  }
  createPairing.mutate(
    { platform: platform.value, label: label.value.trim() },
    {
      onSuccess: (data) => {
        created.value = data;
        startTimer(data.expires_at);
      },
    },
  );
}

function copyCode(): void {
  if (!created.value) {
    return;
  }
  void navigator.clipboard.writeText(created.value.code);
  toast.add({ title: t("settings.copied"), duration: 2500 });
}

function copyToken(): void {
  void navigator.clipboard.writeText(rotatedToken.value);
  toast.add({ title: t("settings.copied"), duration: 2500 });
}

function openRotate(device: Device): void {
  rotateDevice.mutate(device.public_id, {
    onSuccess: (data) => {
      rotatedToken.value = data.token;
      rotatedName.value = data.device.label || data.device.name;
      tokenOpen.value = true;
    },
  });
}

function openRevoke(device: Device): void {
  revokeTarget.value = device;
  revokeOpen.value = true;
}

function submitRevoke(): void {
  if (!revokeTarget.value) {
    return;
  }
  revokeDevice.mutate(revokeTarget.value.public_id, {
    onSuccess: () => {
      revokeOpen.value = false;
      revokeTarget.value = null;
      toast.add({ title: t("settings.deviceRevoked"), duration: 3000 });
    },
  });
}

function actionsFor(device: Device) {
  return [
    { label: t("settings.rotate"), icon: icons.refresh, onSelect: () => openRotate(device) },
    { label: t("settings.revoke"), icon: icons.delete, color: "error" as const, onSelect: () => openRevoke(device) },
  ];
}

function cancel(pairing: Pairing): void {
  cancelPairing.mutate(pairing.public_id);
}
</script>

<template>
  <UCard>
    <template #header>
      <div class="flex items-center justify-between gap-3">
        <h2 class="text-highlighted text-sm font-semibold">{{ t("settings.devices") }}</h2>
        <UButton :icon="icons.add" :label="t('settings.connectDevice')" size="xs" @click="openConnect" />
      </div>
    </template>

    <div class="hidden overflow-x-auto lg:block">
      <UTable
        :data="activeDevices"
        :columns="columns"
        :ui="{ th: 'px-2 sm:px-3', td: 'px-2 sm:px-3' }"
        :empty="t('common.empty')">
        <template #label-cell="{ row }">
          <span class="text-highlighted">{{ row.original.label || row.original.name }}</span>
        </template>
        <template #platform-cell="{ row }">
          <UBadge color="neutral" variant="subtle" :label="platformLabel(row.original.platform)" />
        </template>
        <template #scopes-cell="{ row }">
          <div class="flex flex-wrap gap-1">
            <UBadge
              v-for="scope in row.original.scopes"
              :key="scope"
              color="primary"
              variant="subtle"
              size="sm"
              :label="scopeLabel(scope)" />
          </div>
        </template>
        <template #last_used_at-cell="{ row }">
          <time :datetime="row.original.last_used_at ?? row.original.created_at">{{
            lastUsed(row.original.last_used_at)
          }}</time>
        </template>
        <template #actions-cell="{ row }">
          <div class="flex justify-end">
            <UDropdownMenu :items="actionsFor(row.original)" :content="{ align: 'end' }">
              <UButton
                :icon="icons.more"
                color="neutral"
                variant="ghost"
                size="xs"
                :aria-label="`${t('settings.deviceName')} ${row.original.label}`" />
            </UDropdownMenu>
          </div>
        </template>
      </UTable>
    </div>

    <div class="lg:hidden">
      <UEmpty v-if="activeDevices.length === 0" :title="t('common.empty')" :icon="icons.empty" variant="naked" />
      <ul v-else class="divide-default divide-y">
        <li v-for="device in activeDevices" :key="device.public_id">
          <SwipeRow
            :leading-label="t('settings.rotate')"
            :leading-icon="icons.refresh"
            leading-color="neutral"
            :trailing-label="t('settings.revoke')"
            :trailing-icon="icons.delete"
            trailing-color="error"
            @leading="openRotate(device)"
            @trailing="openRevoke(device)">
            <div class="space-y-1.5 px-4 py-3">
              <div class="flex items-start justify-between gap-3">
                <p class="text-highlighted min-w-0 truncate text-sm font-semibold">
                  {{ device.label || device.name }}
                </p>
                <UBadge color="neutral" variant="subtle" :label="platformLabel(device.platform)" />
              </div>
              <div class="flex flex-wrap gap-1">
                <UBadge
                  v-for="scope in device.scopes"
                  :key="scope"
                  color="primary"
                  variant="subtle"
                  size="sm"
                  :label="scopeLabel(scope)" />
              </div>
              <p class="text-muted text-xs">
                {{ lastUsed(device.last_used_at) }}
              </p>
            </div>
          </SwipeRow>
        </li>
      </ul>
    </div>

    <div v-if="(pairings.data.value?.items.length ?? 0) > 0" class="mt-4 space-y-2">
      <h3 class="text-muted text-xs font-medium">{{ t("settings.activeCodes") }}</h3>
      <div
        v-for="pairing in pairings.data.value?.items ?? []"
        :key="pairing.public_id"
        class="flex items-center justify-between gap-3">
        <span class="text-default text-sm"> {{ pairing.label }} · {{ platformLabel(pairing.platform) }} </span>
        <UButton
          color="neutral"
          variant="ghost"
          size="xs"
          :label="t('settings.cancelPairing')"
          @click="cancel(pairing)" />
      </div>
    </div>
  </UCard>

  <UModal v-model:open="connectOpen" :title="t('settings.connectDevice')" :dismissible="false">
    <template #body>
      <div v-if="!created" class="space-y-4">
        <UFormField :label="t('settings.pairingPlatform')">
          <USelectMenu v-model="platform" :items="platformOptions" label-key="label" value-key="value" class="w-full" />
        </UFormField>
        <UFormField :label="t('settings.pairingLabel')" required>
          <UInput v-model="label" autofocus class="w-full" />
        </UFormField>
      </div>
      <div v-else class="space-y-4 text-center">
        <p class="text-muted text-sm">{{ t("settings.pairingCodeHint") }}</p>
        <p class="font-mono text-3xl tracking-widest tabular-nums">{{ created.code }}</p>
        <UProgress :model-value="progress" color="primary" />
        <p class="text-muted text-xs">{{ t("settings.pairingExpires", { time: `${secondsLeft}s` }) }}</p>
        <UAlert color="warning" variant="subtle" :icon="icons.warning" :title="t('settings.pairingOnce')" />
        <UButton :icon="icons.copy" :label="t('settings.copy')" color="neutral" variant="outline" @click="copyCode" />
      </div>
    </template>
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton color="neutral" variant="ghost" :label="t('common.close')" @click="connectOpen = false" />
        <UButton
          v-if="!created"
          :label="t('settings.connectDevice')"
          :loading="createPairing.isPending.value"
          @click="submitConnect" />
      </div>
    </template>
  </UModal>

  <UModal v-model:open="tokenOpen" :title="t('settings.rotateTitle', { name: rotatedName })" :dismissible="false">
    <template #body>
      <div class="space-y-4">
        <p class="text-muted text-sm">{{ t("settings.rotateBody") }}</p>
        <p class="text-highlighted font-mono text-sm break-all">{{ rotatedToken }}</p>
        <UAlert color="warning" variant="subtle" :icon="icons.warning" :title="t('settings.tokenOnce')" />
        <UButton :icon="icons.copy" :label="t('settings.copy')" color="neutral" variant="outline" @click="copyToken" />
      </div>
    </template>
    <template #footer>
      <div class="flex w-full justify-end">
        <UButton color="neutral" variant="ghost" :label="t('common.close')" @click="tokenOpen = false" />
      </div>
    </template>
  </UModal>

  <UModal
    v-model:open="revokeOpen"
    :title="t('settings.revokeTitle', { name: revokeTarget?.label ?? '' })"
    :dismissible="false">
    <template #body>
      <p class="text-muted text-sm">{{ t("settings.revokeBody") }}</p>
    </template>
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="revokeOpen = false" />
        <UButton
          color="error"
          :label="t('settings.revoke')"
          :loading="revokeDevice.isPending.value"
          @click="submitRevoke" />
      </div>
    </template>
  </UModal>
</template>
