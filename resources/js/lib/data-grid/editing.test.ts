import { describe, expect, test } from "bun:test";

import {
  isColumnEditable,
  normalizeEditingCell,
  resolveEditingTarget,
  sameEditingCell,
  validateEditValue,
} from "./editing";
import type { DataGridColumn } from "./types";

interface Row {
  id: string;
  name: string;
  amount: number;
}

const rows: Row[] = [
  { id: "1", name: "Beta", amount: 10 },
  { id: "2", name: "Alpha", amount: 20 },
];

const columns: DataGridColumn<Row>[] = [
  { id: "name", header: "Name", accessor: (row) => row.name, editable: true },
  { id: "amount", header: "Amount", accessor: (row) => row.amount, editable: (row) => row.amount > 0 },
  { id: "actions", header: "", editable: false },
];

describe("data grid editing helpers", () => {
  test("compares and normalizes editing cells by row id and column id", () => {
    expect(sameEditingCell({ rowId: 1, columnId: "name" }, { rowId: "1", columnId: "name" })).toBe(true);
    expect(sameEditingCell({ rowId: "1", columnId: "name" }, { rowId: "1", columnId: "amount" })).toBe(false);
    expect(sameEditingCell(null, null)).toBe(true);
    expect(sameEditingCell({ rowId: "1", columnId: "name" }, null)).toBe(false);
    expect(normalizeEditingCell({ rowId: 7, columnId: "name" })).toEqual({ rowId: "7", columnId: "name" });
    expect(normalizeEditingCell(undefined)).toBeNull();
  });

  test("checks column editability for static and per-row flags", () => {
    expect(isColumnEditable(columns[0]!, rows[0]!)).toBe(true);
    expect(isColumnEditable(columns[1]!, rows[0]!)).toBe(true);
    expect(isColumnEditable(columns[1]!, { id: "3", name: "Zero", amount: 0 })).toBe(false);
    expect(isColumnEditable(columns[2]!, rows[0]!)).toBe(false);
  });

  test("resolves editing targets by cell identity or position", () => {
    const byCell = resolveEditingTarget({ rowId: "2", columnId: "amount" }, rows, ["1", "2"], columns);
    expect(byCell).toMatchObject({
      row: rows[1],
      rowId: "2",
      rowIndex: 1,
      column: columns[1],
      columnIndex: 1,
      previousValue: 20,
      cell: { rowId: "2", columnId: "amount" },
    });
    const byPosition = resolveEditingTarget({ rowIndex: 0, colIndex: 1 }, rows, ["1", "2"], columns);
    expect(byPosition?.rowId).toBe("1");
    expect(byPosition?.previousValue).toBe(10);
    expect(resolveEditingTarget({ rowId: "missing", columnId: "name" }, rows, ["1", "2"], columns)).toBeNull();
    expect(resolveEditingTarget({ rowIndex: 9, colIndex: 0 }, rows, ["1", "2"], columns)).toBeNull();
    expect(resolveEditingTarget({ rowId: "1", columnId: "missing" }, rows, ["1", "2"], columns)).toBeNull();
  });

  test("validates values through the column validator", () => {
    const column: DataGridColumn<Row> = {
      id: "amount",
      header: "Amount",
      validate: (value, row) => (typeof value === "number" && value >= 0 ? null : `${row.name} invalid`),
    };
    expect(validateEditValue(5, rows[0]!, column)).toBeNull();
    expect(validateEditValue(-1, rows[0]!, column)).toBe("Beta invalid");
    expect(validateEditValue("x", rows[0]!, { id: "amount", header: "Amount", validate: () => "" })).toBeNull();
  });
});
