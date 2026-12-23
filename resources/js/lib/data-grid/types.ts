export type DataGridAlign = "left" | "right" | "center";

export type DataGridDensity = "compact" | "normal";

export type DataGridSortDirection = "asc" | "desc";

export interface DataGridSortItem {
  columnId: string;
  direction: DataGridSortDirection;
}

export type DataGridSort = DataGridSortItem[];

export type DataGridRowId = string | number;

export type DataGridGetRowId<T> = (row: T, index: number) => DataGridRowId;

export interface DataGridColumn<T = unknown> {
  id: string;
  header: string;
  getValue?: (row: T) => unknown;
  accessor?: (row: T) => unknown;
  align?: DataGridAlign;
  width?: number | string;
  minWidth?: number | string;
  sortable?: boolean;
  meta?: Record<string, unknown>;
}

export interface DataGridFocus {
  rowIndex: number;
  colIndex: number;
}

export interface DataGridActiveCell<T = unknown> {
  rowIndex: number;
  colIndex: number;
  rowId: string;
  row: T;
  column: DataGridColumn<T>;
}

export interface DataGridCellEvent<T = unknown> extends DataGridActiveCell<T> {
  value: unknown;
}

export interface DataGridRowClassMap {
  [className: string]: boolean;
}

export type DataGridRowClass = string | DataGridRowClassMap | ReadonlyArray<string | DataGridRowClassMap>;
