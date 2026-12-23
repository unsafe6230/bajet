<script setup lang="ts" generic="T">
import { computed, nextTick, onBeforeUnmount, ref } from "vue";

import { useDataGridContext } from "@/lib/data-grid/context";
import { dataGridRowAriaIndex } from "@/lib/data-grid/headerGroups";
import type {
  DataGridCellPosition,
  DataGridCellSlotProps,
  DataGridColumn,
  DataGridRowClickEvent,
} from "@/lib/data-grid/types";

const props = defineProps<{
  row: T;
  rowIndex: number;
  column: DataGridColumn<T>;
  columnIndex: number;
  rowId: string;
  value: unknown;
  depth?: number;
  hasChildren?: boolean;
  expanded?: boolean;
  toggleExpanded?: () => void;
  rowClick?: (event: DataGridRowClickEvent<T>) => void;
  ariaRowIndex?: number;
}>();

const grid = useDataGridContext<T>();
const cellRef = ref<HTMLElement | null>(null);
let dragging = false;
let lastRowIndex = -1;
let lastColIndex = -1;

const rowAriaIndex = computed(
  () => props.ariaRowIndex ?? dataGridRowAriaIndex(props.rowIndex, grid.headerRowCount.value),
);
const active = computed(() => grid.isActiveCell(props.rowIndex, props.columnIndex));
const selected = computed(() => grid.isCellSelected(props.rowIndex, props.columnIndex, props.rowId));
const editing = computed(() => grid.isEditing(props.rowId, props.column.id));
const editable = computed(() => grid.isCellEditable(props.row, props.column));
const editingClass = computed(() => {
  if (!editing.value) {
    return "";
  }
  return grid.editError.value
    ? "ring-error bg-error/5 ring-2 ring-inset"
    : "ring-primary bg-primary/5 ring-1 ring-inset";
});
const slotProps = computed<DataGridCellSlotProps<T>>(() => ({
  row: props.row,
  rowId: props.rowId,
  rowIndex: props.rowIndex,
  column: props.column,
  columnIndex: props.columnIndex,
  value: props.value,
  editing: editing.value,
  isEditable: editable.value,
  draft: editing.value ? grid.editDraft.value : undefined,
  error: editing.value ? grid.editError.value : null,
  depth: props.depth ?? 0,
  hasChildren: props.hasChildren ?? false,
  expanded: props.expanded ?? false,
  toggleExpanded: props.toggleExpanded,
  startEdit: (initialValue?: unknown) =>
    grid.startEdit({ rowIndex: props.rowIndex, colIndex: props.columnIndex }, initialValue),
  setEditDraft: grid.setEditDraft,
  commitEdit: grid.commitEdit,
  cancelEdit: grid.cancelEdit,
}));
const alignClass = computed(() => {
  if (props.column.align === "right") {
    return "text-right tabular-nums";
  }
  if (props.column.align === "center") {
    return "text-center";
  }
  return "text-left";
});
const densityClass = computed(() => (grid.density.value === "compact" ? "px-2 py-1 text-xs" : "px-2 py-1.5 text-sm"));
const pinnedStyle = computed(() => {
  const side = props.column.pinned;
  if (!side) {
    return undefined;
  }
  const offset =
    side === "left"
      ? (grid.pinnedOffsets.value.left[props.column.id] ?? 0)
      : (grid.pinnedOffsets.value.right[props.column.id] ?? 0);
  return { [side]: `${offset}px` };
});
const pinnedClass = computed(() => {
  if (!props.column.pinned) {
    return "";
  }
  return selected.value ? "sticky z-10 bg-muted" : "sticky z-10 bg-default";
});
const selectedClass = computed(() => {
  if (!selected.value) {
    return "";
  }
  if (grid.selectionMode.value === "row") {
    return props.column.pinned ? "ring-primary/40 ring-1 ring-inset" : "";
  }
  return props.column.pinned ? "ring-primary/40 ring-1 ring-inset" : "bg-primary/10";
});

function isInlineTrigger(target: EventTarget | null): boolean {
  return target instanceof Element && target.closest("[data-grid-cell-trigger]") !== null;
}

function isInteractive(target: EventTarget | null): boolean {
  if (isInlineTrigger(target)) {
    return false;
  }
  return (
    target instanceof Element &&
    target.closest("input, textarea, select, button, a, [contenteditable='true'], [draggable='true']") !== null
  );
}

function cellAtPoint(x: number, y: number): DataGridCellPosition | null {
  if (typeof document === "undefined") {
    return null;
  }
  const cell = document.elementFromPoint(x, y)?.closest<HTMLElement>("[data-grid-cell]");
  if (!cell) {
    return null;
  }
  const raw = cell.dataset.gridCell;
  if (!raw) {
    return null;
  }
  const [rowText, colText] = raw.split(":");
  const rowIndex = Number(rowText);
  const colIndex = Number(colText);
  if (!Number.isInteger(rowIndex) || !Number.isInteger(colIndex)) {
    return null;
  }
  return { rowIndex, colIndex };
}

