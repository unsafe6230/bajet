import type {
  DataGridColumn,
  DataGridGetRowId,
  DataGridRowId,
  DataGridSort,
  DataGridSortDirection,
  DataGridSortItem,
} from "./types";

export type DataGridSortInput = DataGridSortItem | readonly DataGridSortItem[] | null | undefined;

export interface ToggleSortOptions {
  multi?: boolean;
  allowClear?: boolean;
  initialDirection?: DataGridSortDirection;
}

export function rowIdKey(id: DataGridRowId): string {
  return String(id);
}

export function resolveRowId<T>(row: T, index: number, getRowId?: DataGridGetRowId<T>): DataGridRowId {
  if (getRowId) {
    return getRowId(row, index);
  }
  if (row !== null && typeof row === "object") {
    const candidate = (row as { id?: unknown }).id;
    if (typeof candidate === "string" || typeof candidate === "number") {
      return candidate;
    }
  }
  return index;
}

export function buildRowIds<T>(rows: readonly T[], getRowId?: DataGridGetRowId<T>): string[] {
  return rows.map((row, index) => rowIdKey(resolveRowId(row, index, getRowId)));
}

export function columnValue<T>(row: T, column: DataGridColumn<T>): unknown {
  if (column.getValue) {
    return column.getValue(row);
  }
  if (column.accessor) {
    return column.accessor(row);
  }
  if (row !== null && typeof row === "object") {
    return (row as Record<string, unknown>)[column.id];
  }
  return undefined;
}

export function normalizeSort(sort: DataGridSortInput): DataGridSort {
  if (!sort) {
    return [];
  }
  if (Array.isArray(sort)) {
    return sort.map((item) => ({ ...item }));
  }
  return [{ ...(sort as DataGridSortItem) }];
}

function compareNonNull(a: unknown, b: unknown): number {
  if (typeof a === "number" && typeof b === "number") {
    if (Number.isNaN(a)) {
      return Number.isNaN(b) ? 0 : 1;
    }
    if (Number.isNaN(b)) {
      return -1;
    }
    if (a < b) {
      return -1;
    }
    return a > b ? 1 : 0;
  }
  if (a instanceof Date && b instanceof Date) {
    return compareNonNull(a.getTime(), b.getTime());
  }
  if (typeof a === "boolean" && typeof b === "boolean") {
    return Number(a) - Number(b);
  }
  const left = String(a);
  const right = String(b);
  if (left < right) {
    return -1;
  }
  return left > right ? 1 : 0;
}

export function compareValues(a: unknown, b: unknown, direction: DataGridSortDirection = "asc"): number {
  const leftEmpty = a === null || a === undefined;
  const rightEmpty = b === null || b === undefined;
  if (leftEmpty || rightEmpty) {
    if (leftEmpty && rightEmpty) {
      return 0;
    }
    return leftEmpty ? 1 : -1;
  }
  const order = compareNonNull(a, b);
  return direction === "desc" ? -order : order;
}

export function sortRows<T>(rows: readonly T[], columns: readonly DataGridColumn<T>[], sort?: DataGridSortInput): T[] {
  const columnMap = new Map(columns.map((column) => [column.id, column]));
  const activeSort = normalizeSort(sort).filter((item) => columnMap.has(item.columnId));
  if (activeSort.length === 0) {
    return [...rows];
  }
  const decorated = rows.map((row, index) => ({ row, index }));
  decorated.sort((left, right) => {
    for (const item of activeSort) {
      const column = columnMap.get(item.columnId);
      if (!column) {
        continue;
      }
      const order = compareValues(columnValue(left.row, column), columnValue(right.row, column), item.direction);
      if (order !== 0) {
        return order;
      }
    }
    return left.index - right.index;
  });
  return decorated.map((entry) => entry.row);
}

function oppositeDirection(direction: DataGridSortDirection): DataGridSortDirection {
  return direction === "asc" ? "desc" : "asc";
}

function toggledDirection(
  existing: DataGridSortDirection | undefined,
  initial: DataGridSortDirection,
): DataGridSortDirection {
  if (existing === undefined) {
    return initial;
  }
  return existing === initial ? oppositeDirection(initial) : initial;
}

export function toggleSort(sort: DataGridSortInput, columnId: string, options: ToggleSortOptions = {}): DataGridSort {
  const current = normalizeSort(sort);
  const { multi = false, allowClear = true, initialDirection = "asc" } = options;
  const existing = current.find((item) => item.columnId === columnId);
  const nextDirection = toggledDirection(existing?.direction, initialDirection);
  const shouldClear = existing !== undefined && existing.direction !== initialDirection && allowClear;
  if (shouldClear) {
    return current.filter((item) => item.columnId !== columnId);
  }
  const nextItem: DataGridSortItem = { columnId, direction: nextDirection };
  if (!multi) {
    return [nextItem];
  }
  if (!existing) {
    return [...current, nextItem];
  }
  return current.map((item) => (item.columnId === columnId ? nextItem : item));
}

export function sortDirectionFor(sort: DataGridSortInput, columnId: string): DataGridSortDirection | null {
  const item = normalizeSort(sort).find((entry) => entry.columnId === columnId);
  return item?.direction ?? null;
}
