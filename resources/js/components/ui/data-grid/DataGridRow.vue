<script setup lang="ts" generic="T">
import { computed, type StyleValue } from "vue";

import { t } from "@/i18n/id";
import { useDataGridContext } from "@/lib/data-grid/context";
import { dataGridRowAriaIndex } from "@/lib/data-grid/headerGroups";
import { columnValue } from "@/lib/data-grid/rowModel";
import type {
  DataGridColumn,
  DataGridRowClass,
  DataGridRowClickEvent,
  DataGridRowDropPosition,
} from "@/lib/data-grid/types";
import { icons } from "@/lib/icons";

import DataGridCell from "./DataGridCell.vue";
import DataGridRowDragHandle from "./DataGridRowDragHandle.vue";

const props = withDefaults(
  defineProps<{
    row: T;
    rowIndex: number;
    rowId: string;
    depth?: number;
    hasChildren?: boolean;
    expanded?: boolean;
    toggleExpanded?: () => void;
    showDefaultExpander?: boolean;
    rowClick?: (event: DataGridRowClickEvent<T>) => void;
    ariaRowIndex?: number;
    cellClass?: (row: T, column: DataGridColumn<T>, index: number) => DataGridRowClass;
    cellStyle?: (row: T, column: DataGridColumn<T>, index: number) => StyleValue;
  }>(),
  { depth: 0, hasChildren: false, expanded: false, showDefaultExpander: true },
);

const grid = useDataGridContext<T>();
const rowSelected = computed(() => grid.selectionMode.value === "row" && grid.isRowSelected(props.rowId));
const rowAriaIndex = computed(
  () => props.ariaRowIndex ?? dataGridRowAriaIndex(props.rowIndex, grid.headerRowCount.value),
);
const indentStyle = computed(() =>
  props.showDefaultExpander && props.depth > 0 ? { paddingLeft: `${props.depth * 0.75}rem` } : undefined,
);
const dragging = computed(() => grid.draggingRowId.value === props.rowId);
const dropPosition = computed<DataGridRowDropPosition | null>(() => {
  const target = grid.rowDropTarget.value;
  return target?.rowId === props.rowId ? target.position : null;
});
const dropClass = computed(() => {
  if (dropPosition.value === "before") {
    return "data-grid-row-drop-before";
  }
  if (dropPosition.value === "after") {
    return "data-grid-row-drop-after";
  }
  return "";
});

function positionFromEvent(event: DragEvent): DataGridRowDropPosition {
  const rect = (event.currentTarget as HTMLElement).getBoundingClientRect();
  return event.clientY < rect.top + rect.height / 2 ? "before" : "after";
}

function onDragOver(event: DragEvent): void {
  const activeId = grid.draggingRowId.value;
  if (!activeId || activeId === props.rowId) {
    return;
  }
  const position = positionFromEvent(event);
  if (!grid.canDropRow(activeId, props.rowId, position)) {
    return;
  }
  event.preventDefault();
  if (event.dataTransfer) {
    event.dataTransfer.dropEffect = "move";
  }
  const current = grid.rowDropTarget.value;
  if (current?.rowId !== props.rowId || current.position !== position) {
    grid.setRowDropTarget({ rowId: props.rowId, position });
  }
}

function onDragLeave(event: DragEvent): void {
  const current = event.currentTarget as HTMLElement;
  if (event.relatedTarget instanceof Node && current.contains(event.relatedTarget)) {
    return;
  }
  if (grid.rowDropTarget.value?.rowId === props.rowId) {
    grid.setRowDropTarget(null);
  }
}

function onDrop(event: DragEvent): void {
  const activeId = grid.draggingRowId.value ?? event.dataTransfer?.getData("application/x-data-grid-row") ?? "";
  if (activeId) {
    event.preventDefault();
    const target = grid.rowDropTarget.value;
    const position = target?.rowId === props.rowId ? target.position : positionFromEvent(event);
    if (activeId !== props.rowId && grid.canDropRow(activeId, props.rowId, position)) {
      grid.moveRow(activeId, props.rowId, position);
    }
  }
  grid.setDraggingRow(null);
  grid.setRowDropTarget(null);
}
</script>

<template>
  <div
    role="row"
    :aria-rowindex="rowAriaIndex"
    :data-row-id="rowId"
    :data-depth="props.depth"
    :aria-selected="grid.selectionMode.value === 'row' ? (rowSelected ? 'true' : 'false') : undefined"
    class="data-grid-row group border-default grid border-b"
    :class="[rowSelected ? 'bg-primary/10' : 'hover:bg-elevated/40', { 'data-grid-dragging': dragging }, dropClass]"
    :style="{ gridTemplateColumns: 'var(--data-grid-columns)' }"
    @dragover="onDragOver"
    @dragleave="onDragLeave"
    @drop="onDrop">
    <DataGridCell
      v-for="(column, columnIndex) in grid.columns.value"
      :key="column.id"
      :row="row"
      :row-index="rowIndex"
      :column="column"
      :column-index="columnIndex"
      :row-id="rowId"
      :value="columnValue(row, column)"
      :depth="props.depth"
      :has-children="props.hasChildren"
      :expanded="props.expanded"
      :toggle-expanded="props.toggleExpanded"
      :row-click="props.rowClick"
      :aria-row-index="rowAriaIndex"
      :class="props.cellClass?.(row, column, columnIndex)"
      :style="props.cellStyle?.(row, column, columnIndex)">
      <template #default="cellProps">
        <span
          v-if="
            columnIndex === 0 && ((grid.hasRowHierarchy.value && props.showDefaultExpander) || grid.rowReorder.value)
          "
          class="flex min-w-0 items-center gap-1"
          :style="indentStyle">
          <DataGridRowDragHandle v-if="grid.rowReorder.value" :row-id="rowId" :locked="grid.isRowLocked(rowId)" />
          <UButton
            v-if="grid.hasRowHierarchy.value && props.showDefaultExpander && props.hasChildren"
            :icon="props.expanded ? icons.chevronDown : icons.next"
            color="neutral"
            variant="ghost"
            size="xs"
            class="shrink-0"
            :aria-expanded="props.expanded ? 'true' : 'false'"
            :aria-label="props.expanded ? t('dataGrid.collapseRow') : t('dataGrid.expandRow')"
            @click.stop="props.toggleExpanded?.()" />
          <span
            v-else-if="grid.hasRowHierarchy.value && props.showDefaultExpander"
            class="size-4 shrink-0"
            aria-hidden="true" />
          <span class="min-w-0 flex-1">
            <slot :name="`cell-${column.id}`" v-bind="cellProps">
              {{ columnValue(row, column) ?? "" }}
            </slot>
          </span>
        </span>
        <slot v-else :name="`cell-${column.id}`" v-bind="cellProps">
          {{ columnValue(row, column) ?? "" }}
        </slot>
      </template>
    </DataGridCell>
  </div>
</template>
