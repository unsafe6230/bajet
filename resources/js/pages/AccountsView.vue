<script setup lang="ts">
import { useToast } from "@nuxt/ui/composables/useToast";
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { z } from "zod";

import AddAccountModal from "@/components/accounts/AddAccountModal.vue";
import UndoButtons from "@/components/undo/UndoButtons.vue";
import { t } from "@/i18n/id";
import AppLayout from "@/layouts/AppLayout.vue";
import { accountKindLabelKey } from "@/lib/accounts";
import { useRouteBudgetId } from "@/lib/budgetRoute";
import type { Account } from "@/lib/contracts/ledger";
import { todayISO } from "@/lib/dates";
import { icons } from "@/lib/icons";
import { formatMinor, formatMoney, minorFromWire, minorToWire, parseAmountInput } from "@/lib/money";
import { useBudgetsQuery } from "@/queries/budget";
import { useAccountsQuery, useReconcileMutation, useUpdateAccountMutation } from "@/queries/ledger";

const router = useRouter();
const route = useRoute();
const toast = useToast();
const budgets = useBudgetsQuery();
const budgetId = useRouteBudgetId();
const accounts = useAccountsQuery(budgetId);
const updateAccount = useUpdateAccountMutation();
const reconcile = useReconcileMutation();

const groups = computed(() => [
  {
    id: "on",
    label: t("account.groupOn"),
    hint: t("account.groupOnHint"),
    items: (accounts.data.value?.items ?? []).filter((account) => account.is_on_budget && !account.is_closed),
  },
  {
    id: "off",
    label: t("account.groupOff"),
    hint: t("account.groupOffHint"),
    items: (accounts.data.value?.items ?? []).filter((account) => !account.is_on_budget && !account.is_closed),
  },
]);

const addOpen = ref(route.query.add === "1");

if (addOpen.value) {
  const query = { ...route.query };
  delete query.add;
  void router.replace({ query });
}

const totalAccounts = computed(() => groups.value.reduce((total, group) => total + group.items.length, 0));
const showEmpty = computed(() => accounts.data.value !== undefined && totalAccounts.value === 0);

function openAdd(): void {
  addOpen.value = true;
}

const reconcileOpen = ref(false);
const target = ref<Account | null>(null);
const reconcileState = ref({ statement_balance: "", reconciled_on: todayISO() });

const reconcileSchema = z.object({
  statement_balance: z.string().min(1, t("account.statementRequired")),
  reconciled_on: z.string().min(1, t("transaction.dateRequired")),
});

const difference = computed(() => {
  const parsed = parseAmountInput(reconcileState.value.statement_balance);
  if (parsed === null || !target.value) {
    return null;
  }
  return parsed - minorFromWire(target.value.balance);
});

function openReconcile(account: Account): void {
  target.value = account;
  reconcileState.value = { statement_balance: "", reconciled_on: todayISO() };
  reconcileOpen.value = true;
}

function submitReconcile(): void {
  const parsed = parseAmountInput(reconcileState.value.statement_balance);
  if (parsed === null || !target.value) {
    return;
  }
  reconcile.mutate(
    {
      budgetId: budgetId.value,
      accountId: target.value.public_id,
      statementBalance: minorToWire(parsed),
      reconciledOn: reconcileState.value.reconciled_on,
    },
    {
      onSuccess: () => {
        reconcileOpen.value = false;
        toast.add({ title: t("common.saved"), duration: 3000 });
      },
    },
  );
}

const closeOpen = ref(false);
const closing = ref<Account | null>(null);

function openClose(account: Account): void {
  closing.value = account;
  closeOpen.value = true;
}

function submitClose(): void {
  if (!closing.value) {
    return;
  }
  updateAccount.mutate(
    { budgetId: budgetId.value, accountId: closing.value.public_id, body: { is_closed: true } },
    {
      onSuccess: () => {
        closeOpen.value = false;
        toast.add({ title: t("account.closed"), duration: 3000 });
      },
    },
  );
}

function kindLabel(value: string): string {
  const key = accountKindLabelKey(value);
  return key ? t(key) : value;
}

function openRegister(account: Account): void {
  void router.push({ name: "transactions", query: { account: account.public_id } });
}
</script>

