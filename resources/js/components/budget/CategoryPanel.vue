<script setup lang="ts">
import { computed } from "vue";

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
const targetProgress = computed(() => {
  if (underfunded.value <= 0) {
    return 100;
  }
  const needed = Math.max(underfunded.value + available.value, 1);
  return Math.min(100, Math.round((Math.max(available.value, 0) / needed) * 100));
});

const targetText = computed(() => {
  const target = props.category.target;
  if (!target) {
    return t("budget.targetNone");
  }
  if (target.behavior === "refill") {
    return t("budget.targetRefill", { amount: targetAmount.value });
  }
  return t("budget.targetMonthly", { amount: targetAmount.value });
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
  <UCard :aria-label="t('budget.panelTitle')">
    <template #header>
      <div class="flex items-start justify-between gap-2">
        <div>
          <h2 class="text-highlighted text-base font-semibold">{{ category.name }}</h2>
          <p class="text-muted mt-1 text-xs">{{ targetText }}</p>
        </div>
        <UBadge v-if="category.target?.snoozed" color="warning" variant="subtle" :label="t('budget.snoozed')" />
      </div>
    </template>

    <dl class="grid grid-cols-2 gap-3 text-sm">
      <div>
        <dt class="text-muted text-xs">{{ t("budget.columnAvailable") }}</dt>
        <dd
          class="text-right tabular-nums"
          :class="available < 0 ? 'text-error font-medium' : available > 0 ? 'text-success' : 'text-muted'">
          {{ formatMoney(category.available_minor) }}
        </dd>
      </div>
      <div>
        <dt class="text-muted text-xs">{{ t("budget.carry") }}</dt>
        <dd class="text-right tabular-nums">{{ formatMinor(carry) }}</dd>
      </div>
      <div>
        <dt class="text-muted text-xs">{{ t("budget.columnAssigned") }}</dt>
        <dd class="text-right tabular-nums">{{ formatMoney(category.assigned_minor) }}</dd>
      </div>
      <div>
        <dt class="text-muted text-xs">{{ t("budget.columnActivity") }}</dt>
        <dd class="text-right tabular-nums">{{ formatMoney(category.activity_minor) }}</dd>
      </div>
    </dl>

    <div v-if="category.target" class="mt-4 space-y-1">
      <UProgress :model-value="targetProgress" size="sm" />
      <p class="text-muted text-xs">
        {{ t("budget.targetSummary") }} · {{ targetAmount }} ·
        {{ t("budget.statusUnder", { amount: formatMinor(underfunded) }) }}
      </p>
    </div>

    <div class="mt-4 grid gap-2">
      <UButton
        :label="t('budget.fillTarget')"
        :icon="icons.target"
        :disabled="underfunded <= 0"
        block
        @click="fillTarget" />
      <UButton
        :label="t('budget.move')"
        :icon="icons.move"
        color="neutral"
        variant="outline"
        block
        @click="emit('move')" />
      <UButton
        :label="category.target?.snoozed ? t('budget.unsnooze') : t('budget.snooze')"
        :icon="icons.snooze"
        color="neutral"
        variant="outline"
        block
        @click="emit('snooze')" />
      <UButton
        :label="t('budget.plan')"
        :icon="icons.preferences"
        color="neutral"
        variant="outline"
        block
        @click="emit('target')" />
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
