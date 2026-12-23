<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";

import BrandMark from "@/components/BrandMark.vue";
import UndoButtons from "@/components/undo/UndoButtons.vue";
import UndoTree from "@/components/undo/UndoTree.vue";
import { useShortcuts } from "@/composables/useShortcuts";
import { useUndo } from "@/composables/useUndo";
import { t } from "@/i18n/id";
import { activeBudgetId, setActiveBudget, useBudgetSummary } from "@/lib/activeBudget";
import { useRouteBudgetId } from "@/lib/budgetRoute";
import { currentMonth } from "@/lib/dates";
import { icons } from "@/lib/icons";
import { formatMinor, formatMoney, minorFromWire } from "@/lib/money";
import { useLogoutMutation, useMeQuery } from "@/queries/auth";
import { useBudgetsQuery } from "@/queries/budget";
import { useAccountsQuery } from "@/queries/ledger";

const props = defineProps<{ title?: string; hideNavbar?: boolean; hideUndo?: boolean; fill?: boolean }>();

const panelBodyClass = computed(() =>
  props.fill
    ? "flex flex-col flex-1 min-h-0 overflow-y-auto gap-0 p-0 pb-20 sm:p-0 sm:pb-20 lg:overflow-hidden lg:pb-0"
    : "flex flex-col flex-1 min-h-0 overflow-y-auto gap-0 p-0 pb-20 sm:p-0 sm:pb-20 lg:pb-0",
);

const route = useRoute();
const router = useRouter();
const me = useMeQuery();
const budgets = useBudgetsQuery();
const logout = useLogoutMutation();
const budgetId = useRouteBudgetId();
const activeBudget = useBudgetSummary(budgets, budgetId);
const budgetBase = computed(() => (budgetId.value === "" ? "/" : `/${budgetId.value}`));
const accounts = useAccountsQuery(budgetId);
const {
  undoOpen,
  tree: undoTree,
  busy: undoBusy,
  data: undoTreeData,
  canUndo,
  canRedo,
  performUndo,
  performRedo,
  checkoutUndo,
} = useUndo(budgetId);

const displayName = computed(() => me.data.value?.user.display_name ?? "");
const username = computed(() => me.data.value?.user.username ?? "");
const avatarUrl = computed(() => {
  const seed = username.value.trim() || displayName.value.trim() || "bajet";
  return `https://api.dicebear.com/11.x/jonna/svg?seed=${encodeURIComponent(seed)}`;
});
const budgetName = computed(() => activeBudget.value?.name ?? t("app.name"));
watch(
  budgetId,
  (id) => {
    if (id !== "" && id !== activeBudgetId()) {
      setActiveBudget(id);
    }
  },
  { immediate: true },
);

const budgetMenuItems = computed(() => [
  (budgets.data.value?.items ?? []).map((budget) => ({
    label: budget.name,
    icon: budget.public_id === budgetId.value ? icons.check : icons.budget,
    onSelect: () => switchBudget(budget.public_id),
  })),
]);

function switchBudget(publicID: string): void {
  if (publicID === budgetId.value) {
    return;
  }
  setActiveBudget(publicID);
  if (typeof route.name === "string") {
    void router.push({ name: route.name, params: { ...route.params, budgetId: publicID }, query: route.query });
    return;
  }
  void router.push(`/${publicID}/budget/${currentMonth()}`);
}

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
    to: `${budgetBase.value}/budget/${currentMonth()}`,
    active: route.name === "budget",
  },
  {
    label: t("nav.transactions"),
    icon: icons.transactions,
    to: `${budgetBase.value}/transactions`,
    active: route.name === "transactions",
  },
  {
    label: t("nav.calendar"),
    icon: icons.calendar,
    to: `${budgetBase.value}/calendar`,
    active: route.name === "calendar",
  },
  { label: t("nav.reflect"), icon: icons.reflect, to: `${budgetBase.value}/reflect`, active: route.name === "reflect" },
  {
    label: t("nav.import"),
    icon: icons.import,
    to: `${budgetBase.value}/import`,
    active: route.name === "import" || route.name === "import-detail",
  },
]);

