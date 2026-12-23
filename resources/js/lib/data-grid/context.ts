import { inject, type ComputedRef, type InjectionKey } from "vue";

import type { UseDataGridReturn } from "./useDataGrid";

export interface DataGridContext<T = unknown> extends UseDataGridReturn<T> {
  loading: ComputedRef<boolean>;
  stickyHeader: ComputedRef<boolean>;
  onCellKeydown: (event: KeyboardEvent, rowIndex: number, colIndex: number) => void;
  focusCellElement: (rowIndex: number, colIndex: number) => void;
}

export const DATA_GRID_CONTEXT: InjectionKey<DataGridContext<unknown>> = Symbol("data-grid");

export function useDataGridContext<T = unknown>(): DataGridContext<T> {
  const context = inject(DATA_GRID_CONTEXT);
  if (!context) {
    throw new Error("DataGrid context is missing");
  }
  return context as DataGridContext<T>;
}
