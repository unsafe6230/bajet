<script setup lang="ts">
import { useToast } from "@nuxt/ui/composables/useToast";
import { computed, ref, watch } from "vue";
import { useRouter } from "vue-router";

import BrandMark from "@/components/BrandMark.vue";
import { t } from "@/i18n/id";
import { useActiveBudgetId, setActiveBudget } from "@/lib/activeBudget";
import type { BudgetSummary } from "@/lib/contracts/budget";
import { currentMonth } from "@/lib/dates";
import { RequestError } from "@/lib/http";
import { icons } from "@/lib/icons";
import { useLogoutMutation, useMeQuery } from "@/queries/auth";
import { useBudgetsQuery, useCreateBudgetMutation } from "@/queries/budget";

type BudgetLayout = "grid" | "list" | "table";

const layoutKey = "bajet.budgetsLayout";

const router = useRouter();
const toast = useToast();
const budgets = useBudgetsQuery();
const activeId = useActiveBudgetId(budgets);
const createBudget = useCreateBudgetMutation();
const me = useMeQuery();
const logout = useLogoutMutation();
const search = ref("");
const createOpen = ref(false);
const createError = ref("");
const draft = ref({ name: "", first_month: currentMonth() });
const layout = ref<BudgetLayout>(readLayout());

const items = computed(() => budgets.data.value?.items ?? []);
const filtered = computed(() => {
  const term = search.value.trim().toLowerCase();
  if (term === "") {
    return items.value;
  }
  return items.value.filter((budget) => {
    const haystack = `${budget.name} ${roleLabel(budget.role)} ${budget.currency} ${budget.timezone}`.toLowerCase();
    return haystack.includes(term);
  });
});

const columns = computed(() => [
  { id: "name", header: t("budgets.columnName"), accessorKey: "name" },
  { id: "role", header: t("budgets.columnRole"), accessorKey: "role" },
  { id: "currency", header: t("budgets.columnCurrency"), accessorKey: "currency" },
  { id: "timezone", header: t("budgets.columnTimezone"), accessorKey: "timezone" },
  { id: "first_month", header: t("budgets.columnFirstMonth"), accessorKey: "first_month" },
  { id: "status", header: t("budgets.columnStatus") },
  { id: "actions", header: "" },
]);

const layoutItems = computed(() => [
  { value: "grid" as const, icon: icons.grid, label: t("budgets.layoutGrid") },
  { value: "list" as const, icon: icons.list, label: t("budgets.layoutList") },
  { value: "table" as const, icon: icons.table, label: t("budgets.layoutTable") },
]);

const displayName = computed(() => me.data.value?.user.display_name ?? "");
const username = computed(() => me.data.value?.user.username ?? "");
const isAdmin = computed(() => me.data.value?.user.is_admin === true);
const avatarUrl = computed(() => {
  const seed = username.value.trim() || displayName.value.trim() || "bajet";
  return `https://api.dicebear.com/11.x/jonna/svg?seed=${encodeURIComponent(seed)}`;
});
const userMenu = computed(() => [
  [
    { label: t("nav.settings"), icon: icons.settings, onSelect: () => void router.push("/settings/preferences") },
    ...(isAdmin.value
      ? [{ label: t("nav.admin"), icon: icons.admin, onSelect: () => void router.push("/admin") }]
      : []),
  ],
  [{ label: t("nav.logout"), icon: icons.logout, onSelect: () => logout.mutate() }],
]);

function readLayout(): BudgetLayout {
  if (typeof localStorage === "undefined") {
    return "grid";
  }
  const stored = localStorage.getItem(layoutKey);
  return stored === "list" || stored === "table" || stored === "grid" ? stored : "grid";
}

watch(layout, (value) => {
  if (typeof localStorage !== "undefined") {
    localStorage.setItem(layoutKey, value);
  }
});

function roleLabel(role: BudgetSummary["role"]): string {
  return role === "owner" ? t("settings.membersRoleOwner") : t("settings.membersRoleMember");
}

