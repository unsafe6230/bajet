<script setup lang="ts" generic="T">
import type { StyleValue } from "vue";

import { useDataGridContext } from "@/lib/data-grid/context";
import { dataGridRowAriaIndex } from "@/lib/data-grid/headerGroups";
import { columnValue } from "@/lib/data-grid/rowModel";
import type { DataGridColumn, DataGridRowClass } from "@/lib/data-grid/types";

import DataGridCell from "./DataGridCell.vue";

const props = defineProps<{
  row: T;
  rowIndex: number;
  rowId: string;
  cellClass?: (row: T, column: DataGridColumn<T>, index: number) => DataGridRowClass;
  cellStyle?: (row: T, column: DataGridColumn<T>, index: number) => StyleValue;
}>();

const grid = useDataGridContext<T>();
</script>

<template>
  <div
    role="row"
    :aria-rowindex="dataGridRowAriaIndex(rowIndex, grid.headerRowCount.value)"
    :data-row-id="rowId"
    class="data-grid-row group border-default hover:bg-elevated/40 grid border-b"
    :style="{ gridTemplateColumns: 'var(--data-grid-columns)' }">
    <DataGridCell
      v-for="(column, columnIndex) in grid.columns.value"
      :key="column.id"
      :row="row"
      :row-index="rowIndex"
      :column="column"
      :column-index="columnIndex"
      :row-id="rowId"
      :value="columnValue(row, column)"
      :class="props.cellClass?.(row, column, columnIndex)"
      :style="props.cellStyle?.(row, column, columnIndex)">
      <slot
        :name="`cell-${column.id}`"
        :row="row"
        :row-index="rowIndex"
        :column="column"
        :column-index="columnIndex"
        :row-id="rowId"
        :value="columnValue(row, column)">
        {{ columnValue(row, column) ?? "" }}
      </slot>
    </DataGridCell>
  </div>
</template>
