import type { DataGridColumn, DataGridColumnLayout, DataGridColumnWidth, DataGridPinnedSide } from "./types";

export const DATA_GRID_COLUMNS_VAR = "--data-grid-columns";
export const DATA_GRID_LAYOUT_VERSION = 1;
export const DATA_GRID_LAYOUT_STORAGE_PREFIX = `bajet:data-grid:v${DATA_GRID_LAYOUT_VERSION}`;

export interface DataGridTrackColumn {
  id?: string;
  width?: DataGridColumnWidth;
  minWidth?: DataGridColumnWidth;
  maxWidth?: DataGridColumnWidth;
}

export interface DataGridPinnedColumn {
  id: string;
  width?: DataGridColumnWidth;
  pinned?: DataGridPinnedSide | null;
}

export interface DataGridPinnedOffsets {
  left: Record<string, number>;
  right: Record<string, number>;
}

export interface ResolvedDataGridColumn<T = unknown> extends DataGridColumn<T> {
  hideable: boolean;
  resizable: boolean;
}

export interface ResolvedColumnLayout<T = unknown> {
  columns: ResolvedDataGridColumn<T>[];
  hiddenColumns: ResolvedDataGridColumn<T>[];
  allColumns: ResolvedDataGridColumn<T>[];
  offsets: DataGridPinnedOffsets;
  layout: DataGridColumnLayout;
}

export interface DataGridLayoutStorage {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
  removeItem?(key: string): void;
}

export function cssLength(value: DataGridColumnWidth): string {
  return typeof value === "number" ? `${value}px` : value;
}

export function numericLength(value: DataGridColumnWidth | undefined): number | undefined {
  if (typeof value === "number") {
    return Number.isFinite(value) ? value : undefined;
  }
  if (typeof value === "string") {
    const match = /^\s*(-?\d+(?:\.\d+)?)px\s*$/.exec(value);
    if (match?.[1] !== undefined) {
      return Number(match[1]);
    }
  }
  return undefined;
}

export function clampColumnWidth(
  width: number,
  minWidth?: DataGridColumnWidth,
  maxWidth?: DataGridColumnWidth,
): number {
  const min = numericLength(minWidth) ?? 0;
  const maxCandidate = numericLength(maxWidth);
  const max = maxCandidate !== undefined && maxCandidate >= min ? maxCandidate : Number.POSITIVE_INFINITY;
  const safe = Number.isFinite(width) ? width : min;
  return Math.min(Math.max(safe, min), max);
}

export function columnTrack(column: DataGridTrackColumn): string {
  const hasWidth = column.width !== undefined;
  const hasMin = column.minWidth !== undefined;
  const hasMax = column.maxWidth !== undefined;
  if (!hasWidth && !hasMin && !hasMax) {
    return "1fr";
  }
  const min = hasMin ? cssLength(column.minWidth as DataGridColumnWidth) : "0";
  if (hasMax) {
    const max = cssLength(column.maxWidth as DataGridColumnWidth);
    const upper = hasWidth ? `min(${cssLength(column.width as DataGridColumnWidth)}, ${max})` : max;
    return `minmax(${min}, ${upper})`;
  }
  if (!hasWidth) {
    return `minmax(${min}, 1fr)`;
  }
  return `minmax(${min}, ${cssLength(column.width as DataGridColumnWidth)})`;
}

export function buildGridTemplate(
  columns: readonly DataGridTrackColumn[],
  widths?: Record<string, DataGridColumnWidth>,
): string {
  return columns
    .map((column) => {
      const override = column.id === undefined ? undefined : widths?.[column.id];
      return columnTrack(override === undefined ? column : { ...column, width: override });
    })
    .join(" ");
}

export function gridTemplateStyle(
  columns: readonly DataGridTrackColumn[],
  widths?: Record<string, DataGridColumnWidth>,
): Record<string, string> {
  return { [DATA_GRID_COLUMNS_VAR]: buildGridTemplate(columns, widths) };
}

function pinnedWidth(column: DataGridPinnedColumn, widths?: Record<string, DataGridColumnWidth>): number {
  return numericLength(widths?.[column.id] ?? column.width) ?? 0;
}