function preventSelectStart(event: Event): void {
  event.preventDefault();
}

function removeDragListeners(): void {
  window.removeEventListener("pointermove", onPointerMove);
  window.removeEventListener("pointerup", onDragEnd);
  window.removeEventListener("pointercancel", onDragEnd);
  window.removeEventListener("selectstart", preventSelectStart);
}

function stopDrag(): void {
  if (!dragging) {
    return;
  }
  dragging = false;
  removeDragListeners();
}

function onPointerMove(event: PointerEvent): void {
  if (!dragging) {
    return;
  }
  const target = cellAtPoint(event.clientX, event.clientY);
  if (!target || (target.rowIndex === lastRowIndex && target.colIndex === lastColIndex)) {
    return;
  }
  lastRowIndex = target.rowIndex;
  lastColIndex = target.colIndex;
  grid.extendSelection(target);
}

function onDragEnd(): void {
  stopDrag();
}

function startDrag(): void {
  if (dragging) {
    return;
  }
  dragging = true;
  window.addEventListener("pointermove", onPointerMove);
  window.addEventListener("pointerup", onDragEnd);
  window.addEventListener("pointercancel", onDragEnd);
  window.addEventListener("selectstart", preventSelectStart);
}

function onPointerDown(event: PointerEvent): void {
  if (event.button !== 0 || isInteractive(event.target)) {
    return;
  }
  const mode = grid.selectionMode.value;
  if (mode !== "cell" && mode !== "range") {
    return;
  }
  const position = { rowIndex: props.rowIndex, colIndex: props.columnIndex };
  grid.setFocus(position);
  if (mode === "range" && event.shiftKey) {
    grid.extendSelection(position);
  } else {
    grid.selectCell(position);
  }
  if (mode === "range") {
    lastRowIndex = props.rowIndex;
    lastColIndex = props.columnIndex;
    startDrag();
  }
}

function onFocus(): void {
  grid.setFocus({ rowIndex: props.rowIndex, colIndex: props.columnIndex });
}

function onFocusOut(event: FocusEvent): void {
  const target = event.target;
  if (!(target instanceof HTMLElement) || !target.matches("[data-grid-cell-editor]")) {
    return;
  }
  if (event.relatedTarget instanceof Node && cellRef.value?.contains(event.relatedTarget)) {
    return;
  }
  void nextTick(() => {
    const active = document.activeElement;
    if (!active || active === document.body) {
      cellRef.value?.focus();
    }
  });
}

function onKeydown(event: KeyboardEvent): void {
  if (event.defaultPrevented || isInteractive(event.target)) {
    return;
  }
  grid.onCellKeydown(event, props.rowIndex, props.columnIndex);
}

function onContextMenu(event: MouseEvent): void {
  if (isInteractive(event.target)) {
    return;
  }
  if (grid.openContextMenu(event, props.rowIndex, props.columnIndex)) {
    event.preventDefault();
    cellRef.value?.focus();
  }
}

function onClick(event: MouseEvent): void {
  const position = { rowIndex: props.rowIndex, colIndex: props.columnIndex };
  grid.setFocus(position);
  if (isInteractive(event.target)) {
    return;
  }
  cellRef.value?.focus();
  if (!isInlineTrigger(event.target)) {
    props.rowClick?.({ event, row: props.row, rowId: props.rowId, rowIndex: props.rowIndex });
  }
  if (grid.selectionMode.value === "row") {
    if (event.shiftKey) {
      grid.selectRow(props.rowId, { range: true });
    } else if (event.ctrlKey || event.metaKey) {
      grid.toggleRow(props.rowId);
    } else {
      grid.selectRow(props.rowId);
    }
  }
}

onBeforeUnmount(stopDrag);
</script>

<template>
  <div
    ref="cellRef"
    role="gridcell"
    :aria-colindex="columnIndex + 1"
    :aria-rowindex="rowAriaIndex"
    :aria-selected="grid.selectionMode.value !== 'none' ? (selected ? 'true' : 'false') : undefined"
    :tabindex="active ? 0 : -1"
    :data-grid-cell="`${rowIndex}:${columnIndex}`"
    :data-grid-column="column.id"
    class="data-grid-cell focus-visible:ring-primary relative outline-none focus-visible:ring-2 focus-visible:ring-inset"
    :class="[alignClass, densityClass, pinnedClass, selectedClass, editingClass]"
    :style="pinnedStyle"
    @focus="onFocus"
    @focusout="onFocusOut"
    @keydown="onKeydown"
    @pointerdown="onPointerDown"
    @click="onClick"
    @contextmenu="onContextMenu">
    <slot v-bind="slotProps" />
  </div>
</template>
