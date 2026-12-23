<script setup lang="ts" generic="T">
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  provide,
  ref,
  shallowRef,
  useSlots,
  watch,
  type StyleValue,
} from "vue";

import { DATA_GRID_CONTEXT, type DataGridContext, type DataGridDropTarget } from "@/lib/data-grid/context";
import {
  dataGridHeaderRowCount,
  dataGridRowAriaIndex,
  resolveHeaderGroups,
  type ResolvedHeaderGroup,
} from "@/lib/data-grid/headerGroups";
import { clampColumnWidth, cssLength, numericLength } from "@/lib/data-grid/layout";
import { columnValue } from "@/lib/data-grid/rowModel";
import type {
  DataGridCellEvent,
  DataGridCellSlotProps,
  DataGridClipboardEvent,
  DataGridColumn,
  DataGridColumnGroup,
  DataGridColumnLayout,
  DataGridContextMenuEvent,
  DataGridContextMenuSlotProps,
  DataGridDensity,
  DataGridEditCancelEvent,
  DataGridEditCommitEvent,
  DataGridEditingCell,
  DataGridEditErrorEvent,
  DataGridExpandedState,
  DataGridFocus,
  DataGridGetRowId,
  DataGridRowClass,
  DataGridRowClickEvent,
  DataGridRowDropPosition,
  DataGridRowDropTarget,
  DataGridRowId,
  DataGridRowNode,
  DataGridRowReorderEvent,
  DataGridSelection,
  DataGridSelectionMode,
  DataGridSort,
} from "@/lib/data-grid/types";
import { useDataGrid } from "@/lib/data-grid/useDataGrid";
import { DEFAULT_OVERSCAN, DEFAULT_ROW_HEIGHT, rowIndexToOffset, useDataGridVirtual } from "@/lib/data-grid/virtual";
import { icons } from "@/lib/icons";

import DataGridContextMenu from "./DataGridContextMenu.vue";
import DataGridEmpty from "./DataGridEmpty.vue";
import DataGridFooter from "./DataGridFooter.vue";
import DataGridHeader from "./DataGridHeader.vue";
import DataGridLoading from "./DataGridLoading.vue";
import DataGridRow from "./DataGridRow.vue";
import DataGridToolbar from "./DataGridToolbar.vue";

defineSlots<{
  [key: `cell-${string}`]: (props: DataGridCellSlotProps<T>) => unknown;
  [key: `header-${string}`]: (props: Record<string, unknown>) => unknown;
  toolbar?: (props: Record<string, unknown>) => unknown;
  loading?: () => unknown;
  empty?: () => unknown;
  expanded?: (props: Record<string, unknown>) => unknown;
  footer?: (props: Record<string, unknown>) => unknown;
  "mobile-card"?: (props: Record<string, unknown>) => unknown;
  "mobile-loading"?: (props: { rowCount: number }) => unknown;
  "mobile-empty"?: () => unknown;
  "context-menu"?: (props: DataGridContextMenuSlotProps<T>) => unknown;
}>();

