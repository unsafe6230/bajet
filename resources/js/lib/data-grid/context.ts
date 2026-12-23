import { inject, type ComputedRef, type InjectionKey, type Ref } from "vue";

import type { ResolvedHeaderGroup } from "./headerGroups";
import type { DataGridRowDropTarget } from "./types";
import type { UseDataGridReturn } from "./useDataGrid";

export interface DataGridDropTarget {
  columnId: string;
  position: "before" | "after";
}

export interface DataGridContext<T = unknown> extends UseDataGridReturn<T> {
  loading: ComputedRef<boolean>;
  stickyHeader: ComputedRef<boolean>;
  stickyFooter: ComputedRef<boolean>;
  headerGroups: ComputedRef<readonly ResolvedHeaderGroup[]>;
  headerRowCount: ComputedRef<number>;
  draggingColumnId: Ref<string | null>;
  dropTarget: Ref<DataGridDropTarget | null>;
  draggingRowId: Ref<string | null>;
  rowDropTarget: Ref<DataGridRowDropTarget | null>;
  columnResizeLabel: ComputedRef<string | undefined>;
  onCellKeydown: (event: KeyboardEvent, rowIndex: number, colIndex: number) => void;
  openContextMenu: (event: MouseEvent, rowIndex: number, colIndex: number) => boolean;
  focusCellElement: (rowIndex: number, colIndex: number) => void;
  autoFitColumn: (columnId: string) => void;
  setDraggingColumn: (columnId: string | null) => void;
  setDropTarget: (target: DataGridDropTarget | null) => void;
  setDraggingRow: (rowId: string | null) => void;
  setRowDropTarget: (target: DataGridRowDropTarget | null) => void;
}

export const DATA_GRID_CONTEXT: InjectionKey<DataGridContext<unknown>> = Symbol("data-grid");

export function useDataGridContext<T = unknown>(): DataGridContext<T> {
  const context = inject(DATA_GRID_CONTEXT);
  if (!context) {
    throw new Error("DataGrid context is missing");
  }
  return context as DataGridContext<T>;
}
