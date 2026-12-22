<script setup lang="ts">
import { useRegisterSW } from "virtual:pwa-register/vue";
import { onUnmounted, ref } from "vue";

import { t } from "@/i18n/id";
import { icons } from "@/lib/icons";

const isUpdating = ref(false);
let updateInterval: number | null = null;
let reloadTimer: number | null = null;

const { offlineReady, needRefresh, updateServiceWorker } = useRegisterSW({
  onRegisteredSW(_url, registration) {
    if (!registration || updateInterval !== null) {
      return;
    }
    updateInterval = window.setInterval(
      () => {
        void registration.update();
      },
      60 * 60 * 1000,
    );
  },
  onRegisterError(error) {
    console.error("SW registration error", error);
  },
});

function close(): void {
  offlineReady.value = false;
  needRefresh.value = false;
}

async function reload(): Promise<void> {
  if (isUpdating.value) {
    return;
  }
  isUpdating.value = true;
  reloadTimer = window.setTimeout(() => window.location.reload(), 10000);
  try {
    await updateServiceWorker();
  } catch (error) {
    console.error("SW update error", error);
    if (reloadTimer !== null) {
      window.clearTimeout(reloadTimer);
    }
    window.location.reload();
  }
}

onUnmounted(() => {
  if (updateInterval !== null) {
    window.clearInterval(updateInterval);
  }
  if (reloadTimer !== null) {
    window.clearTimeout(reloadTimer);
  }
});
</script>

<template>
  <div
    class="pointer-events-none fixed inset-x-3 bottom-20 z-50 flex justify-end sm:inset-x-auto sm:right-4 sm:bottom-4">
    <UCard v-if="offlineReady || needRefresh" class="pointer-events-auto max-w-sm shadow-lg" :ui="{ body: 'p-4' }">
      <p class="text-sm">{{ needRefresh ? t("pwa.updateAvailable") : t("pwa.offlineReady") }}</p>
      <div class="mt-3 flex items-center gap-2">
        <UButton
          v-if="needRefresh"
          size="sm"
          :icon="icons.refresh"
          :loading="isUpdating"
          :label="isUpdating ? t('pwa.updating') : t('pwa.reload')"
          @click="reload" />
        <UButton
          size="sm"
          color="neutral"
          variant="ghost"
          :label="t('pwa.close')"
          :disabled="isUpdating"
          @click="close" />
      </div>
    </UCard>
  </div>
</template>
