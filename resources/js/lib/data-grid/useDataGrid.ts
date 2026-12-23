import { computed, ref, toValue, watch, type ComputedRef, type MaybeRefOrGetter, type Ref } from "vue";

import { clipboardEventWithContext, parseTSV } from "./clipboard";
import {
  isColumnEditable,
  normalizeEditingCell,
  resolveEditingTarget,
  sameEditingCell,
  validateEditValue,
  type DataGridEditTarget,
  type ResolvedDataGridEditing,
} from "./editing";
import type { GridKeyEvent, GridKeyResult, GridNavigationOptions } from "./keyboard";
import { clampFocus, handleGridKeydown } from "./keyboard";
import {
  DATA_GRID_COLUMNS_VAR,
  buildGridTemplate,
  clampColumnWidth,
  loadColumnLayout,
  normalizeColumnLayout,
  pruneColumnLayout,
  reorderColumnIds,
  resolveColumnLayout,
  saveColumnLayout,
  type DataGridPinnedOffsets,
  type ResolvedDataGridColumn,
} from "./layout";
import {
  columnValue,
  findRowNode,
  flattenRows,
  normalizeSort,
  resolveExpandedState,
  reorderRowsWithLocks,
  rowIdKey,
  rowIdsFromNodes,
  setExpandedState,
  sortRows,
  toggleExpandedState,
  toggleSort as toggleSortState,
  type DataGridSortInput,
  type ToggleSortOptions,
} from "./rowModel";
import {
  cellRange,
  emptySelection,
  extendSelection as extendSelectionState,
  isCellSelected as isCellSelectedState,
  isRowSelected as isRowSelectedState,
  moveSelection,
  normalizeSelectionForMode,
  selectAllRows,
  selectCell as selectCellState,
  selectRow as selectRowState,
  toggleRow as toggleRowState,
  type SelectRowOptions,
} from "./selection";
import type {
  DataGridActiveCell,
  DataGridCellEvent,
  DataGridCellPosition,
  DataGridCellRange,
  DataGridClipboardEvent,
  DataGridColumn,
  DataGridColumnLayout,
  DataGridColumnWidth,
  DataGridDensity,
  DataGridEditCancelEvent,
  DataGridEditCommitEvent,
  DataGridEditContext,
  DataGridEditErrorEvent,
  DataGridEditingCell,
  DataGridFocus,
  DataGridExpandedState,
  DataGridGetRowId,
  DataGridPinnedSide,
  DataGridReorderEvent,
  DataGridResizeEvent,
  DataGridRowDropPosition,
  DataGridRowId,
  DataGridRowNode,
  DataGridRowReorderEvent,
  DataGridSelection,
  DataGridSelectionMode,
  DataGridSort,
} from "./types";
import { normalizeOverscan, normalizeRowHeight } from "./virtual";

export interface SetColumnWidthOptions {
  persist?: boolean;
}

export interface UseDataGridOptions<T> {
  rows: MaybeRefOrGetter<readonly T[]>;
  columns: MaybeRefOrGetter<readonly DataGridColumn<T>[]>;
  getRowId?: DataGridGetRowId<T>;
  sort?: MaybeRefOrGetter<DataGridSort | undefined>;
  density?: MaybeRefOrGetter<DataGridDensity | undefined>;
  defaultSort?: DataGridSortInput;
  defaultDensity?: DataGridDensity;
  gridId?: string;
  columnLayout?: MaybeRefOrGetter<DataGridColumnLayout | undefined>;
  defaultColumnLayout?: Partial<DataGridColumnLayout>;
  pageSize?: MaybeRefOrGetter<number | undefined>;
  multiSort?: MaybeRefOrGetter<boolean>;
  manualSorting?: MaybeRefOrGetter<boolean | undefined>;
  totalRows?: MaybeRefOrGetter<number | undefined>;
  virtual?: MaybeRefOrGetter<boolean | undefined>;
  rowHeight?: MaybeRefOrGetter<number | undefined>;
  overscan?: MaybeRefOrGetter<number | undefined>;
  isCellDisabled?: (rowIndex: number, colIndex: number) => boolean;
  onSortChange?: (sort: DataGridSort) => void;
  onDensityChange?: (density: DataGridDensity) => void;
  onColumnLayoutChange?: (layout: DataGridColumnLayout) => void;
  onColumnResize?: (event: DataGridResizeEvent) => void;
  onColumnReorder?: (event: DataGridReorderEvent) => void;
  selectionMode?: MaybeRefOrGetter<DataGridSelectionMode | undefined>;
  selection?: MaybeRefOrGetter<DataGridSelection | undefined>;
  defaultSelection?: Partial<DataGridSelection>;
  onCellActivate?: (cell: DataGridCellEvent<T>) => void;
  onCellCancel?: (cell: DataGridCellEvent<T>) => void;
  onFocusChange?: (focus: DataGridFocus) => void;
  onSelectionChange?: (selection: DataGridSelection) => void;
  onCopy?: (event: DataGridClipboardEvent) => void;
  onPaste?: (event: DataGridClipboardEvent) => void;
  editing?: MaybeRefOrGetter<DataGridEditingCell | null | undefined>;
  defaultEditing?: DataGridEditingCell | null;
  onEditingChange?: (editing: DataGridEditingCell | null) => void;
  onEditStart?: (event: DataGridEditCommitEvent<T>) => void;
  onEditCommit?: (event: DataGridEditCommitEvent<T>) => void;
  onEditCancel?: (event: DataGridEditCancelEvent<T>) => void;
  onEditError?: (event: DataGridEditErrorEvent<T>) => void;
  getSubRows?: (row: T) => readonly T[] | undefined;
  expanded?: MaybeRefOrGetter<DataGridExpandedState | undefined>;
  defaultExpanded?: DataGridExpandedState;
  onExpandedChange?: (state: DataGridExpandedState) => void;
  rowReorder?: MaybeRefOrGetter<boolean | undefined>;
  lockedRowIds?: MaybeRefOrGetter<readonly DataGridRowId[] | undefined>;
  canReorderRow?: (context: {
    row: T;
    rowId: DataGridRowId;
    targetRow: T;
    targetId: DataGridRowId;
    position: DataGridRowDropPosition;
  }) => boolean;
  onRowReorder?: (event: DataGridRowReorderEvent<T>) => void;
}

