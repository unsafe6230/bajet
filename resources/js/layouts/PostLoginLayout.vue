<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";

import BrandMark from "@/components/BrandMark.vue";
import { t } from "@/i18n/id";
import { useActiveBudgetId } from "@/lib/activeBudget";
import { icons } from "@/lib/icons";
import { useLogoutMutation, useMeQuery } from "@/queries/auth";
import { useBudgetsQuery } from "@/queries/budget";

const route = useRoute();
const router = useRouter();
const me = useMeQuery();
const logout = useLogoutMutation();
const budgets = useBudgetsQuery();
const activeBudget = useActiveBudgetId(budgets);
const settingsBase = computed(() => (activeBudget.value === "" ? "/" : `/${activeBudget.value}/settings`));

const displayName = computed(() => me.data.value?.user.display_name ?? "");
const username = computed(() => me.data.value?.user.username ?? "");
const isAdmin = computed(() => me.data.value?.user.is_admin === true);
const avatarUrl = computed(() => {
  const seed = username.value.trim() || displayName.value.trim() || "bajet";
  return `https://api.dicebear.com/11.x/jonna/svg?seed=${encodeURIComponent(seed)}`;
});

const navItems = computed(() =>
  isAdmin.value
    ? [{ label: t("nav.admin"), icon: icons.admin, to: "/admin", active: route.path.startsWith("/admin") }]
    : [],
);

const userMenu = computed(() => [
  [
    {
      label: t("nav.settings"),
      icon: icons.settings,
      onSelect: () => void router.push(`${settingsBase.value}/preferences`),
    },
    {
      label: t("settings.devices"),
      icon: icons.device,
      onSelect: () => void router.push(`${settingsBase.value}/devices`),
    },
  ],
  [{ label: t("nav.logout"), icon: icons.logout, onSelect: () => logout.mutate() }],
]);
</script>

<template>
  <div class="bg-default flex min-h-dvh flex-col">
    <header class="border-default bg-default border-b">
      <div class="mx-auto flex w-full max-w-5xl items-center justify-between gap-3 px-4 py-3 sm:px-6">
        <UButton
          to="/"
          color="neutral"
          variant="ghost"
          class="text-highlighted shrink-0 gap-2 px-2 text-sm font-semibold"
          :aria-label="t('nav.home')">
          <BrandMark :size="30" class="text-primary shrink-0" />
          <span class="hidden sm:inline">{{ t("app.name") }}</span>
        </UButton>
        <div class="flex min-w-0 items-center gap-2">
          <UNavigationMenu v-if="navItems.length > 0" :items="navItems" orientation="horizontal" class="min-w-0" />
          <UDropdownMenu :items="userMenu" :content="{ align: 'end' }">
            <UButton color="neutral" variant="ghost" size="sm">
              <UAvatar :src="avatarUrl" :alt="displayName || t('app.name')" size="xs" />
              <span class="hidden max-w-32 truncate sm:inline">{{ displayName || username }}</span>
            </UButton>
          </UDropdownMenu>
        </div>
      </div>
    </header>

    <div class="mx-auto w-full max-w-5xl flex-1 px-4 py-6 sm:px-6 sm:py-8">
      <slot />
    </div>
  </div>
</template>