<template>
  <AppLayout :title="t('account.title')" hide-navbar>
    <template #toolbar>
      <header class="bajet-page-header px-4 py-3 sm:px-5">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h1 class="text-highlighted text-xl font-semibold">{{ t("account.title") }}</h1>
            <p class="text-muted mt-1 text-sm">{{ t("account.subtitle") }}</p>
          </div>
          <div class="flex items-center gap-2">
            <UndoButtons class="hidden lg:flex" />
            <UButton v-if="!showEmpty" :icon="icons.add" :label="t('account.add')" @click="openAdd" />
          </div>
        </div>
      </header>
    </template>

    <div class="py-3">
      <div v-if="showEmpty" class="border-default border-y">
        <UEmpty
          :title="t('account.emptyTitle')"
          :description="t('account.emptyHint')"
          :icon="icons.accounts"
          variant="naked">
          <template #actions>
            <UButton :icon="icons.add" :label="t('account.addFirst')" @click="openAdd" />
          </template>
        </UEmpty>
      </div>
      <div v-else class="border-default divide-default divide-y border-y">
        <div v-for="group in groups" :key="group.id">
          <div class="bg-elevated px-4 py-2.5">
            <h2 class="text-muted text-xs font-semibold tracking-wide uppercase">{{ group.label }}</h2>
            <p class="text-muted mt-1 text-xs">{{ group.hint }}</p>
          </div>
          <UEmpty
            v-if="group.items.length === 0"
            :title="t('common.empty')"
            :icon="icons.empty"
            size="sm"
            variant="naked" />
          <ul v-else class="divide-default divide-y">
            <li
              v-for="account in group.items"
              :key="account.public_id"
              class="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
              <div class="min-w-0">
                <UButton
                  color="neutral"
                  variant="ghost"
                  size="sm"
                  class="max-w-full justify-start px-0 font-medium"
                  :label="account.name"
                  :aria-label="t('account.openRegister', { name: account.name })"
                  @click="openRegister(account)" />
                <p class="text-muted mt-0.5 text-xs">{{ kindLabel(account.kind) }}</p>
              </div>
              <div class="flex items-center gap-2">
                <span
                  class="bajet-pill text-sm"
                  :class="minorFromWire(account.balance) < 0 ? 'bajet-pill-error' : 'bajet-pill-neutral'">
                  {{ formatMoney(account.balance) }}
                </span>
                <UTooltip :text="t('account.reconcile')">
                  <UButton
                    :icon="icons.reconcile"
                    color="neutral"
                    variant="outline"
                    size="xs"
                    :aria-label="`${t('account.reconcile')} ${account.name}`"
                    @click="openReconcile(account)" />
                </UTooltip>
                <UTooltip :text="t('account.close')">
                  <UButton
                    :icon="icons.lock"
                    color="neutral"
                    variant="ghost"
                    size="xs"
                    :aria-label="`${t('account.close')} ${account.name}`"
                    @click="openClose(account)" />
                </UTooltip>
              </div>
            </li>
          </ul>
        </div>
      </div>
    </div>

    <AddAccountModal :open="addOpen" :budget-id="budgetId" @close="addOpen = false" @saved="addOpen = false" />

    <UModal v-model:open="reconcileOpen" :title="t('account.reconcileTitle')" :dismissible="false">
      <template #body>
        <UForm :schema="reconcileSchema" :state="reconcileState" class="space-y-4" @submit="submitReconcile">
          <UAlert
            v-if="target"
            color="neutral"
            variant="subtle"
            :title="target.name"
            :description="formatMoney(target.balance)" />
          <UFormField :label="t('account.statementBalance')" name="statement_balance" required>
            <UInput
              v-model="reconcileState.statement_balance"
              inputmode="decimal"
              class="w-full text-right tabular-nums" />
          </UFormField>
          <UFormField :label="t('common.date')" name="reconciled_on" required>
            <UInput v-model="reconcileState.reconciled_on" type="date" class="w-full" />
          </UFormField>
          <UAlert
            v-if="difference !== null && difference !== 0"
            color="warning"
            variant="subtle"
            :icon="icons.warning"
            :title="t('account.difference')"
            :description="formatMinor(difference)" />
          <UAlert
            v-else-if="difference === 0"
            color="success"
            variant="subtle"
            :icon="icons.check"
            :title="t('account.noDifference')" />
        </UForm>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="reconcileOpen = false" />
          <UButton :label="t('common.save')" :loading="reconcile.isPending.value" @click="submitReconcile" />
        </div>
      </template>
    </UModal>

    <UModal v-model:open="closeOpen" :title="t('account.close')" :dismissible="false">
      <template #body>
        <UAlert
          color="error"
          variant="subtle"
          :icon="icons.warning"
          :title="t('account.closeConfirm')"
          :description="closing ? `${closing.name} · ${formatMoney(closing.balance)}` : ''" />
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="closeOpen = false" />
          <UButton
            color="error"
            :label="t('account.close')"
            :loading="updateAccount.isPending.value"
            @click="submitClose" />
        </div>
      </template>
    </UModal>
  </AppLayout>
</template>