const props = withDefaults(
  defineProps<{
    rows: readonly T[];
    columns: readonly DataGridColumn<T>[];
    getRowId: DataGridGetRowId<T>;
    loading?: boolean;
    density?: DataGridDensity;
    sort?: DataGridSort;
    gridId?: string;
    columnLayout?: DataGridColumnLayout;
    defaultColumnLayout?: Partial<DataGridColumnLayout>;
    columnResizeLabel?: string;
    emptyText?: string;
    ariaLabel?: string;
    stickyHeader?: boolean;
    stickyFooter?: boolean;
    fill?: boolean;
    showDefaultExpander?: boolean;
    virtual?: boolean;
    rowHeight?: number;
    overscan?: number;
    height?: number | string;
    maxHeight?: number | string;
    manualSorting?: boolean;
    totalRows?: number;
    selectionMode?: DataGridSelectionMode;
    selection?: DataGridSelection;
    defaultSelection?: Partial<DataGridSelection>;
    headerGroups?: DataGridColumnGroup[];
    rowClass?: (row: T, index: number) => DataGridRowClass;
    rowStyle?: (row: T, index: number) => StyleValue;
    cellClass?: (row: T, column: DataGridColumn<T>, index: number) => DataGridRowClass;
    cellStyle?: (row: T, column: DataGridColumn<T>, index: number) => StyleValue;
    editing?: DataGridEditingCell | null;
    defaultEditing?: DataGridEditingCell | null;
    contextMenu?: boolean;
    contextMenuLabel?: string;
    getSubRows?: (row: T) => readonly T[] | undefined;
    expanded?: DataGridExpandedState;
    defaultExpanded?: DataGridExpandedState;
    rowReorder?: boolean;
    lockedRowIds?: readonly DataGridRowId[];
    canReorderRow?: (context: {
      row: T;
      rowId: DataGridRowId;
      targetRow: T;
      targetId: DataGridRowId;
      position: DataGridRowDropPosition;
    }) => boolean;
  }>(),
  {
    loading: false,
    stickyHeader: true,
    stickyFooter: true,
    fill: false,
    showDefaultExpander: true,
    contextMenu: false,
    virtual: false,
    rowHeight: DEFAULT_ROW_HEIGHT,
    overscan: DEFAULT_OVERSCAN,
    manualSorting: false,
  },
);

const emit = defineEmits<{
  "update:sort": [sort: DataGridSort];
  "update:density": [density: DataGridDensity];
  "update:column-layout": [layout: DataGridColumnLayout];
  "column-layout-change": [layout: DataGridColumnLayout];
  sort: [sort: DataGridSort];
  density: [density: DataGridDensity];
  "cell-activate": [cell: DataGridCellEvent<T>];
  "cell-cancel": [cell: DataGridCellEvent<T>];
  "focus-change": [focus: DataGridFocus];
  "update:selection": [selection: DataGridSelection];
  "selection-change": [selection: DataGridSelection];
  copy: [event: DataGridClipboardEvent];
  paste: [event: DataGridClipboardEvent];
  "update:editing": [editing: DataGridEditingCell | null];
  "editing-change": [editing: DataGridEditingCell | null];
  "edit-start": [event: DataGridEditCommitEvent<T>];
  "edit-commit": [event: DataGridEditCommitEvent<T>];
  "edit-cancel": [event: DataGridEditCancelEvent<T>];
  "edit-error": [event: DataGridEditErrorEvent<T>];
  "context-menu": [event: DataGridContextMenuEvent<T>];
  "update:expanded": [state: DataGridExpandedState];
  "expanded-change": [state: DataGridExpandedState];
  "row-reorder": [event: DataGridRowReorderEvent<T>];
  "row-click": [event: DataGridRowClickEvent<T>];
}>();

const root = ref<HTMLElement | null>(null);
const draggingColumnId = ref<string | null>(null);
const dropTarget = ref<DataGridDropTarget | null>(null);
const draggingRowId = ref<string | null>(null);
const rowDropTarget = ref<DataGridRowDropTarget | null>(null);
const scrollRef = ref<HTMLElement | null>(null);
const rowScrollTop = ref(0);
const rowViewportHeight = ref(0);
const measuredHeaderHeight = ref(0);
const measuredFooterHeight = ref(0);
let scrollFrame: number | null = null;
let resizeObserver: ResizeObserver | null = null;