export interface UseDataGridReturn<T> {
  rows: ComputedRef<readonly T[]>;
  columns: ComputedRef<readonly ResolvedDataGridColumn<T>[]>;
  visibleColumns: ComputedRef<readonly ResolvedDataGridColumn<T>[]>;
  orderedColumns: ComputedRef<readonly ResolvedDataGridColumn<T>[]>;
  allColumns: ComputedRef<readonly ResolvedDataGridColumn<T>[]>;
  hiddenColumns: ComputedRef<readonly ResolvedDataGridColumn<T>[]>;
  sortedRows: ComputedRef<readonly T[]>;
  visibleRows: ComputedRef<readonly T[]>;
  rowNodes: ComputedRef<readonly DataGridRowNode<T>[]>;
  hasRowHierarchy: ComputedRef<boolean>;
  rowIds: ComputedRef<readonly string[]>;
  rowCount: ComputedRef<number>;
  totalRows: ComputedRef<number>;
  manualSorting: ComputedRef<boolean>;
  virtual: ComputedRef<boolean>;
  rowHeight: ComputedRef<number>;
  overscan: ComputedRef<number>;
  expanded: ComputedRef<DataGridExpandedState>;
  rowReorder: ComputedRef<boolean>;
  lockedRowIds: ComputedRef<readonly DataGridRowId[]>;
  isRowExpanded: (rowId: DataGridRowId) => boolean;
  toggleRowExpanded: (rowId: DataGridRowId) => boolean;
  setRowExpanded: (rowId: DataGridRowId, expanded: boolean) => boolean;
  rowHasChildren: (rowId: DataGridRowId) => boolean;
  isRowLocked: (rowId: DataGridRowId) => boolean;
  canDropRow: (rowId: DataGridRowId, targetId: DataGridRowId, position: DataGridRowDropPosition) => boolean;
  moveRow: (rowId: DataGridRowId, targetId: DataGridRowId, position: DataGridRowDropPosition) => boolean;
  reorderRows: (rowId: DataGridRowId, targetId: DataGridRowId, position: DataGridRowDropPosition) => boolean;
  columnCount: ComputedRef<number>;
  gridTemplate: ComputedRef<string>;
  gridStyle: ComputedRef<Record<string, string>>;
  columnLayout: ComputedRef<DataGridColumnLayout>;
  columnWidths: ComputedRef<Record<string, DataGridColumnWidth>>;
  pinnedOffsets: ComputedRef<DataGridPinnedOffsets>;
  sort: ComputedRef<DataGridSort>;
  density: ComputedRef<DataGridDensity>;
  focus: Ref<DataGridFocus>;
  activeCell: ComputedRef<DataGridActiveCell<T> | null>;
  selectionMode: ComputedRef<DataGridSelectionMode>;
  selection: ComputedRef<DataGridSelection>;
  selectionRange: ComputedRef<DataGridCellRange | null>;
  gridBounds: ComputedRef<GridNavigationOptions>;
  editing: ComputedRef<DataGridEditingCell | null>;
  editDraft: Ref<unknown>;
  editError: Ref<string | null>;
  isEditing: (rowId: DataGridRowId, columnId: string) => boolean;
  isCellEditable: (row: T, column: DataGridColumn<T>) => boolean;
  startEdit: (target: DataGridEditTarget, initialValue?: unknown) => boolean;
  setEditDraft: (value: unknown) => void;
  commitEdit: (value?: unknown) => boolean;
  cancelEdit: () => boolean;
  clearEditError: () => void;
  isActiveCell: (rowIndex: number, colIndex: number) => boolean;
  isCellSelected: (rowIndex: number, colIndex: number, rowId?: DataGridRowId) => boolean;
  isRowSelected: (rowId: DataGridRowId) => boolean;
  setSelection: (selection: DataGridSelection) => void;
  clearSelection: () => void;
  selectAll: () => void;
  selectCell: (position: DataGridCellPosition) => void;
  extendSelection: (position: DataGridCellPosition) => void;
  selectRow: (rowId: DataGridRowId, options?: SelectRowOptions) => void;
  toggleRow: (rowId: DataGridRowId) => void;
  copySelection: () => DataGridClipboardEvent | null;
  pasteText: (text: string) => DataGridClipboardEvent | null;
  setFocus: (focus: DataGridFocus) => void;
  focusCell: (rowIndex: number, colIndex: number) => void;
  setSort: (sort: DataGridSortInput) => void;
  toggleSort: (columnId: string, options?: ToggleSortOptions) => void;
  setDensity: (density: DataGridDensity) => void;
  setColumnWidth: (columnId: string, width: DataGridColumnWidth, options?: SetColumnWidthOptions) => void;
  resetColumnWidth: (columnId: string) => void;
  setColumnPinned: (columnId: string, pinned: DataGridPinnedSide | null) => void;
  setColumnHidden: (columnId: string, hidden: boolean) => void;
  toggleColumnVisibility: (columnId: string) => void;
  moveColumn: (columnId: string, targetId: string, position: "before" | "after") => void;
  reorderColumns: (columnId: string, targetId: string, position: "before" | "after") => void;
  resetColumnLayout: () => void;
  cellEventAt: (rowIndex: number, colIndex: number) => DataGridCellEvent<T> | null;
  handleKeydown: (event: GridKeyEvent, focus?: DataGridFocus) => GridKeyResult | null;
}

