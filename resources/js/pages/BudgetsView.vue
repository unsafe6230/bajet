<script setup lang="ts">
import { useToast } from "@nuxt/ui/composables/useToast";
import { computed, ref } from "vue";
import { useRouter } from "vue-router";

import { t } from "@/i18n/id";
import AppLayout from "@/layouts/AppLayout.vue";
import { useActiveBudgetId, setActiveBudget } from "@/lib/activeBudget";
import type { BudgetSummary } from "@/lib/contracts/budget";
import { currentMonth } from "@/lib/dates";
import { RequestError } from "@/lib/http";
import { icons } from "@/lib/icons";
import { useBudgetsQuery, useCreateBudgetMutation } from "@/queries/budget";

const router = useRouter();
const toast = useToast();
const budgets = useBudgetsQuery();
const activeId = useActiveBudgetId(budgets);
const createBudget = useCreateBudgetMutation();
const search = ref("");
const createOpen = ref(false);
const createError = ref("");
const draft = ref({ name: "", first_month: currentMonth() });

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
  <AppLayout :title="t('budgets.title')" hide-navbar>
    <template #toolbar>
      <header class="bajet-page-header px-4 py-3 sm:px-5">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0">
            <h1 class="text-highlighted text-lg font-semibold">{{ t("budgets.title") }}</h1>
            <p class="text-muted mt-1 text-sm">{{ t("budgets.subtitle") }}</p>
          </div>
          <UButton :icon="icons.add" :label="t('budgets.create')" @click="openCreate" />
        </div>
        <UInput
          v-model="search"
          :icon="icons.search"
          :placeholder="t('budgets.search')"
          :aria-label="t('budgets.search')"
          class="mt-3 w-full sm:max-w-md" />
      </header>
    </template>

    <div class="p-4 sm:p-5">
      <UEmpty
        v-if="!budgets.isPending.value && filtered.length === 0"
        :title="items.length === 0 ? t('budgets.emptyTitle') : t('budgets.noMatchTitle')"
        :description="items.length === 0 ? t('budgets.emptyHint') : t('budgets.noMatchHint')"
        :icon="icons.budget"
        variant="naked">
        <template #actions>
          <UButton v-if="items.length === 0" :icon="icons.add" :label="t('budgets.create')" @click="openCreate" />
        </template>
      </UEmpty>

      <ul v-else class="space-y-2">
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
  </AppLayout>
</template>