const mobileNavItems = computed(() => [
  {
    label: t("nav.budget"),
    icon: icons.budget,
    to: `${budgetBase.value}/budget/${currentMonth()}`,
    active: route.name === "budget",
  },
  {
    label: t("nav.transactions"),
    icon: icons.transactions,
    to: `${budgetBase.value}/transactions`,
    active: route.name === "transactions",
  },
  {
    label: t("nav.calendar"),
    icon: icons.calendar,
    to: `${budgetBase.value}/calendar`,
    active: route.name === "calendar",
  },
  { label: t("nav.reflect"), icon: icons.reflect, to: `${budgetBase.value}/reflect`, active: route.name === "reflect" },
  {
    label: t("nav.accounts"),
    icon: icons.accounts,
    to: `${budgetBase.value}/accounts`,
    active: route.name === "accounts",
  },
  {
    label: t("nav.import"),
    icon: icons.import,
    to: `${budgetBase.value}/import`,
    active: route.name === "import" || route.name === "import-detail",
  },
  {
    label: t("nav.settings"),
    icon: icons.settings,
    to: `${budgetBase.value}/settings/preferences`,
    active: route.name === "settings",
  },
]);

const userMenu = computed(() => [
  [
    { label: t("nav.homeMenu"), icon: icons.home, onSelect: () => void router.push("/") },
    {
      label: t("nav.settings"),
      icon: icons.settings,
      onSelect: () => void router.push(`${budgetBase.value}/settings/preferences`),
    },
    {
      label: t("settings.devices"),
      icon: icons.device,
      onSelect: () => void router.push(`${budgetBase.value}/settings/devices`),
    },
  ],
  [{ label: t("nav.logout"), icon: icons.logout, onSelect: () => logout.mutate() }],
]);

const paletteOpen = ref(false);

const paletteGroups = computed(() => [
  {
    id: "pages",
    label: t("nav.openMenu"),
    items: [
      {
        label: t("nav.budget"),
        icon: icons.budget,
        onSelect: () => void router.push(`${budgetBase.value}/budget/${currentMonth()}`),
      },
      {
        label: t("nav.transactions"),
        icon: icons.transactions,
        onSelect: () => void router.push(`${budgetBase.value}/transactions`),
      },
      {
        label: t("nav.calendar"),
        icon: icons.calendar,
        onSelect: () => void router.push(`${budgetBase.value}/calendar`),
      },
      { label: t("nav.reflect"), icon: icons.reflect, onSelect: () => void router.push(`${budgetBase.value}/reflect`) },
      { label: t("nav.homeMenu"), icon: icons.home, onSelect: () => void router.push("/") },
      {
        label: t("nav.accounts"),
        icon: icons.accounts,
        onSelect: () => void router.push(`${budgetBase.value}/accounts`),
      },
      {
        label: t("nav.settings"),
        icon: icons.settings,
        onSelect: () => void router.push(`${budgetBase.value}/settings/preferences`),
      },
    ],
  },
]);

function openPalette(): void {
  paletteOpen.value = true;
}

function openAccount(publicId: string): void {
  void router.push({ name: "transactions", params: { budgetId: budgetId.value }, query: { account: publicId } });
}

function openAccounts(): void {
  void router.push(`${budgetBase.value}/accounts`);
}

function openFirstAccount(): void {
  void router.push({ path: `${budgetBase.value}/accounts`, query: { add: "1" } });
}

function isActiveAccount(publicId: string): boolean {
  return route.name === "transactions" && route.query.account === publicId;
}

function isTypingTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) {
    return false;
  }
  return target.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(target.tagName);
}

function onUndoKeydown(event: KeyboardEvent): void {
  if (props.hideUndo) {
    return;
  }
  if (!(event.metaKey || event.ctrlKey) || event.altKey || event.key.toLowerCase() !== "z") {
    return;
  }
  if (isTypingTarget(event.target)) {
    return;
  }
  event.preventDefault();
  if (event.shiftKey) {
    void performRedo();
  } else {
    void performUndo();
  }
}

onMounted(() => window.addEventListener("keydown", onUndoKeydown));
onUnmounted(() => window.removeEventListener("keydown", onUndoKeydown));

useShortcuts({ palette: openPalette, search: openPalette });
</script>

