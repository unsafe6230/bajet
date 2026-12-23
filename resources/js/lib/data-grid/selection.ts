import { rowIdKey } from "./rowModel";
import type {
  DataGridCellPosition,
  DataGridCellRange,
  DataGridRowId,
  DataGridSelection,
  DataGridSelectionMode,
} from "./types";

export interface DataGridSelectionBounds {
  rowCount: number;
  columnCount: number;
}

export interface DataGridSelectionClampOptions extends DataGridSelectionBounds {
  rowIds?: readonly DataGridRowId[];
}

export interface SelectRowOptions {
  toggle?: boolean;
  multi?: boolean;
  range?: boolean;
  rowIds?: readonly DataGridRowId[];
  anchorRowId?: DataGridRowId;
}

export interface MoveSelectionOptions {
  extend?: boolean;
  origin?: DataGridCellPosition;
  rowIds?: readonly DataGridRowId[];
}

function copyPosition(position: DataGridCellPosition): DataGridCellPosition {
  return { rowIndex: position.rowIndex, colIndex: position.colIndex };
}

function clampIndex(value: number, size: number): number {
  if (size <= 0) {
    return 0;
  }
  if (!Number.isFinite(value)) {
    return 0;
  }
  return Math.min(Math.max(Math.trunc(value), 0), size - 1);
}

function clampPosition(
  position: DataGridCellPosition | null,
  bounds: DataGridSelectionBounds,
): DataGridCellPosition | null {
  if (!position || bounds.rowCount <= 0 || bounds.columnCount <= 0) {
    return null;
  }
  return {
    rowIndex: clampIndex(position.rowIndex, bounds.rowCount),
    colIndex: clampIndex(position.colIndex, bounds.columnCount),
  };
}

function uniqueRowIds(rows: readonly DataGridRowId[], valid?: ReadonlySet<string>): DataGridRowId[] {
  const seen = new Set<string>();
  const result: DataGridRowId[] = [];
  for (const row of rows) {
    const key = rowIdKey(row);
    if (seen.has(key)) {
      continue;
    }
    if (valid && !valid.has(key)) {
      continue;
    }
    seen.add(key);
    result.push(row);
  }
  return result;
}

function validRowIdSet(rowIds?: readonly DataGridRowId[]): ReadonlySet<string> | undefined {
  if (!rowIds) {
    return undefined;
  }
  return new Set(rowIds.map(rowIdKey));
}

function rowIdMatches(left: DataGridRowId, right: DataGridRowId): boolean {
  return rowIdKey(left) === rowIdKey(right);
}

function includesRow(rows: readonly DataGridRowId[], rowId: DataGridRowId): boolean {
  const key = rowIdKey(rowId);
  return rows.some((entry) => rowIdKey(entry) === key);
}

export function emptySelection(): DataGridSelection {
  return { anchor: null, focus: null, rows: [] };
}

export function clampSelection(selection: DataGridSelection, bounds: DataGridSelectionClampOptions): DataGridSelection {
  const valid = validRowIdSet(bounds.rowIds);
  const result: DataGridSelection = {
    anchor: clampPosition(selection.anchor, bounds),
    focus: clampPosition(selection.focus, bounds),
    rows: uniqueRowIds(selection.rows, valid),
  };
  if (selection.rowAnchor !== undefined) {
    const validAnchor = selection.rowAnchor !== null && (!valid || valid.has(rowIdKey(selection.rowAnchor)));
    result.rowAnchor = validAnchor ? selection.rowAnchor : null;
  }
  return result;
}

export function normalizeSelectionForMode(
  selection: DataGridSelection,
  mode: DataGridSelectionMode,
  bounds: DataGridSelectionClampOptions,
): DataGridSelection {
  if (mode === "none") {
    return emptySelection();
  }
  const clamped = clampSelection(selection, bounds);
  if (mode === "cell") {
    const position = clamped.focus ?? clamped.anchor;
    return position ? { anchor: copyPosition(position), focus: copyPosition(position), rows: [] } : emptySelection();
  }
  if (mode === "range") {
    const anchor = clamped.anchor ?? clamped.focus;
    const focus = clamped.focus ?? clamped.anchor;
    return { anchor: anchor ? copyPosition(anchor) : null, focus: focus ? copyPosition(focus) : null, rows: [] };
  }
  const rows = clamped.rows;
  const rowAnchor = rows.length === 0 ? null : (clamped.rowAnchor ?? rows[0] ?? null);
  return { anchor: null, focus: null, rows, rowAnchor };
}

export function normalizeRange(
  anchor: DataGridCellPosition | null,
  focus: DataGridCellPosition | null,
): DataGridCellRange | null {
  if (!anchor || !focus) {
    return null;
  }
  return {
    startRow: Math.min(anchor.rowIndex, focus.rowIndex),
    endRow: Math.max(anchor.rowIndex, focus.rowIndex),
    startCol: Math.min(anchor.colIndex, focus.colIndex),
    endCol: Math.max(anchor.colIndex, focus.colIndex),
  };
}

export function cellRange(selection: DataGridSelection): DataGridCellRange | null {
  return normalizeRange(selection.anchor, selection.focus);
}

export function rangeContains(range: DataGridCellRange, rowIndex: number, colIndex: number): boolean {
  return (
    rowIndex >= range.startRow && rowIndex <= range.endRow && colIndex >= range.startCol && colIndex <= range.endCol
  );
}

export function isRowSelected(selection: DataGridSelection, rowId: DataGridRowId): boolean {
  return includesRow(selection.rows, rowId);
}

