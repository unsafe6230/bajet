import { computed, type ComputedRef } from "vue";
import { useRoute } from "vue-router";

export function useRouteBudgetId(): ComputedRef<string> {
  const route = useRoute();
  return computed(() => {
    const raw = route.params.budgetId;
    if (Array.isArray(raw)) {
      return raw[0] ?? "";
    }
    return typeof raw === "string" ? raw : "";
  });
}

export function budgetPath(budgetId: string, suffix: string): string {
  return `/budgets/${budgetId}${suffix}`;
}
