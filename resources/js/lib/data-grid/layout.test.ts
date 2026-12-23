import { describe, expect, test } from "bun:test";

import {
  DATA_GRID_COLUMNS_VAR,
  buildGridTemplate,
  clampColumnWidth,
  clearColumnLayout,
  columnTrack,
  computePinnedOffsets,
  cssLength,
  dataGridLayoutStorageKey,
  deserializeColumnLayout,
  gridTemplateStyle,
  loadColumnLayout,
  mergeColumnLayout,
  normalizeColumnLayout,
  numericLength,
  pruneColumnLayout,
  reorderColumnIds,
  resolveColumnLayout,
  saveColumnLayout,
  serializeColumnLayout,
  type DataGridLayoutStorage,
} from "./layout";
import type { DataGridColumn, DataGridColumnLayout } from "./types";

interface Row {
  id: string;
  name: string;
  amount: number;
}

const columns: DataGridColumn<Row>[] = [
  { id: "name", header: "Name", minWidth: 100, maxWidth: 300 },
  { id: "amount", header: "Amount", align: "right", width: 120, pinned: "right" },
  { id: "note", header: "Note", hideable: false, resizable: false },
];

function memoryStorage(): DataGridLayoutStorage {
  const values = new Map<string, string>();
  return {
    getItem: (key) => values.get(key) ?? null,
    setItem: (key, value) => {
      values.set(key, value);
    },
    removeItem: (key) => {
      values.delete(key);
    },
  };
}

describe("column tracks", () => {
  test("falls back to 1fr and supports pixel numbers", () => {
    expect(cssLength(120)).toBe("120px");
    expect(cssLength("10rem")).toBe("10rem");
    expect(numericLength(120)).toBe(120);
    expect(numericLength("96px")).toBe(96);
    expect(numericLength("10rem")).toBeUndefined();
    expect(columnTrack({})).toBe("1fr");
    expect(columnTrack({ minWidth: 80 })).toBe("minmax(80px, 1fr)");
    expect(columnTrack({ width: 120 })).toBe("minmax(0, 120px)");
    expect(columnTrack({ width: "30%", minWidth: "8rem" })).toBe("minmax(8rem, 30%)");
    expect(columnTrack({ maxWidth: 240 })).toBe("minmax(0, 240px)");
    expect(columnTrack({ width: 200, maxWidth: 240, minWidth: 80 })).toBe("minmax(80px, min(200px, 240px))");
  });

  test("joins tracks and exposes the CSS custom property", () => {
    const tracks = [{ width: 120 }, {}, { minWidth: 80 }];
    expect(buildGridTemplate(tracks)).toBe("minmax(0, 120px) 1fr minmax(80px, 1fr)");
    expect(buildGridTemplate([])).toBe("");
    expect(gridTemplateStyle(tracks)).toEqual({ [DATA_GRID_COLUMNS_VAR]: "minmax(0, 120px) 1fr minmax(80px, 1fr)" });
  });

  test("applies width overrides by column id", () => {
    const tracks = [{ id: "a" }, { id: "b", width: 80 }];
    expect(buildGridTemplate(tracks, { a: 140, b: 60 })).toBe("minmax(0, 140px) minmax(0, 60px)");
  });

  test("clamps widths to numeric bounds", () => {
    expect(clampColumnWidth(20, 48, 200)).toBe(48);
    expect(clampColumnWidth(400, 48, 200)).toBe(200);
    expect(clampColumnWidth(120, 48, 200)).toBe(120);
    expect(clampColumnWidth(120, "3rem", 200)).toBe(120);
    expect(clampColumnWidth(Number.NaN, 48, 200)).toBe(48);
    expect(clampColumnWidth(120, 200, 100)).toBe(200);
  });
});

describe("pinned offsets", () => {
  test("accumulates left and right offsets without touching unpinned columns", () => {
    const offsets = computePinnedOffsets([
      { id: "a", width: 40, pinned: "left" },
      { id: "b", width: 100 },
      { id: "c", width: 50, pinned: "left" },
      { id: "d", width: 60, pinned: "right" },
      { id: "e", width: 30, pinned: "right" },
    ]);
    expect(offsets.left).toEqual({ a: 0, c: 40 });
    expect(offsets.right).toEqual({ e: 0, d: 30 });
  });

  test("uses width overrides and ignores non-pixel widths", () => {
    const offsets = computePinnedOffsets(
      [
        { id: "a", width: 40, pinned: "left" },
        { id: "b", width: "10rem", pinned: "left" },
        { id: "c", width: 50, pinned: "left" },
      ],
      { a: 70 },
    );
    expect(offsets.left).toEqual({ a: 0, b: 70, c: 70 });
  });
});

describe("column reordering", () => {
  test("moves before and after without mutating input", () => {
    const ids = ["a", "b", "c", "d"];
    expect(reorderColumnIds(ids, "d", "b", "before")).toEqual(["a", "d", "b", "c"]);
    expect(reorderColumnIds(ids, "a", "c", "after")).toEqual(["b", "c", "a", "d"]);
    expect(ids).toEqual(["a", "b", "c", "d"]);
  });

  test("preserves unknown ids and returns a copy when ids are missing", () => {
    const ids = ["a", "x", "b", "y"];
    expect(reorderColumnIds(ids, "x", "b", "before")).toEqual(["a", "x", "b", "y"]);
    expect(reorderColumnIds(ids, "x", "b", "after")).toEqual(["a", "b", "x", "y"]);
    const missing = reorderColumnIds(ids, "nope", "b", "after");
    expect(missing).toEqual(ids);
    expect(missing).not.toBe(ids);
  });
});

