import { describe, expect, test } from "bun:test";

import { dataGridHeaderRowCount, dataGridRowAriaIndex, resolveHeaderGroups } from "./headerGroups";
import type { DataGridColumn, DataGridColumnGroup } from "./types";

const columns: DataGridColumn[] = [
  { id: "name", header: "Nama" },
  { id: "plan", header: "Rencana", align: "right" },
  { id: "actual", header: "Realisasi", align: "right" },
  { id: "note", header: "Catatan" },
];

describe("resolveHeaderGroups", () => {
  test("creates standalone groups for every column when no groups are provided", () => {
    const resolved = resolveHeaderGroups(columns);
    expect(resolved).toEqual([
      { id: "name", header: "Nama", columns: ["name"] },
      { id: "plan", header: "Rencana", columns: ["plan"], align: "right" },
      { id: "actual", header: "Realisasi", columns: ["actual"], align: "right" },
      { id: "note", header: "Catatan", columns: ["note"] },
    ]);
  });

  test("maps declared groups to visible columns in grid order and appends uncovered columns", () => {
    const groups: DataGridColumnGroup[] = [
      { id: "amounts", header: "Nominal", columns: ["actual", "plan"], align: "right", meta: { tone: "muted" } },
      { id: "empty", header: "Kosong", columns: ["hidden", "missing"] },
    ];
    const resolved = resolveHeaderGroups(columns, groups);
    expect(resolved).toEqual([
      { id: "amounts", header: "Nominal", columns: ["plan", "actual"], align: "right", meta: { tone: "muted" } },
      { id: "name", header: "Nama", columns: ["name"] },
      { id: "note", header: "Catatan", columns: ["note"] },
    ]);
  });

  test("orders declared groups by their first visible column", () => {
    const groups: DataGridColumnGroup[] = [
      { id: "later", header: "Belakang", columns: ["actual", "note"] },
      { id: "earlier", header: "Depan", columns: ["name", "plan"] },
    ];
    const resolved = resolveHeaderGroups(columns, groups);
    expect(resolved.map((group) => group.id)).toEqual(["earlier", "later"]);
  });

  test("skips unknown and duplicate memberships without mutating inputs", () => {
    const groups: DataGridColumnGroup[] = [
      { id: "first", header: "Pertama", columns: ["plan", "missing", "plan"] },
      { id: "second", header: "Kedua", columns: ["plan", "actual"] },
    ];
    const snapshot = JSON.stringify({ columns, groups });
    const resolved = resolveHeaderGroups(columns, groups);
    expect(resolved).toEqual([
      { id: "first", header: "Pertama", columns: ["plan"] },
      { id: "second", header: "Kedua", columns: ["actual"] },
      { id: "name", header: "Nama", columns: ["name"] },
      { id: "note", header: "Catatan", columns: ["note"] },
    ]);
    expect(JSON.stringify({ columns, groups })).toBe(snapshot);
  });

  test("omits empty groups and ignores hidden columns", () => {
    const visible = [columns[0]!, columns[3]!];
    const groups: DataGridColumnGroup[] = [
      { id: "empty", header: "Kosong", columns: [] },
      { id: "hidden", header: "Tersembunyi", columns: ["plan"] },
    ];
    const resolved = resolveHeaderGroups(visible, groups);
    expect(resolved.map((group) => group.id)).toEqual(["name", "note"]);
  });
});

describe("header row indexing", () => {
  test("counts one or two header rows", () => {
    expect(dataGridHeaderRowCount()).toBe(1);
    expect(dataGridHeaderRowCount([])).toBe(1);
    expect(dataGridHeaderRowCount([{ id: "a" }])).toBe(2);
  });

  test("offsets data rows after header rows", () => {
    expect(dataGridRowAriaIndex(0, 1)).toBe(2);
    expect(dataGridRowAriaIndex(3, 1)).toBe(5);
    expect(dataGridRowAriaIndex(0, 2)).toBe(3);
    expect(dataGridRowAriaIndex(3, 2)).toBe(6);
  });
});
