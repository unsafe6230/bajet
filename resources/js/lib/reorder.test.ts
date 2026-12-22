import { describe, expect, test } from "bun:test";

import { reorderRelative, reorderWithAnchors } from "./reorder";

describe("reorderRelative", () => {
  test("moves a row before and after its target", () => {
    expect(reorderRelative(["a", "b", "c"], "c", "a", false)).toEqual(["c", "a", "b"]);
    expect(reorderRelative(["a", "b", "c"], "a", "c", true)).toEqual(["b", "c", "a"]);
  });

  test("ignores unknown ids and self drops", () => {
    expect(reorderRelative(["a", "b"], "a", "a", true)).toEqual(["a", "b"]);
    expect(reorderRelative(["a", "b"], "x", "a", false)).toEqual(["a", "b"]);
  });
});

describe("reorderWithAnchors", () => {
  test("keeps a locked group at its absolute slot", () => {
    const locked = new Set(["credit"]);
    expect(
      reorderWithAnchors({
        ids: ["one", "credit", "bills", "debt"],
        locked,
        sourceId: "debt",
        targetId: "one",
        after: false,
      }),
    ).toEqual(["debt", "credit", "one", "bills"]);
  });

  test("refuses to move or drop on the locked group", () => {
    const locked = new Set(["credit"]);
    expect(
      reorderWithAnchors({
        ids: ["one", "credit", "bills"],
        locked,
        sourceId: "credit",
        targetId: "one",
        after: false,
      }),
    ).toEqual(["one", "credit", "bills"]);
    expect(
      reorderWithAnchors({
        ids: ["one", "credit", "bills"],
        locked,
        sourceId: "bills",
        targetId: "credit",
        after: false,
      }),
    ).toEqual(["one", "credit", "bills"]);
  });
});
