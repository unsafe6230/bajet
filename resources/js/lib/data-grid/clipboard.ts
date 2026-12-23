import { buildRowIds, columnValue, rowIdKey } from "./rowModel";
import { cellRange } from "./selection";
import type {
  DataGridCellRange,
  DataGridClipboardEvent,
  DataGridColumn,
  DataGridGetRowId,
  DataGridRowId,
  DataGridSelection,
  DataGridSelectionMode,
} from "./types";

export interface SerializeRangeOptions {
  trailingNewline?: boolean;
}

export interface SerializeSelectionOptions<T> {
  rowIds?: readonly DataGridRowId[];
  getRowId?: DataGridGetRowId<T>;
}

function clipboardValue(value: unknown): string {
  if (value === null || value === undefined) {
    return "";
  }
  return String(value);
}

export function escapeTSVField(value: string): string {
  if (!/[\t\r\n"]/.test(value)) {
    return value;
  }
  return `"${value.replaceAll('"', '""')}"`;
}

export function rowsToCells<T>(rows: readonly T[], columns: readonly DataGridColumn<T>[]): string[][] {
  return rows.map((row) => columns.map((column) => clipboardValue(columnValue(row, column))));
}

export function rangeToCells<T>(
  rows: readonly T[],
  columns: readonly DataGridColumn<T>[],
  range: DataGridCellRange,
): string[][] {
  const startRow = Math.max(0, range.startRow);
  const endRow = Math.min(rows.length - 1, range.endRow);
  const startCol = Math.max(0, range.startCol);
  const endCol = Math.min(columns.length - 1, range.endCol);
  if (startRow > endRow || startCol > endCol) {
    return [];
  }
  const cells: string[][] = [];
  for (let rowIndex = startRow; rowIndex <= endRow; rowIndex += 1) {
    const row = rows[rowIndex];
    if (row === undefined) {
      continue;
    }
    const line: string[] = [];
    for (let colIndex = startCol; colIndex <= endCol; colIndex += 1) {
      const column = columns[colIndex];
      line.push(column ? clipboardValue(columnValue(row, column)) : "");
    }
    cells.push(line);
  }
  return cells;
}

export function cellsToTSV(cells: readonly (readonly string[])[], options: SerializeRangeOptions = {}): string {
  const lines = cells.map((row) => row.map(escapeTSVField).join("\t"));
  const body = lines.join("\n");
  return options.trailingNewline && body.length > 0 ? `${body}\n` : body;
}

export function serializeRangeToTSV<T>(
  rows: readonly T[],
  columns: readonly DataGridColumn<T>[],
  range: DataGridCellRange,
  options: SerializeRangeOptions = {},
): string {
  return cellsToTSV(rangeToCells(rows, columns, range), options);
}

export function serializeRowsToTSV<T>(
  rows: readonly T[],
  columns: readonly DataGridColumn<T>[],
  options: SerializeRangeOptions = {},
): string {
  return cellsToTSV(rowsToCells(rows, columns), options);
}

interface SelectionContext<T> extends SerializeSelectionOptions<T> {
  mode: DataGridSelectionMode;
}

function selectedRowIndices<T>(
  selection: DataGridSelection,
  rows: readonly T[],
  options: SerializeSelectionOptions<T>,
): number[] {
  const rowIds = options.rowIds ?? buildRowIds(rows, options.getRowId);
  const selected = new Set(selection.rows.map(rowIdKey));
  const indices: number[] = [];
  rowIds.forEach((rowId, index) => {
    if (selected.has(rowIdKey(rowId))) {
      indices.push(index);
    }
  });
  return indices;
}

function selectionCells<T>(
  selection: DataGridSelection,
  rows: readonly T[],
  columns: readonly DataGridColumn<T>[],
  context: SelectionContext<T>,
): string[][] {
  if (context.mode === "none") {
    return [];
  }
  if (context.mode === "row") {
    const selectedRows = selectedRowIndices(selection, rows, context)
      .map((index) => rows[index])
      .filter((row): row is T => row !== undefined);
    return rowsToCells(selectedRows, columns);
  }
  const range = cellRange(selection);
  if (!range) {
    return [];
  }
  return rangeToCells(rows, columns, range);
}

export function selectionToCells<T>(
  selection: DataGridSelection,
  rows: readonly T[],
  columns: readonly DataGridColumn<T>[],
  mode: DataGridSelectionMode,
): string[][] {
  return selectionCells(selection, rows, columns, { mode });
}

export function serializeSelectionToTSV<T>(
  selection: DataGridSelection,
  rows: readonly T[],
  columns: readonly DataGridColumn<T>[],
  mode: DataGridSelectionMode,
): string {
  return cellsToTSV(selectionCells(selection, rows, columns, { mode }));
}

export function selectionToClipboardEvent<T>(
  selection: DataGridSelection,
  rows: readonly T[],
  columns: readonly DataGridColumn<T>[],
  mode: DataGridSelectionMode,
): DataGridClipboardEvent | null {
  return clipboardEventWithContext(selection, rows, columns, { mode });
}

export function clipboardEventWithContext<T>(
  selection: DataGridSelection,
  rows: readonly T[],
  columns: readonly DataGridColumn<T>[],
  context: SelectionContext<T>,
): DataGridClipboardEvent | null {
  if (context.mode === "none") {
    return null;
  }
  const cells = selectionCells(selection, rows, columns, context);
  if (cells.length === 0) {
    return null;
  }
  return { text: cellsToTSV(cells), cells };
}

export function parseTSV(text: string): string[][] {
  if (text.length === 0) {
    return [];
  }
  const rows: string[][] = [];
  let row: string[] = [];
  let field = "";
  let inQuotes = false;
  let index = 0;
  while (index < text.length) {
    const char = text[index];
    if (inQuotes) {
      if (char === '"' && text[index + 1] === '"') {
        field += '"';
        index += 2;
        continue;
      }
      if (char === '"') {
        inQuotes = false;
        index += 1;
        continue;
      }
      field += char ?? "";
      index += 1;
      continue;
    }
    if (char === '"' && field.length === 0) {
      inQuotes = true;
      index += 1;
      continue;
    }
    if (char === "\t") {
      row.push(field);
      field = "";
      index += 1;
      continue;
    }
    if (char === "\n" || char === "\r") {
      if (char === "\r" && text[index + 1] === "\n") {
        index += 1;
      }
      row.push(field);
      field = "";
      rows.push(row);
      row = [];
      index += 1;
      continue;
    }
    field += char ?? "";
    index += 1;
  }
  if (field.length > 0 || row.length > 0) {
    row.push(field);
    rows.push(row);
  }
  return rows;
}
