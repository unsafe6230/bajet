<script setup lang="ts">
import { computed } from "vue";

import { useDataGridContext } from "@/lib/data-grid/context";
import { numericLength } from "@/lib/data-grid/layout";
import { sortDirectionFor } from "@/lib/data-grid/rowModel";
import type { DataGridColumn } from "@/lib/data-grid/types";
import { icons } from "@/lib/icons";

import DataGridResizeHandle from "./DataGridResizeHandle.vue";

const props = defineProps<{ column: DataGridColumn; columnIndex: number }>();

const grid = useDataGridContext();

const direction = computed(() => sortDirectionFor(grid.sort.value, props.column.id));
const densityClass = computed(() => (grid.density.value === "compact" ? "px-2 py-1 text-xs" : "px-2 py-1.5 text-sm"));
const alignClass = computed(() => {
  if (props.column.align === "right") {
    return "text-right";
  }
  if (props.column.align === "center") {
    return "text-center";
  }
  return "text-left";
});
const justifyClass = computed(() => {
  if (props.column.align === "right") {
    return "justify-end";
  }
  if (props.column.align === "center") {
    return "justify-center";
  }
  return "justify-start";
});
const ariaSort = computed(() => {
  if (direction.value === "asc") {
    return "ascending";
  }
  if (direction.value === "desc") {
    return "descending";
  }
  return "none";
});
const sortIcon = computed(() => {
  if (direction.value === "asc") {
    return icons.up;
  }
  if (direction.value === "desc") {
    return icons.down;
  }
  return icons.chevronsUpDown;
});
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
const pinnedClass = computed(() => (props.column.pinned ? "sticky z-30 bg-default" : ""));
const resizable = computed(() => props.column.resizable !== false);
const reorderable = computed(() => grid.orderedColumns.value.length > 1);
const dragging = computed(() => grid.draggingColumnId.value === props.column.id);
const dropPosition = computed(() => {
  const target = grid.dropTarget.value;
  return target?.columnId === props.column.id ? target.position : null;
});
const dropClass = computed(() => {
  if (dropPosition.value === "before") {
    return "data-grid-reorder-before";
  }
  if (dropPosition.value === "after") {
    return "data-grid-reorder-after";
  }
  return "";
});
const handleWidth = computed(() => numericLength(props.column.width) ?? 0);
const minWidth = computed(() => numericLength(props.column.minWidth) ?? 64);
const maxWidth = computed(() => numericLength(props.column.maxWidth) ?? 1200);
const contentPadding = computed(() => (reorderable.value ? "pl-4" : ""));

function onSort(event: MouseEvent): void {
  grid.toggleSort(props.column.id, { multi: event.shiftKey });
}

function onDragStart(event: DragEvent): void {
  grid.setDraggingColumn(props.column.id);
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = "move";
    event.dataTransfer.setData("text/plain", props.column.id);
  }
}

function onDragEnd(): void {
  grid.setDraggingColumn(null);
  grid.setDropTarget(null);
}

function positionFromEvent(event: DragEvent): "before" | "after" {
  const rect = (event.currentTarget as HTMLElement).getBoundingClientRect();
  return event.clientX < rect.left + rect.width / 2 ? "before" : "after";
}

function onDragOver(event: DragEvent): void {
  const activeId = grid.draggingColumnId.value;
  if (!activeId || activeId === props.column.id) {
    return;
  }
  event.preventDefault();
  if (event.dataTransfer) {
    event.dataTransfer.dropEffect = "move";
  }
  const position = positionFromEvent(event);
  const current = grid.dropTarget.value;
  if (current?.columnId !== props.column.id || current.position !== position) {
    grid.setDropTarget({ columnId: props.column.id, position });
  }
}

function onDragLeave(event: DragEvent): void {
  const current = event.currentTarget as HTMLElement;
  if (event.relatedTarget instanceof Node && current.contains(event.relatedTarget)) {
    return;
  }
  if (grid.dropTarget.value?.columnId === props.column.id) {
    grid.setDropTarget(null);
  }
}

function onDrop(event: DragEvent): void {
  event.preventDefault();
  const activeId = grid.draggingColumnId.value ?? event.dataTransfer?.getData("text/plain") ?? "";
  const position =
    grid.dropTarget.value?.columnId === props.column.id ? grid.dropTarget.value.position : positionFromEvent(event);
  if (activeId && activeId !== props.column.id) {
    grid.moveColumn(activeId, props.column.id, position);
  }
  grid.setDraggingColumn(null);
  grid.setDropTarget(null);
}
</script>

<template>
  <div
    role="columnheader"
    :aria-colindex="columnIndex + 1"
    :aria-sort="column.sortable ? ariaSort : undefined"
    :data-grid-header-cell="column.id"
    class="data-grid-header-cell group text-muted relative min-w-0"
    :class="[alignClass, pinnedClass, dropClass, { 'data-grid-dragging': dragging }]"
    :style="pinnedStyle"
    @dragover="onDragOver"
    @dragleave="onDragLeave"
    @drop="onDrop">
    <span
      v-if="reorderable"
      draggable="true"
      aria-hidden="true"
      class="text-dimmed hover:text-highlighted absolute top-0 left-0 z-20 flex h-full w-3 cursor-grab items-center justify-center opacity-0 group-focus-within:opacity-100 group-hover:opacity-100"
      @dragstart="onDragStart"
      @dragend="onDragEnd"
      @click.stop>
      <UIcon :name="icons.drag" class="size-3.5" />
    </span>
    <UButton
      v-if="column.sortable"
      color="neutral"
      variant="ghost"
      block
      class="rounded-none font-medium"
      :class="[densityClass, justifyClass, contentPadding]"
      @click="onSort">
      <span class="truncate"><slot>{{ column.header }}</slot></span>
      <UIcon :name="sortIcon" class="size-3.5 shrink-0" aria-hidden="true" />
    </UButton>
    <span v-else class="block min-w-0 truncate font-medium" :class="[densityClass, contentPadding]">
      <slot>{{ column.header }}</slot>
    </span>
    <DataGridResizeHandle
      v-if="resizable"
      :column-id="column.id"
      :width="handleWidth"
      :min-width="minWidth"
      :max-width="maxWidth"
      :label="grid.columnResizeLabel.value ?? column.header" />
  </div>
</template>
