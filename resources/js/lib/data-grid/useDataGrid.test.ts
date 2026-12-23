import { describe, expect, test } from "bun:test";

import { nextTick, ref } from "vue";

import { dataGridLayoutStorageKey, type DataGridLayoutStorage } from "./layout";
import type {
  DataGridColumn,
  DataGridColumnLayout,
  DataGridDensity,
  DataGridReorderEvent,
  DataGridResizeEvent,
  DataGridSort,
} from "./types";
import { useDataGrid } from "./useDataGrid";

interface Row {
  id: string;
  name: string;
}

const rows: Row[] = [
  { id: "1", name: "Beta" },
  { id: "2", name: "Alpha" },
];

const columns: DataGridColumn<Row>[] = [
  { id: "name", header: "Name", accessor: (row) => row.name, sortable: true, minWidth: 80, maxWidth: 240 },
  { id: "amount", header: "Amount", width: 120, pinned: "right" },
  { id: "actions", header: "", width: 48, hideable: false, resizable: false },
];

function memoryStorage(initial: Record<string, string> = {}): DataGridLayoutStorage & { values: Map<string, string> } {
  const values = new Map<string, string>(Object.entries(initial));
  return {
    values,
    getItem: (key) => values.get(key) ?? null,
    setItem: (key, value) => {
      values.set(key, value);
    },
    removeItem: (key) => {
      values.delete(key);
    },
  };
}

