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

export type DataGridPinnedSide = "left" | "right";

export type DataGridColumnWidth = number | string;

export interface DataGridColumn<T = unknown> {
  id: string;
  header: string;
  getValue?: (row: T) => unknown;
  accessor?: (row: T) => unknown;
  align?: DataGridAlign;
  width?: DataGridColumnWidth;
  minWidth?: DataGridColumnWidth;
  maxWidth?: DataGridColumnWidth;
  pinned?: DataGridPinnedSide;
  hideable?: boolean;
  resizable?: boolean;
  sortable?: boolean;
  meta?: Record<string, unknown>;
}

export interface DataGridColumnGroup {
  id: string;
  header: string;
  columns: string[];
  align?: DataGridAlign;
  meta?: Record<string, unknown>;
}

export interface DataGridColumnLayout {
  widths: Record<string, DataGridColumnWidth>;
  pinned: Record<string, DataGridPinnedSide | null>;
  order: string[];
  hidden: string[];
}

export interface DataGridResizeEvent {
  columnId: string;
  width: number;
  previousWidth?: DataGridColumnWidth;
}

export interface DataGridReorderPosition {
  position: "before" | "after";
}

export interface DataGridReorderEvent extends DataGridReorderPosition {
  columnId: string;
  targetId: string;
  order: string[];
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

export interface DataGridCellPosition {
  rowIndex: number;
  colIndex: number;
}

export type DataGridSelectionMode = "none" | "cell" | "range" | "row";

export interface DataGridSelection {
  anchor: DataGridCellPosition | null;
  focus: DataGridCellPosition | null;
  rows: DataGridRowId[];
  rowAnchor?: DataGridRowId | null;
}

export interface DataGridCellRange {
  startRow: number;
  endRow: number;
  startCol: number;
  endCol: number;
}

export interface DataGridClipboardEvent {
  text: string;
  cells: string[][];
}