const grid = useDataGrid<T>({
  rows: () => props.rows,
  columns: () => props.columns,
  getRowId: props.getRowId,
  sort: () => props.sort,
  density: () => props.density,
  manualSorting: () => props.manualSorting,
  totalRows: () => props.totalRows,
  virtual: () => props.virtual,
  rowHeight: () => props.rowHeight,
  overscan: () => props.overscan,
  gridId: props.gridId,
  columnLayout: () => props.columnLayout,
  defaultColumnLayout: props.defaultColumnLayout,
  selectionMode: () => props.selectionMode,
  selection: () => props.selection,
  defaultSelection: props.defaultSelection,
  onSortChange: (sort) => {
    emit("update:sort", sort);
    emit("sort", sort);
  },
  onDensityChange: (density) => {
    emit("update:density", density);
    emit("density", density);
  },
  onColumnLayoutChange: (layout) => {
    emit("update:column-layout", layout);
    emit("column-layout-change", layout);
  },
  onCellActivate: (cell) => emit("cell-activate", cell),
  onCellCancel: (cell) => emit("cell-cancel", cell),
  onFocusChange: (focus) => emit("focus-change", focus),
  onSelectionChange: (selection) => {
    emit("update:selection", selection);
    emit("selection-change", selection);
  },
  onCopy: (event) => {
    emit("copy", event);
    void writeClipboardText(event.text);
  },
  onPaste: (event) => emit("paste", event),
  editing: () => props.editing,
  defaultEditing: props.defaultEditing,
  onEditingChange: (editing) => {
    emit("update:editing", editing);
    emit("editing-change", editing);
  },
  onEditStart: (event) => emit("edit-start", event),
  onEditCommit: (event) => emit("edit-commit", event),
  onEditCancel: (event) => emit("edit-cancel", event),
  onEditError: (event) => emit("edit-error", event),
  getSubRows: props.getSubRows,
  expanded: () => props.expanded,
  defaultExpanded: props.defaultExpanded,
  onExpandedChange: (state) => {
    emit("update:expanded", state);
    emit("expanded-change", state);
  },
  rowReorder: () => props.rowReorder,
  lockedRowIds: () => props.lockedRowIds,
  canReorderRow: props.canReorderRow,
  onRowReorder: (event) => emit("row-reorder", event as DataGridRowReorderEvent<T>),
});

async function writeClipboardText(text: string): Promise<void> {
  if (typeof navigator === "undefined" || !navigator.clipboard?.writeText) {
    return;
  }
  try {
    await navigator.clipboard.writeText(text);
  } catch {
    return;
  }
}

function isEditableTarget(target: EventTarget | null): boolean {
  return target instanceof Element && target.closest("input, textarea, select, [contenteditable='true']") !== null;
}

function onRootCopy(event: ClipboardEvent): void {
  if (grid.selectionMode.value === "none" || isEditableTarget(event.target)) {
    return;
  }
  const payload = grid.copySelection();
  if (!payload) {
    return;
  }
  event.clipboardData?.setData("text/plain", payload.text);
  event.preventDefault();
}

function onRootPaste(event: ClipboardEvent): void {
  if (grid.selectionMode.value === "none" || isEditableTarget(event.target)) {
    return;
  }
  const text = event.clipboardData?.getData("text/plain") ?? "";
  if (!text) {
    return;
  }
  const payload = grid.pasteText(text);
  if (!payload) {
    return;
  }
  event.preventDefault();
}

function measureViewport(): void {
  const element = scrollRef.value;
  if (!element) {
    return;
  }
  const header = element.querySelector<HTMLElement>("[data-grid-header]");
  const footer = element.querySelector<HTMLElement>("[data-grid-footer]");
  measuredHeaderHeight.value = header?.offsetHeight ?? 0;
  measuredFooterHeight.value = footer?.offsetHeight ?? 0;
  const stickyHeaderHeight = props.stickyHeader ? measuredHeaderHeight.value : 0;
  const stickyFooterHeight = props.stickyFooter ? measuredFooterHeight.value : 0;
  rowScrollTop.value = props.stickyHeader
    ? element.scrollTop
    : Math.max(0, element.scrollTop - measuredHeaderHeight.value);
  rowViewportHeight.value = Math.max(0, element.clientHeight - stickyHeaderHeight - stickyFooterHeight);
}

