<script setup lang="ts" generic="T">
import { computed, ref } from "vue";

import { useDataGridContext } from "@/lib/data-grid/context";
import { dataGridRowAriaIndex } from "@/lib/data-grid/headerGroups";
import type { DataGridColumn } from "@/lib/data-grid/types";

const props = defineProps<{
  row: T;
  rowIndex: number;
  column: DataGridColumn<T>;
  columnIndex: number;
  rowId: string;
  value: unknown;
}>();

const grid = useDataGridContext<T>();
const cellRef = ref<HTMLElement | null>(null);

const active = computed(() => grid.isActiveCell(props.rowIndex, props.columnIndex));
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
const pinnedClass = computed(() => (props.column.pinned ? "sticky z-10 bg-default" : ""));

function isInteractive(target: EventTarget | null): boolean {
  return (
    target instanceof Element && target.closest("input, textarea, select, button, a, [contenteditable='true']") !== null
  );
}

function onFocus(): void {
  grid.setFocus({ rowIndex: props.rowIndex, colIndex: props.columnIndex });
}

function onKeydown(event: KeyboardEvent): void {
  if (event.defaultPrevented || isInteractive(event.target)) {
    return;
  }
  grid.onCellKeydown(event, props.rowIndex, props.columnIndex);
}

function onClick(event: MouseEvent): void {
  grid.setFocus({ rowIndex: props.rowIndex, colIndex: props.columnIndex });
  if (!isInteractive(event.target)) {
    cellRef.value?.focus();
  }
}
</script>

<template>
  <div
    ref="cellRef"
    role="gridcell"
    :aria-colindex="columnIndex + 1"
    :aria-rowindex="dataGridRowAriaIndex(rowIndex, grid.headerRowCount.value)"
    :tabindex="active ? 0 : -1"
    :data-grid-cell="`${rowIndex}:${columnIndex}`"
    :data-grid-column="column.id"
    class="data-grid-cell focus-visible:ring-primary outline-none focus-visible:ring-2 focus-visible:ring-inset"
    :class="[alignClass, densityClass, pinnedClass]"
    :style="pinnedStyle"
    @focus="onFocus"
    @keydown="onKeydown"
    @click="onClick">
    <slot />
  </div>
</template>
