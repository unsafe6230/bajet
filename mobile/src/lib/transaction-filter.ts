import type { Transaction } from '../api/types';

export function mergeTransactionPages(pages: Array<{ items: Transaction[] }> | undefined): Transaction[] {
  const seen = new Set<string>();
  const merged: Transaction[] = [];
  for (const page of pages ?? []) {
    for (const item of page.items) {
      if (seen.has(item.public_id)) continue;
      seen.add(item.public_id);
      merged.push(item);
    }
  }
  return merged;
}

export function filterTransactions(
  items: Transaction[],
  filter: { month?: string; text?: string },
): Transaction[] {
  const text = filter.text?.trim().toLowerCase() ?? '';
  return items.filter((item) => {
    if (filter.month && !item.occurred_on.startsWith(filter.month)) return false;
    if (!text) return true;
    return (
      item.memo.toLowerCase().includes(text) ||
      item.amount.toLowerCase().includes(text) ||
      item.occurred_on.includes(text)
    );
  });
}