function scheduleViewportMeasure(): void {
  if (scrollFrame !== null) {
    return;
  }
  if (typeof requestAnimationFrame !== "function") {
    measureViewport();
    return;
  }
  scrollFrame = requestAnimationFrame(() => {
    scrollFrame = null;
    measureViewport();
  });
}

function ensureRowVisible(rowIndex: number): void {
  if (!virtualActive.value) {
    return;
  }
  const element = scrollRef.value;
  if (!element) {
    return;
  }
  const rowHeight = grid.rowHeight.value;
  const rowTop = rowIndexToOffset(rowIndex, rowHeight, grid.rowCount.value);
  const rowBottom = rowTop + rowHeight;
  const headerHeight = props.stickyHeader ? measuredHeaderHeight.value : 0;
  const footerHeight = props.stickyFooter ? measuredFooterHeight.value : 0;
  const viewportHeight = Math.max(0, element.clientHeight - headerHeight - footerHeight);
  const viewTop = props.stickyHeader ? element.scrollTop : Math.max(0, element.scrollTop - measuredHeaderHeight.value);
  let nextScrollTop = element.scrollTop;
  if (rowTop < viewTop) {
    nextScrollTop = props.stickyHeader ? rowTop : rowTop + measuredHeaderHeight.value;
  } else if (rowBottom > viewTop + viewportHeight) {
    const target = Math.max(0, rowBottom - viewportHeight);
    nextScrollTop = props.stickyHeader ? target : target + measuredHeaderHeight.value;
  }
  if (nextScrollTop !== element.scrollTop) {
    element.scrollTop = nextScrollTop;
    measureViewport();
  }
}

function focusGridCell(rowIndex: number, colIndex: number): void {
  ensureRowVisible(rowIndex);
  void nextTick(() => focusCellElement(rowIndex, colIndex));
}

function focusCellElement(rowIndex: number, colIndex: number): void {
  const selector = `[data-grid-cell="${rowIndex}:${colIndex}"]`;
  root.value?.querySelector<HTMLElement>(selector)?.focus();
}

function handleCellKeydown(event: KeyboardEvent, rowIndex: number, colIndex: number): void {
  const result = grid.handleKeydown(event, { rowIndex, colIndex });
  if (!result) {
    return;
  }
  if (result.preventDefault) {
    event.preventDefault();
  }
  if (result.action === "focus" || (result.action === "tab" && result.leavesGrid !== true)) {
    focusGridCell(result.focus.rowIndex, result.focus.colIndex);
  }
}

function measureContentWidth(element: HTMLElement): number {
  const previousWidth = element.style.width;
  const previousMinWidth = element.style.minWidth;
  const previousMaxWidth = element.style.maxWidth;
  element.style.width = "max-content";
  element.style.minWidth = "0";
  element.style.maxWidth = "none";
  const width = element.getBoundingClientRect().width;
  element.style.width = previousWidth;
  element.style.minWidth = previousMinWidth;
  element.style.maxWidth = previousMaxWidth;
  return width;
}

function autoFitColumn(columnId: string): void {
  const container = root.value;
  const column = grid.allColumns.value.find((entry) => entry.id === columnId);
  if (!container || !column) {
    return;
  }
  const elements = Array.from(
    container.querySelectorAll<HTMLElement>("[data-grid-header-cell], [data-grid-column]"),
  ).filter((element) => element.dataset.gridHeaderCell === columnId || element.dataset.gridColumn === columnId);
  if (elements.length === 0) {
    return;
  }
  const measured = elements.reduce((max, element) => Math.max(max, measureContentWidth(element)), 0);
  if (measured <= 0) {
    return;
  }
  const min = numericLength(column.minWidth) ?? 64;
  const max = numericLength(column.maxWidth) ?? 1200;
  grid.setColumnWidth(columnId, Math.ceil(clampColumnWidth(measured, min, max)));
}

