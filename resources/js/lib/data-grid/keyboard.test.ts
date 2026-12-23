import { describe, expect, test } from "bun:test";

import {
  DEFAULT_GRID_PAGE_SIZE,
  clampFocus,
  handleGridKeydown,
  isActivateKey,
  isCancelKey,
  moveFocus,
  tabFocus,
} from "./keyboard";

const bounds = { rowCount: 5, columnCount: 3 };

describe("focus clamping", () => {
  test("keeps focus inside row and column bounds", () => {
    expect(clampFocus({ rowIndex: -2, colIndex: 99 }, bounds)).toEqual({ rowIndex: 0, colIndex: 2 });
    expect(clampFocus({ rowIndex: 7, colIndex: 1 }, bounds)).toEqual({ rowIndex: 4, colIndex: 1 });
    expect(clampFocus({ rowIndex: 1, colIndex: 1 }, { rowCount: 0, columnCount: 0 })).toEqual({
      rowIndex: 0,
      colIndex: 0,
    });
  });
});

describe("arrow movement", () => {
  test("moves within bounds and clamps at edges", () => {
    const origin = { rowIndex: 2, colIndex: 1 };
    expect(moveFocus(origin, "ArrowUp", bounds)).toEqual({ rowIndex: 1, colIndex: 1 });
    expect(moveFocus(origin, "ArrowDown", bounds)).toEqual({ rowIndex: 3, colIndex: 1 });
    expect(moveFocus(origin, "ArrowLeft", bounds)).toEqual({ rowIndex: 2, colIndex: 0 });
    expect(moveFocus(origin, "ArrowRight", bounds)).toEqual({ rowIndex: 2, colIndex: 2 });
    expect(moveFocus({ rowIndex: 0, colIndex: 0 }, "ArrowUp", bounds)).toEqual({ rowIndex: 0, colIndex: 0 });
    expect(moveFocus({ rowIndex: 4, colIndex: 2 }, "ArrowDown", bounds)).toEqual({ rowIndex: 4, colIndex: 2 });
  });

  test("supports Home, End, PageUp, and PageDown", () => {
    const origin = { rowIndex: 3, colIndex: 2 };
    expect(moveFocus(origin, "Home", bounds)).toEqual({ rowIndex: 3, colIndex: 0 });
    expect(moveFocus(origin, "End", bounds)).toEqual({ rowIndex: 3, colIndex: 2 });
    expect(moveFocus(origin, "PageUp", { ...bounds, pageSize: 2 })).toEqual({ rowIndex: 1, colIndex: 2 });
    expect(moveFocus(origin, "PageDown", { ...bounds, pageSize: 2 })).toEqual({ rowIndex: 4, colIndex: 2 });
    expect(moveFocus(origin, "PageUp", bounds)).toEqual({
      rowIndex: 3 - DEFAULT_GRID_PAGE_SIZE < 0 ? 0 : 3 - DEFAULT_GRID_PAGE_SIZE,
      colIndex: 2,
    });
  });

  test("returns null for unknown keys and disabled navigation", () => {
    expect(moveFocus({ rowIndex: 0, colIndex: 0 }, "x", bounds)).toBeNull();
    expect(moveFocus({ rowIndex: 0, colIndex: 0 }, "ArrowDown", { ...bounds, disabled: true })).toBeNull();
    expect(moveFocus({ rowIndex: 0, colIndex: 0 }, "ArrowDown", { rowCount: 0, columnCount: 3 })).toBeNull();
    expect(tabFocus({ rowIndex: 0, colIndex: 0 }, { ...bounds, disabled: true })).toBeNull();
  });

  test("stays put when the target cell is disabled", () => {
    const options = { ...bounds, isCellDisabled: (rowIndex: number) => rowIndex === 1 };
    expect(moveFocus({ rowIndex: 0, colIndex: 0 }, "ArrowDown", options)).toEqual({ rowIndex: 0, colIndex: 0 });
    expect(tabFocus({ rowIndex: 0, colIndex: 2 }, options)).toBeNull();
  });
});

describe("tab movement", () => {
  test("moves to the next and previous cell across rows", () => {
    expect(tabFocus({ rowIndex: 0, colIndex: 2 }, bounds)).toEqual({ rowIndex: 1, colIndex: 0 });
    expect(tabFocus({ rowIndex: 1, colIndex: 0 }, { ...bounds, backwards: true })).toEqual({
      rowIndex: 0,
      colIndex: 2,
    });
  });

  test("leaves the grid at the first and last cell", () => {
    expect(tabFocus({ rowIndex: 4, colIndex: 2 }, bounds)).toBeNull();
    expect(tabFocus({ rowIndex: 0, colIndex: 0 }, { ...bounds, backwards: true })).toBeNull();
  });
});

describe("key handling", () => {
  test("recognizes activation and cancel keys", () => {
    expect(isActivateKey("Enter")).toBe(true);
    expect(isActivateKey("F2")).toBe(true);
    expect(isActivateKey(" ")).toBe(false);
    expect(isCancelKey("Escape")).toBe(true);
    expect(isCancelKey("Esc")).toBe(true);
  });

  test("returns activate and cancel results", () => {
    const focus = { rowIndex: 1, colIndex: 1 };
    expect(handleGridKeydown({ key: "Enter" }, focus, bounds)).toEqual({
      action: "activate",
      focus,
      preventDefault: true,
      activateKey: "enter",
    });
    expect(handleGridKeydown({ key: "F2" }, focus, bounds)?.activateKey).toBe("f2");
    expect(handleGridKeydown({ key: "Escape" }, focus, bounds)).toEqual({
      action: "cancel",
      focus,
      preventDefault: true,
    });
  });

  test("returns focus results for navigation and ctrl boundaries", () => {
    const focus = { rowIndex: 2, colIndex: 1 };
    expect(handleGridKeydown({ key: "ArrowDown" }, focus, bounds)).toEqual({
      action: "focus",
      focus: { rowIndex: 3, colIndex: 1 },
      preventDefault: true,
    });
    expect(handleGridKeydown({ key: "Home", ctrlKey: true }, focus, bounds)?.focus).toEqual({
      rowIndex: 0,
      colIndex: 0,
    });
    expect(handleGridKeydown({ key: "End", metaKey: true }, focus, bounds)?.focus).toEqual({
      rowIndex: 4,
      colIndex: 2,
    });
    expect(handleGridKeydown({ key: "x" }, focus, bounds)).toBeNull();
  });

  test("returns tab results with whether focus leaves the grid", () => {
    expect(handleGridKeydown({ key: "Tab" }, { rowIndex: 0, colIndex: 0 }, bounds)).toEqual({
      action: "tab",
      focus: { rowIndex: 0, colIndex: 1 },
      preventDefault: true,
      backwards: false,
      leavesGrid: false,
    });
    expect(handleGridKeydown({ key: "Tab", shiftKey: true }, { rowIndex: 0, colIndex: 0 }, bounds)).toEqual({
      action: "tab",
      focus: { rowIndex: 0, colIndex: 0 },
      preventDefault: false,
      backwards: true,
      leavesGrid: true,
    });
  });

  test("ignores all keys when disabled or empty", () => {
    const focus = { rowIndex: 0, colIndex: 0 };
    expect(handleGridKeydown({ key: "Enter" }, focus, { ...bounds, disabled: true })).toBeNull();
    expect(handleGridKeydown({ key: "Escape" }, focus, { rowCount: 0, columnCount: 0 })).toBeNull();
  });
});
