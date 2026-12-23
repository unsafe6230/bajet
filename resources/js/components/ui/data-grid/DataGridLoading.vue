<script setup lang="ts">
import { computed } from "vue";

import { useDataGridContext } from "@/lib/data-grid/context";
import { dataGridRowAriaIndex } from "@/lib/data-grid/headerGroups";

const props = defineProps<{ rowCount: number }>();
const grid = useDataGridContext();

const rows = computed(() => Array.from({ length: props.rowCount }, (_, index) => index));
const densityClass = computed(() => (grid.density.value === "compact" ? "px-2 py-1" : "px-2 py-1.5"));
</script>

<template>
  <div role="rowgroup" aria-hidden="true">
    <div
      v-for="rowIndex in rows"
      :key="rowIndex"
      role="row"
      :aria-rowindex="dataGridRowAriaIndex(rowIndex, grid.headerRowCount.value)"
      class="data-grid-loading-row border-default grid border-b"
      :style="{ gridTemplateColumns: 'var(--data-grid-columns)' }">
      <div
        v-for="(column, columnIndex) in grid.columns.value"
        :key="column.id"
        role="gridcell"
        :aria-colindex="columnIndex + 1"
        :class="densityClass">
        <USkeleton class="h-4 w-full" />
      </div>
    </div>
  </div>
</template>
