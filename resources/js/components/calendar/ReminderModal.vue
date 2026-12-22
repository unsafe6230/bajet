<script setup lang="ts">
import { useToast } from "@nuxt/ui/composables/useToast";
import { computed, ref, watch } from "vue";

import { t } from "@/i18n/id";
import { isValidISODate } from "@/lib/calendar";
import type { Category } from "@/lib/contracts/ledger";
import type { Reminder, ReminderRecurrence } from "@/lib/contracts/reminders";
import { icons } from "@/lib/icons";
import { formatAmountInput, minorFromWire, minorToWire, parseAmountInput } from "@/lib/money";
import { useCreateReminderMutation, useUpdateReminderMutation } from "@/queries/reminders";

const props = defineProps<{
  open: boolean;
  budgetId: string;
  reminder: Reminder | null;
  categories: Category[];
  defaultDate: string;
}>();
const emit = defineEmits<{ close: []; saved: [reminder: Reminder] }>();

const toast = useToast();
const create = useCreateReminderMutation();
const update = useUpdateReminderMutation();

interface FormState {
  title: string;
  notes: string;
  dueOn: string;
  recurrence: ReminderRecurrence;
  repeatEvery: number;
  leadDays: number;
  amount: string;
  categoryId: string;
  isActive: boolean;
}

const state = ref<FormState>({
  title: "",
  notes: "",
  dueOn: "",
  recurrence: "none",
  repeatEvery: 1,
  leadDays: 7,
  amount: "",
  categoryId: "",
  isActive: true,
});
const attempted = ref(false);

const editing = computed(() => props.reminder !== null);
const modalOpen = computed({
  get: () => props.open,
  set: (value: boolean) => {
    if (!value) {
      emit("close");
    }
  },
});

const recurrenceOptions = computed(() => [
  { label: t("reminder.recurrenceNone"), value: "none" },
  { label: t("reminder.recurrenceDaily"), value: "daily" },
  { label: t("reminder.recurrenceWeekly"), value: "weekly" },
  { label: t("reminder.recurrenceMonthly"), value: "monthly" },
  { label: t("reminder.recurrenceYearly"), value: "yearly" },
]);

const categoryOptions = computed(() => [
  { label: t("reminder.categoryNone"), value: "" },
  ...props.categories.map((category) => ({ label: category.name, value: category.public_id })),
]);

const repeatUnit = computed(() => {
  if (state.value.recurrence === "daily") {
    return t("reminder.repeatUnitDay");
  }
  if (state.value.recurrence === "weekly") {
    return t("reminder.repeatUnitWeek");
  }
  if (state.value.recurrence === "yearly") {
    return t("reminder.repeatUnitYear");
  }
  return t("reminder.repeatUnitMonth");
});

const titleError = computed(() =>
  attempted.value && state.value.title.trim() === "" ? t("reminder.titleRequired") : "",
);
const dateError = computed(() =>
  attempted.value && !isValidISODate(state.value.dueOn) ? t("reminder.dueOnRequired") : "",
);
const amountError = computed(() => {
  if (!attempted.value || state.value.amount.trim() === "") {
    return "";
  }
  return parseAmountInput(state.value.amount) === null ? t("common.error") : "";
});

function reset(): void {
  const source = props.reminder;
  state.value = {
    title: source?.title ?? "",
    notes: source?.notes ?? "",
    dueOn: source?.due_on ?? props.defaultDate,
    recurrence: source?.recurrence ?? "none",
    repeatEvery: source?.repeat_every ?? 1,
    leadDays: source?.lead_days ?? 7,
    amount: source ? formatAmountInput(minorFromWire(source.amount)) : "",
    categoryId: source?.category_public_id ?? "",
    isActive: source?.is_active ?? true,
  };
  attempted.value = false;
}

watch(
  () => [props.open, props.reminder?.public_id, props.defaultDate] as const,
  () => {
    if (props.open) {
      reset();
    }
  },
  { immediate: true },
);

function submit(): void {
  attempted.value = true;
  const amount = state.value.amount.trim() === "" ? 0 : parseAmountInput(state.value.amount);
  if (
    titleError.value !== "" ||
    dateError.value !== "" ||
    amountError.value !== "" ||
    amount === null ||
    state.value.repeatEvery < 1 ||
    state.value.leadDays < 0
  ) {
    return;
  }
  const body = {
    title: state.value.title.trim(),
    notes: state.value.notes,
    due_on: state.value.dueOn,
    recurrence: state.value.recurrence,
    repeat_every: state.value.repeatEvery,
    lead_days: state.value.leadDays,
    amount: minorToWire(amount),
    category_public_id: state.value.categoryId,
    is_active: state.value.isActive,
  };
  const onSuccess = (saved: Reminder): void => {
    toast.add({ title: t("common.saved"), duration: 2500 });
    emit("saved", saved);
    emit("close");
  };
  if (props.reminder) {
    update.mutate({ budgetId: props.budgetId, reminderId: props.reminder.public_id, body }, { onSuccess });
  } else {
    create.mutate({ budgetId: props.budgetId, body }, { onSuccess });
  }
}
</script>

<template>
  <UModal v-model:open="modalOpen" :dismissible="false">
    <template #header>
      <h2 class="text-highlighted text-base font-semibold">
        {{ editing ? t("reminder.formTitleEdit") : t("reminder.formTitleCreate") }}
      </h2>
    </template>
    <template #body>
      <UForm :state="state" class="space-y-4" @submit="submit">
        <UFormField :label="t('reminder.title')" name="title" required :error="titleError">
          <UInput v-model="state.title" class="w-full" autofocus maxlength="120" />
        </UFormField>
        <UFormField :label="t('reminder.notes')" name="notes">
          <UTextarea v-model="state.notes" :rows="2" class="w-full" maxlength="2000" />
        </UFormField>
        <div class="grid gap-4 sm:grid-cols-2">
          <UFormField :label="t('reminder.dueOn')" name="dueOn" required :error="dateError">
            <UInput v-model="state.dueOn" type="date" class="w-full" />
          </UFormField>
          <UFormField :label="t('reminder.recurrence')" name="recurrence">
            <USelectMenu
              v-model="state.recurrence"
              :items="recurrenceOptions"
              label-key="label"
              value-key="value"
              class="w-full" />
          </UFormField>
          <UFormField
            v-if="state.recurrence !== 'none'"
            :label="`${t('reminder.repeatEvery')} (${repeatUnit})`"
            name="repeatEvery">
            <UInputNumber v-model="state.repeatEvery" :min="1" :max="120" class="w-full" />
          </UFormField>
          <UFormField :label="t('reminder.leadDays')" name="leadDays">
            <UInputNumber v-model="state.leadDays" :min="0" :max="365" class="w-full" />
          </UFormField>
          <UFormField :label="t('reminder.amount')" name="amount" :error="amountError">
            <UInput v-model="state.amount" inputmode="decimal" class="w-full text-right tabular-nums" />
          </UFormField>
          <UFormField :label="t('reminder.category')" name="categoryId">
            <USelectMenu
              v-model="state.categoryId"
              :items="categoryOptions"
              label-key="label"
              value-key="value"
              search-input
              class="w-full" />
          </UFormField>
        </div>
        <USwitch v-model="state.isActive" :label="t('reminder.active')" />
      </UForm>
    </template>
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="emit('close')" />
        <UButton
          :label="t('common.save')"
          :icon="icons.save"
          :loading="create.isPending.value || update.isPending.value"
          @click="submit" />
      </div>
    </template>
  </UModal>
</template>
