<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { z } from "zod";

import { t } from "@/i18n/id";
import type { Account, Category, Payee, Transaction } from "@/lib/contracts/ledger";
import { todayISO } from "@/lib/dates";
import { icons } from "@/lib/icons";
import { formatAmountInput, formatMinor, minorFromWire, minorToWire, parseAmountInput } from "@/lib/money";
import { useCreateTransactionMutation, usePayeeMutation, useUpdateTransactionMutation } from "@/queries/ledger";

interface FormState {
  accountId: string;
  payeeId: string;
  newPayee: string;
  categoryId: string;
  occurredOn: string;
  amount: string;
  memo: string;
  cleared: boolean;
}

interface SplitRow {
  categoryId: string;
  amount: string;
}

const props = defineProps<{
  open: boolean;
  budgetId: string;
  month: string;
  accounts: Account[];
  categories: Category[];
  payees: Payee[];
  transaction: Transaction | null;
}>();
const emit = defineEmits<{ close: []; saved: [] }>();

const create = useCreateTransactionMutation();
const update = useUpdateTransactionMutation();
const createPayee = usePayeeMutation();

const state = ref<FormState>({
  accountId: "",
  payeeId: "",
  newPayee: "",
  categoryId: "",
  occurredOn: todayISO(),
  amount: "",
  memo: "",
  cleared: false,
});
const splits = ref<SplitRow[]>([]);

const schema = computed(() =>
  z.object({
    accountId: z.string().min(1, t("transaction.accountRequired")),
    amount: z.string().refine((value) => (parseAmountInput(value) ?? 0) !== 0, t("transaction.amountRequired")),
    occurredOn: z.string().min(1, t("transaction.dateRequired")),
  }),
);

const editing = computed(() => props.transaction !== null);
const accountOptions = computed(() =>
  props.accounts.map((account) => ({ label: account.name, value: account.public_id })),
);
const categoryOptions = computed(() =>
  props.categories.map((category) => ({ label: category.name, value: category.public_id })),
);
const payeeOptions = computed(() => props.payees.map((payee) => ({ label: payee.name, value: payee.public_id })));

const totalMinor = computed(() => parseAmountInput(state.value.amount) ?? 0);
const splitTotal = computed(() => splits.value.reduce((sum, entry) => sum + (parseAmountInput(entry.amount) ?? 0), 0));
const splitDifference = computed(() => totalMinor.value - splitTotal.value);

const canSubmit = computed(() => {
  if (state.value.accountId === "" || totalMinor.value === 0) {
    return false;
  }
  if (splits.value.length > 0) {
    return splitDifference.value === 0 && splits.value.every((entry) => entry.categoryId !== "");
  }
  return state.value.categoryId !== "" || totalMinor.value > 0;
});

function reset(): void {
  const source = props.transaction;
  const matched = props.payees.find((payee) => payee.public_id === source?.payee_public_id);
  state.value = {
    accountId: source?.account_public_id ?? props.accounts[0]?.public_id ?? "",
    payeeId: matched?.public_id ?? "",
    newPayee: "",
    categoryId: source?.category_public_id ?? "",
    occurredOn: source?.occurred_on ?? todayISO(),
    amount: source ? formatAmountInput(minorFromWire(source.amount)) : "",
    memo: source?.memo ?? "",
    cleared: source?.state !== "uncleared",
  };
  splits.value = (source?.splits ?? []).map((split) => ({
    categoryId: split.category_public_id,
    amount: formatAmountInput(minorFromWire(split.amount)),
  }));
}

watch(
  () => [props.open, props.transaction?.public_id] as const,
  () => {
    if (props.open) {
      reset();
    }
  },
  { immediate: true },
);

function addSplit(): void {
  splits.value = [...splits.value, { categoryId: props.categories[0]?.public_id ?? "", amount: "" }];
}

function removeSplit(index: number): void {
  splits.value = splits.value.filter((_, position) => position !== index);
}

async function resolvePayee(): Promise<string | undefined> {
  const name = state.value.newPayee.trim();
  if (name !== "") {
    const created = await createPayee.mutateAsync({ budgetId: props.budgetId, name });
    return created.public_id;
  }
  return state.value.payeeId === "" ? undefined : state.value.payeeId;
}

