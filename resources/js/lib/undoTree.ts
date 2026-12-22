import type { UndoNode, UndoTree } from "@/lib/contracts/undo";

export interface UndoBranch {
  branchId: string;
  node: UndoNode;
  expanded: boolean;
}

export interface UndoTreeRow {
  key: string;
  kind: "root" | "node";
  node: UndoNode | null;
  depth: number;
  branches: UndoBranch[];
}

interface WalkContext {
  rows: UndoTreeRow[];
  children: Map<string | null, UndoNode[]>;
  expanded: ReadonlySet<string>;
}

function sortNodes(nodes: UndoNode[]): UndoNode[] {
  return [...nodes].sort((left, right) => {
    const time = left.created_at.localeCompare(right.created_at);
    return time !== 0 ? time : left.id.localeCompare(right.id);
  });
}

export function childrenIndex(nodes: UndoNode[]): Map<string | null, UndoNode[]> {
  const children = new Map<string | null, UndoNode[]>();
  for (const node of nodes) {
    const siblings = children.get(node.parent_id) ?? [];
    siblings.push(node);
    children.set(node.parent_id, siblings);
  }
  for (const [parentId, siblings] of children) {
    children.set(parentId, sortNodes(siblings));
  }
  return children;
}

export function activePathNodes(tree: UndoTree | undefined): UndoNode[] {
  if (!tree?.head_id) {
    return [];
  }
  const byId = new Map(tree.nodes.map((node) => [node.id, node]));
  const path: UndoNode[] = [];
  let current: UndoNode | undefined = byId.get(tree.head_id);
  while (current) {
    path.push(current);
    current = current.parent_id ? byId.get(current.parent_id) : undefined;
  }
  return path.reverse();
}

export function subtreeCount(nodeId: string, children: Map<string | null, UndoNode[]>): number {
  const descendants = children.get(nodeId) ?? [];
  return descendants.reduce((total, child) => total + subtreeCount(child.id, children), 1);
}

function branchesFor(context: WalkContext, nodes: UndoNode[]): UndoBranch[] {
  return nodes.map((node) => ({ branchId: node.id, node, expanded: context.expanded.has(node.id) }));
}

export function flattenUndoTree(tree: UndoTree | undefined, expanded: ReadonlySet<string>): UndoTreeRow[] {
  const nodes = tree?.nodes ?? [];
  const context: WalkContext = { rows: [], children: childrenIndex(nodes), expanded };
  const path = activePathNodes(tree);
  const rootRow: UndoTreeRow = { key: "root", kind: "root", node: null, depth: 0, branches: [] };
  context.rows.push(rootRow);
  const rootChildren = context.children.get(null) ?? [];
  const firstActive = path[0]?.id ?? null;
  rootRow.branches = branchesFor(
    context,
    rootChildren.filter((child) => child.id !== firstActive),
  );
  for (const branch of rootRow.branches) {
    if (branch.expanded) {
      pushSubtree(context, branch.node, 1);
    }
  }
  path.forEach((node, index) => {
    const children = context.children.get(node.id) ?? [];
    const nextActive = path[index + 1]?.id ?? null;
    const row: UndoTreeRow = {
      key: `node-${node.id}`,
      kind: "node",
      node,
      depth: 0,
      branches: branchesFor(
        context,
        children.filter((child) => child.id !== nextActive),
      ),
    };
    context.rows.push(row);
    for (const branch of row.branches) {
      if (branch.expanded) {
        pushSubtree(context, branch.node, 1);
      }
    }
  });
  return context.rows;
}

function pushSubtree(context: WalkContext, node: UndoNode, depth: number): void {
  const siblings = context.children.get(node.id) ?? [];
  const [primary, ...extra] = siblings;
  const row: UndoTreeRow = { key: `node-${node.id}`, kind: "node", node, depth, branches: branchesFor(context, extra) };
  context.rows.push(row);
  for (const branch of row.branches) {
    if (branch.expanded) {
      pushSubtree(context, branch.node, depth + 1);
    }
  }
  if (primary) {
    pushSubtree(context, primary, depth);
  }
}
