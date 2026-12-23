import { describe, expect, test } from "bun:test";

import { nextTick, ref } from "vue";

import type { DataGridColumn, DataGridDensity, DataGridSort } from "./types";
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
  { id: "name", header: "Name", accessor: (row) => row.name, sortable: true },
  { id: "actions", header: "", width: 48 },
];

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
    expect(grid.columnCount.value).toBe(2);
    expect(grid.gridTemplate.value).toBe("1fr minmax(0, 48px)");
    grid.focusCell(1, 0);
    expect(grid.activeCell.value?.rowId).toBe("1");
    grid.setFocus({ rowIndex: 99, colIndex: 99 });
    expect(grid.focus.value).toEqual({ rowIndex: 1, colIndex: 1 });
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
    grid.focusCell(1, 1);
    currentRows.value = rows.slice(0, 1);
    await nextTick();
    expect(grid.focus.value).toEqual({ rowIndex: 0, colIndex: 1 });
  });
});
