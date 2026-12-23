import { describe, expect, test } from "bun:test";

import {
  cellRange,
  clampSelection,
  clearRows,
  emptySelection,
  extendSelection,
  isCellSelected,
  isRowSelected,
  moveSelection,
  normalizeRange,
  normalizeSelectionForMode,
  selectAllRows,
  selectCell,
  selectRow,
  selectedCellCount,
  toggleRow,
} from "./selection";
import type { DataGridSelection } from "./types";

const bounds = { rowCount: 4, columnCount: 3 };

describe("selection ranges and normalization", () => {
  test("normalizes anchor and focus into an inclusive range", () => {
    expect(normalizeRange({ rowIndex: 3, colIndex: 2 }, { rowIndex: 1, colIndex: 0 })).toEqual({
      startRow: 1,
      endRow: 3,
      startCol: 0,
      endCol: 2,
    });
    expect(normalizeRange(null, { rowIndex: 1, colIndex: 0 })).toBeNull();
    expect(cellRange(emptySelection())).toBeNull();
  });

  test("clamps positions and filters rows to current bounds without mutation", () => {
    const source: DataGridSelection = {
      anchor: { rowIndex: -1, colIndex: 9 },
      focus: { rowIndex: 8, colIndex: -2 },
      rows: ["a", "stale", "a", "b"],
      rowAnchor: "stale",
    };
    const clamped = clampSelection(source, { ...bounds, rowIds: ["a", "b", "c"] });
    expect(clamped).toEqual({
      anchor: { rowIndex: 0, colIndex: 2 },
      focus: { rowIndex: 3, colIndex: 0 },
      rows: ["a", "b"],
      rowAnchor: null,
    });
    expect(source.anchor).toEqual({ rowIndex: -1, colIndex: 9 });
    expect(source.rows).toEqual(["a", "stale", "a", "b"]);
  });

  test("normalizes selection shape per mode", () => {
    const base: DataGridSelection = {
      anchor: { rowIndex: 1, colIndex: 1 },
      focus: { rowIndex: 3, colIndex: 2 },
      rows: ["a"],
      rowAnchor: "a",
    };
    expect(normalizeSelectionForMode(base, "none", bounds)).toEqual(emptySelection());
    expect(normalizeSelectionForMode(base, "cell", bounds)).toEqual({
      anchor: { rowIndex: 3, colIndex: 2 },
      focus: { rowIndex: 3, colIndex: 2 },
      rows: [],
    });
    expect(normalizeSelectionForMode(base, "range", bounds)).toEqual({
      anchor: { rowIndex: 1, colIndex: 1 },
      focus: { rowIndex: 3, colIndex: 2 },
      rows: [],
    });
    expect(normalizeSelectionForMode(base, "row", { ...bounds, rowIds: ["a", "b"] })).toEqual({
      anchor: null,
      focus: null,
      rows: ["a"],
      rowAnchor: "a",
    });
  });
});

