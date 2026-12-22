import type { UndoNode, UndoTree } from "@/lib/contracts/undo";

export interface UndoTreeRow {
  key: string;
  kind: "root" | "node" | "chip";
  node: UndoNode | null;
  depth: number;
  branchId?: string;
  count?: number;
  expanded?: boolean;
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

interface WalkContext {
  rows: UndoTreeRow[];
  children: Map<string | null, UndoNode[]>;
  expanded: ReadonlySet<string>;
}

export function flattenUndoTree(tree: UndoTree | undefined, expanded: ReadonlySet<string>): UndoTreeRow[] {
  const nodes = tree?.nodes ?? [];
  const context: WalkContext = {
    rows: [{ key: "root", kind: "root", node: null, depth: 0 }],
    children: childrenIndex(nodes),
    expanded,
  };
  const path = activePathNodes(tree);
  pushBranchChips(context, null, 0, path[0]?.id ?? null);
  path.forEach((node, index) => {
    context.rows.push({ key: `node-${node.id}`, kind: "node", node, depth: 0 });
    pushBranchChips(context, node.id, 0, path[index + 1]?.id ?? null);
  });
  return context.rows;
}

function pushBranchChips(
  context: WalkContext,
  parentId: string | null,
  depth: number,
  activeChildId: string | null,
): void {
  for (const child of context.children.get(parentId) ?? []) {
    if (child.id === activeChildId) {
      continue;
    }
    const isExpanded = context.expanded.has(child.id);
    context.rows.push({
      key: `chip-${child.id}`,
      kind: "chip",
      node: child,
      branchId: child.id,
      count: subtreeCount(child.id, context.children),
      depth,
      expanded: isExpanded,
    });
    if (isExpanded) {
      pushSubtree(context, child, depth + 1);
    }
  }
}

function pushSubtree(context: WalkContext, node: UndoNode, depth: number): void {
  context.rows.push({ key: `node-${node.id}`, kind: "node", node, depth });
  const siblings = context.children.get(node.id) ?? [];
  if (siblings.length === 0) {
    return;
  }
  const [primary, ...extra] = siblings;
  if (!primary) {
    return;
  }
  for (const branch of extra) {
    const isExpanded = context.expanded.has(branch.id);
    context.rows.push({
      key: `chip-${branch.id}`,
      kind: "chip",
      node: branch,
      branchId: branch.id,
      count: subtreeCount(branch.id, context.children),
      depth,
      expanded: isExpanded,
    });
    if (isExpanded) {
      pushSubtree(context, branch, depth + 1);
    }
  }
  pushSubtree(context, primary, depth);
}
