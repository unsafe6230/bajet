import type { DataGridAlign, DataGridColumn, DataGridColumnGroup } from "./types";

export interface ResolvedHeaderGroup {
  id: string;
  header: string;
  columns: string[];
  align?: DataGridAlign;
  meta?: Record<string, unknown>;
}

export function resolveHeaderGroups<T = unknown>(
  columns: readonly Pick<DataGridColumn<T>, "id" | "header" | "align">[],
  groups: readonly DataGridColumnGroup[] = [],
): ResolvedHeaderGroup[] {
  const visibleIds = columns.map((column) => column.id);
  const claimed = new Set<string>();
  const resolved: ResolvedHeaderGroup[] = [];

  for (const group of groups) {
    const members = visibleIds.filter((id) => group.columns.includes(id) && !claimed.has(id));
    if (members.length === 0) {
      continue;
    }
    for (const id of members) {
      claimed.add(id);
    }
    resolved.push({
      id: group.id,
      header: group.header,
      columns: members,
      ...(group.align === undefined ? {} : { align: group.align }),
      ...(group.meta === undefined ? {} : { meta: group.meta }),
    });
  }

  resolved.sort((left, right) => {
    const leftIndex = visibleIds.indexOf(left.columns[0] ?? "");
    const rightIndex = visibleIds.indexOf(right.columns[0] ?? "");
    return leftIndex - rightIndex;
  });

  for (const column of columns) {
    if (claimed.has(column.id)) {
      continue;
    }
    claimed.add(column.id);
    resolved.push({
      id: column.id,
      header: column.header,
      columns: [column.id],
      ...(column.align === undefined ? {} : { align: column.align }),
    });
  }

  return resolved;
}

export function dataGridHeaderRowCount(groups?: readonly unknown[]): number {
  return groups && groups.length > 0 ? 2 : 1;
}

export function dataGridRowAriaIndex(rowIndex: number, headerRowCount: number): number {
  return rowIndex + headerRowCount + 1;
}