const headerGroups = computed<readonly ResolvedHeaderGroup[]>(() => {
  const groups = props.headerGroups;
  if (!groups || groups.length === 0) {
    return [];
  }
  const visibleIds = new Set(grid.columns.value.map((column) => column.id));
  const hasActiveGroup = groups.some((group) => group.columns.some((id) => visibleIds.has(id)));
  return hasActiveGroup ? resolveHeaderGroups(grid.columns.value, groups) : [];
});
const headerRowCount = computed(() => dataGridHeaderRowCount(headerGroups.value));

const slots = useSlots();
const virtualActive = computed(() => grid.virtual.value && !grid.hasRowHierarchy.value && !slots.expanded);
const { virtualWindow } = useDataGridVirtual({
  scrollTop: rowScrollTop,
  viewportHeight: rowViewportHeight,
  rowCount: () => grid.rowCount.value,
  rowHeight: () => grid.rowHeight.value,
  overscan: () => grid.overscan.value,
});
const scrollContainerStyle = computed<StyleValue>(() => {
  const style: Record<string, string> = {};
  if (props.height !== undefined) {
    style.height = cssLength(props.height);
  }
  if (props.maxHeight !== undefined) {
    style.maxHeight = cssLength(props.maxHeight);
  }
  return style;
});

onMounted(() => {
  const element = scrollRef.value;
  if (!element) {
    return;
  }
  element.addEventListener("scroll", scheduleViewportMeasure, { passive: true });
  measureViewport();
  if (typeof ResizeObserver !== "undefined") {
    resizeObserver = new ResizeObserver(() => measureViewport());
    resizeObserver.observe(element);
  } else if (typeof window !== "undefined") {
    window.addEventListener("resize", measureViewport);
  }
});

onBeforeUnmount(() => {
  scrollRef.value?.removeEventListener("scroll", scheduleViewportMeasure);
  resizeObserver?.disconnect();
  resizeObserver = null;
  if (typeof window !== "undefined") {
    window.removeEventListener("resize", measureViewport);
  }
  if (scrollFrame !== null && typeof cancelAnimationFrame === "function") {
    cancelAnimationFrame(scrollFrame);
    scrollFrame = null;
  }
});

watch(
  () => [
    props.height,
    props.maxHeight,
    props.virtual,
    props.stickyHeader,
    props.stickyFooter,
    grid.density.value,
    grid.rowCount.value,
  ],
  () => {
    void nextTick(measureViewport);
  },
);
const contextMenuState = shallowRef<DataGridContextMenuEvent<T> | null>(null);
const contextMenuEnabled = computed(() => props.contextMenu || Boolean(slots["context-menu"]));

function preserveOrSelectContextCell(cell: DataGridCellEvent<T>): void {
  const mode = grid.selectionMode.value;
  if (mode === "cell" || mode === "range") {
    if (!grid.isCellSelected(cell.rowIndex, cell.colIndex, cell.rowId)) {
      grid.selectCell({ rowIndex: cell.rowIndex, colIndex: cell.colIndex });
    }
    return;
  }
  if (mode === "row" && !grid.isRowSelected(cell.rowId)) {
    grid.selectRow(cell.rowId);
  }
}

function openContextMenu(event: MouseEvent, rowIndex: number, colIndex: number): boolean {
  if (!contextMenuEnabled.value) {
    return false;
  }
  const cell = grid.cellEventAt(rowIndex, colIndex);
  if (!cell) {
    return false;
  }
  grid.setFocus({ rowIndex, colIndex });
  preserveOrSelectContextCell(cell);
  const menuEvent: DataGridContextMenuEvent<T> = {
    ...cell,
    columnIndex: cell.colIndex,
    x: event.clientX,
    y: event.clientY,
  };
  contextMenuState.value = menuEvent;
  emit("context-menu", menuEvent);
  return true;
}

