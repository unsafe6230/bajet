<script setup lang="ts">
import { computed } from "vue";

import { useDataGridContext } from "@/lib/data-grid/context";
import { sortDirectionFor } from "@/lib/data-grid/rowModel";
import type { DataGridColumn } from "@/lib/data-grid/types";
import { icons } from "@/lib/icons";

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

function onSort(event: MouseEvent): void {
  grid.toggleSort(props.column.id, { multi: event.shiftKey });
}
</script>

<template>
  <div
    role="columnheader"
    :aria-colindex="columnIndex + 1"
    :aria-sort="column.sortable ? ariaSort : undefined"
    class="data-grid-header-cell text-muted min-w-0"
    :class="alignClass">
    <UButton
      v-if="column.sortable"
      color="neutral"
      variant="ghost"
      block
      class="rounded-none font-medium"
      :class="[densityClass, justifyClass]"
      @click="onSort">
      <span class="truncate"><slot>{{ column.header }}</slot></span>
      <UIcon :name="sortIcon" class="size-3.5 shrink-0" aria-hidden="true" />
    </UButton>
    <span v-else class="block min-w-0 truncate font-medium" :class="densityClass">
      <slot>{{ column.header }}</slot>
    </span>
  </div>
</template>