export function computePinnedOffsets(
  columns: readonly DataGridPinnedColumn[],
  widths?: Record<string, DataGridColumnWidth>,
): DataGridPinnedOffsets {
  const left: Record<string, number> = {};
  const right: Record<string, number> = {};
  let leftTotal = 0;
  for (const column of columns) {
    if (column.pinned === "left") {
      left[column.id] = leftTotal;
      leftTotal += pinnedWidth(column, widths);
    }
  }
  let rightTotal = 0;
  for (let index = columns.length - 1; index >= 0; index -= 1) {
    const column = columns[index];
    if (column?.pinned === "right") {
      right[column.id] = rightTotal;
      rightTotal += pinnedWidth(column, widths);
    }
  }
  return { left, right };
}

export function reorderColumnIds(
  ids: readonly string[],
  activeId: string,
  targetId: string,
  position: "before" | "after",
): string[] {
  const next = [...ids];
  if (activeId === targetId) {
    return next;
  }
  const from = next.indexOf(activeId);
  if (from < 0 || next.indexOf(targetId) < 0) {
    return next;
  }
  next.splice(from, 1);
  const targetIndex = next.indexOf(targetId);
  next.splice(targetIndex + (position === "after" ? 1 : 0), 0, activeId);
  return next;
}

export function emptyColumnLayout(): DataGridColumnLayout {
  return { widths: {}, pinned: {}, order: [], hidden: [] };
}

function isValidWidth(value: unknown): value is DataGridColumnWidth {
  if (typeof value === "number") {
    return Number.isFinite(value) && value > 0;
  }
  return typeof value === "string" && value.trim().length > 0;
}

function uniqueStrings(value: unknown): string[] {
  if (!Array.isArray(value)) {
    return [];
  }
  const seen = new Set<string>();
  const result: string[] = [];
  for (const entry of value) {
    if (typeof entry === "string" && !seen.has(entry)) {
      seen.add(entry);
      result.push(entry);
    }
  }
  return result;
}

export function normalizeColumnLayout(input?: Partial<DataGridColumnLayout> | null): DataGridColumnLayout {
  const widths: Record<string, DataGridColumnWidth> = {};
  const pinned: Record<string, DataGridPinnedSide | null> = {};
  if (input?.widths && typeof input.widths === "object") {
    for (const [id, value] of Object.entries(input.widths)) {
      if (isValidWidth(value)) {
        widths[id] = value;
      }
    }
  }
  if (input?.pinned && typeof input.pinned === "object") {
    for (const [id, value] of Object.entries(input.pinned)) {
      if (value === "left" || value === "right" || value === null) {
        pinned[id] = value;
      }
    }
  }
  return { widths, pinned, order: uniqueStrings(input?.order), hidden: uniqueStrings(input?.hidden) };
}

export function mergeColumnLayout(
  base?: Partial<DataGridColumnLayout> | null,
  patch?: Partial<DataGridColumnLayout> | null,
): DataGridColumnLayout {
  const left = normalizeColumnLayout(base);
  const right = normalizeColumnLayout(patch);
  return {
    widths: { ...left.widths, ...right.widths },
    pinned: { ...left.pinned, ...right.pinned },
    order: patch?.order !== undefined ? right.order : left.order,
    hidden: patch?.hidden !== undefined ? right.hidden : left.hidden,
  };
}

export function orderColumns<T>(columns: readonly DataGridColumn<T>[], order: readonly string[]): DataGridColumn<T>[] {
  const byId = new Map(columns.map((column) => [column.id, column]));
  const seen = new Set<string>();
  const ordered: DataGridColumn<T>[] = [];
  for (const id of order) {
    const column = byId.get(id);
    if (column && !seen.has(id)) {
      ordered.push(column);
      seen.add(id);
    }
  }
  for (const column of columns) {
    if (!seen.has(column.id)) {
      ordered.push(column);
      seen.add(column.id);
    }
  }
  return ordered;
}

export function pruneColumnLayout<T>(
  layout: Partial<DataGridColumnLayout> | null | undefined,
  columns: readonly DataGridColumn<T>[],
): DataGridColumnLayout {
  const normalized = normalizeColumnLayout(layout);
  const ids = new Set(columns.map((column) => column.id));
  const hideable = new Map(columns.map((column) => [column.id, column.hideable !== false]));
  const widths: Record<string, DataGridColumnWidth> = {};
  for (const [id, width] of Object.entries(normalized.widths)) {
    if (ids.has(id)) {
      widths[id] = width;
    }
  }
  const pinned: Record<string, DataGridPinnedSide | null> = {};
  for (const [id, side] of Object.entries(normalized.pinned)) {
    if (ids.has(id)) {
      pinned[id] = side;
    }
  }
  const order = normalized.order.filter((id) => ids.has(id));
  const orderedIds = orderColumns(columns, order).map((column) => column.id);
  let hidden = normalized.hidden.filter((id) => ids.has(id) && hideable.get(id) === true);
  if (orderedIds.length > 0 && hidden.length >= orderedIds.length) {
    const first = orderedIds[0];
    hidden = hidden.filter((id) => id !== first);
  }
  return { widths, pinned, order, hidden };
}

