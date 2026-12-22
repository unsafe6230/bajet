<script setup lang="ts">
import { computed } from "vue";

import { t } from "@/i18n/id";
import type { MonthCategory } from "@/lib/contracts/budget";
import { icons } from "@/lib/icons";
import { formatMinor, formatMoney, minorFromWire } from "@/lib/money";

const props = withDefaults(defineProps<{ value: string; category?: MonthCategory | null; size?: "sm" | "md" }>(), {
  category: null,
  size: "sm",
});

const minor = computed(() => minorFromWire(props.value));
const target = computed(() => props.category?.target ?? null);
const underfunded = computed(() => minorFromWire(target.value?.underfunded_minor ?? "0.00"));
const amount = computed(() => formatMoney(props.value));

const color = computed<"error" | "warning" | "success" | "neutral">(() => {
  if (minor.value < 0) {
    return "error";
  }
  if (!target.value || target.value.snoozed) {
    return "neutral";
  }
  return underfunded.value > 0 ? "warning" : "success";
});

const showBadge = computed(() => minor.value < 0 || (target.value !== null && !target.value.snoozed));

const icon = computed(() => {
  if (minor.value < 0) {
    return icons.warning;
  }
  if (target.value && !target.value.snoozed) {
    return underfunded.value > 0 ? icons.snooze : icons.check;
  }
  return "";
});

const hint = computed(() => {
  if (minor.value < 0) {
    return t("budget.statusOver", { amount: formatMinor(Math.abs(minor.value)) });
  }
  if (target.value && !target.value.snoozed && underfunded.value > 0) {
    return t("budget.statusUnder", { amount: formatMinor(underfunded.value) });
  }
  return target.value && !target.value.snoozed ? t("budget.statusFull") : "";
});
</script>

<template>
  <UBadge v-if="showBadge" :color="color" variant="soft" :size="size" class="tabular-nums" :title="hint">
    <UIcon v-if="icon" :name="icon" class="size-3.5" aria-hidden="true" />
    {{ amount }}
  </UBadge>
  <span
    v-else
    class="text-muted inline-flex items-center justify-end font-medium tabular-nums"
    :class="size === 'md' ? 'text-sm' : 'text-xs'"
    :title="hint">
    {{ amount }}
  </span>
</template>
