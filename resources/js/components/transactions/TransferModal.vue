<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { z } from "zod";

import { t } from "@/i18n/id";
import type { Account, Category } from "@/lib/contracts/ledger";
import { todayISO } from "@/lib/dates";
import { minorToWire, parseAmountInput } from "@/lib/money";
import { useTransferMutation } from "@/queries/ledger";

interface TransferState {
  fromId: string;
  toId: string;
  amount: string;
  occurredOn: string;
  memo: string;
  paymentCategory: string;
}

const props = defineProps<{
  open: boolean;
  budgetId: string;
  month: string;
  accounts: Account[];
  categories: Category[];
}>();
const emit = defineEmits<{ close: []; saved: [] }>();

const transfer = useTransferMutation();

const state = ref<TransferState>({
  fromId: "",
  toId: "",
  amount: "",
  occurredOn: todayISO(),
  memo: "",
  paymentCategory: "",
});

const schema = computed(() =>
  z.object({
    fromId: z.string().min(1, t("transaction.accountRequired")),
    toId: z.string().min(1, t("transaction.accountRequired")),
    amount: z.string().refine((value) => (parseAmountInput(value) ?? 0) > 0, t("transaction.amountRequired")),
  }),
);

const accountOptions = computed(() =>
  props.accounts.map((account) => ({ label: account.name, value: account.public_id })),
);
const categoryOptions = computed(() =>
  props.categories.map((category) => ({ label: category.name, value: category.public_id })),
);
const target = computed(() => props.accounts.find((account) => account.public_id === state.value.toId) ?? null);
const needsPayment = computed(() => target.value?.kind === "credit_card");
const canSubmit = computed(
  () =>
    state.value.fromId !== "" &&
    state.value.toId !== "" &&
    state.value.fromId !== state.value.toId &&
    (parseAmountInput(state.value.amount) ?? 0) > 0,
);

watch(
  () => props.open,
  (open) => {
    if (!open) {
      return;
    }
    state.value = {
      fromId: props.accounts[0]?.public_id ?? "",
      toId: props.accounts[1]?.public_id ?? "",
      amount: "",
      occurredOn: todayISO(),
      memo: "",
      paymentCategory: props.categories[0]?.public_id ?? "",
    };
  },
  { immediate: true },
);

async function submit(): Promise<void> {
  const parsed = parseAmountInput(state.value.amount);
  if (!canSubmit.value || parsed === null) {
    return;
  }
  await transfer.mutateAsync({
    budgetId: props.budgetId,
    month: props.month,
    body: {
      from_account_public_id: state.value.fromId,
      to_account_public_id: state.value.toId,
      amount: minorToWire(parsed),
      occurred_on: state.value.occurredOn,
      memo: state.value.memo,
      category_public_id: needsPayment.value ? state.value.paymentCategory : undefined,
    },
  });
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
      <h2 class="text-highlighted text-base font-semibold">{{ t("transaction.transferTitle") }}</h2>
    </template>

    <template #body>
      <UForm :schema="schema" :state="state" class="space-y-4" @submit="submit">
        <UFormField :label="t('transaction.transferFrom')" name="fromId" required>
          <USelectMenu
            v-model="state.fromId"
            :items="accountOptions"
            label-key="label"
            value-key="value"
            search-input
            class="w-full" />
        </UFormField>

        <UFormField :label="t('transaction.transferTo')" name="toId" required>
          <USelectMenu
            v-model="state.toId"
            :items="accountOptions"
            label-key="label"
            value-key="value"
            search-input
            class="w-full" />
        </UFormField>

        <UFormField v-if="needsPayment" :label="t('transaction.transferPayment')" name="paymentCategory">
          <USelectMenu
            v-model="state.paymentCategory"
            :items="categoryOptions"
            label-key="label"
            value-key="value"
            search-input
            class="w-full" />
        </UFormField>

        <UFormField :label="t('common.amount')" name="amount" required>
          <UInput v-model="state.amount" inputmode="decimal" class="w-full text-right tabular-nums" />
        </UFormField>

        <UFormField :label="t('common.date')" name="occurredOn" required>
          <UInput v-model="state.occurredOn" type="date" class="w-full" />
        </UFormField>

        <UFormField :label="t('common.memo')" name="memo">
          <UInput v-model="state.memo" class="w-full" />
        </UFormField>
      </UForm>
    </template>

    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="emit('close')" />
        <UButton
          :label="t('transaction.transfer')"
          :loading="transfer.isPending.value"
          :disabled="!canSubmit"
          @click="submit" />
      </div>
    </template>
  </UModal>
</template>
