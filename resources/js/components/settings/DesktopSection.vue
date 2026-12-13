<script setup lang="ts">
import { useToast } from "@nuxt/ui/composables/useToast";
import { onMounted, ref } from "vue";
import { useRouter } from "vue-router";

import { t } from "@/i18n/id";
import { icons } from "@/lib/icons";
import {
  appVersion,
  clearToken,
  ensureSession,
  resetSessionCache,
  type AuthSession,
  type VersionInfo,
} from "@/lib/platform";
import { resetSession } from "@/lib/session";

const toast = useToast();
const router = useRouter();
const session = ref<AuthSession | null>(null);
const version = ref<VersionInfo>({ version: "—", tauri: "" });
const busy = ref(false);

function backendLabel(backend: AuthSession["backend"]): string {
  return backend === "keychain" ? t("settings.desktopBackendKeychain") : t("settings.desktopBackendFile");
}

onMounted(async () => {
  session.value = await ensureSession(true);
  version.value = await appVersion();
});

async function disconnect(): Promise<void> {
  busy.value = true;
  try {
    await clearToken();
    resetSessionCache();
    resetSession();
    toast.add({ title: t("settings.desktopDisconnectHint"), duration: 3000 });
    await router.replace({ name: "pair" });
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <UCard>
    <template #header>
      <h2 class="text-highlighted text-sm font-semibold">{{ t("settings.desktopTitle") }}</h2>
    </template>

    <dl class="space-y-3 text-sm">
      <div class="flex items-start justify-between gap-4">
        <dt class="text-muted">{{ t("settings.desktopVersion") }}</dt>
        <dd class="text-highlighted text-right font-mono tabular-nums">{{ version.version }}</dd>
      </div>
      <div class="flex items-start justify-between gap-4">
        <dt class="text-muted">{{ t("settings.desktopBackend") }}</dt>
        <dd class="text-right">
          <UBadge
            v-if="session"
            :color="session.backend === 'keychain' ? 'success' : 'warning'"
            variant="subtle"
            size="sm"
            :label="backendLabel(session.backend)" />
          <span v-else class="text-muted">{{ t("settings.desktopUnknown") }}</span>
        </dd>
      </div>
      <div class="flex items-start justify-between gap-4">
        <dt class="text-muted">{{ t("settings.desktopServer") }}</dt>
        <dd class="text-highlighted truncate text-right font-mono">
          {{ session?.server ?? t("settings.desktopUnknown") }}
        </dd>
      </div>
    </dl>

    <template #footer>
      <div class="flex justify-end">
        <UButton
          color="error"
          variant="ghost"
          :icon="icons.logout"
          :label="t('settings.desktopDisconnect')"
          :loading="busy"
          @click="disconnect" />
      </div>
    </template>
  </UCard>
</template>
