export const DATA_GRID_COLUMNS_VAR = "--data-grid-columns";

export interface DataGridTrackColumn {
  width?: number | string;
  minWidth?: number | string;
}

export interface DataGridPinnedColumn {
  id: string;
  width?: number;
  pinned?: "left" | "right";
}

export interface DataGridPinnedOffsets {
  left: Record<string, number>;
  right: Record<string, number>;
}

export function cssLength(value: number | string): string {
  return typeof value === "number" ? `${value}px` : value;
}

export function columnTrack(column: DataGridTrackColumn): string {
  if (column.width === undefined && column.minWidth === undefined) {
    return "1fr";
  }
  if (column.width === undefined) {
    return `minmax(${cssLength(column.minWidth as number | string)}, 1fr)`;
  }
  const min = column.minWidth === undefined ? "0" : cssLength(column.minWidth);
  return `minmax(${min}, ${cssLength(column.width)})`;
}

export function buildGridTemplate(columns: readonly DataGridTrackColumn[]): string {
  return columns.map(columnTrack).join(" ");
}

export function gridTemplateStyle(columns: readonly DataGridTrackColumn[]): Record<string, string> {
  return { [DATA_GRID_COLUMNS_VAR]: buildGridTemplate(columns) };
}

export function computePinnedOffsets(columns: readonly DataGridPinnedColumn[]): DataGridPinnedOffsets {
  const left: Record<string, number> = {};
  const right: Record<string, number> = {};
  let leftTotal = 0;
  for (const column of columns) {
    if (column.pinned === "left") {
      left[column.id] = leftTotal;
      leftTotal += column.width ?? 0;
    }
  }
  let rightTotal = 0;
  for (let index = columns.length - 1; index >= 0; index -= 1) {
    const column = columns[index];
    if (column?.pinned === "right") {
      right[column.id] = rightTotal;
      rightTotal += column.width ?? 0;
    }
  }
  return { left, right };
}
