import { describe, expect, test } from "bun:test";

import { nextTick, ref } from "vue";

import { dataGridLayoutStorageKey, type DataGridLayoutStorage } from "./layout";
import type {
  DataGridClipboardEvent,
  DataGridColumn,
  DataGridColumnLayout,
  DataGridDensity,
  DataGridExpandedState,
  DataGridReorderEvent,
  DataGridResizeEvent,
  DataGridRowReorderEvent,
  DataGridSelection,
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

describe("useDataGrid selection", () => {
  test("supports uncontrolled cell, range, select-all, and clipboard events", () => {
    const changes: DataGridSelection[] = [];
    const copied: DataGridClipboardEvent[] = [];
    const pasted: DataGridClipboardEvent[] = [];
    const grid = useDataGrid({
      rows,
      columns,
      getRowId: (row) => row.id,
      selectionMode: "range",
      onSelectionChange: (selection) => changes.push(selection),
      onCopy: (event) => copied.push(event),
      onPaste: (event) => pasted.push(event),
    });
    expect(grid.selectionMode.value).toBe("range");
    expect(grid.selection.value).toEqual({ anchor: null, focus: null, rows: [] });

    grid.selectCell({ rowIndex: 0, colIndex: 0 });
    expect(grid.selection.value).toEqual({
      anchor: { rowIndex: 0, colIndex: 0 },
      focus: { rowIndex: 0, colIndex: 0 },
      rows: [],
    });
    expect(grid.isCellSelected(0, 0)).toBe(true);

    grid.extendSelection({ rowIndex: 1, colIndex: 1 });
    expect(grid.selectionRange.value).toEqual({ startRow: 0, endRow: 1, startCol: 0, endCol: 1 });
    expect(grid.isCellSelected(1, 1)).toBe(true);
    expect(grid.isCellSelected(1, 2)).toBe(false);

    expect(grid.copySelection()?.cells).toEqual([
      ["Beta", ""],
      ["Alpha", ""],
    ]);
    expect(copied).toHaveLength(1);
    expect(copied[0]?.text).toBe("Beta\t\nAlpha\t");

    grid.pasteText("x\ty\nz\tw");
    expect(pasted).toHaveLength(1);
    expect(pasted[0]?.cells).toEqual([
      ["x", "y"],
      ["z", "w"],
    ]);

    grid.selectAll();
    expect(grid.selectionRange.value).toEqual({ startRow: 0, endRow: 1, startCol: 0, endCol: 2 });
    grid.clearSelection();
    expect(grid.selection.value).toEqual({ anchor: null, focus: null, rows: [] });
    expect(changes.length).toBeGreaterThanOrEqual(4);
  });

  test("respects controlled selection and clamps on data changes", async () => {
    const controlled = ref<DataGridSelection>({
      anchor: { rowIndex: 0, colIndex: 0 },
      focus: { rowIndex: 0, colIndex: 0 },
      rows: [],
    });
    const changes: DataGridSelection[] = [];
    const grid = useDataGrid({
      rows,
      columns,
      selectionMode: "range",
      selection: controlled,
      onSelectionChange: (selection) => {
        changes.push(selection);
        controlled.value = selection;
      },
    });
    grid.extendSelection({ rowIndex: 1, colIndex: 2 });
    expect(changes.at(-1)?.focus).toEqual({ rowIndex: 1, colIndex: 2 });
    expect(grid.selectionRange.value).toEqual({ startRow: 0, endRow: 1, startCol: 0, endCol: 2 });

    const stuck = useDataGrid({
      rows,
      columns,
      selectionMode: "range",
      selection: () => ({ anchor: { rowIndex: 0, colIndex: 0 }, focus: { rowIndex: 0, colIndex: 0 }, rows: [] }),
    });
    stuck.extendSelection({ rowIndex: 1, colIndex: 1 });
    expect(stuck.selection.value.focus).toEqual({ rowIndex: 0, colIndex: 0 });

    const currentRows = ref<Row[]>(rows);
    const currentColumns = ref<DataGridColumn<Row>[]>(columns);
    const clamped = useDataGrid({
      rows: currentRows,
      columns: currentColumns,
      selectionMode: "range",
      defaultSelection: { anchor: { rowIndex: 0, colIndex: 0 }, focus: { rowIndex: 1, colIndex: 2 } },
    });
    currentRows.value = rows.slice(0, 1);
    currentColumns.value = columns.slice(0, 2);
    await nextTick();
    expect(clamped.selection.value.focus).toEqual({ rowIndex: 0, colIndex: 1 });

    const rowGrid = useDataGrid({
      rows: currentRows,
      columns,
      getRowId: (row) => row.id,
      selectionMode: "row",
      defaultSelection: { rows: ["1", "2"] },
    });
    expect(rowGrid.selection.value.rows).toEqual(["1"]);
  });

  test("clears incompatible state when selection mode changes", async () => {
    const mode = ref<"none" | "cell" | "range" | "row">("range");
    const grid = useDataGrid({
      rows,
      columns,
      selectionMode: mode,
      defaultSelection: { anchor: { rowIndex: 0, colIndex: 0 }, focus: { rowIndex: 1, colIndex: 1 } },
    });
    expect(grid.selectionRange.value).not.toBeNull();
    mode.value = "row";
    await nextTick();
    expect(grid.selection.value).toEqual({ anchor: null, focus: null, rows: [], rowAnchor: null });
    mode.value = "none";
    await nextTick();
    expect(grid.selection.value).toEqual({ anchor: null, focus: null, rows: [] });
  });

  test("handles selection keyboard shortcuts and row selection", () => {
    const copied: DataGridClipboardEvent[] = [];
    const grid = useDataGrid({
      rows,
      columns,
      getRowId: (row) => row.id,
      selectionMode: "range",
      onCopy: (event) => copied.push(event),
    });
    grid.handleKeydown({ key: "ArrowRight", shiftKey: true });
    expect(grid.selection.value).toEqual({
      anchor: { rowIndex: 0, colIndex: 0 },
      focus: { rowIndex: 0, colIndex: 1 },
      rows: [],
    });
    grid.handleKeydown({ key: "ArrowDown", shiftKey: true });
    expect(grid.selection.value.focus).toEqual({ rowIndex: 1, colIndex: 1 });
    grid.handleKeydown({ key: "ArrowLeft" });
    expect(grid.selection.value).toEqual({
      anchor: { rowIndex: 1, colIndex: 0 },
      focus: { rowIndex: 1, colIndex: 0 },
      rows: [],
    });

    const selectAll = grid.handleKeydown({ key: "a", ctrlKey: true });
    expect(selectAll?.action).toBe("select-all");
    expect(selectAll?.preventDefault).toBe(true);
    expect(grid.selectionRange.value).toEqual({ startRow: 0, endRow: 1, startCol: 0, endCol: 2 });

    const copy = grid.handleKeydown({ key: "c", metaKey: true });
    expect(copy?.action).toBe("copy");
    expect(copy?.preventDefault).toBe(true);
    expect(copied).toHaveLength(1);

    const rowGrid = useDataGrid({ rows, columns, getRowId: (row) => row.id, selectionMode: "row" });
    rowGrid.handleKeydown({ key: "ArrowDown" });
    expect(rowGrid.focus.value).toEqual({ rowIndex: 1, colIndex: 0 });
    expect(rowGrid.selection.value.rows).toEqual(["2"]);
    expect(rowGrid.isRowSelected("2")).toBe(true);
    rowGrid.handleKeydown({ key: "ArrowUp", shiftKey: true });
    expect(rowGrid.selection.value.rows).toEqual(["1", "2"]);
    expect(rowGrid.selection.value.rowAnchor).toBe("2");
    rowGrid.toggleRow("1");
    expect(rowGrid.selection.value.rows).toEqual(["2"]);
    rowGrid.selectAll();
    expect(rowGrid.selection.value.rows).toEqual(["1", "2"]);
    expect(rowGrid.copySelection()?.cells).toEqual([
      ["Beta", "", ""],
      ["Alpha", "", ""],
    ]);
  });
});

describe("useDataGrid editing", () => {
  interface EditRow {
    id: string;
    name: string;
    amount: number;
  }

  const editRows: EditRow[] = [
    { id: "1", name: "Beta", amount: 10 },
    { id: "2", name: "Alpha", amount: 20 },
  ];

  const editColumns: DataGridColumn<EditRow>[] = [
    { id: "name", header: "Name", accessor: (row) => row.name, editable: true },
    {
      id: "amount",
      header: "Amount",
      accessor: (row) => row.amount,
      editable: (row) => row.amount > 0,
      validate: (value) => (typeof value === "number" && value >= 0 ? null : "Nominal tidak valid"),
    },
    { id: "actions", header: "", editable: false },
  ];

  test("starts editing only editable cells and aligns focus", () => {
    const started: unknown[] = [];
    const grid = useDataGrid({
      rows: editRows,
      columns: editColumns,
      getRowId: (row) => row.id,
      onEditStart: (event) => started.push(event),
    });
    expect(grid.startEdit({ rowIndex: 0, colIndex: 2 })).toBe(false);
    expect(grid.startEdit({ rowId: "2", columnId: "name" })).toBe(true);
    expect(grid.editing.value).toEqual({ rowId: "2", columnId: "name" });
    expect(grid.editDraft.value).toBe("Alpha");
    expect(grid.focus.value).toEqual({ rowIndex: 1, colIndex: 0 });
    expect(grid.isEditing("2", "name")).toBe(true);
    expect(grid.isCellEditable(editRows[0]!, editColumns[0]!)).toBe(true);
    expect(started).toHaveLength(1);
    expect(started[0]).toMatchObject({
      row: editRows[1],
      rowId: "2",
      rowIndex: 1,
      column: editColumns[0],
      columnIndex: 0,
      value: "Alpha",
      draft: "Alpha",
      previousValue: "Alpha",
    });
  });

  test("supports default editing and explicit initial values", () => {
    const grid = useDataGrid({
      rows: editRows,
      columns: editColumns,
      getRowId: (row) => row.id,
      defaultEditing: { rowId: "1", columnId: "amount" },
    });
    expect(grid.editing.value).toEqual({ rowId: "1", columnId: "amount" });
    expect(grid.editDraft.value).toBe(10);
    expect(grid.startEdit({ rowId: "1", columnId: "amount" }, 99)).toBe(true);
    expect(grid.editDraft.value).toBe(99);
  });

  test("keeps editing and reports errors when validation fails", () => {
    const errors: unknown[] = [];
    const commits: unknown[] = [];
    const changes: unknown[] = [];
    const grid = useDataGrid({
      rows: editRows,
      columns: editColumns,
      getRowId: (row) => row.id,
      onEditError: (event) => errors.push(event),
      onEditCommit: (event) => commits.push(event),
      onEditingChange: (editing) => changes.push(editing),
    });
    expect(grid.startEdit({ rowIndex: 0, colIndex: 1 })).toBe(true);
    expect(grid.editDraft.value).toBe(10);
    grid.setEditDraft(-5);
    expect(grid.commitEdit()).toBe(false);
    expect(grid.editing.value).not.toBeNull();
    expect(grid.editError.value).toBe("Nominal tidak valid");
    expect(errors).toHaveLength(1);
    expect(errors[0]).toMatchObject({
      rowId: "1",
      columnIndex: 1,
      previousValue: 10,
      value: -5,
      draft: -5,
      error: "Nominal tidak valid",
    });
    expect(grid.commitEdit("bad")).toBe(false);
    expect(grid.editError.value).toBe("Nominal tidak valid");
    grid.setEditDraft(50);
    expect(grid.editError.value).toBeNull();
    expect(grid.commitEdit()).toBe(true);
    expect(grid.editing.value).toBeNull();
    expect(grid.editDraft.value).toBeUndefined();
    expect(grid.editError.value).toBeNull();
    expect(commits).toHaveLength(1);
    expect(commits[0]).toMatchObject({ rowId: "1", previousValue: 10, value: 50, draft: 50 });
    expect((commits[0] as { column: DataGridColumn<EditRow> }).column.id).toBe("amount");
    expect(changes).toEqual([{ rowId: "1", columnId: "amount" }, null]);
    expect(grid.commitEdit()).toBe(false);
  });

  test("cancels editing with the current draft and clears state", () => {
    const canceled: unknown[] = [];
    const grid = useDataGrid({
      rows: editRows,
      columns: editColumns,
      getRowId: (row) => row.id,
      onEditCancel: (event) => canceled.push(event),
    });
    grid.startEdit({ rowId: "1", columnId: "name" });
    grid.setEditDraft("Draft");
    expect(grid.cancelEdit()).toBe(true);
    expect(grid.editing.value).toBeNull();
    expect(grid.editDraft.value).toBeUndefined();
    expect(grid.editError.value).toBeNull();
    expect(canceled).toHaveLength(1);
    expect(canceled[0]).toMatchObject({ rowId: "1", previousValue: "Beta", draft: "Draft" });
    expect(grid.cancelEdit()).toBe(false);
  });

  test("accepts controlled editing state and honors default selection clearing", async () => {
    const editing = ref<{ rowId: string | number; columnId: string } | null>(null);
    const changes: Array<{ rowId: string | number; columnId: string } | null> = [];
    const commits: unknown[] = [];
    const grid = useDataGrid({
      rows: editRows,
      columns: editColumns,
      getRowId: (row) => row.id,
      editing,
      onEditingChange: (next) => {
        changes.push(next);
        editing.value = next;
      },
      onEditCommit: (event) => commits.push(event),
    });
    grid.startEdit({ rowIndex: 0, colIndex: 0 });
    expect(editing.value).toEqual({ rowId: "1", columnId: "name" });
    expect(grid.editing.value).toEqual({ rowId: "1", columnId: "name" });
    expect(grid.editDraft.value).toBe("Beta");
    grid.setEditDraft("Changed");
    expect(grid.commitEdit()).toBe(true);
    expect(editing.value).toBeNull();
    expect(grid.editing.value).toBeNull();
    expect(changes).toEqual([{ rowId: "1", columnId: "name" }, null]);
    expect(commits).toHaveLength(1);
  });

  test("clears editing when the row or column disappears", async () => {
    const currentRows = ref<EditRow[]>(editRows);
    const currentColumns = ref<DataGridColumn<EditRow>[]>(editColumns);
    const changes: Array<{ rowId: string | number; columnId: string } | null> = [];
    const grid = useDataGrid({
      rows: currentRows,
      columns: currentColumns,
      getRowId: (row) => row.id,
      onEditingChange: (editing) => changes.push(editing),
    });
    grid.startEdit({ rowId: "2", columnId: "name" });
    expect(grid.editing.value).not.toBeNull();
    currentRows.value = editRows.slice(0, 1);
    await nextTick();
    expect(grid.editing.value).toBeNull();
    expect(grid.editDraft.value).toBeUndefined();
    expect(changes.at(-1)).toBeNull();

    currentRows.value = editRows;
    grid.startEdit({ rowId: "1", columnId: "amount" });
    expect(grid.editing.value).not.toBeNull();
    currentColumns.value = editColumns.filter((column) => column.id !== "amount");
    await nextTick();
    expect(grid.editing.value).toBeNull();
    expect(changes.at(-1)).toBeNull();
  });

  test("starts editing with Enter or F2 and cancels with Escape", () => {
    const activated: string[] = [];
    const canceled: string[] = [];
    const started: string[] = [];
    const editCanceled: unknown[] = [];
    const grid = useDataGrid({
      rows: editRows,
      columns: editColumns,
      getRowId: (row) => row.id,
      onCellActivate: (cell) => activated.push(cell.column.id),
      onCellCancel: (cell) => canceled.push(cell.column.id),
      onEditStart: (event) => started.push(`${event.rowId}:${event.column.id}`),
      onEditCancel: (event) => editCanceled.push(event),
    });
    expect(grid.handleKeydown({ key: "Enter" })?.action).toBe("activate");
    expect(activated).toEqual(["name"]);
    expect(started).toEqual(["1:name"]);
    expect(grid.isEditing("1", "name")).toBe(true);
    expect(grid.handleKeydown({ key: "Enter" })?.action).toBe("activate");
    expect(started).toEqual(["1:name"]);
    expect(grid.handleKeydown({ key: "Escape" })?.action).toBe("cancel");
    expect(grid.editing.value).toBeNull();
    expect(editCanceled).toHaveLength(1);
    expect(canceled).toEqual([]);
    expect(grid.handleKeydown({ key: "Escape" })?.action).toBe("cancel");
    expect(canceled).toEqual(["name"]);

    grid.setFocus({ rowIndex: 0, colIndex: 2 });
    grid.handleKeydown({ key: "F2" });
    expect(grid.editing.value).toBeNull();
    grid.setFocus({ rowIndex: 0, colIndex: 0 });
    grid.handleKeydown({ key: "F2" });
    expect(grid.isEditing("1", "name")).toBe(true);
    expect(started).toHaveLength(2);
  });
});

describe("useDataGrid hierarchy", () => {
  interface TreeRow {
    id: string;
    name: string;
    amount?: number;
    children?: TreeRow[];
  }

  const treeRows: TreeRow[] = [
    {
      id: "g2",
      name: "Beta",
      children: [
        { id: "g2b", name: "Zeta" },
        { id: "g2a", name: "Alpha" },
      ],
    },
    {
      id: "g1",
      name: "Alpha",
      children: [
        { id: "g1b", name: "Child B" },
        { id: "g1a", name: "Child A" },
      ],
    },
  ];

  const treeColumns: DataGridColumn<TreeRow>[] = [
    { id: "name", header: "Name", accessor: (row) => row.name, editable: true },
    { id: "amount", header: "Amount", align: "right", accessor: (row) => row.amount ?? 0 },
  ];

  test("flattens sub rows, expands uncontrolled state, and sorts children recursively", () => {
    const changes: DataGridExpandedState[] = [];
    const grid = useDataGrid({
      rows: treeRows,
      columns: treeColumns,
      getRowId: (row) => row.id,
      getSubRows: (row) => row.children,
      defaultSort: [{ columnId: "name", direction: "asc" }],
      onExpandedChange: (state) => changes.push(state),
    });
    expect(grid.rowNodes.value.map((node) => [node.rowId, node.rowIndex, node.depth, node.parentId])).toEqual([
      ["g1", 0, 0, null],
      ["g2", 1, 0, null],
    ]);
    expect(grid.rowCount.value).toBe(2);
    expect(grid.rowIds.value).toEqual(["g1", "g2"]);
    expect(grid.sortedRows.value.map((row) => row.id)).toEqual(["g1", "g2"]);
    expect(grid.visibleRows.value).toBe(grid.sortedRows.value);
    expect(grid.rowNodes.value[0]).toMatchObject({ hasChildren: true, expanded: false });

    expect(grid.toggleRowExpanded("g1")).toBe(true);
    expect(changes).toEqual([{ g1: true }]);
    expect(grid.rowIds.value).toEqual(["g1", "g1a", "g1b", "g2"]);
    expect(grid.rowNodes.value.map((node) => node.depth)).toEqual([0, 1, 1, 0]);
    expect(grid.rowCount.value).toBe(4);
    expect(grid.isRowExpanded("g1")).toBe(true);
    expect(grid.rowHasChildren("g1")).toBe(true);
    expect(grid.rowHasChildren("g1a")).toBe(false);
    expect(grid.rowHasChildren("missing")).toBe(false);

    expect(grid.setRowExpanded("g1", false)).toBe(true);
    expect(changes.at(-1)).toEqual({ g1: false });
    expect(grid.rowIds.value).toEqual(["g1", "g2"]);
    expect(grid.toggleRowExpanded("g1a")).toBe(false);
    expect(grid.setRowExpanded("missing", true)).toBe(false);
    expect(changes).toHaveLength(2);
  });

  test("supports controlled expanded state and default expansion", async () => {
    const expanded = ref<DataGridExpandedState>({ g1: true });
    const changes: DataGridExpandedState[] = [];
    const grid = useDataGrid({
      rows: treeRows,
      columns: treeColumns,
      getRowId: (row) => row.id,
      getSubRows: (row) => row.children,
      expanded,
      onExpandedChange: (state) => {
        changes.push(state);
        expanded.value = state;
      },
    });
    expect(grid.rowIds.value).toEqual(["g2", "g1", "g1b", "g1a"]);
    grid.setRowExpanded("g1", false);
    expect(changes.at(-1)).toEqual({ g1: false });
    expect(grid.rowIds.value).toEqual(["g2", "g1"]);
    await nextTick();
    expect(grid.rowCount.value).toBe(2);
    grid.toggleRowExpanded("g1");
    expect(changes.at(-1)).toEqual({ g1: true });
    expect(grid.rowIds.value).toEqual(["g2", "g1", "g1b", "g1a"]);

    const defaultGrid = useDataGrid({
      rows: treeRows,
      columns: treeColumns,
      getRowId: (row) => row.id,
      getSubRows: (row) => row.children,
      defaultExpanded: { g1: true, ghost: true },
    });
    expect(defaultGrid.rowIds.value).toEqual(["g2", "g1", "g1b", "g1a"]);
  });

  test("clamps focus, selection, and editing when a parent collapses", async () => {
    const grid = useDataGrid({
      rows: treeRows,
      columns: treeColumns,
      getRowId: (row) => row.id,
      getSubRows: (row) => row.children,
      defaultExpanded: { g1: true },
      selectionMode: "range",
      defaultSelection: { anchor: { rowIndex: 3, colIndex: 0 }, focus: { rowIndex: 3, colIndex: 0 }, rows: [] },
    });
    grid.focusCell(3, 0);
    expect(grid.startEdit({ rowId: "g1a", columnId: "name" })).toBe(true);
    expect(grid.editing.value).not.toBeNull();
    grid.setRowExpanded("g1", false);
    await nextTick();
    expect(grid.rowIds.value).toEqual(["g2", "g1"]);
    expect(grid.rowCount.value).toBe(2);
    expect(grid.focus.value).toEqual({ rowIndex: 1, colIndex: 0 });
    expect(grid.selection.value.focus).toEqual({ rowIndex: 1, colIndex: 0 });
    expect(grid.selection.value.anchor).toEqual({ rowIndex: 1, colIndex: 0 });
    expect(grid.editing.value).toBeNull();
    expect(grid.editDraft.value).toBeUndefined();
  });

  test("moves rows while preserving locked slots and honoring canReorderRow", () => {
    interface ReorderRow {
      id: string;
      name: string;
    }
    const reorderRows: ReorderRow[] = [
      { id: "1", name: "One" },
      { id: "2", name: "Two" },
      { id: "3", name: "Three" },
      { id: "4", name: "Four" },
    ];
    const reorderColumns: DataGridColumn<ReorderRow>[] = [{ id: "name", header: "Name", accessor: (row) => row.name }];
    const events: DataGridRowReorderEvent[] = [];
    const contexts: Array<{ rowId: string; targetId: string; position: "before" | "after" }> = [];
    const grid = useDataGrid({
      rows: reorderRows,
      columns: reorderColumns,
      getRowId: (row) => row.id,
      rowReorder: true,
      lockedRowIds: ["2"],
      canReorderRow: (context) => {
        contexts.push({ rowId: String(context.rowId), targetId: String(context.targetId), position: context.position });
        return !(context.rowId === "3" && context.targetId === "1" && context.position === "before");
      },
      onRowReorder: (event) => events.push(event),
    });
    expect(grid.canDropRow("1", "1", "before")).toBe(false);
    expect(grid.canDropRow("2", "1", "before")).toBe(false);
    expect(grid.canDropRow("1", "2", "before")).toBe(false);
    expect(grid.canDropRow("1", "missing", "before")).toBe(false);
    expect(grid.canDropRow("3", "1", "before")).toBe(false);
    expect(grid.canDropRow("1", "3", "after")).toBe(true);
    expect(contexts.at(-1)).toEqual({ rowId: "1", targetId: "3", position: "after" });

    expect(grid.moveRow("3", "1", "before")).toBe(false);
    expect(events).toHaveLength(0);
    expect(grid.moveRow("4", "1", "before")).toBe(true);
    expect(events).toEqual([{ rowId: "4", targetId: "1", position: "before", order: ["4", "2", "1", "3"] }]);
    expect(reorderRows.map((row) => row.id)).toEqual(["1", "2", "3", "4"]);

    const disabled = useDataGrid({
      rows: reorderRows,
      columns: reorderColumns,
      getRowId: (row) => row.id,
      onRowReorder: (event) => events.push(event),
    });
    expect(disabled.canDropRow("1", "2", "before")).toBe(false);
    expect(disabled.reorderRows("1", "2", "before")).toBe(false);
    expect(events).toHaveLength(1);
  });
});

describe("useDataGrid server mode", () => {
  test("preserves row order when manualSorting while updating sort state", () => {
    const order = rows.map((row) => row.id);
    const changes: DataGridSort[] = [];
    const grid = useDataGrid({
      rows,
      columns,
      getRowId: (row) => row.id,
      manualSorting: true,
      defaultSort: [{ columnId: "name", direction: "asc" }],
      onSortChange: (next) => changes.push(next),
    });
    expect(grid.manualSorting.value).toBe(true);
    expect(grid.sort.value).toEqual([{ columnId: "name", direction: "asc" }]);
    expect(grid.sortedRows.value.map((row) => row.id)).toEqual(["1", "2"]);
    expect(rows.map((row) => row.id)).toEqual(order);

    grid.toggleSort("name");
    expect(grid.sort.value).toEqual([{ columnId: "name", direction: "desc" }]);
    expect(grid.sortedRows.value.map((row) => row.id)).toEqual(["1", "2"]);
    expect(changes).toEqual([[{ columnId: "name", direction: "desc" }]]);

    const controlled = useDataGrid({
      rows,
      columns,
      getRowId: (row) => row.id,
      manualSorting: true,
      sort: [{ columnId: "name", direction: "asc" }],
    });
    controlled.toggleSort("name");
    expect(controlled.sort.value).toEqual([{ columnId: "name", direction: "asc" }]);
    expect(controlled.sortedRows.value.map((row) => row.id)).toEqual(["1", "2"]);
  });

  test("keeps sub row order when manualSorting and hierarchy are both active", () => {
    interface TreeRow {
      id: string;
      name: string;
      children?: TreeRow[];
    }
    const treeRows: TreeRow[] = [
      {
        id: "g1",
        name: "Zeta",
        children: [
          { id: "g1b", name: "Beta" },
          { id: "g1a", name: "Alpha" },
        ],
      },
      { id: "g2", name: "Alpha" },
    ];
    const treeColumns: DataGridColumn<TreeRow>[] = [{ id: "name", header: "Name", accessor: (row) => row.name }];
    const grid = useDataGrid({
      rows: treeRows,
      columns: treeColumns,
      getRowId: (row) => row.id,
      getSubRows: (row) => row.children,
      manualSorting: true,
      defaultSort: [{ columnId: "name", direction: "asc" }],
      defaultExpanded: { g1: true },
    });
    expect(grid.sortedRows.value.map((row) => row.id)).toEqual(["g1", "g1b", "g1a", "g2"]);
  });

  test("defaults totalRows to the visible row count and accepts an override", () => {
    const defaultGrid = useDataGrid({ rows, columns, getRowId: (row) => row.id });
    expect(defaultGrid.rowCount.value).toBe(2);
    expect(defaultGrid.totalRows.value).toBe(2);

    const paged = useDataGrid({ rows, columns, getRowId: (row) => row.id, totalRows: 125 });
    expect(paged.rowCount.value).toBe(2);
    expect(paged.totalRows.value).toBe(125);
    expect(paged.rowIds.value).toEqual(["1", "2"]);

    const zero = useDataGrid({ rows, columns, totalRows: -5 });
    expect(zero.totalRows.value).toBe(0);
    expect(zero.rowCount.value).toBe(2);
  });

  test("exposes normalized virtual options with defaults", () => {
    const defaults = useDataGrid({ rows, columns });
    expect(defaults.virtual.value).toBe(false);
    expect(defaults.rowHeight.value).toBe(40);
    expect(defaults.overscan.value).toBe(5);

    const tuned = useDataGrid({ rows, columns, virtual: true, rowHeight: 48, overscan: 2 });
    expect(tuned.virtual.value).toBe(true);
    expect(tuned.rowHeight.value).toBe(48);
    expect(tuned.overscan.value).toBe(2);

    const sanitized = useDataGrid({ rows, columns, virtual: true, rowHeight: 0, overscan: -3 });
    expect(sanitized.rowHeight.value).toBe(40);
    expect(sanitized.overscan.value).toBe(0);
  });
});
