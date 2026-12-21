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

const tone = computed(() => {
  if (minor.value < 0) {
    return "bajet-pill-error";
  }
  if (!target.value || target.value.snoozed) {
    return "bajet-pill-neutral";
  }
  return underfunded.value > 0 ? "bajet-pill-warning" : "bajet-pill-success";
});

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
  <span
    :class="[
      tone === 'bajet-pill-neutral'
        ? 'text-muted inline-flex items-center justify-end font-medium tabular-nums'
        : 'bajet-pill',
      tone,
      size === 'md' ? 'text-sm' : 'text-xs',
    ]"
    :title="hint">
    <UIcon v-if="icon" :name="icon" class="size-3.5" aria-hidden="true" />
    {{ amount }}
  </span>
</template>
