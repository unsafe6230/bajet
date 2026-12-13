import type { Transaction } from '../src/api/types';
import { filterTransactions, mergeTransactionPages } from '../src/lib/transaction-filter';

function tx(id: string, occurred: string, memo: string, amount: string): Transaction {
  return {
    public_id: id,
    account_public_id: 'acc',
    payee_public_id: null,
    category_public_id: null,
    occurred_on: occurred,
    amount,
    memo,
    state: 'cleared',
    source: 'manual',
    transfer_group_id: null,
    balance_after: '0.00',
  };
}

const rows = [
  tx('tx_1', '2026-01-05', 'Belanja pasar', '-125000.00'),
  tx('tx_2', '2026-01-01', 'Gaji', '6200000.00'),
  tx('tx_3', '2025-12-31', 'Kopi', '-25000.00'),
];

describe('mergeTransactionPages', () => {
  it('flattens pages and drops duplicate rows across page boundaries', () => {
    const merged = mergeTransactionPages([
      { items: [rows[0]!, rows[1]!] },
      { items: [rows[1]!, rows[2]!] },
    ]);
    expect(merged.map((item) => item.public_id)).toEqual(['tx_1', 'tx_2', 'tx_3']);
  });

  it('returns an empty list without data', () => {
    expect(mergeTransactionPages(undefined)).toEqual([]);
  });
});

describe('filterTransactions', () => {
  it('filters by month and free text against memo, amount, and date', () => {
    expect(filterTransactions(rows, { month: '2026-01' }).map((row) => row.public_id)).toEqual([
      'tx_1',
      'tx_2',
    ]);
    expect(filterTransactions(rows, { text: 'gaji' }).map((row) => row.public_id)).toEqual(['tx_2']);
    expect(filterTransactions(rows, { text: '2025-12' }).map((row) => row.public_id)).toEqual(['tx_3']);
    expect(filterTransactions(rows, { text: '125000' }).map((row) => row.public_id)).toEqual(['tx_1']);
  });
});