<template>
  <UDashboardGroup storage="local" storage-key="bajet-dashboard">
    <UDashboardSidebar id="sidebar" collapsible :toggle="false" :ui="{ body: 'gap-5 py-3' }">
      <template #header="{ collapsed }">
        <div v-if="!collapsed" class="flex min-w-0 flex-1 items-center justify-between gap-2">
          <UDropdownMenu
            :items="budgetMenuItems"
            :content="{ align: 'center', collisionPadding: 12 }"
            :ui="{ content: 'w-(--reka-dropdown-menu-trigger-width)' }"
            class="min-w-0 flex-1">
            <UButton
              color="neutral"
              variant="ghost"
              block
              class="data-[state=open]:bg-elevated min-w-0 justify-between gap-2 px-2 py-2"
              :ui="{ trailingIcon: 'text-dimmed' }">
              <span class="text-highlighted flex min-w-0 items-center gap-2 text-sm font-semibold">
                <BrandMark :size="30" class="text-primary shrink-0" />
                <span class="min-w-0 text-left">
                  <span class="block truncate">{{ budgetName }}</span>
                  <span class="text-muted block truncate text-xs font-normal">{{ t("app.name") }}</span>
                </span>
              </span>
              <template #trailing>
                <UIcon :name="icons.chevronsUpDown" class="text-dimmed size-4 shrink-0" />
              </template>
            </UButton>
          </UDropdownMenu>
          <UDashboardSidebarCollapse :icon="icons.collapse" size="sm" :aria-label="t('nav.collapseSidebar')" />
        </div>
        <div v-else class="flex w-full flex-col items-center gap-1">
          <UDropdownMenu :items="budgetMenuItems" :content="{ align: 'start', side: 'right' }">
            <UButton square color="neutral" variant="ghost" :icon="icons.budget" :aria-label="t('nav.switchBudget')" />
          </UDropdownMenu>
          <UDashboardSidebarCollapse :icon="icons.expand" size="sm" :aria-label="t('nav.expandSidebar')" />
        </div>
      </template>

      <template #default="{ collapsed }">
        <UNavigationMenu :items="navItems" orientation="vertical" :collapsed="collapsed" tooltip />

        <div class="mt-2 space-y-2">
          <UButton
            v-if="!collapsed"
            color="neutral"
            variant="ghost"
            block
            class="justify-between gap-2 px-2.5 py-2"
            :class="{ 'bg-elevated': route.path === '/accounts' }"
            :aria-label="t('account.manage')"
            @click="openAccounts">
            <span class="text-muted text-xs font-semibold tracking-wide uppercase">{{ t("nav.accountsSection") }}</span>
            <span class="text-highlighted text-xs font-semibold tabular-nums" :title="t('nav.budgetTotal')">
              {{ budgetTotal }}
            </span>
          </UButton>
          <UPopover
            v-else
            mode="hover"
            :content="{ side: 'right', align: 'start', sideOffset: 8 }"
            :ui="{ content: 'w-64 p-2' }">
            <UButton
              color="neutral"
              variant="ghost"
              block
              square
              :icon="icons.accounts"
              :class="{ 'bg-elevated': route.path === '/accounts' }"
              :aria-label="t('account.manage')"
              @click="openAccounts" />
            <template #content>
              <div class="space-y-1">
                <div class="flex items-center justify-between gap-2 px-2 py-1">
                  <span class="text-muted text-xs font-semibold tracking-wide uppercase">
                    {{ t("nav.accountsSection") }}
                  </span>
                  <span class="text-highlighted text-xs font-semibold tabular-nums">{{ budgetTotal }}</span>
                </div>
                <UButton
                  v-for="account in accountItems"
                  :key="account.public_id"
                  color="neutral"
                  variant="ghost"
                  block
                  class="justify-between gap-2 px-2.5 py-2"
                  :class="{ 'bg-elevated': isActiveAccount(account.public_id) }"
                  :aria-label="t('account.openRegister', { name: account.name })"
                  @click="openAccount(account.public_id)">
                  <span class="min-w-0 truncate text-left text-sm">{{ account.name }}</span>
                  <span
                    class="shrink-0 text-xs tabular-nums"
                    :class="minorFromWire(account.balance) < 0 ? 'text-error font-semibold' : 'text-muted'">
                    {{ formatMoney(account.balance) }}
                  </span>
                </UButton>
                <template v-if="accountItems.length === 0">
                  <p class="text-muted px-2 py-1 text-xs">{{ t("account.emptyHint") }}</p>
                  <UButton
                    color="neutral"
                    variant="ghost"
                    block
                    :icon="icons.add"
                    :label="t('account.addFirst')"
                    class="justify-start px-2.5"
                    @click="openFirstAccount" />
                </template>
                <UButton
                  color="neutral"
                  variant="ghost"
                  block
                  :icon="icons.accounts"
                  :label="t('account.manage')"
                  class="justify-start px-2.5"
                  @click="openAccounts" />
              </div>
            </template>
          </UPopover>

          <ul v-if="!collapsed" class="space-y-1">
            <li v-for="account in accountItems" :key="account.public_id">
              <UButton
                color="neutral"
                variant="ghost"
                block
                class="justify-between gap-2 px-2.5 py-2"
                :class="{ 'bg-elevated': isActiveAccount(account.public_id) }"
                :aria-label="t('account.openRegister', { name: account.name })"
                @click="openAccount(account.public_id)">
                <span class="min-w-0 truncate text-left text-sm">{{ account.name }}</span>
                <span
                  class="shrink-0 text-xs tabular-nums"
                  :class="
                    minorFromWire(account.balance) < 0 ? 'text-error font-semibold' : 'text-highlighted font-medium'
                  ">
                  {{ formatMoney(account.balance) }}
                </span>
              </UButton>
            </li>
          </ul>
          <UButton
            v-if="!collapsed && accountItems.length === 0"
            color="neutral"
            variant="ghost"
            block
            :icon="icons.add"
            :label="t('account.add')"
            class="justify-start px-2.5"
            @click="openFirstAccount" />
        </div>
      </template>

      <template #footer="{ collapsed }">
        <UDropdownMenu :items="userMenu" :content="{ align: 'start' }" class="w-full min-w-0">
          <UButton
            color="neutral"
            variant="ghost"
            block
            :square="collapsed"
            :class="collapsed ? 'justify-center px-0' : 'min-w-0 justify-start'">
            <UAvatar v-if="collapsed" :src="avatarUrl" :alt="displayName || t('app.name')" size="sm" />
            <UUser
              v-else
              :name="displayName || t('app.name')"
              :description="username"
              :avatar="{ src: avatarUrl }"
              size="sm" />
          </UButton>
        </UDropdownMenu>
      </template>
    </UDashboardSidebar>

    <UDashboardPanel id="main" :ui="{ body: panelBodyClass }">
      <template #header>
        <UDashboardNavbar v-if="!hideNavbar" :title="title ?? budgetName" class="hidden lg:flex">
          <template #right>
            <UndoButtons v-if="!hideUndo" />
            <UButton
              :icon="icons.search"
              color="neutral"
              variant="ghost"
              :aria-label="t('common.search')"
              @click="openPalette" />
          </template>
        </UDashboardNavbar>
        <div class="border-default flex items-center justify-between gap-2 border-b px-4 py-2.5 lg:hidden">
          <div class="flex min-w-0 items-center gap-2">
            <BrandMark :size="24" class="text-primary shrink-0" />
            <span class="text-highlighted min-w-0 truncate text-sm font-semibold">{{ budgetName }}</span>
          </div>
          <div class="flex items-center gap-1">
            <UndoButtons v-if="!hideUndo" />
            <UButton
              :icon="icons.search"
              color="neutral"
              variant="ghost"
              :aria-label="t('common.search')"
              @click="openPalette" />
          </div>
        </div>
        <slot name="toolbar" />
      </template>
      <template #body>
        <slot />
      </template>
    </UDashboardPanel>

    <nav
      class="border-default bg-default fixed inset-x-0 bottom-0 z-40 border-t pb-[env(safe-area-inset-bottom)] lg:hidden"
      :aria-label="t('nav.mobile')">
      <div class="grid grid-cols-7">
        <UButton
          v-for="item in mobileNavItems"
          :key="item.to"
          color="neutral"
          :variant="item.active ? 'soft' : 'ghost'"
          block
          class="h-14 flex-col gap-0.5 rounded-none px-1 py-1 text-[10px] font-medium"
          :class="item.active ? 'text-primary' : 'text-muted'"
          :aria-current="item.active ? 'page' : undefined"
          @click="router.push(item.to)">
          <UIcon :name="item.icon" class="size-5" />
          <span class="max-w-full truncate">{{ item.label }}</span>
        </UButton>
      </div>
    </nav>

    <USlideover v-model:open="undoOpen" :title="t('undo.title')" :ui="{ content: 'sm:max-w-md' }">
      <template #body>
        <UndoTree
          :tree="undoTreeData"
          :pending="undoBusy"
          @undo="performUndo"
          @redo="performRedo"
          @checkout="checkoutUndo" />
      </template>
    </USlideover>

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
