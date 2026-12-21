<script setup lang="ts">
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
}

const props = withDefaults(
  defineProps<{
    category: MonthCategory;
    transactions: Transaction[];
    targetSaving?: boolean;
    editTargetToken?: number;
  }>(),
  { targetSaving: false, editTargetToken: 0 },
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
  { label: t("budget.cadenceMonthly"), value: "monthly" },
  { label: t("budget.cadenceWeekly"), value: "weekly" },
  { label: t("budget.cadenceYearly"), value: "yearly" },
  { label: t("budget.cadenceCustom"), value: "custom" },
  { label: t("budget.cadenceByDate"), value: "by_date" },
]);
const behaviorOptions = computed(() => [
  { label: t("budget.behaviorSetAside"), value: "set_aside" },
  { label: t("budget.behaviorRefill"), value: "refill" },
  { label: t("budget.behaviorHaveBalance"), value: "have_balance" },
]);
const dueDayOptions = computed(() => [
  { label: t("budget.dueDayNone"), value: "none" },
  ...Array.from({ length: 31 }, (_, index) => ({
    label: t("budget.dueDayOption", { day: String(index + 1) }),
    value: String(index + 1),
  })),
]);

const targetEditing = ref(false);
const targetSubmitted = ref(false);
const targetForm = ref({ cadence: "monthly", behavior: "set_aside", amount: "", dueDay: "none" });

function openTargetForm(): void {
  const target = props.category.target;
  targetForm.value = {
    cadence: target?.cadence ?? "monthly",
    behavior: target?.behavior ?? "set_aside",
    amount: formatAmountInput(minorFromWire(target?.amount_minor ?? "0.00")),
    dueDay: target?.due_day === null || target?.due_day === undefined ? "none" : String(target.due_day),
  };
  targetEditing.value = true;
}

function saveTargetForm(): void {
  const parsed = parseAmountInput(targetForm.value.amount);
  if (parsed === null || parsed <= 0) {
    return;
  }
  targetSubmitted.value = true;
  emit("save-target", {
    cadence: targetForm.value.cadence,
    behavior: targetForm.value.behavior,
    amountMinor: parsed,
    dueDay: targetForm.value.dueDay === "none" ? null : Number(targetForm.value.dueDay),
  });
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
        <div class="flex items-center justify-between gap-3 py-2">
          <dt class="text-muted">{{ t("budget.carry") }}</dt>
          <dd class="text-right tabular-nums" :class="carry < 0 ? 'text-error' : 'text-default'">
            {{ formatMinor(carry) }}
          </dd>
        </div>
        <div class="flex items-center justify-between gap-3 py-2">
          <dt class="text-muted">{{ t("budget.columnAssigned") }}</dt>
          <dd class="min-w-0">
            <InlineAmount
              :value="category.assigned_minor"
              :label="`${t('budget.columnAssigned')} ${category.name}`"
              @save="(minor: number) => emit('assign', minor)" />
          </dd>
        </div>
        <div class="flex items-center justify-between gap-3 py-2">
          <dt class="text-muted">{{ t("budget.columnActivity") }}</dt>
          <dd class="text-right tabular-nums" :class="activity < 0 ? 'text-default' : 'text-success'">
            {{ formatMinor(activity) }}
          </dd>
        </div>
      </dl>

      <section class="bg-elevated/60 space-y-2 rounded-lg p-3">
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
            <USelectMenu
              v-model="targetForm.cadence"
              :items="cadenceOptions"
              label-key="label"
              value-key="value"
              size="sm"
              :aria-label="t('budget.planCadence')"
              class="w-full" />
          </UFormField>
          <UFormField :label="t('settings.targetAmount')">
            <UInput
              v-model="targetForm.amount"
              inputmode="decimal"
              size="sm"
              :aria-label="t('settings.targetAmount')"
              class="w-full text-right tabular-nums" />
          </UFormField>
          <UFormField :label="t('budget.dueDay')">
            <USelectMenu
              v-model="targetForm.dueDay"
              :items="dueDayOptions"
              label-key="label"
              value-key="value"
              search-input
              size="sm"
              :aria-label="t('budget.dueDay')"
              class="w-full" />
          </UFormField>
          <UFormField :label="t('budget.planBehavior')">
            <USelectMenu
              v-model="targetForm.behavior"
              :items="behaviorOptions"
              label-key="label"
              value-key="value"
              size="sm"
              :aria-label="t('budget.planBehavior')"
              class="w-full" />
          </UFormField>
          <div class="flex justify-end gap-2">
            <UButton
              color="neutral"
              variant="ghost"
              size="sm"
              :label="t('common.cancel')"
              @click="targetEditing = false" />
            <UButton type="submit" size="sm" :label="t('settings.targetSave')" :loading="targetSaving" />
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
      <h3 class="text-muted mb-2 text-xs font-medium">{{ t("budget.recent") }}</h3>
      <UEmpty v-if="transactions.length === 0" :title="t('budget.recentEmpty')" :icon="icons.empty" size="sm" />
      <ul v-else class="space-y-2">
        <li v-for="entry in transactions" :key="entry.public_id" class="flex justify-between gap-3 text-sm">
          <span class="text-muted truncate">{{ shortDate(entry.occurred_on) }} · {{ recentLabel(entry) }}</span>
          <span class="shrink-0 text-right tabular-nums">{{ formatMoney(entry.amount) }}</span>
        </li>
      </ul>
    </template>
  </UCard>
</template>
