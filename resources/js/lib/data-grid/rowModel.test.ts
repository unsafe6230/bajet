import { describe, expect, test } from "bun:test";

import {
  buildRowIds,
  columnValue,
  compareValues,
  normalizeSort,
  resolveRowId,
  sortDirectionFor,
  sortRows,
  toggleSort,
} from "./rowModel";
import type { DataGridColumn } from "./types";

interface Row {
  id: string;
  name: string;
  amount: number | null;
  group: string;
  created: Date;
}

const rows: Row[] = [
  { id: "r1", name: "Beta", amount: 20, group: "b", created: new Date("2024-01-02") },
  { id: "r2", name: "Alpha", amount: 10, group: "a", created: new Date("2024-01-01") },
  { id: "r3", name: "Alpha", amount: null, group: "a", created: new Date("2024-01-03") },
];

const columns: DataGridColumn<Row>[] = [
  { id: "name", header: "Name", accessor: (row) => row.name },
  { id: "amount", header: "Amount", align: "right", getValue: (row) => row.amount },
  { id: "group", header: "Group", getValue: (row) => row.group },
  { id: "created", header: "Created", getValue: (row) => row.created },
];

describe("row ids", () => {
  test("uses getRowId, falls back to id then index", () => {
    expect(buildRowIds(rows, (row) => row.id)).toEqual(["r1", "r2", "r3"]);
    expect(buildRowIds(rows)).toEqual(["r1", "r2", "r3"]);
    expect(resolveRowId({ name: "x" }, 4)).toBe(4);
    expect(resolveRowId({ id: 7 }, 0)).toBe(7);
    expect(resolveRowId({ id: 7 }, 0, () => "custom")).toBe("custom");
  });
});

describe("column values", () => {
  test("reads getValue, accessor, and property by column id", () => {
    expect(columnValue(rows[0]!, columns[0]!)).toBe("Beta");
    expect(columnValue(rows[0]!, columns[1]!)).toBe(20);
    expect(columnValue(rows[1]!, { id: "id", header: "Id" })).toBe("r2");
    expect(columnValue(rows[0]!, { id: "missing", header: "Missing" })).toBeUndefined();
  });
});

describe("sorting", () => {
  test("sorts single columns ascending and descending", () => {
    expect(sortRows(rows, columns, { columnId: "name", direction: "asc" }).map((row) => row.id)).toEqual([
      "r2",
      "r3",
      "r1",
    ]);
    expect(sortRows(rows, columns, { columnId: "name", direction: "desc" }).map((row) => row.id)).toEqual([
      "r1",
      "r2",
      "r3",
    ]);
  });

  test("keeps equal values stable and nulls last in both directions", () => {
    expect(sortRows(rows, columns, { columnId: "group", direction: "asc" }).map((row) => row.id)).toEqual([
      "r2",
      "r3",
      "r1",
    ]);
    expect(sortRows(rows, columns, { columnId: "amount", direction: "asc" }).map((row) => row.id)).toEqual([
      "r2",
      "r1",
      "r3",
    ]);
    expect(sortRows(rows, columns, { columnId: "amount", direction: "desc" }).map((row) => row.id)).toEqual([
      "r1",
      "r2",
      "r3",
    ]);
  });

  test("applies multi-sort by priority and ignores unknown columns", () => {
    const sort = normalizeSort([
      { columnId: "group", direction: "asc" },
      { columnId: "name", direction: "desc" },
    ]);
    expect(sortRows(rows, columns, sort).map((row) => row.id)).toEqual(["r2", "r3", "r1"]);
    const multi = normalizeSort([
      { columnId: "name", direction: "asc" },
      { columnId: "amount", direction: "desc" },
    ]);
    expect(sortRows(rows, columns, multi).map((row) => row.id)).toEqual(["r2", "r3", "r1"]);
    expect(sortRows(rows, columns, { columnId: "unknown", direction: "asc" }).map((row) => row.id)).toEqual([
      "r1",
      "r2",
      "r3",
    ]);
  });

  test("does not mutate the input rows", () => {
    const copy = [...rows];
    sortRows(rows, columns, { columnId: "name", direction: "asc" });
    expect(rows).toEqual(copy);
  });

  test("compares dates, booleans, strings, and nulls deterministically", () => {
    expect(compareValues(new Date("2024-01-01"), new Date("2024-01-02"))).toBe(-1);
    expect(compareValues(true, false)).toBe(1);
    expect(compareValues("a", "b")).toBe(-1);
    expect(compareValues(null, "a")).toBe(1);
    expect(compareValues(undefined, null)).toBe(0);
    expect(compareValues(10, 20, "desc")).toBe(1);
  });
});

describe("sort state", () => {
  test("cycles a column asc, desc, then clears", () => {
    const first = toggleSort([], "name");
    expect(first).toEqual([{ columnId: "name", direction: "asc" }]);
    const second = toggleSort(first, "name");
    expect(second).toEqual([{ columnId: "name", direction: "desc" }]);
    expect(toggleSort(second, "name")).toEqual([]);
  });

  test("switches columns in single mode and respects initial direction", () => {
    expect(toggleSort([{ columnId: "a", direction: "asc" }], "b")).toEqual([{ columnId: "b", direction: "asc" }]);
    expect(toggleSort([], "a", { initialDirection: "desc" })).toEqual([{ columnId: "a", direction: "desc" }]);
    expect(toggleSort([{ columnId: "a", direction: "desc" }], "a", { initialDirection: "desc" })).toEqual([
      { columnId: "a", direction: "asc" },
    ]);
  });

  test("supports multi-sort and non-clearing cycles", () => {
    const multi = toggleSort([{ columnId: "a", direction: "asc" }], "b", { multi: true });
    expect(multi).toEqual([
      { columnId: "a", direction: "asc" },
      { columnId: "b", direction: "asc" },
    ]);
    const descending = toggleSort(multi, "b", { multi: true });
    expect(descending).toEqual([
      { columnId: "a", direction: "asc" },
      { columnId: "b", direction: "desc" },
    ]);
    expect(toggleSort(descending, "b", { multi: true })).toEqual([{ columnId: "a", direction: "asc" }]);
    expect(toggleSort([{ columnId: "a", direction: "desc" }], "a", { allowClear: false })).toEqual([
      { columnId: "a", direction: "asc" },
    ]);
  });

  test("reports direction for a column", () => {
    expect(sortDirectionFor([{ columnId: "a", direction: "desc" }], "a")).toBe("desc");
    expect(sortDirectionFor([{ columnId: "a", direction: "desc" }], "b")).toBeNull();
  });
});
