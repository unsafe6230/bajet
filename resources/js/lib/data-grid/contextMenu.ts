export interface DataGridContextMenuViewport {
  width: number;
  height: number;
}

export interface DataGridContextMenuSize {
  width: number;
  height: number;
}

export interface DataGridContextMenuPoint {
  left: number;
  top: number;
}

const MENU_MARGIN = 8;

export function clampContextMenuPosition(
  x: number,
  y: number,
  viewport: DataGridContextMenuViewport,
  menu: DataGridContextMenuSize,
): DataGridContextMenuPoint {
  const maxLeft = Math.max(MENU_MARGIN, viewport.width - menu.width - MENU_MARGIN);
  const maxTop = Math.max(MENU_MARGIN, viewport.height - menu.height - MENU_MARGIN);
  return { left: Math.min(Math.max(x, MENU_MARGIN), maxLeft), top: Math.min(Math.max(y, MENU_MARGIN), maxTop) };
}