async function submit(): Promise<void> {
  if (!canSubmit.value) {
    return;
  }
  const payeeId = await resolvePayee();
  const body = {
    account_public_id: state.value.accountId,
    payee_public_id: payeeId,
    category_public_id: splits.value.length > 0 ? undefined : state.value.categoryId,
    occurred_on: state.value.occurredOn,
    amount: minorToWire(totalMinor.value),
    memo: state.value.memo,
    state: state.value.cleared ? "cleared" : "uncleared",
    splits:
      splits.value.length > 0
        ? splits.value.map((entry) => ({
            category_public_id: entry.categoryId,
            amount: minorToWire(parseAmountInput(entry.amount) ?? 0),
          }))
        : undefined,
  };
  if (props.transaction) {
    await update.mutateAsync({
      budgetId: props.budgetId,
      month: props.month,
      transactionId: props.transaction.public_id,
      body,
    });
  } else {
    await create.mutateAsync({ budgetId: props.budgetId, month: props.month, body });
  }
  emit("saved");
  emit("close");
}

function onOpenChange(value: boolean): void {
  if (!value) {
    emit("close");
  }
}
</script>

<template>
  <UModal :open="open" :dismissible="false" @update:open="onOpenChange">
    <template #header>
      <h2 class="text-highlighted text-base font-semibold">
        {{ editing ? t("transaction.edit") : t("transaction.add") }}
      </h2>
    </template>

    <template #body>
      <UForm :schema="schema" :state="state" class="space-y-4" @submit="submit">
        <div class="grid gap-4 sm:grid-cols-2">
          <UFormField :label="t('common.date')" name="occurredOn" required>
            <UInput v-model="state.occurredOn" type="date" class="w-full" />
          </UFormField>

          <UFormField :label="t('common.amount')" name="amount" required>
            <UInput v-model="state.amount" inputmode="decimal" class="w-full text-right tabular-nums" />
          </UFormField>

          <UFormField :label="t('transaction.payee')" name="payeeId">
            <USelectMenu
              v-model="state.payeeId"
              :items="payeeOptions"
              label-key="label"
              value-key="value"
              search-input
              clear
              :placeholder="t('transaction.payeePlaceholder')"
              class="w-full" />
          </UFormField>

          <UFormField :label="t('transaction.payeeNew')" name="newPayee" :hint="t('common.optional')">
            <UInput v-model="state.newPayee" class="w-full" />
          </UFormField>

          <UFormField :label="t('transaction.account')" name="accountId" required>
            <USelectMenu
              v-model="state.accountId"
              :items="accountOptions"
              label-key="label"
              value-key="value"
              search-input
              class="w-full" />
          </UFormField>

          <UFormField v-if="splits.length === 0" :label="t('transaction.category')" name="categoryId" required>
            <USelectMenu
              v-model="state.categoryId"
              :items="categoryOptions"
              label-key="label"
              value-key="value"
              search-input
              :placeholder="t('transaction.unallocated')"
              class="w-full" />
          </UFormField>

          <UFormField :label="t('common.memo')" name="memo">
            <UInput v-model="state.memo" class="w-full" />
          </UFormField>
        </div>

        <USwitch v-model="state.cleared" :label="t('transaction.cleared')" />

        <USeparator />

        <div class="space-y-2">
          <UButton
            color="neutral"
            variant="outline"
            size="xs"
            :icon="icons.add"
            :label="t('transaction.splitAdd')"
            @click="addSplit" />

          <div v-for="(entry, index) in splits" :key="index" class="flex items-end gap-2">
            <USelectMenu
              v-model="entry.categoryId"
              :items="categoryOptions"
              label-key="label"
              value-key="value"
              search-input
              size="sm"
              class="min-w-0 flex-1" />
            <UInput v-model="entry.amount" inputmode="decimal" size="sm" class="w-28 text-right tabular-nums" />
            <UButton
              :icon="icons.delete"
              color="error"
              variant="ghost"
              size="xs"
              :aria-label="t('common.delete')"
              @click="removeSplit(index)" />
          </div>

          <UAlert
            v-if="splits.length > 0 && splitDifference !== 0"
            color="error"
            variant="subtle"
            :icon="icons.warning"
            :title="t('transaction.splitDiff', { amount: formatMinor(splitDifference) })" />
          <UAlert
            v-else-if="splits.length > 0"
            color="success"
            variant="subtle"
            :icon="icons.check"
            :title="t('transaction.splitBalanced')" />
        </div>
      </UForm>
    </template>

    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="emit('close')" />
        <UButton
          :label="t('common.save')"
          :loading="create.isPending.value || update.isPending.value"
          :disabled="!canSubmit"
          @click="submit" />
      </div>
    </template>
  </UModal>
</template>
