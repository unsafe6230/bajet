<script setup lang="ts">
import { useToast } from "@nuxt/ui/composables/useToast";
import { computed, ref } from "vue";
import { z } from "zod";

import { t } from "@/i18n/id";
import AppLayout from "@/layouts/AppLayout.vue";
import type { Account } from "@/lib/contracts/ledger";
import { todayISO } from "@/lib/dates";
import { icons } from "@/lib/icons";
import { formatMinor, formatMoney, minorFromWire, minorToWire, parseAmountInput } from "@/lib/money";
import { useBudgetsQuery } from "@/queries/budget";
import {
  useAccountsQuery,
  useCreateAccountMutation,
  useReconcileMutation,
  useUpdateAccountMutation,
} from "@/queries/ledger";

interface KindOption {
  label: string;
  value: string;
}

const toast = useToast();
const budgets = useBudgetsQuery();
const budgetId = computed(() => budgets.data.value?.items[0]?.public_id ?? "");
const accounts = useAccountsQuery(budgetId);
const createAccount = useCreateAccountMutation();
const updateAccount = useUpdateAccountMutation();
const reconcile = useReconcileMutation();

const kindOptions = computed<KindOption[]>(() => [
  { label: t("account.kindChecking"), value: "checking" },
  { label: t("account.kindSavings"), value: "savings" },
  { label: t("account.kindCash"), value: "cash" },
  { label: t("account.kindCreditCard"), value: "credit_card" },
  { label: t("account.kindLoan"), value: "loan" },
  { label: t("account.kindTracking"), value: "tracking" },
]);

const groups = computed(() => [
  {
    id: "on",
    label: t("account.groupOn"),
    items: (accounts.data.value?.items ?? []).filter((account) => account.is_on_budget && !account.is_closed),
  },
  {
    id: "off",
    label: t("account.groupOff"),
    items: (accounts.data.value?.items ?? []).filter((account) => !account.is_on_budget && !account.is_closed),
  },
]);

const addSchema = z.object({
  name: z.string().min(1, t("account.nameRequired")),
  kind: z.string().min(1),
  opening_balance: z.string().min(1, t("account.openingRequired")),
});

const addOpen = ref(false);
const addState = ref({ name: "", kind: "checking", opening_balance: "" });

function openAdd(): void {
  addState.value = { name: "", kind: "checking", opening_balance: "" };
  addOpen.value = true;
}

function submitAdd(): void {
  const parsed = parseAmountInput(addState.value.opening_balance) ?? 0;
  createAccount.mutate(
    {
      budgetId: budgetId.value,
      body: {
        name: addState.value.name,
        kind: addState.value.kind,
        opening_balance: minorToWire(parsed),
        is_on_budget: true,
      },
    },
    {
      onSuccess: () => {
        addOpen.value = false;
        toast.add({ title: t("common.saved"), duration: 3000 });
      },
    },
  );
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

function kindLabel(value: Account["kind"]): string {
  return kindOptions.value.find((entry) => entry.value === value)?.label ?? value;
}
</script>

<template>
  <AppLayout :title="t('account.title')">
    <template #toolbar>
      <UDashboardToolbar class="flex-wrap">
        <template #right>
          <UButton :icon="icons.add" :label="t('account.add')" @click="openAdd" />
        </template>
      </UDashboardToolbar>
    </template>

    <div class="grid gap-4 p-4 md:grid-cols-2">
      <UCard v-for="group in groups" :key="group.id">
        <template #header>
          <h2 class="text-muted text-xs font-medium">{{ group.label }}</h2>
        </template>

        <UEmpty v-if="group.items.length === 0" :title="t('common.empty')" :icon="icons.empty" size="sm" />
        <ul v-else class="space-y-3">
          <li
            v-for="account in group.items"
            :key="account.public_id"
            class="flex flex-wrap items-center justify-between gap-3">
            <div>
              <p class="text-highlighted text-sm font-medium">{{ account.name }}</p>
              <p class="text-muted text-xs">{{ kindLabel(account.kind) }}</p>
            </div>
            <div class="flex items-center gap-2">
              <span
                class="tabular-nums"
                :class="minorFromWire(account.balance) < 0 ? 'text-error' : 'text-highlighted'">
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
      </UCard>
    </div>

    <UModal v-model:open="addOpen" :title="t('account.add')" :dismissible="false">
      <template #body>
        <UForm :schema="addSchema" :state="addState" class="space-y-4" @submit="submitAdd">
          <UFormField :label="t('common.name')" name="name" required>
            <UInput v-model="addState.name" class="w-full" />
          </UFormField>
          <UFormField :label="t('account.kind')" name="kind">
            <USelectMenu
              v-model="addState.kind"
              :items="kindOptions"
              label-key="label"
              value-key="value"
              class="w-full" />
          </UFormField>
          <UFormField :label="t('account.opening')" name="opening_balance" required>
            <UInput v-model="addState.opening_balance" inputmode="decimal" class="w-full text-right tabular-nums" />
          </UFormField>
        </UForm>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="addOpen = false" />
          <UButton :label="t('common.save')" :loading="createAccount.isPending.value" @click="submitAdd" />
        </div>
      </template>
    </UModal>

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
