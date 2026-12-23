import type { DataGridFocus } from "./types";

export interface GridBounds {
  rowCount: number;
  columnCount: number;
  pageSize?: number;
}

export interface GridNavigationOptions extends GridBounds {
  disabled?: boolean;
  isCellDisabled?: (rowIndex: number, colIndex: number) => boolean;
}

export interface GridTabOptions extends GridNavigationOptions {
  backwards?: boolean;
}

export interface GridKeyEvent {
  key: string;
  shiftKey?: boolean;
  ctrlKey?: boolean;
  metaKey?: boolean;
  altKey?: boolean;
}

export type GridKeyAction = "focus" | "activate" | "cancel" | "tab" | "copy" | "select-all";

export interface GridKeyResult {
  action: GridKeyAction;
  focus: DataGridFocus;
  preventDefault: boolean;
  activateKey?: "enter" | "f2";
  backwards?: boolean;
  leavesGrid?: boolean;
}

export const DEFAULT_GRID_PAGE_SIZE = 10;

function clamp(value: number, max: number): number {
  if (max <= 0) {
    return 0;
  }
  return Math.min(Math.max(value, 0), max - 1);
}

function hasBounds(bounds: GridBounds): boolean {
  return bounds.rowCount > 0 && bounds.columnCount > 0;
}

function isCellDisabled(focus: DataGridFocus, options: GridNavigationOptions): boolean {
  return options.isCellDisabled?.(focus.rowIndex, focus.colIndex) ?? false;
}

export function clampFocus(focus: DataGridFocus, bounds: GridBounds): DataGridFocus {
  return { rowIndex: clamp(focus.rowIndex, bounds.rowCount), colIndex: clamp(focus.colIndex, bounds.columnCount) };
}

function pageSizeOf(options: GridNavigationOptions): number {
  return Math.max(1, Math.floor(options.pageSize ?? DEFAULT_GRID_PAGE_SIZE));
}

function arrowTarget(focus: DataGridFocus, key: string, options: GridNavigationOptions): DataGridFocus | null {
  switch (key) {
    case "ArrowUp":
      return { ...focus, rowIndex: clamp(focus.rowIndex - 1, options.rowCount) };
    case "ArrowDown":
      return { ...focus, rowIndex: clamp(focus.rowIndex + 1, options.rowCount) };
    case "ArrowLeft":
      return { ...focus, colIndex: clamp(focus.colIndex - 1, options.columnCount) };
    case "ArrowRight":
      return { ...focus, colIndex: clamp(focus.colIndex + 1, options.columnCount) };
    case "Home":
      return { ...focus, colIndex: 0 };
    case "End":
      return { ...focus, colIndex: options.columnCount - 1 };
    case "PageUp":
      return { ...focus, rowIndex: clamp(focus.rowIndex - pageSizeOf(options), options.rowCount) };
    case "PageDown":
      return { ...focus, rowIndex: clamp(focus.rowIndex + pageSizeOf(options), options.rowCount) };
    default:
      return null;
  }
}

export function moveFocus(focus: DataGridFocus, key: string, options: GridNavigationOptions): DataGridFocus | null {
  if (options.disabled || !hasBounds(options)) {
    return null;
  }
  const current = clampFocus(focus, options);
  const target = arrowTarget(current, key, options);
  if (!target) {
    return null;
  }
  if (isCellDisabled(target, options)) {
    return current;
  }
  return target;
}

function nextLinearFocus(focus: DataGridFocus, options: GridBounds): DataGridFocus | null {
  const index = focus.rowIndex * options.columnCount + focus.colIndex;
  const total = options.rowCount * options.columnCount;
  const next = index + 1;
  if (next >= total) {
    return null;
  }
  return { rowIndex: Math.floor(next / options.columnCount), colIndex: next % options.columnCount };
}

function previousLinearFocus(focus: DataGridFocus, options: GridBounds): DataGridFocus | null {
  const index = focus.rowIndex * options.columnCount + focus.colIndex;
  const next = index - 1;
  if (next < 0) {
    return null;
  }
  return { rowIndex: Math.floor(next / options.columnCount), colIndex: next % options.columnCount };
}

export function tabFocus(
  focus: DataGridFocus,
  options: GridTabOptions = { rowCount: 0, columnCount: 0 },
): DataGridFocus | null {
  if (options.disabled || !hasBounds(options)) {
    return null;
  }
  const current = clampFocus(focus, options);
  const target = options.backwards ? previousLinearFocus(current, options) : nextLinearFocus(current, options);
  if (!target || isCellDisabled(target, options)) {
    return null;
  }
  return target;
}

export function isActivateKey(key: string): boolean {
  return key === "Enter" || key === "F2";
}

export function isCancelKey(key: string): boolean {
  return key === "Escape" || key === "Esc";
}

function boundaryTarget(focus: DataGridFocus, bounds: GridBounds, event: GridKeyEvent): DataGridFocus | null {
  if (!event.ctrlKey && !event.metaKey) {
    return null;
  }
  if (event.key === "Home") {
    return { rowIndex: 0, colIndex: 0 };
  }
  if (event.key === "End") {
    return { rowIndex: bounds.rowCount - 1, colIndex: bounds.columnCount - 1 };
  }
  return null;
}

function tabResult(current: DataGridFocus, backwards: boolean, options: GridNavigationOptions): GridKeyResult {
  const next = tabFocus(current, { ...options, backwards });
  if (!next) {
    return { action: "tab", focus: current, preventDefault: false, backwards, leavesGrid: true };
  }
  return { action: "tab", focus: next, preventDefault: true, backwards, leavesGrid: false };
}

export function handleGridKeydown(
  event: GridKeyEvent,
  focus: DataGridFocus,
  options: GridNavigationOptions,
): GridKeyResult | null {
  if (options.disabled || !hasBounds(options)) {
    return null;
  }
  const current = clampFocus(focus, options);
  if (isActivateKey(event.key)) {
    return {
      action: "activate",
      focus: current,
      preventDefault: true,
      activateKey: event.key === "F2" ? "f2" : "enter",
    };
  }
  if (isCancelKey(event.key)) {
    return { action: "cancel", focus: current, preventDefault: true };
  }
  if (event.key === "Tab") {
    return tabResult(current, event.shiftKey === true, options);
  }
  const target = boundaryTarget(current, options, event) ?? moveFocus(current, event.key, options);
  if (!target) {
    return null;
  }
  return { action: "focus", focus: target, preventDefault: true };
}