function closeContextMenu(restoreFocus = true): void {
  const current = contextMenuState.value;
  if (!current) {
    return;
  }
  contextMenuState.value = null;
  if (!restoreFocus) {
    return;
  }
  void nextTick(() => focusGridCell(current.rowIndex, current.colIndex));
}

function contextMenuStartEdit(initialValue?: unknown): boolean {
  const current = contextMenuState.value;
  if (!current) {
    return false;
  }
  const target = { rowId: current.rowId, columnId: current.column.id };
  closeContextMenu(false);
  return grid.startEdit(target, initialValue);
}

const context: DataGridContext<T> = {
  ...grid,
  loading: computed(() => props.loading),
  stickyHeader: computed(() => props.stickyHeader),
  stickyFooter: computed(() => props.stickyFooter),
  headerGroups,
  headerRowCount,
  draggingColumnId,
  dropTarget,
  draggingRowId,
  rowDropTarget,
  columnResizeLabel: computed(() => props.columnResizeLabel),
  onCellKeydown: handleCellKeydown,
  openContextMenu,
  focusCellElement,
  autoFitColumn,
  setDraggingColumn: (columnId) => {
    draggingColumnId.value = columnId;
  },
  setDropTarget: (target) => {
    dropTarget.value = target;
  },
  setDraggingRow: (rowId) => {
    draggingRowId.value = rowId;
  },
  setRowDropTarget: (target) => {
    rowDropTarget.value = target;
  },
};

provide(DATA_GRID_CONTEXT, context as unknown as DataGridContext<unknown>);

function handleRowClick(event: DataGridRowClickEvent<T>): void {
  emit("row-click", event);
}

const renderedRows = computed(() => {
  const hasExpandedSlot = Boolean(slots.expanded);
  let detailCount = 0;
  return grid.rowNodes.value.map((node: DataGridRowNode<T>) => {
    const rowAriaIndex = dataGridRowAriaIndex(node.rowIndex, headerRowCount.value) + detailCount;
    const showDetail = hasExpandedSlot && node.hasChildren && node.expanded;
    const detailAriaIndex = showDetail ? rowAriaIndex + 1 : null;
    if (showDetail) {
      detailCount += 1;
    }
    return { node, rowAriaIndex, detailAriaIndex };
  });
});
const visibleRows = computed(() => {
  if (!virtualActive.value) {
    return renderedRows.value;
  }
  const { startIndex, endIndex } = virtualWindow.value;
  return renderedRows.value.slice(startIndex, endIndex);
});

function rowStyleFor(node: DataGridRowNode<T>): StyleValue {
  const custom = props.rowStyle?.(node.row, node.rowIndex);
  if (!virtualActive.value) {
    return custom;
  }
  return [custom, { height: `${grid.rowHeight.value}px` }];
}

const ariaRowCount = computed(
  () =>
    headerRowCount.value +
    grid.totalRows.value +
    renderedRows.value.filter((entry) => entry.detailAriaIndex !== null).length,
);
const skeletonRows = computed(() => Math.max(grid.rowCount.value, 5));
</script>