function openBudget(budget: BudgetSummary): void {
  setActiveBudget(budget.public_id);
  void router.push(`/budget/${currentMonth()}`);
}

function openCreate(): void {
  createError.value = "";
  draft.value = { name: "", first_month: currentMonth() };
  createOpen.value = true;
}

function errorText(cause: unknown): string {
  return cause instanceof RequestError ? (cause.problem?.message ?? cause.message) : t("common.error");
}

async function submitCreate(): Promise<void> {
  createError.value = "";
  const name = draft.value.name.trim();
  if (name === "") {
    createError.value = t("budgets.nameRequired");
    return;
  }
  try {
    const created = await createBudget.mutateAsync({ name, first_month: draft.value.first_month || currentMonth() });
    setActiveBudget(created.public_id);
    createOpen.value = false;
    toast.add({ title: t("budgets.created"), duration: 3000 });
    await router.push(`/budget/${currentMonth()}`);
  } catch (cause) {
    createError.value = errorText(cause);
  }
}
</script>

<template>
  <div class="bg-default flex min-h-dvh flex-col">
    <header class="border-default bg-default border-b">
      <div class="mx-auto flex w-full max-w-5xl items-center justify-between gap-3 px-4 py-3 sm:px-6">
        <span class="text-highlighted flex min-w-0 items-center gap-2 text-sm font-semibold">
          <BrandMark :size="30" class="text-primary shrink-0" />
          <span class="truncate">{{ t("app.name") }}</span>
        </span>
        <UDropdownMenu :items="userMenu" :content="{ align: 'end' }">
          <UButton color="neutral" variant="ghost" size="sm">
            <UAvatar :src="avatarUrl" :alt="displayName || t('app.name')" size="xs" />
            <span class="hidden max-w-32 truncate sm:inline">{{ displayName || username }}</span>
          </UButton>
        </UDropdownMenu>
      </div>
    </header>

    <div class="mx-auto w-full max-w-5xl flex-1 px-4 py-6 sm:px-6 sm:py-8">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0">
          <h1 class="text-highlighted text-xl font-semibold">{{ t("budgets.title") }}</h1>
          <p class="text-muted mt-1 text-sm">{{ t("budgets.subtitle") }}</p>
        </div>
        <UButton :icon="icons.add" :label="t('budgets.create')" @click="openCreate" />
      </div>

      <div class="mt-4 flex flex-wrap items-center justify-between gap-2">
        <UInput
          v-model="search"
          :icon="icons.search"
          :placeholder="t('budgets.search')"
          :aria-label="t('budgets.search')"
          class="w-full sm:max-w-md" />
        <UFieldGroup :aria-label="t('budgets.layout')">
          <UButton
            v-for="entry in layoutItems"
            :key="entry.value"
            :icon="entry.icon"
            color="neutral"
            :variant="layout === entry.value ? 'soft' : 'outline'"
            :aria-label="entry.label"
            :aria-pressed="layout === entry.value"
            @click="layout = entry.value" />
        </UFieldGroup>
      </div>

      <UEmpty
        v-if="!budgets.isPending.value && filtered.length === 0"
        :title="items.length === 0 ? t('budgets.emptyTitle') : t('budgets.noMatchTitle')"
        :description="items.length === 0 ? t('budgets.emptyHint') : t('budgets.noMatchHint')"
        :icon="icons.budget"
        variant="naked"
        class="mt-8">
        <template #actions>
          <UButton v-if="items.length === 0" :icon="icons.add" :label="t('budgets.create')" @click="openCreate" />
        </template>
      </UEmpty>

      <div v-else-if="layout === 'grid'" class="mt-5 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        <UButton
          v-for="budget in filtered"
          :key="budget.public_id"
          color="neutral"
          variant="outline"
          block
          class="h-full flex-col items-stretch gap-3 p-4 text-left"
          :aria-label="t('budgets.open', { name: budget.name })"
          @click="openBudget(budget)">
          <span class="flex w-full items-start justify-between gap-2">
            <span class="bg-elevated text-primary flex size-10 shrink-0 items-center justify-center rounded-lg">
              <UIcon :name="icons.budget" class="size-5" />
            </span>
            <UBadge
              v-if="budget.public_id === activeId"
              color="primary"
              variant="soft"
              size="sm"
              :label="t('budgets.active')" />
          </span>
          <span class="min-w-0">
            <span class="text-highlighted block truncate text-sm font-semibold">{{ budget.name }}</span>
            <span class="text-muted mt-1 block truncate text-xs">
              {{ roleLabel(budget.role) }} · {{ budget.currency }}
            </span>
            <span class="text-muted mt-0.5 block truncate text-xs">
              {{ budget.timezone }} · {{ budget.first_month }}
            </span>
          </span>
        </UButton>
      </div>

      <ul v-else-if="layout === 'list'" class="mt-5 space-y-2">
        <li v-for="budget in filtered" :key="budget.public_id">
          <UButton
            color="neutral"
            variant="outline"
            block
            class="w-full justify-between gap-3 px-4 py-3 text-left"
            :aria-label="t('budgets.open', { name: budget.name })"
            @click="openBudget(budget)">
            <span class="flex min-w-0 items-center gap-3">
              <span class="bg-elevated text-primary flex size-10 shrink-0 items-center justify-center rounded-lg">
                <UIcon :name="icons.budget" class="size-5" />
              </span>
              <span class="min-w-0">
                <span class="text-highlighted block truncate text-sm font-semibold">{{ budget.name }}</span>
                <span class="text-muted block truncate text-xs">
                  {{ roleLabel(budget.role) }} · {{ budget.currency }} · {{ budget.timezone }}
                </span>
              </span>
            </span>
            <span class="flex shrink-0 items-center gap-2">
              <UBadge
                v-if="budget.public_id === activeId"
                color="primary"
                variant="soft"
                size="sm"
                :label="t('budgets.active')" />
              <UIcon :name="icons.next" class="text-muted size-4" />
            </span>
          </UButton>
        </li>
      </ul>

      <UTable v-else :data="filtered" :columns="columns" :loading="budgets.isPending.value" class="mt-5">
        <template #name-cell="{ row }">
          <span class="text-highlighted font-medium">{{ row.original.name }}</span>
        </template>
        <template #role-cell="{ row }">
          <span class="text-muted text-sm">{{ roleLabel(row.original.role) }}</span>
        </template>
        <template #status-cell="{ row }">
          <UBadge
            v-if="row.original.public_id === activeId"
            color="primary"
            variant="soft"
            size="sm"
            :label="t('budgets.active')" />
          <span v-else class="text-muted text-sm">{{ t("common.emptyValue") }}</span>
        </template>
        <template #actions-cell="{ row }">
          <div class="flex justify-end">
            <UButton
              size="xs"
              color="neutral"
              variant="soft"
              :label="t('budgets.openAction')"
              :aria-label="t('budgets.open', { name: row.original.name })"
              @click="openBudget(row.original)" />
          </div>
        </template>
      </UTable>
    </div>

    <UModal v-model:open="createOpen" :title="t('budgets.createTitle')" :dismissible="!createBudget.isPending.value">
      <template #body>
        <div class="space-y-4">
          <UAlert v-if="createError" color="error" variant="subtle" :title="createError" :icon="icons.error" />
          <UFormField :label="t('budgets.name')" required>
            <UInput v-model="draft.name" class="w-full" autofocus :placeholder="t('budgets.namePlaceholder')" />
          </UFormField>
          <UFormField :label="t('budgets.firstMonth')">
            <UInput v-model="draft.first_month" type="month" class="w-full" />
          </UFormField>
        </div>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton
            color="neutral"
            variant="ghost"
            :label="t('common.cancel')"
            :disabled="createBudget.isPending.value"
            @click="createOpen = false" />
          <UButton :label="t('budgets.createSubmit')" :loading="createBudget.isPending.value" @click="submitCreate" />
        </div>
      </template>
    </UModal>
  </div>
</template>
