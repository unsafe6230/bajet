<script setup lang="ts" generic="T">
import { useDataGridContext } from "@/lib/data-grid/context";
import { columnValue } from "@/lib/data-grid/rowModel";

import DataGridCell from "./DataGridCell.vue";

const props = defineProps<{ row: T; rowIndex: number; rowId: string }>();

const grid = useDataGridContext<T>();
</script>

<template>
  <div
    role="row"
    :aria-rowindex="rowIndex + 2"
    :data-row-id="rowId"
    class="data-grid-row border-default hover:bg-elevated/40 grid border-b"
    :style="{ gridTemplateColumns: 'var(--data-grid-columns)' }">
    <DataGridCell
      v-for="(column, columnIndex) in grid.columns.value"
      :key="column.id"
      :row="row"
      :row-index="rowIndex"
      :column="column"
      :column-index="columnIndex"
      :row-id="rowId"
      :value="columnValue(row, column)">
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
