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

export type DataGridExpandedState = Record<string, boolean>;

export type DataGridRowDropPosition = "before" | "after";

export interface DataGridRowNode<T = unknown> {
  row: T;
  rowId: string;
  rowIndex: number;
  depth: number;
  parentId: string | null;
  hasChildren: boolean;
  expanded: boolean;
}

export interface DataGridRowDropTarget {
  rowId: string;
  position: DataGridRowDropPosition;
}

export interface DataGridRowReorderEvent<T = unknown> {
  rowId: string;
  targetId: string;
  position: DataGridRowDropPosition;
  /** Visible row ids (expanded children included) after the move. */
  order: string[];
  row?: T;
  targetRow?: T;
}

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
  editable?: boolean | ((row: T) => boolean);
  validate?: (value: unknown, row: T, column: DataGridColumn<T>) => string | null | undefined;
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

export interface DataGridEditingCell {
  rowId: DataGridRowId;
  columnId: string;
}

export interface DataGridEditContext<T = unknown> {
  row: T;
  rowId: DataGridRowId;
  rowIndex: number;
  column: DataGridColumn<T>;
  columnIndex: number;
  previousValue: unknown;
}

export interface DataGridEditCommitEvent<T = unknown> extends DataGridEditContext<T> {
  value: unknown;
  draft: unknown;
}

export interface DataGridEditCancelEvent<T = unknown> extends DataGridEditContext<T> {
  draft: unknown;
}

export interface DataGridEditErrorEvent<T = unknown> extends DataGridEditContext<T> {
  value: unknown;
  draft: unknown;
  error: string;
}

export interface DataGridContextMenuEvent<T = unknown> extends DataGridCellEvent<T> {
  columnIndex: number;
  x: number;
  y: number;
}

export interface DataGridRowClickEvent<T = unknown> {
  event: MouseEvent;
  row: T;
  rowId: string;
  rowIndex: number;
}

export interface DataGridCellSlotProps<T = unknown> {
  row: T;
  rowId: DataGridRowId;
  rowIndex: number;
  column: DataGridColumn<T>;
  columnIndex: number;
  value: unknown;
  editing: boolean;
  isEditable: boolean;
  draft: unknown;
  error: string | null;
  depth?: number;
  hasChildren?: boolean;
  expanded?: boolean;
  toggleExpanded?: () => void;
  startEdit: (initialValue?: unknown) => boolean;
  setEditDraft: (value: unknown) => void;
  commitEdit: (value?: unknown) => boolean;
  cancelEdit: () => boolean;
}

export interface DataGridContextMenuSlotProps<T = unknown> extends DataGridContextMenuEvent<T> {
  close: () => void;
  startEdit: (initialValue?: unknown) => boolean;
  isEditing: boolean;
  selection: DataGridSelection;
}