describe("useDataGrid", () => {
  test("sorts rows and builds row ids, template, and active cell", () => {
    const grid = useDataGrid({
      rows,
      columns,
      getRowId: (row) => row.id,
      defaultSort: [{ columnId: "name", direction: "asc" }],
    });
    expect(grid.sortedRows.value.map((row) => row.id)).toEqual(["2", "1"]);
    expect(grid.rowIds.value).toEqual(["2", "1"]);
    expect(grid.columnCount.value).toBe(3);
    expect(grid.gridTemplate.value).toBe("minmax(80px, 240px) minmax(0, 120px) minmax(0, 48px)");
    grid.focusCell(1, 0);
    expect(grid.activeCell.value?.rowId).toBe("1");
    grid.setFocus({ rowIndex: 99, colIndex: 99 });
    expect(grid.focus.value).toEqual({ rowIndex: 1, colIndex: 2 });
  });

  test("toggles uncontrolled sort and density and notifies listeners", () => {
    const sortChanges: DataGridSort[] = [];
    const densityChanges: DataGridDensity[] = [];
    const grid = useDataGrid({
      rows,
      columns,
      defaultSort: [],
      onSortChange: (sort) => sortChanges.push(sort),
      onDensityChange: (density) => densityChanges.push(density),
    });
    grid.toggleSort("name");
    expect(grid.sort.value).toEqual([{ columnId: "name", direction: "asc" }]);
    grid.toggleSort("name");
    expect(grid.sort.value).toEqual([{ columnId: "name", direction: "desc" }]);
    grid.toggleSort("name");
    expect(grid.sort.value).toEqual([]);
    expect(sortChanges).toHaveLength(3);
    expect(grid.density.value).toBe("normal");
    grid.setDensity("compact");
    expect(grid.density.value).toBe("compact");
    expect(densityChanges).toEqual(["compact"]);
  });

  test("respects controlled sort and density props", () => {
    const emittedSort: DataGridSort[] = [];
    const emittedDensity: DataGridDensity[] = [];
    const controlledSort: DataGridSort = [{ columnId: "name", direction: "asc" }];
    const grid = useDataGrid({
      rows,
      columns,
      sort: () => controlledSort,
      density: () => "compact",
      onSortChange: (sort) => emittedSort.push(sort),
      onDensityChange: (density) => emittedDensity.push(density),
    });
    grid.toggleSort("name");
    expect(emittedSort).toEqual([[{ columnId: "name", direction: "desc" }]]);
    expect(grid.sort.value).toEqual(controlledSort);
    grid.setDensity("normal");
    expect(emittedDensity).toEqual(["normal"]);
    expect(grid.density.value).toBe("compact");
  });

  test("handles keyboard activation and cancel callbacks", () => {
    const activated: string[] = [];
    const canceled: string[] = [];
    const grid = useDataGrid({
      rows,
      columns,
      getRowId: (row) => row.id,
      onCellActivate: (cell) => activated.push(`${cell.rowId}:${cell.column.id}`),
      onCellCancel: (cell) => canceled.push(`${cell.rowId}:${cell.column.id}`),
    });
    grid.handleKeydown({ key: "ArrowDown" });
    expect(grid.focus.value).toEqual({ rowIndex: 1, colIndex: 0 });
    grid.handleKeydown({ key: "Enter" });
    grid.handleKeydown({ key: "Escape" });
    expect(activated).toEqual(["2:name"]);
    expect(canceled).toEqual(["2:name"]);
  });

  test("clamps focus when rows shrink", async () => {
    const currentRows = ref<Row[]>(rows);
    const grid = useDataGrid({ rows: currentRows, columns, defaultSort: [] });
    grid.focusCell(1, 2);
    currentRows.value = rows.slice(0, 1);
    await nextTick();
    expect(grid.focus.value).toEqual({ rowIndex: 0, colIndex: 2 });
  });

  test("resizes, clamps, resets, pins, hides, and reorders columns", () => {
    const resized: DataGridResizeEvent[] = [];
    const reordered: DataGridReorderEvent[] = [];
    const grid = useDataGrid({
      rows,
      columns,
      defaultColumnLayout: { widths: { amount: 140 }, order: ["amount", "name", "actions"] },
      onColumnResize: (event) => resized.push(event),
      onColumnReorder: (event) => reordered.push(event),
    });
    expect(grid.columns.value.map((column) => column.id)).toEqual(["amount", "name", "actions"]);
    expect(grid.columnWidths.value.amount).toBe(140);
    expect(grid.pinnedOffsets.value.right).toEqual({ amount: 0 });
    expect(grid.gridTemplate.value).toBe("minmax(0, 140px) minmax(80px, 240px) minmax(0, 48px)");

    grid.setColumnWidth("name", 10);
    expect(grid.columnLayout.value.widths.name).toBe(80);
    grid.setColumnWidth("name", 999);
    expect(grid.columnLayout.value.widths.name).toBe(240);
    grid.setColumnWidth("name", "12rem");
    expect(grid.columnLayout.value.widths.name).toBe("12rem");
    expect(resized.at(-1)).toEqual({ columnId: "name", width: 240, previousWidth: 80 });
    grid.resetColumnWidth("name");
    expect(grid.columnLayout.value.widths.name).toBeUndefined();

    grid.setColumnPinned("name", "left");
    expect(grid.pinnedOffsets.value.left).toEqual({ name: 0 });
    grid.setColumnPinned("amount", null);
    expect(grid.pinnedOffsets.value.right).toEqual({});
    grid.setColumnPinned("name", null);

    grid.setColumnHidden("actions", true);
    expect(grid.hiddenColumns.value.map((column) => column.id)).toEqual([]);
    grid.toggleColumnVisibility("amount");
    expect(grid.columns.value.map((column) => column.id)).toEqual(["name", "actions"]);
    grid.toggleColumnVisibility("name");
    expect(grid.columns.value.map((column) => column.id)).toEqual(["actions"]);
    grid.toggleColumnVisibility("actions");
    expect(grid.columns.value.map((column) => column.id)).toEqual(["actions"]);
    grid.toggleColumnVisibility("name");
    expect(grid.columns.value.map((column) => column.id)).toEqual(["name", "actions"]);

    grid.moveColumn("actions", "name", "before");
    expect(grid.columns.value.map((column) => column.id)).toEqual(["actions", "name"]);
    expect(reordered.at(-1)).toEqual({
      columnId: "actions",
      targetId: "name",
      position: "before",
      order: ["amount", "actions", "name"],
    });
    grid.reorderColumns("name", "actions", "after");
    expect(grid.columns.value.map((column) => column.id)).toEqual(["actions", "name"]);

    grid.resetColumnLayout();
    expect(grid.columns.value.map((column) => column.id)).toEqual(["amount", "name", "actions"]);
    expect(grid.columnLayout.value.widths.amount).toBe(140);
    expect(grid.columnLayout.value.pinned).toEqual({});
  });

  test("persists uncontrolled layout only when gridId is set and ignores stale ids", async () => {
    const storage = memoryStorage({
      [dataGridLayoutStorageKey("budget")]: JSON.stringify({
        widths: { name: 180, stale: 90 },
        pinned: { amount: null, stale: "left" },
        order: ["stale", "actions"],
        hidden: ["stale"],
      }),
    });
    const previous = globalThis.localStorage;
    Object.defineProperty(globalThis, "localStorage", { value: storage, configurable: true });
    try {
      const changes: DataGridColumnLayout[] = [];
      const grid = useDataGrid({
        rows,
        columns,
        gridId: "budget",
        onColumnLayoutChange: (layout) => changes.push(layout),
      });
      expect(grid.columns.value.map((column) => column.id)).toEqual(["actions", "name", "amount"]);
      expect(grid.columnLayout.value.widths).toEqual({ name: 180 });
      expect(grid.columnLayout.value.pinned).toEqual({ amount: null });
      grid.setColumnWidth("name", 200, { persist: false });
      expect(grid.columns.value.find((column) => column.id === "name")?.width).toBe(200);
      expect(JSON.parse(storage.getItem(dataGridLayoutStorageKey("budget")) ?? "{}").widths.name).toBe(180);
      grid.setColumnWidth("name", 210);
      expect(JSON.parse(storage.getItem(dataGridLayoutStorageKey("budget")) ?? "{}").widths.name).toBe(210);
      expect(changes.length).toBeGreaterThan(0);
    } finally {
      if (previous === undefined) {
        delete (globalThis as { localStorage?: Storage }).localStorage;
      } else {
        Object.defineProperty(globalThis, "localStorage", { value: previous, configurable: true });
      }
    }

    const noGridId = useDataGrid({ rows, columns });
    noGridId.setColumnWidth("name", 170);
    expect(noGridId.columnLayout.value.widths.name).toBe(170);
  });

  test("respects controlled column layout", () => {
    const layout = ref<DataGridColumnLayout>({
      widths: { name: 150 },
      pinned: {},
      order: ["name", "amount", "actions"],
      hidden: [],
    });
    const changes: DataGridColumnLayout[] = [];
    const grid = useDataGrid({
      rows,
      columns,
      columnLayout: layout,
      onColumnLayoutChange: (next) => {
        changes.push(next);
        layout.value = next;
      },
    });
    expect(grid.columnLayout.value.widths.name).toBe(150);
    grid.setColumnWidth("name", 190);
    expect(changes.at(-1)?.widths.name).toBe(190);
    expect(grid.columns.value.find((column) => column.id === "name")?.width).toBe(190);
  });

  test("does not touch storage when unavailable", () => {
    const previous = globalThis.localStorage;
    Object.defineProperty(globalThis, "localStorage", {
      get() {
        throw new Error("blocked");
      },
      configurable: true,
    });
    try {
      const grid = useDataGrid({ rows, columns, gridId: "blocked" });
      grid.setColumnWidth("name", 160);
      expect(grid.columnLayout.value.widths.name).toBe(160);
    } finally {
      if (previous === undefined) {
        delete (globalThis as { localStorage?: Storage }).localStorage;
      } else {
        Object.defineProperty(globalThis, "localStorage", { value: previous, configurable: true });
      }
    }
  });
});
