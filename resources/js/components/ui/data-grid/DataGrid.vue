<script setup lang="ts" generic="T">
import { computed, nextTick, provide, ref, type StyleValue } from "vue";

import { DATA_GRID_CONTEXT, type DataGridContext } from "@/lib/data-grid/context";
import { columnValue } from "@/lib/data-grid/rowModel";
import type {
  DataGridCellEvent,
  DataGridColumn,
  DataGridDensity,
  DataGridFocus,
  DataGridGetRowId,
  DataGridRowClass,
  DataGridSort,
} from "@/lib/data-grid/types";
import { useDataGrid } from "@/lib/data-grid/useDataGrid";

import DataGridEmpty from "./DataGridEmpty.vue";
import DataGridFooter from "./DataGridFooter.vue";
import DataGridHeader from "./DataGridHeader.vue";
import DataGridLoading from "./DataGridLoading.vue";
import DataGridRow from "./DataGridRow.vue";
import DataGridToolbar from "./DataGridToolbar.vue";

const props = withDefaults(
  defineProps<{
    rows: readonly T[];
    columns: readonly DataGridColumn<T>[];
    getRowId: DataGridGetRowId<T>;
    loading?: boolean;
    density?: DataGridDensity;
    sort?: DataGridSort;
    emptyText?: string;
    ariaLabel?: string;
    stickyHeader?: boolean;
    rowClass?: (row: T, index: number) => DataGridRowClass;
    rowStyle?: (row: T, index: number) => StyleValue;
  }>(),
  { loading: false, stickyHeader: true },
);

const emit = defineEmits<{
  "update:sort": [sort: DataGridSort];
  "update:density": [density: DataGridDensity];
  sort: [sort: DataGridSort];
  density: [density: DataGridDensity];
  "cell-activate": [cell: DataGridCellEvent<T>];
  "cell-cancel": [cell: DataGridCellEvent<T>];
  "focus-change": [focus: DataGridFocus];
}>();

const root = ref<HTMLElement | null>(null);

const grid = useDataGrid<T>({
  rows: () => props.rows,
  columns: () => props.columns,
  getRowId: props.getRowId,
  sort: () => props.sort,
  density: () => props.density,
  onSortChange: (sort) => {
    emit("update:sort", sort);
    emit("sort", sort);
  },
  onDensityChange: (density) => {
    emit("update:density", density);
    emit("density", density);
  },
  onCellActivate: (cell) => emit("cell-activate", cell),
  onCellCancel: (cell) => emit("cell-cancel", cell),
  onFocusChange: (focus) => emit("focus-change", focus),
});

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
    void nextTick(() => focusCellElement(result.focus.rowIndex, result.focus.colIndex));
  }
}

const context: DataGridContext<T> = {
  ...grid,
  loading: computed(() => props.loading),
  stickyHeader: computed(() => props.stickyHeader),
  onCellKeydown: handleCellKeydown,
  focusCellElement,
};

provide(DATA_GRID_CONTEXT, context as unknown as DataGridContext<unknown>);

const skeletonRows = computed(() => Math.max(grid.rowCount.value, 5));
</script>

<template>
  <div ref="root" class="data-grid flex min-w-0 flex-col" :data-density="grid.density.value">
    <DataGridToolbar v-if="$slots.toolbar">
      <slot
        name="toolbar"
        :density="grid.density.value"
        :sort="grid.sort.value"
        :rows="grid.sortedRows.value"
        :set-density="grid.setDensity" />
    </DataGridToolbar>
    <div class="relative overflow-auto">
      <div
        role="grid"
        :aria-label="props.ariaLabel"
        :aria-rowcount="grid.rowCount.value + 1"
        :aria-colcount="grid.columnCount.value"
        :aria-busy="props.loading ? 'true' : undefined"
        :style="grid.gridStyle.value"
        class="border-default bg-default w-full border-y">
        <DataGridHeader>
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
          <DataGridRow
            v-for="(row, rowIndex) in grid.sortedRows.value"
            :key="grid.rowIds.value[rowIndex] ?? String(rowIndex)"
            :row="row"
            :row-index="rowIndex"
            :row-id="grid.rowIds.value[rowIndex] ?? String(rowIndex)"
            :class="props.rowClass?.(row, rowIndex)"
            :style="props.rowStyle?.(row, rowIndex)">
            <template v-for="(column, columnIndex) in grid.columns.value" :key="column.id" #[`cell-${column.id}`]>
              <slot
                :name="`cell-${column.id}`"
                :row="row"
                :column="column"
                :row-index="rowIndex"
                :column-index="columnIndex"
                :row-id="grid.rowIds.value[rowIndex]"
                :value="columnValue(row, column)">
                {{ columnValue(row, column) ?? "" }}
              </slot>
            </template>
          </DataGridRow>
        </div>
      </div>
    </div>
    <DataGridFooter v-if="$slots.footer">
      <slot name="footer" :rows="grid.sortedRows.value" :row-count="grid.rowCount.value" />
    </DataGridFooter>
  </div>
</template>
