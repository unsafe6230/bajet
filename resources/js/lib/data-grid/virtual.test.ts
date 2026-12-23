import { describe, expect, test } from "bun:test";

import { computed, ref } from "vue";

import { computeVirtualWindow, DEFAULT_ROW_HEIGHT, rowIndexToOffset, useDataGridVirtual } from "./virtual";

describe("computeVirtualWindow", () => {
  test("computes the visible window with overscan at the top", () => {
    expect(
      computeVirtualWindow({ scrollTop: 0, viewportHeight: 200, rowHeight: 40, rowCount: 100, overscan: 2 }),
    ).toEqual({ startIndex: 0, endIndex: 7, topOffset: 0, bottomOffset: 3720, visibleCount: 7 });
  });

  test("slices around the middle and keeps spacer offsets summing to total height", () => {
    const window = computeVirtualWindow({
      scrollTop: 400,
      viewportHeight: 200,
      rowHeight: 40,
      rowCount: 100,
      overscan: 2,
    });
    expect(window).toEqual({ startIndex: 8, endIndex: 17, topOffset: 320, bottomOffset: 3320, visibleCount: 9 });
    expect(window.topOffset + window.visibleCount * 40 + window.bottomOffset).toBe(4000);
  });

  test("uses default overscan and handles partial rows", () => {
    const window = computeVirtualWindow({ scrollTop: 100, viewportHeight: 150, rowHeight: 40, rowCount: 100 });
    expect(window.startIndex).toBe(0);
    expect(window.endIndex).toBe(11);
    expect(window.visibleCount).toBe(11);
  });

  test("clamps scroll past the end to the last rows", () => {
    expect(
      computeVirtualWindow({ scrollTop: 10_000, viewportHeight: 200, rowHeight: 40, rowCount: 10, overscan: 2 }),
    ).toEqual({ startIndex: 7, endIndex: 10, topOffset: 280, bottomOffset: 0, visibleCount: 3 });
  });

  test("returns an empty window for zero rows or zero viewport height", () => {
    expect(
      computeVirtualWindow({ scrollTop: 100, viewportHeight: 200, rowHeight: 40, rowCount: 0, overscan: 3 }),
    ).toEqual({ startIndex: 0, endIndex: 0, topOffset: 0, bottomOffset: 0, visibleCount: 0 });

    expect(
      computeVirtualWindow({ scrollTop: 100, viewportHeight: 0, rowHeight: 40, rowCount: 10, overscan: 3 }),
    ).toEqual({ startIndex: 0, endIndex: 0, topOffset: 0, bottomOffset: 400, visibleCount: 0 });
  });

  test("clamps negative scroll, overscan, viewport, row height, and row count", () => {
    const window = computeVirtualWindow({
      scrollTop: -50,
      viewportHeight: -10,
      rowHeight: 0,
      rowCount: 5,
      overscan: -10,
    });
    expect(window).toEqual({
      startIndex: 0,
      endIndex: 0,
      topOffset: 0,
      bottomOffset: 5 * DEFAULT_ROW_HEIGHT,
      visibleCount: 0,
    });

    const clampedOverscan = computeVirtualWindow({
      scrollTop: 0,
      viewportHeight: 100,
      rowHeight: 40,
      rowCount: 3,
      overscan: 100,
    });
    expect(clampedOverscan).toEqual({ startIndex: 0, endIndex: 3, topOffset: 0, bottomOffset: 0, visibleCount: 3 });

    const invalidValues = computeVirtualWindow({
      scrollTop: Number.NaN,
      viewportHeight: 100,
      rowHeight: Number.NaN,
      rowCount: 10,
      overscan: Number.NaN,
    });
    expect(invalidValues.startIndex).toBe(0);
    expect(invalidValues.endIndex).toBeLessThanOrEqual(10);
    expect(Number.isFinite(invalidValues.bottomOffset)).toBe(true);
  });

  test("reacts to row height and viewport changes", () => {
    const compact = computeVirtualWindow({
      scrollTop: 200,
      viewportHeight: 200,
      rowHeight: 20,
      rowCount: 100,
      overscan: 0,
    });
    expect(compact.startIndex).toBe(10);
    expect(compact.endIndex).toBe(20);

    const tall = computeVirtualWindow({
      scrollTop: 200,
      viewportHeight: 400,
      rowHeight: 50,
      rowCount: 100,
      overscan: 0,
    });
    expect(tall.startIndex).toBe(4);
    expect(tall.endIndex).toBe(12);
  });
});

describe("rowIndexToOffset", () => {
  test("computes offsets and clamps negative and out-of-range rows", () => {
    expect(rowIndexToOffset(0, 40)).toBe(0);
    expect(rowIndexToOffset(2.9, 40)).toBe(80);
    expect(rowIndexToOffset(-3, 40)).toBe(0);
    expect(rowIndexToOffset(99, 40, 10)).toBe(360);
    expect(rowIndexToOffset(4, 0)).toBe(4 * DEFAULT_ROW_HEIGHT);
    expect(rowIndexToOffset(4, 40, 0)).toBe(0);
  });
});

describe("useDataGridVirtual", () => {
  test("derives the window and total height from reactive inputs", () => {
    const scrollTop = ref(400);
    const viewportHeight = ref(200);
    const rowCount = ref(100);
    const rowHeight = ref(40);
    const { virtualWindow, totalHeight } = useDataGridVirtual({
      scrollTop,
      viewportHeight,
      rowCount,
      rowHeight,
      overscan: 2,
    });

    expect(virtualWindow.value.startIndex).toBe(8);
    expect(virtualWindow.value.endIndex).toBe(17);
    expect(totalHeight.value).toBe(4000);

    scrollTop.value = 0;
    rowHeight.value = 30;
    rowCount.value = 20;
    viewportHeight.value = 90;
    expect(virtualWindow.value.startIndex).toBe(0);
    expect(virtualWindow.value.endIndex).toBe(5);
    expect(totalHeight.value).toBe(600);

    const derived = useDataGridVirtual({
      scrollTop: computed(() => scrollTop.value),
      viewportHeight: () => viewportHeight.value,
      rowCount: () => rowCount.value,
    });
    expect(derived.virtualWindow.value.visibleCount).toBeLessThanOrEqual(20);
  });
});
