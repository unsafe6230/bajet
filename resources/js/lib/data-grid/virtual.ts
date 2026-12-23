import { computed, toValue, type ComputedRef, type MaybeRefOrGetter } from "vue";

export const DEFAULT_ROW_HEIGHT = 40;
export const DEFAULT_OVERSCAN = 5;

export interface VirtualWindowInput {
  scrollTop: number;
  viewportHeight: number;
  rowHeight: number;
  rowCount: number;
  overscan?: number;
}

export interface VirtualWindow {
  startIndex: number;
  endIndex: number;
  topOffset: number;
  bottomOffset: number;
  /** Number of rows in the rendered window (`endIndex - startIndex`). */
  visibleCount: number;
}

export function normalizeRowHeight(value: number | undefined): number {
  if (typeof value !== "number" || !Number.isFinite(value) || value <= 0) {
    return DEFAULT_ROW_HEIGHT;
  }
  return value;
}

export function normalizeOverscan(value: number | undefined, rowCount?: number): number {
  const raw = typeof value === "number" && Number.isFinite(value) ? Math.floor(value) : DEFAULT_OVERSCAN;
  const safe = Math.max(0, raw);
  if (rowCount === undefined) {
    return safe;
  }
  const total = Number.isFinite(rowCount) ? Math.max(0, Math.floor(rowCount)) : 0;
  return Math.min(safe, total);
}

function nonNegative(value: number): number {
  return Number.isFinite(value) ? Math.max(0, value) : 0;
}

function countOf(value: number): number {
  return Number.isFinite(value) ? Math.max(0, Math.floor(value)) : 0;
}

export function computeVirtualWindow(input: VirtualWindowInput): VirtualWindow {
  const rowCount = countOf(input.rowCount);
  const rowHeight = normalizeRowHeight(input.rowHeight);

  if (rowCount === 0) {
    return { startIndex: 0, endIndex: 0, topOffset: 0, bottomOffset: 0, visibleCount: 0 };
  }

  const totalHeight = rowCount * rowHeight;
  const viewportHeight = nonNegative(input.viewportHeight);

  if (viewportHeight === 0) {
    return { startIndex: 0, endIndex: 0, topOffset: 0, bottomOffset: totalHeight, visibleCount: 0 };
  }

  const scrollTop = nonNegative(input.scrollTop);
  const overscan = normalizeOverscan(input.overscan, rowCount);
  const firstVisible = Math.min(rowCount - 1, Math.floor(scrollTop / rowHeight));
  const viewportRows = Math.max(1, Math.ceil(viewportHeight / rowHeight));
  const startIndex = Math.max(0, firstVisible - overscan);
  const endIndex = Math.min(rowCount, firstVisible + viewportRows + overscan);
  const topOffset = startIndex * rowHeight;
  const bottomOffset = Math.max(0, totalHeight - endIndex * rowHeight);

  return { startIndex, endIndex, topOffset, bottomOffset, visibleCount: Math.max(0, endIndex - startIndex) };
}

export function rowIndexToOffset(rowIndex: number, rowHeight: number = DEFAULT_ROW_HEIGHT, rowCount?: number): number {
  const height = normalizeRowHeight(rowHeight);
  const raw = Number.isFinite(rowIndex) ? Math.floor(rowIndex) : 0;
  const maxIndex =
    rowCount !== undefined && Number.isFinite(rowCount)
      ? Math.max(0, Math.floor(rowCount) - 1)
      : Number.POSITIVE_INFINITY;
  const index = Math.min(Math.max(0, raw), maxIndex);
  return index * height;
}

export interface UseDataGridVirtualOptions {
  scrollTop: MaybeRefOrGetter<number>;
  viewportHeight: MaybeRefOrGetter<number>;
  rowCount: MaybeRefOrGetter<number>;
  rowHeight?: MaybeRefOrGetter<number | undefined>;
  overscan?: MaybeRefOrGetter<number | undefined>;
}

export interface UseDataGridVirtualReturn {
  virtualWindow: ComputedRef<VirtualWindow>;
  totalHeight: ComputedRef<number>;
}

export function useDataGridVirtual(options: UseDataGridVirtualOptions): UseDataGridVirtualReturn {
  const rowHeight = computed(() =>
    normalizeRowHeight(options.rowHeight === undefined ? undefined : toValue(options.rowHeight)),
  );
  const totalHeight = computed(() => countOf(toValue(options.rowCount)) * rowHeight.value);
  const virtualWindow = computed(() =>
    computeVirtualWindow({
      scrollTop: toValue(options.scrollTop),
      viewportHeight: toValue(options.viewportHeight),
      rowHeight: rowHeight.value,
      rowCount: toValue(options.rowCount),
      overscan: options.overscan === undefined ? undefined : toValue(options.overscan),
    }),
  );
  return { virtualWindow, totalHeight };
}
