import { computed, ref, toValue, watch, type ComputedRef, type MaybeRefOrGetter, type Ref } from "vue";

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
  buildRowIds,
  columnValue,
  normalizeSort,
  sortRows,
  toggleSort as toggleSortState,
  type DataGridSortInput,
  type ToggleSortOptions,
} from "./rowModel";
import type {
  DataGridActiveCell,
  DataGridCellEvent,
  DataGridColumn,
  DataGridColumnLayout,
  DataGridColumnWidth,
  DataGridDensity,
  DataGridFocus,
  DataGridGetRowId,
  DataGridPinnedSide,
  DataGridReorderEvent,
  DataGridResizeEvent,
  DataGridSort,
} from "./types";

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
  isCellDisabled?: (rowIndex: number, colIndex: number) => boolean;
  onSortChange?: (sort: DataGridSort) => void;
  onDensityChange?: (density: DataGridDensity) => void;
  onColumnLayoutChange?: (layout: DataGridColumnLayout) => void;
  onColumnResize?: (event: DataGridResizeEvent) => void;
  onColumnReorder?: (event: DataGridReorderEvent) => void;
  onCellActivate?: (cell: DataGridCellEvent<T>) => void;
  onCellCancel?: (cell: DataGridCellEvent<T>) => void;
  onFocusChange?: (focus: DataGridFocus) => void;
}

export interface UseDataGridReturn<T> {
  rows: ComputedRef<readonly T[]>;
  columns: ComputedRef<readonly ResolvedDataGridColumn<T>[]>;
  visibleColumns: ComputedRef<readonly ResolvedDataGridColumn<T>[]>;
  orderedColumns: ComputedRef<readonly ResolvedDataGridColumn<T>[]>;
  allColumns: ComputedRef<readonly ResolvedDataGridColumn<T>[]>;
  hiddenColumns: ComputedRef<readonly ResolvedDataGridColumn<T>[]>;
  sortedRows: ComputedRef<readonly T[]>;
  rowIds: ComputedRef<readonly string[]>;
  rowCount: ComputedRef<number>;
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
  gridBounds: ComputedRef<GridNavigationOptions>;
  isActiveCell: (rowIndex: number, colIndex: number) => boolean;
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

  const sortedRows = computed(() => sortRows(rows.value, sourceColumns.value, sort.value));
  const rowIds = computed(() => buildRowIds(sortedRows.value, options.getRowId));
  const rowCount = computed(() => sortedRows.value.length);
  const columnCount = computed(() => columns.value.length);
  const gridTemplate = computed(() => buildGridTemplate(columns.value));
  const gridStyle = computed(() => ({ [DATA_GRID_COLUMNS_VAR]: gridTemplate.value }));

  const gridBounds = computed<GridNavigationOptions>(() => ({
    rowCount: rowCount.value,
    columnCount: columnCount.value,
    pageSize: options.pageSize ? toValue(options.pageSize) : undefined,
    isCellDisabled: options.isCellDisabled,
  }));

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

  function cellEventAt(rowIndex: number, colIndex: number): DataGridCellEvent<T> | null {
    const row = sortedRows.value[rowIndex];
    const column = columns.value[colIndex];
    const rowId = rowIds.value[rowIndex];
    if (row === undefined || column === undefined || rowId === undefined) {
      return null;
    }
    return { rowIndex, colIndex, rowId, row, column, value: columnValue(row, column) };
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

  function handleKeydown(event: GridKeyEvent, at?: DataGridFocus): GridKeyResult | null {
    const result = handleGridKeydown(event, at ?? focus.value, gridBounds.value);
    if (!result) {
      return null;
    }
    if (result.action === "focus" || (result.action === "tab" && result.leavesGrid !== true)) {
      setFocus(result.focus);
      return result;
    }
    if (result.action === "activate") {
      setFocus(result.focus);
      const cell = cellEventAt(result.focus.rowIndex, result.focus.colIndex);
      if (cell) {
        options.onCellActivate?.(cell);
      }
      return result;
    }
    if (result.action === "cancel") {
      const cell = cellEventAt(result.focus.rowIndex, result.focus.colIndex);
      if (cell) {
        options.onCellCancel?.(cell);
      }
    }
    return result;
  }

  watch([rowCount, columnCount], () => {
    const clamped = clampFocus(focus.value, { rowCount: rowCount.value, columnCount: columnCount.value });
    if (clamped.rowIndex !== focus.value.rowIndex || clamped.colIndex !== focus.value.colIndex) {
      focus.value = clamped;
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
    rowIds,
    rowCount,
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
    gridBounds,
    isActiveCell,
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