<template>
  <div
    ref="root"
    class="data-grid flex min-w-0 flex-col"
    :class="props.fill ? 'min-h-0' : ''"
    :data-density="grid.density.value"
    @copy="onRootCopy"
    @paste="onRootPaste">
    <DataGridToolbar v-if="$slots.toolbar">
      <slot
        name="toolbar"
        :density="grid.density.value"
        :sort="grid.sort.value"
        :rows="grid.sortedRows.value"
        :columns="grid.columns.value"
        :row-count="grid.rowCount.value"
        :total-rows="grid.totalRows.value"
        :layout="grid.columnLayout.value"
        :selection="grid.selection.value"
        :selection-mode="grid.selectionMode.value"
        :select-all="grid.selectAll"
        :clear-selection="grid.clearSelection"
        :is-row-selected="grid.isRowSelected"
        :set-density="grid.setDensity" />
    </DataGridToolbar>
    <div :class="[$slots['mobile-card'] ? 'hidden lg:block' : '', props.fill ? 'flex min-h-0 flex-1 flex-col' : '']">
      <div
        ref="scrollRef"
        data-grid-scroll
        class="relative overflow-auto"
        :class="props.fill ? 'min-h-0 flex-1' : ''"
        :style="scrollContainerStyle">
        <div
          role="grid"
          :aria-label="props.ariaLabel"
          :aria-rowcount="ariaRowCount"
          :aria-colcount="grid.columnCount.value"
          :aria-multiselectable="grid.selectionMode.value !== 'none' ? true : undefined"
          :aria-busy="props.loading ? 'true' : undefined"
          :style="grid.gridStyle.value"
          class="border-default bg-default w-full border-y">
          <DataGridHeader>
            <template v-for="group in headerGroups" :key="group.id" #[`header-group-${group.id}`]>
              <slot :name="`header-group-${group.id}`" :group="group">
                {{ group.header }}
              </slot>
            </template>
            <template v-for="(column, index) in grid.columns.value" :key="column.id" #[`header-${column.id}`]>
              <slot :name="`header-${column.id}`" :column="column" :column-index="index" :index="index">
                {{ column.header }}
              </slot>
            </template>
          </DataGridHeader>
          <template v-if="props.loading">
            <slot name="loading">
              <DataGridLoading :row-count="skeletonRows" />
            </slot>
          </template>
          <DataGridEmpty v-else-if="grid.sortedRows.value.length === 0" :text="props.emptyText">
            <template v-if="$slots.empty" #default>
              <slot name="empty" />
            </template>
          </DataGridEmpty>
          <div v-else role="rowgroup">
            <div
              v-if="virtualActive && virtualWindow.topOffset > 0"
              role="presentation"
              aria-hidden="true"
              :style="{ height: `${virtualWindow.topOffset}px` }" />
            <template v-for="entry in visibleRows" :key="entry.node.rowId">
              <DataGridRow
                :row="entry.node.row"
                :row-index="entry.node.rowIndex"
                :row-id="entry.node.rowId"
                :depth="entry.node.depth"
                :show-default-expander="props.showDefaultExpander"
                :has-children="entry.node.hasChildren"
                :expanded="entry.node.expanded"
                :toggle-expanded="() => grid.toggleRowExpanded(entry.node.rowId)"
                :row-click="handleRowClick"
                :aria-row-index="entry.rowAriaIndex"
                :class="props.rowClass?.(entry.node.row, entry.node.rowIndex)"
                :style="rowStyleFor(entry.node)"
                :cell-class="props.cellClass"
                :cell-style="props.cellStyle">
                <template v-for="column in grid.columns.value" :key="column.id" #[`cell-${column.id}`]="cellProps">
                  <slot :name="`cell-${column.id}`" v-bind="cellProps">
                    {{ columnValue(entry.node.row, column) ?? "" }}
                  </slot>
                </template>
              </DataGridRow>
              <div
                v-if="entry.detailAriaIndex !== null"
                role="row"
                :aria-rowindex="entry.detailAriaIndex"
                :data-grid-detail-for="entry.node.rowId"
                class="data-grid-detail-row border-default border-b">
                <div role="gridcell" aria-colindex="1" :aria-colspan="grid.columnCount.value" class="px-3 py-2">
                  <slot
                    name="expanded"
                    :row="entry.node.row"
                    :row-id="entry.node.rowId"
                    :row-index="entry.node.rowIndex"
                    :depth="entry.node.depth"
                    :expanded="entry.node.expanded"
                    :toggle-expanded="() => grid.toggleRowExpanded(entry.node.rowId)"
                    :close="() => grid.setRowExpanded(entry.node.rowId, false)" />
                </div>
              </div>
            </template>
            <div
              v-if="virtualActive && virtualWindow.bottomOffset > 0"
              role="presentation"
              aria-hidden="true"
              :style="{ height: `${virtualWindow.bottomOffset}px` }" />
          </div>
        </div>
        <DataGridFooter v-if="$slots.footer" :sticky="props.stickyFooter">
          <slot
            name="footer"
            :rows="grid.sortedRows.value"
            :row-count="grid.rowCount.value"
            :total-rows="grid.totalRows.value"
            :sort="grid.sort.value"
            :columns="grid.columns.value"
            :layout="grid.columnLayout.value"
            :selection="grid.selection.value"
            :selection-mode="grid.selectionMode.value"
            :select-all="grid.selectAll"
            :clear-selection="grid.clearSelection" />
        </DataGridFooter>
      </div>
    </div>
    <div v-if="$slots['mobile-card']" class="lg:hidden">
      <div v-if="props.loading" role="list" aria-busy="true" class="border-default bg-default border-y">
        <slot name="mobile-loading" :row-count="skeletonRows">
          <div
            v-for="index in skeletonRows"
            :key="index"
            role="listitem"
            class="border-default border-b px-3 py-3 last:border-b-0">
            <USkeleton class="h-4 w-2/3" />
            <USkeleton class="mt-2 h-3 w-1/2" />
          </div>
        </slot>
      </div>
      <div v-else-if="grid.sortedRows.value.length === 0" role="list" class="border-default bg-default border-y">
        <div role="listitem">
          <slot name="mobile-empty">
            <UEmpty :title="props.emptyText" :icon="icons.empty" size="sm" variant="naked" />
          </slot>
        </div>
      </div>
      <div v-else role="list" class="border-default bg-default border-y">
        <div
          v-for="node in grid.rowNodes.value"
          :key="node.rowId"
          role="listitem"
          :data-row-id="node.rowId"
          :data-depth="node.depth"
          class="border-default border-b px-3 py-3 last:border-b-0">
          <slot
            name="mobile-card"
            :row="node.row"
            :row-index="node.rowIndex"
            :row-id="node.rowId"
            :row-count="grid.rowCount.value"
            :total-rows="grid.totalRows.value"
            :depth="node.depth"
            :has-children="node.hasChildren"
            :expanded="node.expanded"
            :toggle-expanded="() => grid.toggleRowExpanded(node.rowId)"
            :columns="grid.columns.value"
            :layout="grid.columnLayout.value"
            :selection="grid.selection.value"
            :selection-mode="grid.selectionMode.value"
            :select-all="grid.selectAll"
            :clear-selection="grid.clearSelection"
            :editing="grid.editing.value"
            :edit-draft="grid.editDraft.value"
            :edit-error="grid.editError.value"
            :is-cell-editable="grid.isCellEditable"
            :start-edit="grid.startEdit"
            :set-edit-draft="grid.setEditDraft"
            :commit-edit="grid.commitEdit"
            :cancel-edit="grid.cancelEdit" />
        </div>
      </div>
    </div>
    <DataGridContextMenu
      :state="contextMenuState"
      :selection="grid.selection.value"
      :label="props.contextMenuLabel"
      @close="closeContextMenu">
      <template #default="{ close }">
        <slot
          v-if="contextMenuState"
          name="context-menu"
          :row="contextMenuState.row"
          :row-id="contextMenuState.rowId"
          :row-index="contextMenuState.rowIndex"
          :column="contextMenuState.column"
          :col-index="contextMenuState.colIndex"
          :column-index="contextMenuState.columnIndex"
          :value="contextMenuState.value"
          :x="contextMenuState.x"
          :y="contextMenuState.y"
          :selection="grid.selection.value"
          :is-editing="grid.isEditing(contextMenuState.rowId, contextMenuState.column.id)"
          :start-edit="contextMenuStartEdit"
          :close="close" />
      </template>
    </DataGridContextMenu>
  </div>
</template>
