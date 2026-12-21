<script setup lang="ts">
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";

import BrandMark from "@/components/BrandMark.vue";
import { useShortcuts } from "@/composables/useShortcuts";
import { t } from "@/i18n/id";
import { currentMonth } from "@/lib/dates";
import { icons } from "@/lib/icons";
import { formatMinor, formatMoney, minorFromWire } from "@/lib/money";
import { useLogoutMutation, useMeQuery } from "@/queries/auth";
import { useBudgetsQuery } from "@/queries/budget";
import { useAccountsQuery } from "@/queries/ledger";

defineProps<{ title?: string; hideNavbar?: boolean }>();

const route = useRoute();
const router = useRouter();
const me = useMeQuery();
const budgets = useBudgetsQuery();
const logout = useLogoutMutation();
const budgetId = computed(() => budgets.data.value?.items[0]?.public_id ?? "");
const accounts = useAccountsQuery(budgetId);

const displayName = computed(() => me.data.value?.user.display_name ?? "");
const username = computed(() => me.data.value?.user.username ?? "");
const budgetName = computed(() => budgets.data.value?.items[0]?.name ?? t("app.name"));

const accountItems = computed(() => (accounts.data.value?.items ?? []).filter((account) => !account.is_closed));

const budgetTotal = computed(() =>
  formatMinor(
    accountItems.value
      .filter((account) => account.is_on_budget)
      .reduce((total, account) => total + minorFromWire(account.balance), 0),
  ),
);

const navItems = computed(() => [
  {
    label: t("nav.budget"),
    icon: icons.budget,
    to: `/budget/${currentMonth()}`,
    active: route.path.startsWith("/budget/"),
  },
  {
    label: t("nav.transactions"),
    icon: icons.transactions,
    to: "/transactions",
    active: route.path === "/transactions",
  },
  { label: t("nav.import"), icon: icons.import, to: "/import", active: route.path.startsWith("/import") },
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
      { label: t("nav.accounts"), icon: icons.accounts, onSelect: () => void router.push("/accounts") },
      { label: t("nav.settings"), icon: icons.settings, onSelect: () => void router.push("/settings/categories") },
    ],
  },
]);

function openPalette(): void {
  paletteOpen.value = true;
}

function openAccount(publicId: string): void {
  void router.push({ name: "transactions", query: { account: publicId } });
}

function isActiveAccount(publicId: string): boolean {
  return route.name === "transactions" && route.query.account === publicId;
}

useShortcuts({ palette: openPalette, search: openPalette });
</script>

<template>
  <UDashboardGroup>
    <UDashboardSidebar collapsible :toggle="false" class="app-sidebar" :ui="{ body: 'gap-5 py-3' }">
      <template #header="{ collapsed }">
        <span class="text-highlighted flex min-w-0 items-center gap-2 text-sm font-semibold">
          <BrandMark :size="30" class="text-primary shrink-0" />
          <span v-if="!collapsed" class="min-w-0">
            <span class="block truncate">{{ budgetName }}</span>
            <span class="text-muted block truncate text-xs font-normal">{{ t("app.name") }}</span>
          </span>
        </span>
      </template>

      <template #default>
        <UNavigationMenu :items="navItems" orientation="vertical" :collapsed="false" tooltip />

        <div class="mt-2 space-y-2">
          <div class="flex items-center justify-between gap-2 px-2">
            <span class="sidebar-heading">{{ t("nav.accountsSection") }}</span>
            <span class="sidebar-total text-xs" :title="t('nav.budgetTotal')">{{ budgetTotal }}</span>
          </div>

          <ul class="space-y-1">
            <li v-for="account in accountItems" :key="account.public_id">
              <UButton
                color="neutral"
                variant="ghost"
                block
                class="sidebar-account justify-between gap-2 px-2.5 py-2"
                :class="{ 'sidebar-account-active': isActiveAccount(account.public_id) }"
                :aria-label="t('account.openRegister', { name: account.name })"
                @click="openAccount(account.public_id)">
                <span class="min-w-0 truncate text-left text-sm">{{ account.name }}</span>
                <span
                  class="shrink-0 text-xs"
                  :class="minorFromWire(account.balance) < 0 ? 'sidebar-balance-negative' : 'sidebar-balance'">
                  {{ formatMoney(account.balance) }}
                </span>
              </UButton>
            </li>
          </ul>

          <UButton
            color="neutral"
            variant="ghost"
            block
            size="xs"
            class="justify-start px-2.5"
            :icon="icons.accounts"
            :label="t('nav.manageAccounts')"
            @click="router.push('/accounts')" />
        </div>
      </template>

      <template #footer="{ collapsed }">
        <div class="flex w-full items-center gap-1">
          <UDropdownMenu :items="userMenu" :content="{ align: 'start' }" class="min-w-0 flex-1">
            <UButton color="neutral" variant="ghost" block class="min-w-0 justify-start">
              <UUser
                :name="collapsed ? '' : displayName || t('app.name')"
                :description="collapsed ? '' : username"
                size="sm" />
            </UButton>
          </UDropdownMenu>
          <UButton
            v-if="!collapsed"
            :icon="icons.settings"
            color="neutral"
            variant="ghost"
            size="sm"
            :aria-label="t('nav.settings')"
            @click="router.push('/settings/categories')" />
        </div>
      </template>
    </UDashboardSidebar>

    <UDashboardPanel id="main" :ui="{ body: 'flex flex-col flex-1 min-h-0 overflow-y-auto gap-0 p-0 sm:p-0' }">
      <template #header>
        <UDashboardNavbar v-if="!hideNavbar" :title="title ?? budgetName">
          <template #right>
            <UButton
              :icon="icons.search"
              color="neutral"
              variant="ghost"
              :aria-label="t('common.search')"
              @click="openPalette" />
          </template>
        </UDashboardNavbar>
        <div v-else class="border-default flex items-center justify-between gap-2 border-b px-4 py-2 lg:hidden">
          <UDashboardSidebarToggle />
          <span class="text-highlighted min-w-0 truncate text-sm font-semibold">{{ title ?? budgetName }}</span>
          <UButton
            :icon="icons.search"
            color="neutral"
            variant="ghost"
            :aria-label="t('common.search')"
            @click="openPalette" />
        </div>
        <slot name="toolbar" />
      </template>
      <template #body>
        <slot />
      </template>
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
