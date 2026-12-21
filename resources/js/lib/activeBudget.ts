import { computed, ref, type ComputedRef } from "vue";

import type { BudgetSummary } from "./contracts/budget";

const storageKey = "bajet.activeBudget";

function readStored(): string {
  if (typeof localStorage === "undefined") {
    return "";
  }
  return localStorage.getItem(storageKey) ?? "";
}

const activeID = ref(readStored());

export function activeBudgetId(): string {
  return activeID.value;
}

export function setActiveBudget(publicID: string): void {
  activeID.value = publicID;
  if (typeof localStorage !== "undefined") {
    localStorage.setItem(storageKey, publicID);
  }
}

export function clearActiveBudget(): void {
  setActiveBudget("");
}

interface BudgetsQueryLike {
  data: { value: { items: BudgetSummary[] } | undefined };
}

export function useActiveBudgetId(budgets: BudgetsQueryLike): ComputedRef<string> {
  return computed(() => {
    const items = budgets.data.value?.items ?? [];
    const selected = items.find((budget) => budget.public_id === activeID.value);
    return selected?.public_id ?? items[0]?.public_id ?? "";
  });
}

export function useActiveBudgetSummary(budgets: BudgetsQueryLike): ComputedRef<BudgetSummary | null> {
  return computed(() => {
    const items = budgets.data.value?.items ?? [];
    return items.find((budget) => budget.public_id === activeID.value) ?? items[0] ?? null;
  });
}
