import { describe, expect, test } from "bun:test";

import { clampContextMenuPosition } from "./contextMenu";

describe("context menu positioning", () => {
  const viewport = { width: 800, height: 600 };
  const menu = { width: 160, height: 120 };

  test("keeps the menu at the pointer when inside the viewport", () => {
    expect(clampContextMenuPosition(200, 150, viewport, menu)).toEqual({ left: 200, top: 150 });
  });

  test("clamps the menu inside the viewport margins", () => {
    expect(clampContextMenuPosition(780, 590, viewport, menu)).toEqual({ left: 632, top: 472 });
    expect(clampContextMenuPosition(-20, -10, viewport, menu)).toEqual({ left: 8, top: 8 });
  });

  test("falls back to the margin when the menu is larger than the viewport", () => {
    expect(clampContextMenuPosition(20, 20, { width: 100, height: 80 }, menu)).toEqual({ left: 8, top: 8 });
  });
});