describe("cell and row selection helpers", () => {
  test("selects cells and extends ranges while preserving anchor", () => {
    const start = selectCell(emptySelection(), { rowIndex: 1, colIndex: 1 });
    const extended = extendSelection(start, { rowIndex: 3, colIndex: 2 });
    expect(start).toEqual({ anchor: { rowIndex: 1, colIndex: 1 }, focus: { rowIndex: 1, colIndex: 1 }, rows: [] });
    expect(extended).toEqual({ anchor: { rowIndex: 1, colIndex: 1 }, focus: { rowIndex: 3, colIndex: 2 }, rows: [] });
    expect(extendSelection(emptySelection(), { rowIndex: 2, colIndex: 0 }).anchor).toEqual({
      rowIndex: 2,
      colIndex: 0,
    });
  });

  test("checks selected cells across modes and counts them", () => {
    const range: DataGridSelection = {
      anchor: { rowIndex: 1, colIndex: 1 },
      focus: { rowIndex: 2, colIndex: 2 },
      rows: [],
    };
    expect(isCellSelected(range, "none", 1, 1)).toBe(false);
    expect(isCellSelected(range, "range", 1, 1)).toBe(true);
    expect(isCellSelected(range, "range", 2, 2)).toBe(true);
    expect(isCellSelected(range, "range", 0, 1)).toBe(false);
    expect(isCellSelected(range, "cell", 2, 2)).toBe(true);
    expect(isCellSelected(range, "cell", 1, 1)).toBe(false);
    expect(selectedCellCount(range, "range")).toBe(4);
    expect(selectedCellCount(range, "cell")).toBe(1);
    expect(selectedCellCount(emptySelection(), "cell")).toBe(0);

    const rows: DataGridSelection = { anchor: null, focus: null, rows: ["a", "b"] };
    expect(isRowSelected(rows, "a")).toBe(true);
    expect(isRowSelected(rows, "c")).toBe(false);
    expect(isCellSelected(rows, "row", 0, 0, "b")).toBe(true);
    expect(isCellSelected(rows, "row", 0, 0, "c")).toBe(false);
    expect(selectedCellCount(rows, "row", 3)).toBe(6);
  });

  test("selects, toggles, ranges, selects all, and clears rows", () => {
    const rowIds = ["a", "b", "c", "d"];
    const single = selectRow(emptySelection(), "b");
    expect(single.rows).toEqual(["b"]);
    expect(single.rowAnchor).toBe("b");

    const toggled = toggleRow(single, "d");
    expect(toggled.rows).toEqual(["b", "d"]);
    expect(toggleRow(toggled, "b").rows).toEqual(["d"]);

    const ranged = selectRow(single, "d", { range: true, rowIds });
    expect(ranged.rows).toEqual(["b", "c", "d"]);
    expect(ranged.rowAnchor).toBe("b");
    expect(selectRow(ranged, "a", { range: true, rowIds }).rows).toEqual(["a", "b"]);
    expect(selectRow(ranged, "c", { range: true, rowIds }).rows).toEqual(["b", "c"]);

    const multi = selectRow(single, "c", { multi: true });
    expect(multi.rows).toEqual(["b", "c"]);

    const all = selectAllRows(["a", "b", "a", "c"]);
    expect(all.rows).toEqual(["a", "b", "c"]);
    expect(clearRows(all).rows).toEqual([]);
  });

  test("moves selection for cell, range, and row modes", () => {
    const current = selectCell(emptySelection(), { rowIndex: 1, colIndex: 1 });
    expect(
      moveSelection(current, "range", { rowIndex: 2, colIndex: 2 }, { origin: { rowIndex: 1, colIndex: 1 } }),
    ).toEqual({ anchor: { rowIndex: 2, colIndex: 2 }, focus: { rowIndex: 2, colIndex: 2 }, rows: [] });
    expect(
      moveSelection(
        emptySelection(),
        "range",
        { rowIndex: 2, colIndex: 2 },
        { extend: true, origin: { rowIndex: 0, colIndex: 0 } },
      ),
    ).toEqual({ anchor: { rowIndex: 0, colIndex: 0 }, focus: { rowIndex: 2, colIndex: 2 }, rows: [] });
    const extended = moveSelection(current, "range", { rowIndex: 3, colIndex: 0 }, { extend: true });
    expect(extended.anchor).toEqual({ rowIndex: 1, colIndex: 1 });
    expect(extended.focus).toEqual({ rowIndex: 3, colIndex: 0 });
    expect(moveSelection(current, "range", { rowIndex: 3, colIndex: 0 })).toEqual(
      selectCell(current, { rowIndex: 3, colIndex: 0 }),
    );

    const rows = ["a", "b", "c", "d"];
    const rowStart = selectRow(emptySelection(), "b");
    expect(moveSelection(rowStart, "row", { rowIndex: 2, colIndex: 0 }, { rowIds: rows }).rows).toEqual(["c"]);
    const rowExtended = moveSelection(rowStart, "row", { rowIndex: 3, colIndex: 0 }, { extend: true, rowIds: rows });
    expect(rowExtended.rows).toEqual(["b", "c", "d"]);
    expect(rowExtended.rowAnchor).toBe("b");
    expect(
      moveSelection(
        emptySelection(),
        "row",
        { rowIndex: 2, colIndex: 0 },
        { extend: true, origin: { rowIndex: 0, colIndex: 0 }, rowIds: rows },
      ).rows,
    ).toEqual(["a", "b", "c"]);
  });
});
