import { describe, expect, test } from "bun:test";

import type { MonthView } from "@/lib/contracts/budget";
import { sortBreakdown, spendingByCategory, spendingByGroup, totalSpending } from "@/lib/reflect";

function view(): MonthView {
  return {
    month: "2026-01",
    rta_minor: "0.00",
    income_minor: "6200000.00",
    assigned_minor: "0.00",
    activity_minor: "0.00",
    overspend_minor: "0.00",
    credit_accounts: [
      {
        account_id: "card",
        name: "Kartu",
        balance_minor: "-100000.00",
        payment_category: { id: "pay", available_minor: "0.00", assigned_minor: "0.00", activity_minor: "-5000.00" },
      },
    ],
    groups: [
      {
        id: "home",
        name: "Rumah",
        sort_order: 0,
        is_hidden: false,
        categories: [
          {
            id: "rent",
            name: "Sewa",
            assigned_minor: "0.00",
            activity_minor: "-2500000.00",
            available_minor: "0.00",
            target: null,
            is_hidden: false,
          },
          {
            id: "refund",
            name: "Refund",
            assigned_minor: "0.00",
            activity_minor: "100000.00",
            available_minor: "0.00",
            target: null,
            is_hidden: false,
          },
          {
            id: "hidden",
            name: "Rahasia",
            assigned_minor: "0.00",
            activity_minor: "-900000.00",
            available_minor: "0.00",
            target: null,
            is_hidden: true,
          },
        ],
      },
      {
        id: "food",
        name: "Makan",
        sort_order: 1,
        is_hidden: false,
        categories: [
          {
            id: "dining",
            name: "Makan di luar",
            assigned_minor: "0.00",
            activity_minor: "-165000.00",
            available_minor: "0.00",
            target: null,
            is_hidden: false,
          },
        ],
      },
      {
        id: "pay-group",
        name: "Pembayaran",
        sort_order: 2,
        is_hidden: false,
        categories: [
          {
            id: "pay",
            name: "Kartu",
            assigned_minor: "0.00",
            activity_minor: "-5000.00",
            available_minor: "0.00",
            target: null,
            is_hidden: false,
          },
        ],
      },
      {
        id: "hidden-group",
        name: "Tersembunyi",
        sort_order: 3,
        is_hidden: true,
        categories: [
          {
            id: "other",
            name: "Lain",
            assigned_minor: "0.00",
            activity_minor: "-70000.00",
            available_minor: "0.00",
            target: null,
            is_hidden: false,
          },
        ],
      },
    ],
  };
}

describe("reflect spending", () => {
  test("groups sum visible non-transfer categories and skip hidden/positive rows", () => {
    expect(spendingByGroup(view())).toEqual([
      { id: "home", name: "Rumah", amount: 250000000 },
      { id: "food", name: "Makan", amount: 16500000 },
    ]);
  });

  test("categories include visible spending and exclude payment/hidden categories", () => {
    expect(spendingByCategory(view())).toEqual([
      { id: "rent", name: "Sewa", amount: 250000000 },
      { id: "dining", name: "Makan di luar", amount: 16500000 },
    ]);
  });

  test("total spending and descending sort", () => {
    const sample = view();
    expect(totalSpending(sample)).toBe(266500000);
    expect(totalSpending(undefined)).toBe(0);
    expect(sortBreakdown(spendingByCategory(sample)).map((item) => item.name)).toEqual(["Sewa", "Makan di luar"]);
  });
});
