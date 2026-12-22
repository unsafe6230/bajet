import { describe, expect, test } from "bun:test";

import type { UndoNode, UndoTree } from "@/lib/contracts/undo";
import { activePathNodes, childrenIndex, flattenUndoTree, subtreeCount } from "@/lib/undoTree";

function node(id: string, parentId: string | null, createdAt: string, active = false): UndoNode {
  return {
    id,
    parent_id: parentId,
    action: "test",
    label_key: "undo.action.transactionCreate",
    label_params: {},
    target: "",
    created_at: createdAt,
    depth: 0,
    active,
    on_head_path: active,
  };
}

function sampleTree(): UndoTree {
  return {
    head_id: "c",
    redo_id: "e",
    nodes: [
      node("a", null, "2026-12-22T01:00:00Z", false),
      node("b", null, "2026-12-22T02:00:00Z", false),
      node("b1", "b", "2026-12-22T02:01:00Z", false),
      node("c", "a", "2026-12-22T03:00:00Z", true),
      node("d", "a", "2026-12-22T04:00:00Z", false),
      node("e", "c", "2026-12-22T05:00:00Z", false),
    ],
  };
}

describe("undo tree flattening", () => {
  test("attaches branch toggles to their fork node instead of a separate chip row", () => {
    const rows = flattenUndoTree(sampleTree(), new Set());
    expect(rows.map((row) => `${row.kind}:${row.node?.id ?? "root"}`)).toEqual(["root:root", "node:a", "node:c"]);
    expect(rows[0]?.branches.map((branch) => branch.branchId)).toEqual(["b"]);
    expect(rows[1]?.branches.map((branch) => branch.branchId)).toEqual(["d"]);
    expect(rows[2]?.branches.map((branch) => branch.branchId)).toEqual(["e"]);
  });

  test("expands a branch inline under its fork node with its primary chain", () => {
    const rows = flattenUndoTree(sampleTree(), new Set(["b"]));
    expect(rows.map((row) => `${row.node?.id ?? "root"}:${row.depth}`)).toEqual([
      "root:0",
      "b:1",
      "b1:1",
      "a:0",
      "c:0",
    ]);
    expect(rows[0]?.branches[0]?.expanded).toBe(true);
  });

  test("shows redo children as a branch toggle on HEAD", () => {
    const rows = flattenUndoTree(sampleTree(), new Set());
    const head = rows.find((row) => row.node?.id === "c");
    expect(head?.branches[0]?.branchId).toBe("e");
  });

  test("handles a root-only tree with branches", () => {
    const tree: UndoTree = { head_id: null, redo_id: "a", nodes: [node("a", null, "2026-12-22T01:00:00Z")] };
    const rows = flattenUndoTree(tree, new Set());
    expect(rows).toHaveLength(1);
    expect(rows[0]?.branches.map((branch) => branch.branchId)).toEqual(["a"]);
    expect(activePathNodes(tree)).toEqual([]);
  });

  test("sorts siblings by time and counts subtrees recursively", () => {
    const nodes = [
      node("late", null, "2026-12-22T02:00:00Z"),
      node("early", null, "2026-12-22T01:00:00Z"),
      node("child", "early", "2026-12-22T03:00:00Z"),
    ];
    const children = childrenIndex(nodes);
    expect(children.get(null)?.map((item) => item.id)).toEqual(["early", "late"]);
    expect(subtreeCount("early", children)).toBe(2);
  });
});
