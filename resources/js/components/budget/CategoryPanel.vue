<script setup lang="ts">
import { CalendarDate } from "@internationalized/date";
import { computed, ref, watch } from "vue";

import AvailablePill from "@/components/budget/AvailablePill.vue";
import InlineAmount from "@/components/budget/InlineAmount.vue";
import { t } from "@/i18n/id";
import type { MonthCategory } from "@/lib/contracts/budget";
import type { Transaction } from "@/lib/contracts/ledger";
import { shortDate } from "@/lib/dates";
import { icons } from "@/lib/icons";
import { formatAmountInput, formatMinor, formatMoney, minorFromWire, parseAmountInput } from "@/lib/money";

interface TargetFormPayload {
  cadence: string;
  behavior: string;
  amountMinor: number;
  dueDay: number | null;
  dueMonth: number | null;
  dueDate: string | null;
  repeatMonths: number | null;
  startMonth: string | null;
  endMonth: string | null;
}

const props = withDefaults(
  defineProps<{
    category: MonthCategory;
    transactions: Transaction[];
    month?: string;
    targetSaving?: boolean;
    editTargetToken?: number;
  }>(),
  { month: "", targetSaving: false, editTargetToken: 0 },
);
const emit = defineEmits<{
  assign: [minor: number];
  snooze: [];
  move: [];
  "save-target": [payload: TargetFormPayload];
}>();

const assigned = computed(() => minorFromWire(props.category.assigned_minor));
const activity = computed(() => minorFromWire(props.category.activity_minor));
const available = computed(() => minorFromWire(props.category.available_minor));
const carry = computed(() => available.value - assigned.value - activity.value);
const underfunded = computed(() => minorFromWire(props.category.target?.underfunded_minor ?? "0.00"));
const targetAmount = computed(() => formatMoney(props.category.target?.amount_minor ?? "0.00"));

const cadenceLabel = computed(() => {
  const cadence = props.category.target?.cadence;
  if (cadence === "weekly") {
    return t("budget.cadenceWeekly");
  }
  if (cadence === "yearly") {
    return t("budget.cadenceYearly");
  }
  if (cadence === "custom") {
    return t("budget.cadenceCustom");
  }
  if (cadence === "by_date") {
    return t("budget.cadenceByDate");
  }
  return t("budget.cadenceMonthly");
});

const targetText = computed(() => {
  const target = props.category.target;
  if (!target) {
    return t("budget.targetNone");
  }
  if (target.behavior === "refill") {
    return t("budget.targetRefill", { amount: targetAmount.value });
  }
  return t("budget.targetLine", { amount: targetAmount.value, cadence: cadenceLabel.value });
});

const targetProgress = computed(() => {
  if (underfunded.value <= 0) {
    return 100;
  }
  const needed = Math.max(underfunded.value + available.value, 1);
  return Math.min(100, Math.round((Math.max(available.value, 0) / needed) * 100));
});

const targetTone = computed<"success" | "warning" | "error">(() => {
  if (available.value < 0) {
    return "error";
  }
  return underfunded.value > 0 ? "warning" : "success";
});

function fillTarget(): void {
  if (underfunded.value > 0) {
    emit("assign", assigned.value + underfunded.value);
  }
}

const cadenceOptions = computed(() => [
  { label: t("budget.cadenceWeekly"), value: "weekly" },
  { label: t("budget.cadenceMonthly"), value: "monthly" },
  { label: t("budget.cadenceYearly"), value: "yearly" },
  { label: t("budget.cadenceCustom"), value: "custom" },
]);
const behaviorOptions = computed(() => [
  { label: t("budget.behaviorSetAside"), value: "set_aside" },
  { label: t("budget.behaviorRefill"), value: "refill" },
  { label: t("budget.behaviorHaveBalance"), value: "have_balance" },
]);
const weekdayOptions = computed(() => [
  { label: t("budget.weekdayMonday"), value: "1" },
  { label: t("budget.weekdayTuesday"), value: "2" },
  { label: t("budget.weekdayWednesday"), value: "3" },
  { label: t("budget.weekdayThursday"), value: "4" },
  { label: t("budget.weekdayFriday"), value: "5" },
  { label: t("budget.weekdaySaturday"), value: "6" },
  { label: t("budget.weekdaySunday"), value: "7" },
]);
const monthDayOptions = computed(() => [
  { label: t("budget.dueDayLast"), value: "last" },
  ...Array.from({ length: 31 }, (_, index) => ({
    label: t("budget.dueDayOption", { day: String(index + 1) }),
    value: String(index + 1),
  })),
]);

