import { describe, expect, test } from "bun:test";

import {
  DATA_GRID_COLUMNS_VAR,
  buildGridTemplate,
  columnTrack,
  computePinnedOffsets,
  cssLength,
  gridTemplateStyle,
} from "./layout";

describe("column tracks", () => {
  test("falls back to 1fr and supports pixel numbers", () => {
    expect(cssLength(120)).toBe("120px");
    expect(cssLength("10rem")).toBe("10rem");
    expect(columnTrack({})).toBe("1fr");
    expect(columnTrack({ minWidth: 80 })).toBe("minmax(80px, 1fr)");
    expect(columnTrack({ width: 120 })).toBe("minmax(0, 120px)");
    expect(columnTrack({ width: "30%", minWidth: "8rem" })).toBe("minmax(8rem, 30%)");
  });

  test("joins tracks and exposes the CSS custom property", () => {
    const columns = [{ width: 120 }, {}, { minWidth: 80 }];
    expect(buildGridTemplate(columns)).toBe("minmax(0, 120px) 1fr minmax(80px, 1fr)");
    expect(buildGridTemplate([])).toBe("");
    expect(gridTemplateStyle(columns)).toEqual({ [DATA_GRID_COLUMNS_VAR]: "minmax(0, 120px) 1fr minmax(80px, 1fr)" });
  });
});

describe("pinned offsets", () => {
  test("accumulates left and right offsets without touching unpinned columns", () => {
    const offsets = computePinnedOffsets([
      { id: "a", width: 40, pinned: "left" },
      { id: "b", width: 100 },
      { id: "c", width: 50, pinned: "left" },
      { id: "d", width: 60, pinned: "right" },
      { id: "e", width: 30, pinned: "right" },
    ]);
    expect(offsets.left).toEqual({ a: 0, c: 40 });
    expect(offsets.right).toEqual({ e: 0, d: 30 });
  });
});
