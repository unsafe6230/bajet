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
  test("keeps the active path in one lane and places branch chips at their forks", () => {
    const rows = flattenUndoTree(sampleTree(), new Set());
    expect(rows.map((row) => `${row.kind}:${row.node?.id ?? "root"}`)).toEqual([
      "root:root",
      "chip:b",
      "node:a",
      "chip:d",
      "node:c",
      "chip:e",
    ]);
    expect(rows.find((row) => row.kind === "chip" && row.node?.id === "b")?.count).toBe(2);
    expect(rows.every((row) => row.kind === "chip" || row.depth === 0)).toBe(true);
  });

  test("expands a branch inline with its primary chain and indents its rows", () => {
    const rows = flattenUndoTree(sampleTree(), new Set(["b"]));
    expect(rows.map((row) => `${row.kind}:${row.node?.id ?? "root"}:${row.depth}`)).toEqual([
      "root:root:0",
      "chip:b:0",
      "node:b:1",
      "node:b1:1",
      "node:a:0",
      "chip:d:0",
      "node:c:0",
      "chip:e:0",
    ]);
    expect(rows.find((row) => row.kind === "chip" && row.node?.id === "b")?.expanded).toBe(true);
  });

  test("shows redo children as branch chips under HEAD", () => {
    const rows = flattenUndoTree(sampleTree(), new Set());
    const headIndex = rows.findIndex((row) => row.kind === "node" && row.node?.id === "c");
    expect(rows[headIndex + 1]?.kind).toBe("chip");
    expect(rows[headIndex + 1]?.node?.id).toBe("e");
  });

  test("handles a root-only tree with branches", () => {
    const tree: UndoTree = { head_id: null, redo_id: "a", nodes: [node("a", null, "2026-12-22T01:00:00Z")] };
    const rows = flattenUndoTree(tree, new Set());
    expect(rows.map((row) => `${row.kind}:${row.node?.id ?? "root"}`)).toEqual(["root:root", "chip:a"]);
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