const targetEditing = ref(false);
const targetSubmitted = ref(false);
const targetForm = ref({
  cadence: "monthly",
  behavior: "set_aside",
  amount: "",
  weekday: "1",
  monthDay: "last",
  dueDate: "",
  repeat: false,
  repeatMonths: 1,
});

function parseIsoDate(value: string): CalendarDate | null {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) {
    return null;
  }
  return new CalendarDate(Number(value.slice(0, 4)), Number(value.slice(5, 7)), Number(value.slice(8, 10)));
}

function isoDate(value: CalendarDate | null): string {
  if (!value) {
    return "";
  }
  return `${String(value.year).padStart(4, "0")}-${String(value.month).padStart(2, "0")}-${String(value.day).padStart(2, "0")}`;
}

const dueDateModel = computed<CalendarDate | null>({
  get: () => parseIsoDate(targetForm.value.dueDate),
  set: (value) => {
    targetForm.value.dueDate = isoDate(value);
  },
});

const isWeekly = computed(() => targetForm.value.cadence === "weekly");
const isMonthly = computed(() => targetForm.value.cadence === "monthly");
const isYearly = computed(() => targetForm.value.cadence === "yearly");
const isCustom = computed(() => targetForm.value.cadence === "custom");
const needsDate = computed(() => isYearly.value || isCustom.value);
const amountLabel = computed(() => (isCustom.value ? t("settings.targetAmount") : t("budget.planNeed")));
const behaviorLabel = computed(() => {
  if (isYearly.value) {
    return t("budget.planBehaviorYearly");
  }
  if (isCustom.value) {
    return t("budget.planBehaviorCustom");
  }
  return t("budget.planBehaviorMonthly");
});

function targetCadence(target: MonthCategory["target"]): string {
  if (target?.cadence === "by_date") {
    return "custom";
  }
  return target?.cadence ?? "monthly";
}

function initialDueDate(target: MonthCategory["target"], cadence: string): string {
  if (target?.due_date) {
    return target.due_date;
  }
  if (cadence === "yearly" && target?.due_month) {
    const year = props.month.slice(0, 4) || "2026";
    const month = String(target.due_month).padStart(2, "0");
    const day = String(target.due_day ?? 1).padStart(2, "0");
    return `${year}-${month}-${day}`;
  }
  if (cadence === "custom" && target?.start_month) {
    return `${target.start_month}-01`;
  }
  return "";
}

function initialWeekday(target: MonthCategory["target"]): string {
  const dueDay = target?.due_day;
  return dueDay != null && dueDay >= 1 && dueDay <= 7 ? String(dueDay) : "1";
}

function initialMonthDay(target: MonthCategory["target"]): string {
  return target?.due_day == null ? "last" : String(target.due_day);
}

function initialRepeat(target: MonthCategory["target"], cadence: string): boolean {
  return cadence === "custom" && (target?.repeat_months ?? 0) > 0 && !target?.end_month;
}

function openTargetForm(): void {
  const target = props.category.target;
  const cadence = targetCadence(target);
  targetForm.value = {
    cadence,
    behavior: target?.behavior ?? "set_aside",
    amount: formatAmountInput(minorFromWire(target?.amount_minor ?? "0.00")),
    weekday: initialWeekday(target),
    monthDay: initialMonthDay(target),
    dueDate: initialDueDate(target, cadence),
    repeat: initialRepeat(target, cadence),
    repeatMonths: target?.repeat_months ?? 1,
  };
  targetEditing.value = true;
}

function saveTargetForm(): void {
  const parsed = parseAmountInput(targetForm.value.amount);
  if (parsed === null || parsed <= 0) {
    return;
  }
  const form = targetForm.value;
  const payload: TargetFormPayload = {
    cadence: form.cadence,
    behavior: form.behavior,
    amountMinor: parsed,
    dueDay: null,
    dueMonth: null,
    dueDate: null,
    repeatMonths: null,
    startMonth: null,
    endMonth: null,
  };
  if (form.cadence === "weekly") {
    payload.dueDay = Number(form.weekday);
  } else if (form.cadence === "monthly") {
    payload.dueDay = form.monthDay === "last" ? null : Number(form.monthDay);
  } else if (form.cadence === "yearly") {
    if (form.dueDate === "") {
      return;
    }
    payload.dueDay = Number(form.dueDate.slice(8, 10));
    payload.dueMonth = Number(form.dueDate.slice(5, 7));
    payload.dueDate = form.dueDate;
  } else if (form.cadence === "custom") {
    if (form.dueDate === "") {
      return;
    }
    payload.dueDay = Number(form.dueDate.slice(8, 10));
    payload.dueMonth = Number(form.dueDate.slice(5, 7));
    payload.dueDate = form.dueDate;
    payload.repeatMonths = form.repeat ? Math.max(1, form.repeatMonths) : 1;
    payload.startMonth = form.dueDate.slice(0, 7);
    payload.endMonth = form.repeat ? null : form.dueDate.slice(0, 7);
  }
  targetSubmitted.value = true;
  emit("save-target", payload);
}