function sameSort(left: DataGridSort, right: DataGridSort): boolean {
  if (left.length !== right.length) {
    return false;
  }
  return left.every((item, index) => {
    const other = right[index];
    return other?.columnId === item.columnId && other.direction === item.direction;
  });
}

function sameOrder(left: readonly string[], right: readonly string[]): boolean {
  return left.length === right.length && left.every((id, index) => id === right[index]);
}

function sameRecord<T>(left: Record<string, T>, right: Record<string, T>): boolean {
  const leftKeys = Object.keys(left).sort();
  const rightKeys = Object.keys(right).sort();
  if (!sameOrder(leftKeys, rightKeys)) {
    return false;
  }
  return leftKeys.every((key) => left[key] === right[key]);
}

function sameLayout(left: DataGridColumnLayout, right: DataGridColumnLayout): boolean {
  return (
    sameRecord(left.widths, right.widths) &&
    sameRecord(left.pinned, right.pinned) &&
    sameOrder(left.order, right.order) &&
    sameOrder(left.hidden, right.hidden)
  );
}

function defaultSelection(partial?: Partial<DataGridSelection>): DataGridSelection {
  const selection: DataGridSelection = {
    anchor: partial?.anchor ? { ...partial.anchor } : null,
    focus: partial?.focus ? { ...partial.focus } : null,
    rows: partial?.rows ? [...partial.rows] : [],
  };
  if (partial?.rowAnchor !== undefined) {
    selection.rowAnchor = partial.rowAnchor;
  }
  return selection;
}

function samePosition(left: DataGridCellPosition | null, right: DataGridCellPosition | null): boolean {
  if (left === null || right === null) {
    return left === right;
  }
  return left.rowIndex === right.rowIndex && left.colIndex === right.colIndex;
}

function sameSelection(left: DataGridSelection, right: DataGridSelection): boolean {
  if (!samePosition(left.anchor, right.anchor) || !samePosition(left.focus, right.focus)) {
    return false;
  }
  if ((left.rowAnchor ?? null) !== (right.rowAnchor ?? null)) {
    return false;
  }
  return sameOrder(left.rows.map(String), right.rows.map(String));
}

const NAVIGATION_KEYS = new Set([
  "ArrowUp",
  "ArrowDown",
  "ArrowLeft",
  "ArrowRight",
  "Home",
  "End",
  "PageUp",
  "PageDown",
]);

