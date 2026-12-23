import { computed, ref, toValue, watch, type ComputedRef, type MaybeRefOrGetter, type Ref } from "vue";

import type { GridKeyEvent, GridKeyResult, GridNavigationOptions } from "./keyboard";
import { clampFocus, handleGridKeydown } from "./keyboard";
import { DATA_GRID_COLUMNS_VAR, buildGridTemplate } from "./layout";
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
  DataGridDensity,
  DataGridFocus,
  DataGridGetRowId,
  DataGridSort,
} from "./types";

export interface UseDataGridOptions<T> {
  rows: MaybeRefOrGetter<readonly T[]>;
  columns: MaybeRefOrGetter<readonly DataGridColumn<T>[]>;
  getRowId?: DataGridGetRowId<T>;
  sort?: MaybeRefOrGetter<DataGridSort | undefined>;
  density?: MaybeRefOrGetter<DataGridDensity | undefined>;
  defaultSort?: DataGridSortInput;
  defaultDensity?: DataGridDensity;
  pageSize?: MaybeRefOrGetter<number | undefined>;
  multiSort?: MaybeRefOrGetter<boolean>;
  isCellDisabled?: (rowIndex: number, colIndex: number) => boolean;
  onSortChange?: (sort: DataGridSort) => void;
  onDensityChange?: (density: DataGridDensity) => void;
  onCellActivate?: (cell: DataGridCellEvent<T>) => void;
  onCellCancel?: (cell: DataGridCellEvent<T>) => void;
  onFocusChange?: (focus: DataGridFocus) => void;
}

export interface UseDataGridReturn<T> {
  rows: ComputedRef<readonly T[]>;
  columns: ComputedRef<readonly DataGridColumn<T>[]>;
  sortedRows: ComputedRef<readonly T[]>;
  rowIds: ComputedRef<readonly string[]>;
  rowCount: ComputedRef<number>;
  columnCount: ComputedRef<number>;
  gridTemplate: ComputedRef<string>;
  gridStyle: ComputedRef<Record<string, string>>;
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

export function useDataGrid<T>(options: UseDataGridOptions<T>): UseDataGridReturn<T> {
  const internalSort = ref<DataGridSort>(normalizeSort(options.defaultSort));
  const internalDensity = ref<DataGridDensity>(options.defaultDensity ?? "normal");
  const focus = ref<DataGridFocus>({ rowIndex: 0, colIndex: 0 });

  const rows = computed(() => toValue(options.rows));
  const columns = computed(() => toValue(options.columns));

  const sort = computed<DataGridSort>(() => {
    const controlled = options.sort ? toValue(options.sort) : undefined;
    return controlled === undefined ? internalSort.value : normalizeSort(controlled);
  });

  const density = computed<DataGridDensity>(() => {
    const controlled = options.density ? toValue(options.density) : undefined;
    return controlled ?? internalDensity.value;
  });

  const sortedRows = computed(() => sortRows(rows.value, columns.value, sort.value));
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
    sortedRows,
    rowIds,
    rowCount,
    columnCount,
    gridTemplate,
    gridStyle,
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
    cellEventAt,
    handleKeydown,
  };
}
