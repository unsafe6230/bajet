import { columnValue, rowIdKey } from "./rowModel";
import type { DataGridCellPosition, DataGridColumn, DataGridEditingCell } from "./types";

export interface ResolvedDataGridEditing<T> {
  row: T;
  rowId: string;
  rowIndex: number;
  column: DataGridColumn<T>;
  columnIndex: number;
  previousValue: unknown;
  cell: DataGridEditingCell;
}

export type DataGridEditTarget = DataGridEditingCell | DataGridCellPosition;

export function sameEditingCell(
  left: DataGridEditingCell | null | undefined,
  right: DataGridEditingCell | null | undefined,
): boolean {
  if (!left || !right) {
    return !left && !right;
  }
  return rowIdKey(left.rowId) === rowIdKey(right.rowId) && left.columnId === right.columnId;
}

export function normalizeEditingCell(cell: DataGridEditingCell | null | undefined): DataGridEditingCell | null {
  if (!cell) {
    return null;
  }
  return { rowId: rowIdKey(cell.rowId), columnId: cell.columnId };
}

export function isColumnEditable<T>(column: DataGridColumn<T>, row: T): boolean {
  if (typeof column.editable === "function") {
    return column.editable(row) === true;
  }
  return column.editable === true;
}

export function resolveEditingTarget<T>(
  target: DataGridEditTarget,
  rows: readonly T[],
  rowIds: readonly string[],
  columns: readonly DataGridColumn<T>[],
): ResolvedDataGridEditing<T> | null {
  let rowIndex: number;
  let columnIndex: number;
  if ("rowIndex" in target) {
    rowIndex = target.rowIndex;
    columnIndex = target.colIndex;
  } else {
    rowIndex = rowIds.findIndex((rowId) => rowId === rowIdKey(target.rowId));
    columnIndex = columns.findIndex((column) => column.id === target.columnId);
  }
  if (!Number.isInteger(rowIndex) || !Number.isInteger(columnIndex) || rowIndex < 0 || columnIndex < 0) {
    return null;
  }
  const row = rows[rowIndex];
  const rowId = rowIds[rowIndex];
  const column = columns[columnIndex];
  if (row === undefined || rowId === undefined || column === undefined) {
    return null;
  }
  return {
    row,
    rowId,
    rowIndex,
    column,
    columnIndex,
    previousValue: columnValue(row, column),
    cell: { rowId, columnId: column.id },
  };
}

export function validateEditValue<T>(value: unknown, row: T, column: DataGridColumn<T>): string | null {
  const message = column.validate?.(value, row, column);
  if (typeof message === "string" && message.length > 0) {
    return message;
  }
  return null;
}