export function useDataGrid<T>(options: UseDataGridOptions<T>): UseDataGridReturn<T> {
  const internalSort = ref<DataGridSort>(normalizeSort(options.defaultSort));
  const internalDensity = ref<DataGridDensity>(options.defaultDensity ?? "normal");
  const focus = ref<DataGridFocus>({ rowIndex: 0, colIndex: 0 });

  const rows = computed(() => toValue(options.rows));
  const sourceColumns = computed(() => toValue(options.columns));

  function initialLayout(): DataGridColumnLayout {
    const defaults = normalizeColumnLayout(options.defaultColumnLayout);
    if (!options.gridId) {
      return pruneColumnLayout(defaults, sourceColumns.value);
    }
    const stored = loadColumnLayout(options.gridId);
    return pruneColumnLayout(stored ?? defaults, sourceColumns.value);
  }

  const internalLayout = ref<DataGridColumnLayout>(initialLayout());

  const sort = computed<DataGridSort>(() => {
    const controlled = options.sort ? toValue(options.sort) : undefined;
    return controlled === undefined ? internalSort.value : normalizeSort(controlled);
  });

  const manualSorting = computed(() =>
    options.manualSorting === undefined ? false : Boolean(toValue(options.manualSorting)),
  );
  const virtual = computed(() => (options.virtual === undefined ? false : Boolean(toValue(options.virtual))));
  const rowHeight = computed(() =>
    normalizeRowHeight(options.rowHeight === undefined ? undefined : toValue(options.rowHeight)),
  );
  const overscan = computed(() =>
    normalizeOverscan(options.overscan === undefined ? undefined : toValue(options.overscan)),
  );

  const density = computed<DataGridDensity>(() => {
    const controlled = options.density ? toValue(options.density) : undefined;
    return controlled ?? internalDensity.value;
  });

  function controlledLayout(): DataGridColumnLayout | undefined {
    return options.columnLayout ? toValue(options.columnLayout) : undefined;
  }

  const columnLayout = computed<DataGridColumnLayout>(() => {
    const controlled = controlledLayout();
    const source = controlled === undefined ? internalLayout.value : normalizeColumnLayout(controlled);
    return pruneColumnLayout(source, sourceColumns.value);
  });

  const resolvedLayout = computed(() => resolveColumnLayout(sourceColumns.value, columnLayout.value));
  const columns = computed<readonly ResolvedDataGridColumn<T>[]>(() => resolvedLayout.value.columns);
  const allColumns = computed<readonly ResolvedDataGridColumn<T>[]>(() => resolvedLayout.value.allColumns);
  const hiddenColumns = computed<readonly ResolvedDataGridColumn<T>[]>(() => resolvedLayout.value.hiddenColumns);
  const columnWidths = computed<Record<string, DataGridColumnWidth>>(() => {
    const widths: Record<string, DataGridColumnWidth> = {};
    for (const column of allColumns.value) {
      if (column.width !== undefined) {
        widths[column.id] = column.width;
      }
    }
    return widths;
  });
  const pinnedOffsets = computed<DataGridPinnedOffsets>(() => resolvedLayout.value.offsets);

  const internalExpanded = ref<DataGridExpandedState>({ ...options.defaultExpanded });

  function controlledExpanded(): DataGridExpandedState | undefined {
    return options.expanded ? toValue(options.expanded) : undefined;
  }

  const expanded = computed<DataGridExpandedState>(() =>
    resolveExpandedState(controlledExpanded(), internalExpanded.value),
  );

  const rowNodes = computed<DataGridRowNode<T>[]>(() => {
    const sourceSubRows = options.getSubRows;
    const orderedRows = manualSorting.value ? rows.value : sortRows(rows.value, sourceColumns.value, sort.value);
    const getSubRows = sourceSubRows
      ? (row: T) => {
          const children = sourceSubRows(row) ?? [];
          return manualSorting.value ? children : sortRows(children, sourceColumns.value, sort.value);
        }
      : undefined;
    return flattenRows(orderedRows, { getRowId: options.getRowId, getSubRows, expanded: expanded.value });
  });
  const visibleRows = computed(() => rowNodes.value.map((node) => node.row));
  const sortedRows = visibleRows;
  const hasRowHierarchy = computed(() => rowNodes.value.some((node) => node.hasChildren));
  const rowIds = computed(() => rowIdsFromNodes(rowNodes.value));
  const rowCount = computed(() => rowNodes.value.length);
  const totalRows = computed(() => {
    const explicit = options.totalRows === undefined ? undefined : toValue(options.totalRows);
    if (explicit === undefined || !Number.isFinite(explicit)) {
      return rowCount.value;
    }
    return Math.max(0, Math.floor(explicit));
  });
  const columnCount = computed(() => columns.value.length);
  const rowReorder = computed(() => Boolean(options.rowReorder ? toValue(options.rowReorder) : false));
  const lockedRowIds = computed<readonly DataGridRowId[]>(() => {
    return options.lockedRowIds ? (toValue(options.lockedRowIds) ?? []) : [];
  });
  const lockedRowKeys = computed(() => new Set(lockedRowIds.value.map(rowIdKey)));
  const gridTemplate = computed(() => buildGridTemplate(columns.value));
  const gridStyle = computed(() => ({ [DATA_GRID_COLUMNS_VAR]: gridTemplate.value }));

  const gridBounds = computed<GridNavigationOptions>(() => ({
    rowCount: rowCount.value,
    columnCount: columnCount.value,
    pageSize: options.pageSize ? toValue(options.pageSize) : undefined,
    isCellDisabled: options.isCellDisabled,
  }));

  const selectionMode = computed<DataGridSelectionMode>(() => toValue(options.selectionMode) ?? "none");

  function controlledSelection(): DataGridSelection | undefined {
    return options.selection ? toValue(options.selection) : undefined;
  }

  function selectionBounds(): { rowCount: number; columnCount: number; rowIds: readonly DataGridRowId[] } {
    return { rowCount: rowCount.value, columnCount: columnCount.value, rowIds: rowIds.value };
  }

  const internalSelection = ref<DataGridSelection>(
    normalizeSelectionForMode(defaultSelection(options.defaultSelection), selectionMode.value, selectionBounds()),
  );

  const selection = computed<DataGridSelection>(() => {
    const controlled = controlledSelection();
    const source = controlled === undefined ? internalSelection.value : (controlled ?? emptySelection());
    return normalizeSelectionForMode(source, selectionMode.value, selectionBounds());
  });

  const selectionRange = computed<DataGridCellRange | null>(() => cellRange(selection.value));

  const internalEditing = ref<DataGridEditingCell | null>(normalizeEditingCell(options.defaultEditing));
  const editDraft = ref<unknown>(undefined);
  const editError = ref<string | null>(null);

  function controlledEditing(): DataGridEditingCell | null | undefined {
    return options.editing ? toValue(options.editing) : undefined;
  }

  function resolveEditing(cell: DataGridEditingCell | null): ResolvedDataGridEditing<T> | null {
    if (!cell) {
      return null;
    }
    return resolveEditingTarget(cell, sortedRows.value, rowIds.value, columns.value);
  }

  const editing = computed<DataGridEditingCell | null>(() => {
    const controlled = controlledEditing();
    const source = controlled === undefined ? internalEditing.value : controlled;
    if (!source) {
      return null;
    }
    return resolveEditing(source)?.cell ?? null;
  });

  function applyEditing(nextInput: DataGridEditingCell | null): void {
    const next = normalizeEditingCell(nextInput);
    if (sameEditingCell(editing.value, next)) {
      return;
    }
    if (controlledEditing() === undefined) {
      internalEditing.value = next;
    }
    options.onEditingChange?.(next);
  }

  function editContext(resolved: ResolvedDataGridEditing<T>): DataGridEditContext<T> {
    return {
      row: resolved.row,
      rowId: resolved.rowId,
      rowIndex: resolved.rowIndex,
      column: resolved.column,
      columnIndex: resolved.columnIndex,
      previousValue: resolved.previousValue,
    };
  }

  function startEdit(target: DataGridEditTarget, initialValue?: unknown): boolean {
    const resolved = resolveEditingTarget(target, sortedRows.value, rowIds.value, columns.value);
    if (!resolved || !isColumnEditable(resolved.column, resolved.row)) {
      return false;
    }
    applyEditing(resolved.cell);
    editDraft.value = initialValue === undefined ? resolved.previousValue : initialValue;
    editError.value = null;
    setFocus({ rowIndex: resolved.rowIndex, colIndex: resolved.columnIndex });
    options.onEditStart?.({ ...editContext(resolved), value: editDraft.value, draft: editDraft.value });
    return true;
  }

  function setEditDraft(value: unknown): void {
    editDraft.value = value;
    editError.value = null;
  }

  function clearEditError(): void {
    editError.value = null;
  }

  function commitEdit(value: unknown = editDraft.value): boolean {
    const resolved = resolveEditing(editing.value);
    if (!resolved) {
      return false;
    }
    const nextValue = value === undefined ? editDraft.value : value;
    const error = validateEditValue(nextValue, resolved.row, resolved.column);
    editDraft.value = nextValue;
    if (error) {
      editError.value = error;
      options.onEditError?.({ ...editContext(resolved), value: nextValue, draft: nextValue, error });
      return false;
    }
    const event: DataGridEditCommitEvent<T> = { ...editContext(resolved), value: nextValue, draft: nextValue };
    applyEditing(null);
    editDraft.value = undefined;
    editError.value = null;
    options.onEditCommit?.(event);
    return true;
  }

  function cancelEdit(): boolean {
    const resolved = resolveEditing(editing.value);
    if (!resolved) {
      return false;
    }
    const event: DataGridEditCancelEvent<T> = { ...editContext(resolved), draft: editDraft.value };
    applyEditing(null);
    editDraft.value = undefined;
    editError.value = null;
    options.onEditCancel?.(event);
    return true;
  }

  function isEditing(rowId: DataGridRowId, columnId: string): boolean {
    const current = editing.value;
    return current !== null && sameEditingCell(current, { rowId, columnId });
  }

  function isCellEditable(row: T, column: DataGridColumn<T>): boolean {
    return isColumnEditable(column, row);
  }

  const activeCell = computed<DataGridActiveCell<T> | null>(() => {
    const row = sortedRows.value[focus.value.rowIndex];
    const column = columns.value[focus.value.colIndex];
    const rowId = rowIds.value[focus.value.rowIndex];
    if (row === undefined || column === undefined || rowId === undefined) {
      return null;
    }
    return { rowIndex: focus.value.rowIndex, colIndex: focus.value.colIndex, rowId, row, column };
  });

  function applyLayout(nextInput: Partial<DataGridColumnLayout>, persist = true): void {
    const next = pruneColumnLayout(nextInput, sourceColumns.value);
    const changed = !sameLayout(columnLayout.value, next);
    const controlled = controlledLayout() !== undefined;
    if (!controlled) {
      internalLayout.value = next;
      if (persist && options.gridId) {
        saveColumnLayout(options.gridId, next);
      }
    }
    if (changed || (controlled && persist)) {
      options.onColumnLayoutChange?.(next);
    }
  }

  function setColumnWidth(columnId: string, width: DataGridColumnWidth, setOptions: SetColumnWidthOptions = {}): void {
    const column = sourceColumns.value.find((entry) => entry.id === columnId);
    if (!column) {
      return;
    }
    let nextWidth: DataGridColumnWidth;
    if (typeof width === "number") {
      if (!Number.isFinite(width)) {
        return;
      }
      const clamped = clampColumnWidth(width, column.minWidth, column.maxWidth);
      if (clamped <= 0) {
        return;
      }
      nextWidth = clamped;
    } else if (width.trim().length === 0) {
      return;
    } else {
      nextWidth = width;
    }
    const previousWidth = columnLayout.value.widths[columnId] ?? column.width;
    const next: DataGridColumnLayout = {
      ...columnLayout.value,
      widths: { ...columnLayout.value.widths, [columnId]: nextWidth },
    };
    const persist = setOptions.persist !== false;
    applyLayout(next, persist);
    if (persist && typeof nextWidth === "number") {
      options.onColumnResize?.({ columnId, width: nextWidth, previousWidth });
    }
  }

  function resetColumnWidth(columnId: string): void {
    if (!(columnId in columnLayout.value.widths)) {
      return;
    }
    const widths = { ...columnLayout.value.widths };
    delete widths[columnId];
    applyLayout({ ...columnLayout.value, widths });
  }

  function setColumnPinned(columnId: string, pinned: DataGridPinnedSide | null): void {
    if (!sourceColumns.value.some((column) => column.id === columnId)) {
      return;
    }
    applyLayout({ ...columnLayout.value, pinned: { ...columnLayout.value.pinned, [columnId]: pinned } });
  }

  function setColumnHidden(columnId: string, hidden: boolean): void {
    const column = sourceColumns.value.find((entry) => entry.id === columnId);
    if (!column || column.hideable === false) {
      return;
    }
    const hiddenSet = new Set(columnLayout.value.hidden);
    if (hidden) {
      if (hiddenSet.has(columnId) || columns.value.length <= 1) {
        return;
      }
      hiddenSet.add(columnId);
    } else {
      if (!hiddenSet.has(columnId)) {
        return;
      }
      hiddenSet.delete(columnId);
    }
    const hiddenIds = allColumns.value.map((entry) => entry.id).filter((id) => hiddenSet.has(id));
    applyLayout({ ...columnLayout.value, hidden: hiddenIds });
  }

  function toggleColumnVisibility(columnId: string): void {
    setColumnHidden(columnId, !columnLayout.value.hidden.includes(columnId));
  }

  function moveColumn(columnId: string, targetId: string, position: "before" | "after"): void {
    const currentOrder = allColumns.value.map((column) => column.id);
    const nextOrder = reorderColumnIds(currentOrder, columnId, targetId, position);
    if (sameOrder(currentOrder, nextOrder)) {
      return;
    }
    applyLayout({ ...columnLayout.value, order: nextOrder });
    options.onColumnReorder?.({ columnId, targetId, position, order: nextOrder });
  }

  function resetColumnLayout(): void {
    const defaults = pruneColumnLayout(options.defaultColumnLayout, sourceColumns.value);
    applyLayout(defaults);
  }

  function applyExpanded(next: DataGridExpandedState): void {
    if (sameRecord(expanded.value, next)) {
      return;
    }
    if (controlledExpanded() === undefined) {
      internalExpanded.value = next;
    }
    options.onExpandedChange?.(next);
  }

  function rowNodeFor(rowId: DataGridRowId): DataGridRowNode<T> | undefined {
    return findRowNode(rowNodes.value, rowIdKey(rowId));
  }

  function isRowExpanded(rowId: DataGridRowId): boolean {
    return expanded.value[rowIdKey(rowId)] === true;
  }

  function rowHasChildren(rowId: DataGridRowId): boolean {
    return rowNodeFor(rowId)?.hasChildren ?? false;
  }

  function setRowExpanded(rowId: DataGridRowId, value: boolean): boolean {
    const node = rowNodeFor(rowId);
    if (!node || !node.hasChildren || isRowExpanded(rowId) === value) {
      return false;
    }
    applyExpanded(setExpandedState(expanded.value, rowIdKey(rowId), value));
    return true;
  }

  function toggleRowExpanded(rowId: DataGridRowId): boolean {
    const node = rowNodeFor(rowId);
    if (!node || !node.hasChildren) {
      return false;
    }
    const next = toggleExpandedState(expanded.value, rowIdKey(rowId));
    if (sameRecord(expanded.value, next)) {
      return false;
    }
    applyExpanded(next);
    return true;
  }

  function isRowLocked(rowId: DataGridRowId): boolean {
    return lockedRowKeys.value.has(rowIdKey(rowId));
  }

  function canDropRow(rowId: DataGridRowId, targetId: DataGridRowId, position: DataGridRowDropPosition): boolean {
    if (!rowReorder.value) {
      return false;
    }
    const activeKey = rowIdKey(rowId);
    const targetKey = rowIdKey(targetId);
    if (activeKey === targetKey || isRowLocked(activeKey) || isRowLocked(targetKey)) {
      return false;
    }
    const activeNode = findRowNode(rowNodes.value, activeKey);
    const targetNode = findRowNode(rowNodes.value, targetKey);
    if (!activeNode || !targetNode) {
      return false;
    }
    if (!options.canReorderRow) {
      return true;
    }
    return options.canReorderRow({
      row: activeNode.row,
      rowId: activeKey,
      targetRow: targetNode.row,
      targetId: targetKey,
      position,
    });
  }

  function moveRow(rowId: DataGridRowId, targetId: DataGridRowId, position: DataGridRowDropPosition): boolean {
    if (!canDropRow(rowId, targetId, position)) {
      return false;
    }
    const activeKey = rowIdKey(rowId);
    const targetKey = rowIdKey(targetId);
    const currentOrder = rowIds.value;
    const nextOrder = reorderRowsWithLocks(currentOrder, activeKey, targetKey, position, lockedRowKeys.value);
    if (sameOrder(currentOrder, nextOrder)) {
      return false;
    }
    options.onRowReorder?.({ rowId: activeKey, targetId: targetKey, position, order: nextOrder });
    return true;
  }

  function cellEventAt(rowIndex: number, colIndex: number): DataGridCellEvent<T> | null {
    const row = sortedRows.value[rowIndex];
    const column = columns.value[colIndex];
    const rowId = rowIds.value[rowIndex];
    if (row === undefined || column === undefined || rowId === undefined) {
      return null;
    }
    return { rowIndex, colIndex, rowId, row, column, value: columnValue<T>(row, column) };
  }

  function isActiveCell(rowIndex: number, colIndex: number): boolean {
    return focus.value.rowIndex === rowIndex && focus.value.colIndex === colIndex;
  }

  function setFocus(next: DataGridFocus): void {
    const clamped = clampFocus(next, { rowCount: rowCount.value, columnCount: columnCount.value });
    if (clamped.rowIndex === focus.value.rowIndex && clamped.colIndex === focus.value.colIndex) {
      return;
    }
    focus.value = clamped;
    options.onFocusChange?.(clamped);
  }

  function focusCell(rowIndex: number, colIndex: number): void {
    setFocus({ rowIndex, colIndex });
  }

  function applySelection(nextInput: DataGridSelection): void {
    const next = normalizeSelectionForMode(nextInput, selectionMode.value, selectionBounds());
    if (sameSelection(selection.value, next)) {
      return;
    }
    const controlled = controlledSelection();
    if (controlled === undefined) {
      internalSelection.value = next;
    }
    options.onSelectionChange?.(next);
  }

  function setSelection(next: DataGridSelection): void {
    applySelection(next);
  }

  function clearSelection(): void {
    applySelection(emptySelection());
  }

  function selectAll(): void {
    if (selectionMode.value === "range") {
      if (rowCount.value <= 0 || columnCount.value <= 0) {
        applySelection(emptySelection());
        return;
      }
      applySelection({
        anchor: { rowIndex: 0, colIndex: 0 },
        focus: { rowIndex: rowCount.value - 1, colIndex: columnCount.value - 1 },
        rows: [],
      });
      return;
    }
    if (selectionMode.value === "row") {
      applySelection(selectAllRows(rowIds.value));
      return;
    }
    if (selectionMode.value === "cell") {
      applySelection(selectCellState(selection.value, focus.value));
    }
  }

  function isCellSelected(rowIndex: number, colIndex: number, rowId?: DataGridRowId): boolean {
    return isCellSelectedState(
      selection.value,
      selectionMode.value,
      rowIndex,
      colIndex,
      rowId ?? rowIds.value[rowIndex],
    );
  }

  function isRowSelected(rowId: DataGridRowId): boolean {
    return isRowSelectedState(selection.value, rowId);
  }

  function selectCell(position: DataGridCellPosition): void {
    if (selectionMode.value !== "cell" && selectionMode.value !== "range") {
      return;
    }
    applySelection(selectCellState(selection.value, position));
  }

  function extendSelection(position: DataGridCellPosition): void {
    if (selectionMode.value === "range") {
      applySelection(extendSelectionState(selection.value, position));
      return;
    }
    selectCell(position);
  }

  function selectRow(rowId: DataGridRowId, rowOptions: SelectRowOptions = {}): void {
    if (selectionMode.value !== "row") {
      return;
    }
    applySelection(selectRowState(selection.value, rowId, { ...rowOptions, rowIds: rowIds.value }));
  }

  function toggleRow(rowId: DataGridRowId): void {
    if (selectionMode.value !== "row") {
      return;
    }
    applySelection(toggleRowState(selection.value, rowId));
  }

  function copySelection(): DataGridClipboardEvent | null {
    if (selectionMode.value === "none") {
      return null;
    }
    const event = clipboardEventWithContext(selection.value, sortedRows.value, columns.value, {
      mode: selectionMode.value,
      rowIds: rowIds.value,
    });
    if (event) {
      options.onCopy?.(event);
    }
    return event;
  }

  function pasteText(text: string): DataGridClipboardEvent | null {
    if (selectionMode.value === "none" || text.length === 0) {
      return null;
    }
    const cells = parseTSV(text);
    const event: DataGridClipboardEvent = { text, cells };
    options.onPaste?.(event);
    return event;
  }

  function setSort(next: DataGridSortInput): void {
    const normalized = normalizeSort(next);
    if (sameSort(sort.value, normalized)) {
      return;
    }
    const controlled = options.sort ? toValue(options.sort) : undefined;
    if (controlled === undefined) {
      internalSort.value = normalized;
    }
    options.onSortChange?.(normalized);
  }

  function toggleSort(columnId: string, toggleOptions: ToggleSortOptions = {}): void {
    const multi = toggleOptions.multi ?? (options.multiSort ? toValue(options.multiSort) : false);
    setSort(toggleSortState(sort.value, columnId, { ...toggleOptions, multi }));
  }

  function setDensity(next: DataGridDensity): void {
    if (density.value === next) {
      return;
    }
    const controlled = options.density ? toValue(options.density) : undefined;
    if (controlled === undefined) {
      internalDensity.value = next;
    }
    options.onDensityChange?.(next);
  }

  function handleSelectionNavigation(event: GridKeyEvent, previous: DataGridFocus, target: DataGridFocus): void {
    if (selectionMode.value === "none" || !NAVIGATION_KEYS.has(event.key)) {
      return;
    }
    const mode = selectionMode.value;
    const next = moveSelection(selection.value, mode, target, {
      extend: event.shiftKey === true,
      origin: previous,
      rowIds: rowIds.value,
    });
    applySelection(next);
  }

  function handleSelectionShortcut(event: GridKeyEvent): GridKeyResult | null {
    if (selectionMode.value === "none" || (!event.ctrlKey && !event.metaKey) || event.altKey) {
      return null;
    }
    const key = event.key.toLowerCase();
    if (key === "a" && (selectionMode.value === "range" || selectionMode.value === "row")) {
      selectAll();
      return { action: "select-all", focus: focus.value, preventDefault: true };
    }
    if (key === "c") {
      const payload = copySelection();
      if (payload) {
        return { action: "copy", focus: focus.value, preventDefault: true };
      }
    }
    return null;
  }

  function handleKeydown(event: GridKeyEvent, at?: DataGridFocus): GridKeyResult | null {
    const previous = at ?? focus.value;
    const shortcut = handleSelectionShortcut(event);
    if (shortcut) {
      return shortcut;
    }
    const result = handleGridKeydown(event, previous, gridBounds.value);
    if (!result) {
      return null;
    }
    if (result.action === "focus") {
      setFocus(result.focus);
      handleSelectionNavigation(event, previous, result.focus);
      return result;
    }
    if (result.action === "tab" && result.leavesGrid !== true) {
      setFocus(result.focus);
      return result;
    }
    if (result.action === "activate") {
      setFocus(result.focus);
      const cell = cellEventAt(result.focus.rowIndex, result.focus.colIndex);
      if (cell) {
        options.onCellActivate?.(cell);
        if (!editing.value && isColumnEditable(cell.column, cell.row)) {
          startEdit({ rowIndex: cell.rowIndex, colIndex: cell.colIndex });
        }
      }
      return result;
    }
    if (result.action === "cancel") {
      if (editing.value) {
        cancelEdit();
        return result;
      }
      const cell = cellEventAt(result.focus.rowIndex, result.focus.colIndex);
      if (cell) {
        options.onCellCancel?.(cell);
      }
    }
    return result;
  }

  watch(
    editing,
    (next, previous) => {
      if (sameEditingCell(next, previous)) {
        return;
      }
      editError.value = null;
      editDraft.value = next ? (resolveEditing(next)?.previousValue ?? undefined) : undefined;
    },
    { flush: "sync", immediate: true },
  );

  watch(
    [rowIds, columns, selectionMode],
    () => {
      const controlled = controlledEditing();
      const raw = controlled === undefined ? internalEditing.value : controlled;
      if (!raw || resolveEditing(raw)) {
        return;
      }
      if (controlled === undefined) {
        internalEditing.value = null;
      }
      editDraft.value = undefined;
      editError.value = null;
      options.onEditingChange?.(null);
    },
    { flush: "sync" },
  );

  watch([rowCount, columnCount], () => {
    const clamped = clampFocus(focus.value, { rowCount: rowCount.value, columnCount: columnCount.value });
    if (clamped.rowIndex !== focus.value.rowIndex || clamped.colIndex !== focus.value.colIndex) {
      focus.value = clamped;
    }
  });

  watch([rowCount, columnCount, rowIds, selectionMode], () => {
    if (controlledSelection() !== undefined) {
      return;
    }
    const normalized = normalizeSelectionForMode(internalSelection.value, selectionMode.value, selectionBounds());
    if (!sameSelection(internalSelection.value, normalized)) {
      internalSelection.value = normalized;
    }
  });

  return {
    rows,
    columns,
    visibleColumns: columns,
    orderedColumns: allColumns,
    allColumns,
    hiddenColumns,
    sortedRows,
    visibleRows,
    rowNodes,
    hasRowHierarchy,
    rowIds,
    rowCount,
    totalRows,
    manualSorting,
    virtual,
    rowHeight,
    overscan,
    expanded,
    rowReorder,
    lockedRowIds,
    isRowExpanded,
    toggleRowExpanded,
    setRowExpanded,
    rowHasChildren,
    isRowLocked,
    canDropRow,
    moveRow,
    reorderRows: moveRow,
    columnCount,
    gridTemplate,
    gridStyle,
    columnLayout,
    columnWidths,
    pinnedOffsets,
    sort,
    density,
    focus,
    activeCell,
    selectionMode,
    selection,
    selectionRange,
    gridBounds,
    editing,
    editDraft,
    editError,
    isEditing,
    isCellEditable,
    startEdit,
    setEditDraft,
    commitEdit,
    cancelEdit,
    clearEditError,
    isActiveCell,
    isCellSelected,
    isRowSelected,
    setSelection,
    clearSelection,
    selectAll,
    selectCell,
    extendSelection,
    selectRow,
    toggleRow,
    copySelection,
    pasteText,
    setFocus,
    focusCell,
    setSort,
    toggleSort,
    setDensity,
    setColumnWidth,
    resetColumnWidth,
    setColumnPinned,
    setColumnHidden,
    toggleColumnVisibility,
    moveColumn,
    reorderColumns: moveColumn,
    resetColumnLayout,
    cellEventAt,
    handleKeydown,
  };
}
