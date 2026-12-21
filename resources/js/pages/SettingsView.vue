<script setup lang="ts">
import { computed } from "vue";

import ActivitySection from "@/components/settings/ActivitySection.vue";
import AttachmentsSection from "@/components/settings/AttachmentsSection.vue";
import BackupSection from "@/components/settings/BackupSection.vue";
import CategoriesSection from "@/components/settings/CategoriesSection.vue";
import DesktopSection from "@/components/settings/DesktopSection.vue";
import DevicesSection from "@/components/settings/DevicesSection.vue";
import MembersSection from "@/components/settings/MembersSection.vue";
import TargetsSection from "@/components/settings/TargetsSection.vue";
import { t } from "@/i18n/id";
import AppLayout from "@/layouts/AppLayout.vue";
import { icons } from "@/lib/icons";
import { isDesktop } from "@/lib/platform";
import { preferences, savePreferences, type Theme } from "@/lib/preferences";
import { shortcutDefinitions } from "@/lib/shortcuts";

const props = defineProps<{ tab: string }>();
const desktop = isDesktop();

const tabItems = computed(() => [
  { label: t("settings.categories"), icon: icons.budget, to: "/settings/categories" },
  { label: t("settings.targets"), icon: icons.target, to: "/settings/targets" },
  { label: t("settings.members"), icon: icons.user, to: "/settings/members" },
  { label: t("settings.devices"), icon: icons.device, to: "/settings/devices" },
  { label: t("settings.attachments"), icon: icons.import, to: "/settings/attachments" },
  { label: t("settings.activity"), icon: icons.transactions, to: "/settings/activity" },
  { label: t("settings.backup"), icon: icons.backup, to: "/settings/backup" },
  { label: t("settings.preferences"), icon: icons.preferences, to: "/settings/preferences" },
]);

const themeOptions = computed(() => [
  { label: t("settings.themeSystem"), value: "system" },
  { label: t("settings.themeLight"), value: "light" },
  { label: t("settings.themeDark"), value: "dark" },
]);

const shortcuts = computed({
  get: () => preferences.value.shortcuts,
  set: (value: boolean) => savePreferences({ ...preferences.value, shortcuts: value }),
});

const theme = computed({
  get: () => preferences.value.theme,
  set: (value: Theme) => savePreferences({ ...preferences.value, theme: value }),
});
</script>

<template>
  <AppLayout :title="t('settings.title')">
    <div class="grid gap-3 px-2 py-2 sm:px-3 lg:grid-cols-[16rem_minmax(0,1fr)]">
      <UNavigationMenu :items="tabItems" orientation="vertical" class="w-full" />

      <div class="min-w-0">
        <CategoriesSection v-if="props.tab === 'categories'" />
        <TargetsSection v-else-if="props.tab === 'targets'" />
        <MembersSection v-else-if="props.tab === 'members'" />
        <DevicesSection v-else-if="props.tab === 'devices'" />
        <AttachmentsSection v-else-if="props.tab === 'attachments'" />
        <ActivitySection v-else-if="props.tab === 'activity'" />

        <BackupSection v-else-if="props.tab === 'backup'" />

        <div v-else class="space-y-4">
          <DesktopSection v-if="desktop" />
          <UCard>
            <template #header>
              <h2 class="text-highlighted text-sm font-semibold">{{ t("settings.preferences") }}</h2>
            </template>
            <div class="space-y-6">
              <USwitch v-model="shortcuts" :label="t('settings.shortcuts')" :icon="icons.keyboard" />
              <UFormField :label="t('settings.theme')">
                <USelectMenu v-model="theme" :items="themeOptions" label-key="label" value-key="value" class="w-56" />
              </UFormField>
              <div>
                <h3 class="text-muted mb-2 text-xs font-medium">{{ t("settings.shortcuts") }}</h3>
                <ul class="space-y-2">
                  <li
                    v-for="entry in shortcutDefinitions"
                    :key="entry.id"
                    class="flex items-center justify-between gap-3 text-sm">
                    <span class="text-default">{{ t(entry.labelKey) }}</span>
                    <UKbd :value="entry.key" />
                  </li>
                </ul>
              </div>
            </div>
          </UCard>
        </div>
      </div>
    </div>
  </AppLayout>
</template>
