import type { MonthCategory, MonthView } from "@/lib/contracts/budget";
import { minorFromWire } from "@/lib/money";

export interface SpendingBreakdownItem {
  id: string;
  name: string;
  amount: number;
}

function spendingOf(activity: string): number {
  const minor = minorFromWire(activity);
  return minor < 0 ? -minor : 0;
}

function paymentCategoryIds(view: MonthView): Set<string> {
  return new Set(
    view.credit_accounts.flatMap((account) => (account.payment_category ? [account.payment_category.id] : [])),
  );
}

function isCounted(category: MonthCategory, paymentIds: Set<string>): boolean {
  return !category.is_hidden && !paymentIds.has(category.id);
}

function visibleCategories(view: MonthView): MonthCategory[] {
  const paymentIds = paymentCategoryIds(view);
  return view.groups
    .filter((group) => !group.is_hidden)
    .flatMap((group) => group.categories.filter((category) => isCounted(category, paymentIds)));
}

export function spendingByGroup(view: MonthView | undefined): SpendingBreakdownItem[] {
  if (!view) {
    return [];
  }
  const paymentIds = paymentCategoryIds(view);
  return view.groups
    .filter((group) => !group.is_hidden)
    .map((group) => ({
      id: group.id,
      name: group.name,
      amount: group.categories
        .filter((category) => isCounted(category, paymentIds))
        .reduce((total, category) => total + spendingOf(category.activity_minor), 0),
    }))
    .filter((item) => item.amount > 0);
}

export function spendingByCategory(view: MonthView | undefined): SpendingBreakdownItem[] {
  if (!view) {
    return [];
  }
  return visibleCategories(view)
    .map((category) => ({ id: category.id, name: category.name, amount: spendingOf(category.activity_minor) }))
    .filter((item) => item.amount > 0);
}

export function totalSpending(view: MonthView | undefined): number {
  if (!view) {
    return 0;
  }
  return visibleCategories(view).reduce((total, category) => total + spendingOf(category.activity_minor), 0);
}

export function sortBreakdown(items: readonly SpendingBreakdownItem[]): SpendingBreakdownItem[] {
  return [...items].sort((left, right) => right.amount - left.amount);
}
