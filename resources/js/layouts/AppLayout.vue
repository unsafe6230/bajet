<script setup lang="ts">
import { computed, ref } from "vue";
import { useRouter } from "vue-router";

import { useShortcuts } from "@/composables/useShortcuts";
import { t } from "@/i18n/id";
import { currentMonth } from "@/lib/dates";
import { icons } from "@/lib/icons";
import { useLogoutMutation, useMeQuery } from "@/queries/auth";
import { useBudgetsQuery } from "@/queries/budget";

defineProps<{ title?: string }>();

const router = useRouter();
const me = useMeQuery();
const budgets = useBudgetsQuery();
const logout = useLogoutMutation();

const displayName = computed(() => me.data.value?.user.display_name ?? "");
const username = computed(() => me.data.value?.user.username ?? "");
const budgetName = computed(() => budgets.data.value?.items[0]?.name ?? t("app.name"));

const navItems = computed(() => [
  { label: t("nav.budget"), icon: icons.budget, to: `/budget/${currentMonth()}` },
  { label: t("nav.transactions"), icon: icons.transactions, to: "/transactions" },
  { label: t("nav.accounts"), icon: icons.settings, to: "/accounts" },
  { label: t("nav.import"), icon: icons.import, to: "/import" },
  { label: t("nav.settings"), icon: icons.preferences, to: "/settings/categories" },
]);

const userMenu = computed(() => [
  [
    { label: t("nav.settings"), icon: icons.settings, onSelect: () => void router.push("/settings/preferences") },
    { label: t("settings.devices"), icon: icons.device, onSelect: () => void router.push("/settings/devices") },
  ],
  [{ label: t("nav.logout"), icon: icons.logout, onSelect: () => logout.mutate() }],
]);

const paletteOpen = ref(false);

const paletteGroups = computed(() => [
  {
    id: "pages",
    label: t("nav.openMenu"),
    items: [
      { label: t("nav.budget"), icon: icons.budget, onSelect: () => void router.push(`/budget/${currentMonth()}`) },
      { label: t("nav.transactions"), icon: icons.transactions, onSelect: () => void router.push("/transactions") },
      { label: t("nav.accounts"), icon: icons.settings, onSelect: () => void router.push("/accounts") },
      { label: t("nav.settings"), icon: icons.preferences, onSelect: () => void router.push("/settings/categories") },
    ],
  },
]);

function openPalette(): void {
  paletteOpen.value = true;
}

useShortcuts({ palette: openPalette, search: openPalette });
</script>

<template>
  <UDashboardGroup>
    <UDashboardSidebar collapsible :toggle="false">
      <template #header="{ collapsed }">
        <span class="text-highlighted flex items-center gap-2 text-sm font-semibold">
          <span class="bg-primary text-inverted grid size-8 place-items-center rounded-lg text-xs font-bold">B</span>
          <span v-if="!collapsed">{{ t("app.name") }}</span>
        </span>
      </template>

      <UNavigationMenu :items="navItems" orientation="vertical" :collapsed="false" tooltip />

      <template #footer>
        <UDropdownMenu :items="userMenu" :content="{ align: 'start' }">
          <UButton color="neutral" variant="ghost" block class="justify-start">
            <UUser :name="displayName || t('app.name')" :description="username" size="sm" />
          </UButton>
        </UDropdownMenu>
      </template>
    </UDashboardSidebar>

    <UDashboardPanel id="main">
      <UDashboardNavbar :title="title ?? budgetName">
        <template #right>
          <UButton
            :icon="icons.search"
            color="neutral"
            variant="ghost"
            :aria-label="t('common.search')"
            @click="openPalette" />
        </template>
      </UDashboardNavbar>
      <slot name="toolbar" />
      <slot />
    </UDashboardPanel>

    <UModal v-model:open="paletteOpen" :ui="{ content: 'sm:max-w-lg' }">
      <template #content>
        <UCommandPalette
          :groups="paletteGroups"
          :placeholder="t('nav.commandPlaceholder')"
          :empty="t('nav.commandEmpty')"
          @update:open="(value: boolean) => (paletteOpen = value)" />
      </template>
    </UModal>
  </UDashboardGroup>
</template>
