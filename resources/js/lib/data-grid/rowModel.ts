import { reorderRelative, reorderWithAnchors } from "../reorder";
import type {
  DataGridColumn,
  DataGridExpandedState,
  DataGridGetRowId,
  DataGridRowId,
  DataGridRowNode,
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

export interface FlattenRowsOptions<T> {
  getRowId?: DataGridGetRowId<T>;
  getSubRows?: (row: T) => readonly T[] | undefined;
  expanded?: DataGridExpandedState;
}

export const DATA_GRID_MAX_ROW_DEPTH = 256;

interface RowEntry<T> {
  row: T;
  rowId: string;
}

export function flattenRows<T>(rows: readonly T[], options: FlattenRowsOptions<T> = {}): DataGridRowNode<T>[] {
  const { getRowId, getSubRows, expanded } = options;

  function entriesOf(siblings: readonly T[]): RowEntry<T>[] {
    return siblings.map((row, index) => ({ row, rowId: rowIdKey(resolveRowId(row, index, getRowId)) }));
  }

  function visit(
    entries: readonly RowEntry<T>[],
    parentId: string | null,
    depth: number,
    ancestors: ReadonlySet<string>,
  ) {
    for (const entry of entries) {
      if (ancestors.has(entry.rowId)) {
        continue;
      }
      const path = new Set(ancestors);
      path.add(entry.rowId);
      const children = entriesOf(getSubRows?.(entry.row) ?? []).filter((child) => !path.has(child.rowId));
      const hasChildren = children.length > 0;
      const isExpanded = hasChildren && expanded?.[entry.rowId] === true;
      nodes.push({
        row: entry.row,
        rowId: entry.rowId,
        rowIndex: nodes.length,
        depth,
        parentId,
        hasChildren,
        expanded: isExpanded,
      });
      if (isExpanded && depth + 1 < DATA_GRID_MAX_ROW_DEPTH) {
        visit(children, entry.rowId, depth + 1, path);
      }
    }
  }

  const nodes: DataGridRowNode<T>[] = [];
  visit(entriesOf(rows), null, 0, new Set());
  return nodes;
}

export function findRowNode<T>(
  nodes: readonly DataGridRowNode<T>[],
  rowId: DataGridRowId,
): DataGridRowNode<T> | undefined {
  const key = rowIdKey(rowId);
  return nodes.find((node) => node.rowId === key);
}

export function rowIdsFromNodes<T>(nodes: readonly DataGridRowNode<T>[]): string[] {
  return nodes.map((node) => node.rowId);
}

export function setExpandedState(
  state: DataGridExpandedState,
  rowId: DataGridRowId,
  expanded: boolean,
): DataGridExpandedState {
  return { ...state, [rowIdKey(rowId)]: expanded };
}

export function toggleExpandedState(state: DataGridExpandedState, rowId: DataGridRowId): DataGridExpandedState {
  const key = rowIdKey(rowId);
  return { ...state, [key]: !(state[key] === true) };
}

export function resolveExpandedState(
  controlled: DataGridExpandedState | undefined,
  fallback: DataGridExpandedState = {},
): DataGridExpandedState {
  return controlled === undefined ? fallback : controlled;
}

function lockedKeySet(lockedIds?: ReadonlySet<string> | readonly DataGridRowId[]): ReadonlySet<string> {
  if (!lockedIds) {
    return new Set();
  }
  if (lockedIds instanceof Set) {
    return new Set(Array.from(lockedIds, (id) => rowIdKey(id)));
  }
  return new Set((lockedIds as readonly DataGridRowId[]).map(rowIdKey));
}

export function reorderRowIds(
  ids: readonly string[],
  activeId: string,
  targetId: string,
  position: "before" | "after",
): string[] {
  return reorderRelative([...ids], activeId, targetId, position === "after");
}

type ReorderRowsWithLocksTail = [
  position: "before" | "after",
  lockedIds?: ReadonlySet<string> | readonly DataGridRowId[],
];

export function reorderRowsWithLocks(
  ids: readonly string[],
  activeId: string,
  targetId: string,
  ...tail: ReorderRowsWithLocksTail
): string[] {
  const [position, lockedIds] = tail;
  const locked = lockedKeySet(lockedIds);
  return reorderWithAnchors({ ids: [...ids], locked, sourceId: activeId, targetId, after: position === "after" });
}