watch(
  () => props.targetSaving,
  (value, previous) => {
    if (targetSubmitted.value && previous && !value) {
      targetSubmitted.value = false;
      targetEditing.value = false;
    }
  },
);

watch(
  () => props.category.id,
  () => {
    targetEditing.value = false;
    targetSubmitted.value = false;
  },
);

let seenTargetToken = 0;
watch(
  () => props.editTargetToken,
  (token) => {
    if (token > seenTargetToken) {
      seenTargetToken = token;
      openTargetForm();
    }
  },
  { immediate: true },
);

function recentLabel(entry: Transaction): string {
  if (entry.memo !== "") {
    return entry.memo;
  }
  return minorFromWire(entry.amount) > 0 ? t("transaction.inflow") : t("common.emptyValue");
}
</script>

<template>
  <UCard class="overflow-hidden" :ui="{ body: 'p-0', header: 'px-4 py-3', footer: 'px-4 py-3' }">
    <template #header>
      <div class="flex items-start justify-between gap-3">
        <div class="min-w-0">
          <h2 class="text-highlighted truncate text-base font-semibold">{{ category.name }}</h2>
          <p class="text-muted mt-0.5 text-xs">{{ targetText }}</p>
        </div>
        <UBadge v-if="category.target?.snoozed" color="warning" variant="subtle" :label="t('budget.snoozed')" />
      </div>
    </template>

    <div class="space-y-4 p-4">
      <div class="space-y-1">
        <div class="flex items-center justify-between gap-3">
          <span class="text-muted text-xs font-medium">{{ t("budget.columnAvailable") }}</span>
          <AvailablePill :value="category.available_minor" :category="category" size="md" />
        </div>
        <p v-if="available < 0" class="text-error text-right text-xs font-medium">
          {{ t("budget.statusOver", { amount: formatMinor(Math.abs(available)) }) }}
        </p>
      </div>

      <dl class="divide-default divide-y text-sm">
        <div class="flex items-center justify-between gap-3 py-2.5">
          <dt class="text-muted">{{ t("budget.carry") }}</dt>
          <dd class="text-right tabular-nums" :class="carry < 0 ? 'text-error' : 'text-default'">
            {{ formatMinor(carry) }}
          </dd>
        </div>
        <div class="flex items-center justify-between gap-3 py-2.5">
          <dt class="text-muted">{{ t("budget.columnAssigned") }}</dt>
          <dd class="min-w-0">
            <InlineAmount
              :value="category.assigned_minor"
              :label="`${t('budget.columnAssigned')} ${category.name}`"
              @save="(minor: number) => emit('assign', minor)" />
          </dd>
        </div>
        <div class="flex items-center justify-between gap-3 py-2.5">
          <dt class="text-muted">{{ t("budget.columnActivity") }}</dt>
          <dd class="text-right tabular-nums" :class="activity < 0 ? 'text-default' : 'text-success'">
            {{ formatMinor(activity) }}
          </dd>
        </div>
      </dl>

      <USeparator />
      <section class="space-y-2">
        <div class="flex items-center justify-between gap-2">
          <h3 class="text-highlighted text-xs font-semibold">{{ t("settings.targets") }}</h3>
          <UButton
            v-if="!targetEditing"
            :icon="category.target ? icons.edit : icons.add"
            color="neutral"
            variant="ghost"
            size="xs"
            :aria-label="t('budget.plan')"
            @click="openTargetForm" />
        </div>
        <form v-if="targetEditing" class="space-y-3" @submit.prevent="saveTargetForm">
          <UFormField :label="t('budget.planCadence')">
            <UTabs
              :model-value="targetForm.cadence"
              :items="cadenceOptions"
              :content="false"
              size="xs"
              class="w-full"
              :aria-label="t('budget.planCadence')"
              @update:model-value="(value: string | number) => (targetForm.cadence = String(value))" />
          </UFormField>
          <UFormField :label="amountLabel">
            <UInput
              v-model="targetForm.amount"
              inputmode="decimal"
              size="sm"
              :aria-label="amountLabel"
              class="w-full text-right tabular-nums" />
          </UFormField>
          <template v-if="isWeekly">
            <UFormField :label="t('budget.planWeeklyBy')">
              <USelect
                v-model="targetForm.weekday"
                :items="weekdayOptions"
                value-key="value"
                size="sm"
                :aria-label="t('budget.planWeeklyBy')"
                class="w-full" />
            </UFormField>
          </template>
          <template v-else-if="isMonthly">
            <UFormField :label="t('budget.planMonthlyBy')">
              <USelect
                v-model="targetForm.monthDay"
                :items="monthDayOptions"
                value-key="value"
                size="sm"
                :aria-label="t('budget.planMonthlyBy')"
                class="w-full" />
            </UFormField>
          </template>
          <template v-else-if="isCustom">
            <UFormField :label="behaviorLabel">
              <USelect
                v-model="targetForm.behavior"
                :items="behaviorOptions"
                value-key="value"
                size="sm"
                :aria-label="behaviorLabel"
                class="w-full" />
            </UFormField>
          </template>
          <template v-if="isYearly">
            <UFormField :label="t('budget.planYearlyBy')">
              <UInputDate v-model="dueDateModel" size="sm" class="w-full" :aria-label="t('budget.planYearlyBy')" />
            </UFormField>
          </template>
          <template v-else-if="isCustom">
            <UFormField :label="t('budget.planCustomDue')">
              <UInputDate v-model="dueDateModel" size="sm" class="w-full" :aria-label="t('budget.planCustomDue')" />
            </UFormField>
            <USwitch v-model="targetForm.repeat" :label="t('budget.planRepeat')" />
            <UFormField v-if="targetForm.repeat" :label="t('budget.planRepeatEvery')">
              <UInputNumber
                v-model="targetForm.repeatMonths"
                :min="1"
                size="sm"
                class="w-full"
                :aria-label="t('budget.planRepeatEvery')" />
            </UFormField>
          </template>
          <UFormField v-if="!isCustom" :label="behaviorLabel">
            <USelect
              v-model="targetForm.behavior"
              :items="behaviorOptions"
              value-key="value"
              size="sm"
              :aria-label="behaviorLabel"
              class="w-full" />
          </UFormField>
          <div class="flex justify-end gap-2">
            <UButton
              color="neutral"
              variant="ghost"
              size="sm"
              :label="t('common.cancel')"
              @click="targetEditing = false" />
            <UButton
              type="submit"
              size="sm"
              :label="t('settings.targetSave')"
              :loading="targetSaving"
              :disabled="needsDate && targetForm.dueDate === ''" />
          </div>
        </form>
        <template v-else-if="category.target">
          <UProgress :model-value="targetProgress" :color="targetTone" size="sm" />
          <p class="text-muted text-xs">
            {{ targetText }} ·
            <span :class="underfunded > 0 ? 'text-warning font-medium' : 'text-success font-medium'">
              {{
                underfunded > 0 ? t("budget.statusUnder", { amount: formatMinor(underfunded) }) : t("budget.statusFull")
              }}
            </span>
          </p>
          <UButton
            :label="t('budget.fillTarget')"
            :icon="icons.target"
            :disabled="underfunded <= 0"
            block
            size="sm"
            @click="fillTarget" />
        </template>
        <template v-else>
          <p class="text-muted text-xs">{{ t("budget.targetNone") }}</p>
          <UButton
            :label="t('budget.plan')"
            :icon="icons.target"
            color="neutral"
            variant="outline"
            block
            size="sm"
            @click="openTargetForm" />
        </template>
      </section>

      <div class="grid grid-cols-2 gap-2">
        <UButton
          :label="t('budget.move')"
          :icon="icons.move"
          color="neutral"
          variant="outline"
          size="sm"
          block
          @click="emit('move')" />
        <UButton
          :label="category.target?.snoozed ? t('budget.unsnooze') : t('budget.snooze')"
          :icon="icons.snooze"
          color="neutral"
          variant="outline"
          size="sm"
          block
          @click="emit('snooze')" />
      </div>
    </div>

    <template #footer>
      <h3 class="text-muted mb-3 text-xs font-medium">{{ t("budget.recent") }}</h3>
      <UEmpty
        v-if="transactions.length === 0"
        :title="t('budget.recentEmpty')"
        :icon="icons.empty"
        size="sm"
        variant="naked" />
      <ul v-else class="space-y-2.5">
        <li v-for="entry in transactions" :key="entry.public_id" class="flex justify-between gap-3 text-sm">
          <span class="text-muted truncate">{{ shortDate(entry.occurred_on) }} · {{ recentLabel(entry) }}</span>
          <span class="shrink-0 text-right tabular-nums">{{ formatMoney(entry.amount) }}</span>
        </li>
      </ul>
    </template>
  </UCard>
</template>
