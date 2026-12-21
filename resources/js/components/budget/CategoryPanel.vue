<script setup lang="ts">
import { computed } from "vue";

import AvailablePill from "@/components/budget/AvailablePill.vue";
import InlineAmount from "@/components/budget/InlineAmount.vue";
import { t } from "@/i18n/id";
import type { MonthCategory } from "@/lib/contracts/budget";
import type { Transaction } from "@/lib/contracts/ledger";
import { shortDate } from "@/lib/dates";
import { icons } from "@/lib/icons";
import { formatMinor, formatMoney, minorFromWire } from "@/lib/money";

const props = defineProps<{ category: MonthCategory; transactions: Transaction[] }>();
const emit = defineEmits<{ assign: [minor: number]; snooze: []; move: []; target: [] }>();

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
            :icon="icons.edit"
            color="neutral"
            variant="ghost"
            size="xs"
            :aria-label="t('budget.plan')"
            @click="emit('target')" />
        </div>
        <template v-if="category.target">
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
            @click="emit('target')" />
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