describe("column layout resolution", () => {
  test("orders visible columns and merges widths and pinned overrides", () => {
    const layout: DataGridColumnLayout = {
      widths: { name: 220, missing: 90 },
      pinned: { name: "left", amount: null, missing: "left" },
      order: ["missing", "note", "amount"],
      hidden: ["note", "amount", "missing"],
    };
    const resolved = resolveColumnLayout(columns, layout);
    expect(resolved.allColumns.map((column) => column.id)).toEqual(["note", "amount", "name"]);
    expect(resolved.columns.map((column) => column.id)).toEqual(["note", "name"]);
    expect(resolved.hiddenColumns.map((column) => column.id)).toEqual(["amount"]);
    expect(resolved.layout.hidden).toEqual(["amount"]);
    expect(resolved.columns.find((column) => column.id === "name")?.width).toBe(220);
    expect(resolved.columns.find((column) => column.id === "name")?.pinned).toBe("left");
    expect(resolved.columns.find((column) => column.id === "amount")).toBeUndefined();
    expect(resolved.offsets.left).toEqual({ name: 0 });
    expect(resolved.offsets.right).toEqual({});
    expect(resolved.columns.find((column) => column.id === "note")?.hideable).toBe(false);
  });

  test("keeps non-hideable columns and avoids hiding every column", () => {
    const allHideable: DataGridColumn<Row>[] = [
      { id: "a", header: "A" },
      { id: "b", header: "B" },
    ];
    const resolved = resolveColumnLayout(allHideable, { hidden: ["a", "b"] });
    expect(resolved.columns.map((column) => column.id)).toEqual(["a"]);
    expect(resolved.hiddenColumns.map((column) => column.id)).toEqual(["b"]);
    expect(resolved.layout.hidden).toEqual(["b"]);

    const locked = resolveColumnLayout(columns, { hidden: ["note"] });
    expect(locked.columns.map((column) => column.id)).toEqual(["name", "amount", "note"]);
  });

  test("prunes stale ids and normalizes malformed layouts", () => {
    const layout = normalizeColumnLayout({
      widths: { name: -4, amount: 120, stale: 30 },
      pinned: { name: "left", amount: "up" as never, stale: null },
      order: ["stale", "amount", "amount"],
      hidden: ["stale", "note", "note"],
    });
    expect(layout).toEqual({
      widths: { amount: 120, stale: 30 },
      pinned: { name: "left", stale: null },
      order: ["stale", "amount"],
      hidden: ["stale", "note"],
    });
    expect(pruneColumnLayout(layout, columns)).toEqual({
      widths: { amount: 120 },
      pinned: { name: "left" },
      order: ["amount"],
      hidden: [],
    });
  });

  test("merges defaults with patches", () => {
    const merged = mergeColumnLayout(
      { widths: { a: 100 }, pinned: { a: "left" }, hidden: ["b"] },
      { widths: { a: 150 }, pinned: { a: null }, order: ["a"] },
    );
    expect(merged).toEqual({ widths: { a: 150 }, pinned: { a: null }, order: ["a"], hidden: ["b"] });
  });
});

describe("column layout persistence", () => {
  const layout: DataGridColumnLayout = {
    widths: { name: 220 },
    pinned: { name: "left" },
    order: ["name", "amount"],
    hidden: ["note"],
  };

  test("round-trips layout JSON under a versioned key", () => {
    const storage = memoryStorage();
    expect(dataGridLayoutStorageKey("budget")).toBe("bajet:data-grid:v1:budget");
    expect(saveColumnLayout("budget", layout, storage)).toBe(true);
    expect(loadColumnLayout("budget", storage)).toEqual(layout);
    expect(storage.getItem("bajet:data-grid:v1:budget")).toBe(serializeColumnLayout(layout));
    expect(clearColumnLayout("budget", storage)).toBe(true);
    expect(loadColumnLayout("budget", storage)).toBeNull();
  });

  test("rejects malformed or blocked storage without throwing", () => {
    const storage = memoryStorage();
    storage.setItem("bajet:data-grid:v1:grid", "{not json");
    expect(loadColumnLayout("grid", storage)).toBeNull();
    expect(deserializeColumnLayout("null")).toBeNull();
    expect(deserializeColumnLayout("[]")).toBeNull();
    expect(deserializeColumnLayout("42")).toBeNull();
    expect(deserializeColumnLayout(null)).toBeNull();
    const blocked: DataGridLayoutStorage = {
      getItem: () => {
        throw new Error("blocked");
      },
      setItem: () => {
        throw new Error("blocked");
      },
    };
    expect(loadColumnLayout("grid", blocked)).toBeNull();
    expect(saveColumnLayout("grid", layout, blocked)).toBe(false);
    expect(loadColumnLayout("", storage)).toBeNull();
    expect(saveColumnLayout("", layout, storage)).toBe(false);
    expect(loadColumnLayout("grid", null)).toBeNull();
  });
});
