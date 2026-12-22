export function reorderRelative(ids: string[], sourceId: string, targetId: string, after: boolean): string[] {
  if (sourceId === targetId) {
    return ids;
  }
  const from = ids.indexOf(sourceId);
  if (from < 0 || ids.indexOf(targetId) < 0) {
    return ids;
  }
  const next = [...ids];
  next.splice(from, 1);
  const targetIndex = next.indexOf(targetId);
  next.splice(targetIndex + (after ? 1 : 0), 0, sourceId);
  return next;
}

export interface AnchorReorder {
  ids: string[];
  locked: ReadonlySet<string>;
  sourceId: string;
  targetId: string;
  after: boolean;
}

export function reorderWithAnchors(input: AnchorReorder): string[] {
  const { ids, locked, sourceId, targetId, after } = input;
  if (sourceId === targetId || locked.has(sourceId) || locked.has(targetId)) {
    return ids;
  }
  const unlocked = ids.filter((id) => !locked.has(id));
  const moved = reorderRelative(unlocked, sourceId, targetId, after);
  if (moved === unlocked) {
    return ids;
  }
  const anchors = ids.map((id, index) => ({ id, index })).filter((entry) => locked.has(entry.id));
  for (const anchor of anchors) {
    moved.splice(Math.min(anchor.index, moved.length), 0, anchor.id);
  }
  return moved;
}
