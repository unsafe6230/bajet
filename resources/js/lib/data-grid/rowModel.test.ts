import { describe, expect, test } from "bun:test";

import {
  buildRowIds,
  columnValue,
  compareValues,
  DATA_GRID_MAX_ROW_DEPTH,
  findRowNode,
  flattenRows,
  normalizeSort,
  reorderRowIds,
  reorderRowsWithLocks,
  resolveExpandedState,
  resolveRowId,
  rowIdsFromNodes,
  setExpandedState,
  sortDirectionFor,
  sortRows,
  toggleExpandedState,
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

interface TreeRow {
  id: string;
  name: string;
  children?: TreeRow[];
}

const treeRows: TreeRow[] = [
  {
    id: "a",
    name: "A",
    children: [
      { id: "a1", name: "A1", children: [{ id: "a11", name: "A11" }] },
      { id: "a2", name: "A2" },
    ],
  },
  { id: "b", name: "B" },
];

const getTreeSubRows = (row: TreeRow) => row.children;

describe("row hierarchy", () => {
  test("flattens visible rows with depth, parent, and visibility metadata", () => {
    const collapsed = flattenRows(treeRows, { getSubRows: getTreeSubRows });
    expect(
      collapsed.map((node) => [node.rowId, node.rowIndex, node.depth, node.parentId, node.hasChildren, node.expanded]),
    ).toEqual([
      ["a", 0, 0, null, true, false],
      ["b", 1, 0, null, false, false],
    ]);

    const expanded = flattenRows(treeRows, { getSubRows: getTreeSubRows, expanded: { a: true } });
    expect(expanded.map((node) => [node.rowId, node.rowIndex, node.depth, node.parentId, node.expanded])).toEqual([
      ["a", 0, 0, null, true],
      ["a1", 1, 1, "a", false],
      ["a2", 2, 1, "a", false],
      ["b", 3, 0, null, false],
    ]);

    const nested = flattenRows(treeRows, { getSubRows: getTreeSubRows, expanded: { a: true, a1: true } });
    expect(nested.map((node) => [node.rowId, node.rowIndex, node.depth, node.parentId])).toEqual([
      ["a", 0, 0, null],
      ["a1", 1, 1, "a"],
      ["a11", 2, 2, "a1"],
      ["a2", 3, 1, "a"],
      ["b", 4, 0, null],
    ]);
  });

  test("supports getRowId, ignores stale expanded ids, and does not mutate inputs", () => {
    const snapshot = JSON.stringify(treeRows);
    const expanded = { "row-a": true, ghost: true };
    const nodes = flattenRows(treeRows, { getSubRows: getTreeSubRows, getRowId: (row) => `row-${row.id}`, expanded });
    expect(nodes.map((node) => node.rowId)).toEqual(["row-a", "row-a1", "row-a2", "row-b"]);
    expect(expanded).toEqual({ "row-a": true, ghost: true });
    expect(JSON.stringify(treeRows)).toBe(snapshot);
    expect(findRowNode(nodes, "row-a1")?.parentId).toBe("row-a");
    expect(findRowNode(nodes, "missing")).toBeUndefined();
    expect(rowIdsFromNodes(nodes)).toEqual(["row-a", "row-a1", "row-a2", "row-b"]);
  });

  test("stops cycles and caps deep hierarchies", () => {
    const self: TreeRow = { id: "self", name: "Self" };
    self.children = [self];
    const selfNodes = flattenRows([self], { getSubRows: getTreeSubRows, expanded: { self: true } });
    expect(selfNodes.map((node) => [node.rowId, node.hasChildren, node.expanded])).toEqual([["self", false, false]]);

    const left: TreeRow = { id: "left", name: "Left" };
    const right: TreeRow = { id: "right", name: "Right" };
    left.children = [right];
    right.children = [left];
    const cycleNodes = flattenRows([left], { getSubRows: getTreeSubRows, expanded: { left: true, right: true } });
    expect(cycleNodes.map((node) => node.rowId)).toEqual(["left", "right"]);
    expect(cycleNodes[1]?.hasChildren).toBe(false);

    let deep: TreeRow = { id: `d${DATA_GRID_MAX_ROW_DEPTH + 20}`, name: "Deep" };
    for (let index = DATA_GRID_MAX_ROW_DEPTH + 19; index >= 1; index -= 1) {
      deep = { id: `d${index}`, name: `Deep ${index}`, children: [deep] };
    }
    const deepExpanded = Object.fromEntries(
      Array.from({ length: DATA_GRID_MAX_ROW_DEPTH + 20 }, (_, index) => [`d${index + 1}`, true]),
    );
    const deepNodes = flattenRows([deep], { getSubRows: getTreeSubRows, expanded: deepExpanded });
    expect(deepNodes).toHaveLength(DATA_GRID_MAX_ROW_DEPTH);
    expect(deepNodes.at(-1)?.depth).toBe(DATA_GRID_MAX_ROW_DEPTH - 1);
  });

  test("updates expanded state without mutating the previous map", () => {
    const initial = { a: true };
    const set = setExpandedState(initial, "b", true);
    expect(set).toEqual({ a: true, b: true });
    expect(initial).toEqual({ a: true });
    expect(setExpandedState(set, 2, false)).toEqual({ a: true, b: true, "2": false });

    const toggledOn = toggleExpandedState(initial, "b");
    expect(toggledOn).toEqual({ a: true, b: true });
    const toggledOff = toggleExpandedState(toggledOn, "a");
    expect(toggledOff).toEqual({ a: false, b: true });
    expect(initial).toEqual({ a: true });

    expect(resolveExpandedState(undefined, { a: true })).toEqual({ a: true });
    expect(resolveExpandedState({ b: false }, { a: true })).toEqual({ b: false });
  });
});

describe("row reorder", () => {
  test("moves row ids before or after a target and validates drops", () => {
    const ids = ["a", "b", "c"];
    expect(reorderRowIds(ids, "c", "a", "before")).toEqual(["c", "a", "b"]);
    expect(reorderRowIds(ids, "a", "c", "after")).toEqual(["b", "c", "a"]);
    expect(reorderRowIds(ids, "a", "a", "before")).toEqual(["a", "b", "c"]);
    expect(reorderRowIds(ids, "missing", "a", "before")).toEqual(["a", "b", "c"]);
    expect(reorderRowIds(ids, "a", "missing", "after")).toEqual(["a", "b", "c"]);
    expect(ids).toEqual(["a", "b", "c"]);
  });

  test("keeps locked rows in absolute slots and refuses locked drags or targets", () => {
    const ids = ["a", "locked", "b", "c", "lockedTwo", "d"];
    const moved = reorderRowsWithLocks(ids, "d", "a", "before", ["locked", "lockedTwo"]);
    expect(moved).toEqual(["d", "locked", "a", "b", "lockedTwo", "c"]);
    expect(moved[1]).toBe("locked");
    expect(moved[4]).toBe("lockedTwo");
    expect(ids).toEqual(["a", "locked", "b", "c", "lockedTwo", "d"]);

    const locked = new Set(["locked"]);
    expect(reorderRowsWithLocks(["a", "locked", "b"], "locked", "a", "before", locked)).toEqual(["a", "locked", "b"]);
    expect(reorderRowsWithLocks(["a", "locked", "b"], "b", "locked", "before", locked)).toEqual(["a", "locked", "b"]);
    expect(reorderRowsWithLocks(["a", "b"], "a", "a", "after", new Set())).toEqual(["a", "b"]);
  });
});