function resolveColumn<T>(column: DataGridColumn<T>, layout: DataGridColumnLayout): ResolvedDataGridColumn<T> {
  const pinnedOverride = layout.pinned[column.id];
  const pinned = pinnedOverride === undefined ? column.pinned : (pinnedOverride ?? undefined);
  return {
    ...column,
    width: layout.widths[column.id] ?? column.width,
    pinned,
    hideable: column.hideable !== false,
    resizable: column.resizable !== false,
  };
}

export function resolveColumnLayout<T>(
  columns: readonly DataGridColumn<T>[],
  layout?: Partial<DataGridColumnLayout> | null,
): ResolvedColumnLayout<T> {
  const normalized = normalizeColumnLayout(layout);
  const ordered = orderColumns(columns, normalized.order);
  const hiddenIds = new Set(normalized.hidden);
  const allColumns = ordered.map((column) => resolveColumn(column, normalized));
  let visible = allColumns.filter((column) => column.hideable === false || !hiddenIds.has(column.id));
  if (visible.length === 0 && allColumns.length > 0 && allColumns[0] !== undefined) {
    visible = [allColumns[0]];
  }
  const visibleIds = new Set(visible.map((column) => column.id));
  const hiddenColumns = allColumns.filter((column) => !visibleIds.has(column.id));
  const effectiveLayout: DataGridColumnLayout = { ...normalized, hidden: hiddenColumns.map((column) => column.id) };
  const offsets = computePinnedOffsets(
    visible.map((column) => ({ id: column.id, width: column.width, pinned: column.pinned })),
  );
  return { columns: visible, hiddenColumns, allColumns, offsets, layout: effectiveLayout };
}

export function dataGridLayoutStorageKey(gridId: string): string {
  return `${DATA_GRID_LAYOUT_STORAGE_PREFIX}:${gridId}`;
}

function defaultStorage(): DataGridLayoutStorage | undefined {
  try {
    if (typeof globalThis === "undefined" || !("localStorage" in globalThis)) {
      return undefined;
    }
    const storage = globalThis.localStorage;
    return storage ?? undefined;
  } catch {
    return undefined;
  }
}

function resolveStorage(storage?: DataGridLayoutStorage | null): DataGridLayoutStorage | undefined {
  return storage === undefined ? defaultStorage() : (storage ?? undefined);
}

export function serializeColumnLayout(layout: Partial<DataGridColumnLayout>): string {
  return JSON.stringify(normalizeColumnLayout(layout));
}

export function deserializeColumnLayout(raw: string | null | undefined): DataGridColumnLayout | null {
  if (!raw) {
    return null;
  }
  try {
    const parsed: unknown = JSON.parse(raw);
    if (parsed === null || typeof parsed !== "object" || Array.isArray(parsed)) {
      return null;
    }
    return normalizeColumnLayout(parsed as Partial<DataGridColumnLayout>);
  } catch {
    return null;
  }
}

export function loadColumnLayout(gridId: string, storage?: DataGridLayoutStorage | null): DataGridColumnLayout | null {
  if (!gridId) {
    return null;
  }
  const target = resolveStorage(storage);
  if (!target) {
    return null;
  }
  try {
    return deserializeColumnLayout(target.getItem(dataGridLayoutStorageKey(gridId)));
  } catch {
    return null;
  }
}

export function saveColumnLayout(
  gridId: string,
  layout: Partial<DataGridColumnLayout>,
  storage?: DataGridLayoutStorage | null,
): boolean {
  if (!gridId) {
    return false;
  }
  const target = resolveStorage(storage);
  if (!target) {
    return false;
  }
  try {
    target.setItem(dataGridLayoutStorageKey(gridId), serializeColumnLayout(layout));
    return true;
  } catch {
    return false;
  }
}

export function clearColumnLayout(gridId: string, storage?: DataGridLayoutStorage | null): boolean {
  if (!gridId) {
    return false;
  }
  const target = resolveStorage(storage);
  if (!target?.removeItem) {
    return false;
  }
  try {
    target.removeItem(dataGridLayoutStorageKey(gridId));
    return true;
  } catch {
    return false;
  }
}