export function isCellSelected(
  selection: DataGridSelection,
  mode: DataGridSelectionMode,
  ...position: [rowIndex: number, colIndex: number, rowId?: DataGridRowId]
): boolean {
  const [rowIndex, colIndex, rowId] = position;
  if (mode === "none") {
    return false;
  }
  if (mode === "row") {
    return rowId !== undefined && isRowSelected(selection, rowId);
  }
  if (mode === "cell") {
    const position = selection.focus ?? selection.anchor;
    return position !== null && position.rowIndex === rowIndex && position.colIndex === colIndex;
  }
  const range = cellRange(selection);
  return range !== null && rangeContains(range, rowIndex, colIndex);
}

export function selectedCellCount(selection: DataGridSelection, mode: DataGridSelectionMode, columnCount = 1): number {
  if (mode === "none") {
    return 0;
  }
  if (mode === "cell") {
    return selection.anchor || selection.focus ? 1 : 0;
  }
  if (mode === "row") {
    return selection.rows.length * Math.max(0, columnCount);
  }
  const range = cellRange(selection);
  if (!range) {
    return 0;
  }
  return (range.endRow - range.startRow + 1) * (range.endCol - range.startCol + 1);
}

export function selectCell(_selection: DataGridSelection, position: DataGridCellPosition): DataGridSelection {
  const point = copyPosition(position);
  return { anchor: copyPosition(point), focus: point, rows: [] };
}

export function extendSelection(selection: DataGridSelection, position: DataGridCellPosition): DataGridSelection {
  if (!selection.anchor) {
    return selectCell(selection, position);
  }
  return { anchor: copyPosition(selection.anchor), focus: copyPosition(position), rows: [] };
}

export function selectAllRows(rowIds: readonly DataGridRowId[]): DataGridSelection {
  const rows = uniqueRowIds(rowIds);
  return { anchor: null, focus: null, rows, rowAnchor: rows[0] ?? null };
}

export function clearRows(selection: DataGridSelection): DataGridSelection {
  return {
    anchor: selection.anchor ? copyPosition(selection.anchor) : null,
    focus: selection.focus ? copyPosition(selection.focus) : null,
    rows: [],
    rowAnchor: null,
  };
}

export function toggleRow(selection: DataGridSelection, rowId: DataGridRowId): DataGridSelection {
  const selected = includesRow(selection.rows, rowId);
  const rows = selected ? selection.rows.filter((entry) => !rowIdMatches(entry, rowId)) : [...selection.rows, rowId];
  const rowAnchor =
    selection.rowAnchor && includesRow(rows, selection.rowAnchor) ? selection.rowAnchor : (rows[0] ?? null);
  return { anchor: null, focus: null, rows, rowAnchor };
}

export function selectRow(
  selection: DataGridSelection,
  rowId: DataGridRowId,
  options: SelectRowOptions = {},
): DataGridSelection {
  if (options.toggle) {
    return toggleRow(selection, rowId);
  }
  if (options.range) {
    return rangeSelectRow(selection, rowId, options);
  }
  if (options.multi) {
    return selection.rows.some((entry) => rowIdMatches(entry, rowId))
      ? { anchor: null, focus: null, rows: [...selection.rows], rowAnchor: selection.rowAnchor ?? null }
      : {
          anchor: null,
          focus: null,
          rows: [...selection.rows, rowId],
          rowAnchor: selection.rowAnchor ?? selection.rows[0] ?? rowId,
        };
  }
  return { anchor: null, focus: null, rows: [rowId], rowAnchor: rowId };
}

function rangeSelectRow(
  selection: DataGridSelection,
  rowId: DataGridRowId,
  options: SelectRowOptions,
): DataGridSelection {
  const rowIds = options.rowIds;
  if (!rowIds || rowIds.length === 0) {
    return { anchor: null, focus: null, rows: [rowId], rowAnchor: rowId };
  }
  const targetIndex = rowIds.findIndex((entry) => rowIdMatches(entry, rowId));
  if (targetIndex < 0) {
    return { anchor: null, focus: null, rows: [rowId], rowAnchor: rowId };
  }
  const anchorId = options.anchorRowId ?? selection.rowAnchor ?? selection.rows[0] ?? rowId;
  const anchorIndex = rowIds.findIndex((entry) => rowIdMatches(entry, anchorId));
  const from = anchorIndex >= 0 ? anchorIndex : targetIndex;
  const start = Math.min(from, targetIndex);
  const end = Math.max(from, targetIndex);
  const rows = uniqueRowIds(rowIds.slice(start, end + 1));
  return { anchor: null, focus: null, rows, rowAnchor: anchorId };
}

export function moveSelection(
  selection: DataGridSelection,
  mode: DataGridSelectionMode,
  position: DataGridCellPosition,
  options: MoveSelectionOptions = {},
): DataGridSelection {
  if (mode === "none") {
    return emptySelection();
  }
  if (mode === "cell") {
    return selectCell(selection, position);
  }
  if (mode === "range") {
    if (!options.extend) {
      return selectCell(selection, position);
    }
    const anchor = selection.anchor ?? options.origin ?? selection.focus ?? position;
    return extendSelection({ ...selection, anchor }, position);
  }
  const rowIds = options.rowIds;
  if (!rowIds) {
    return selection;
  }
  const rowId = rowIds[position.rowIndex];
  if (rowId === undefined) {
    return selection;
  }
  if (!options.extend) {
    return selectRow(selection, rowId);
  }
  const originRowId = options.origin ? rowIds[options.origin.rowIndex] : undefined;
  return selectRow(selection, rowId, { range: true, rowIds, anchorRowId: selection.rowAnchor ?? originRowId });
}
