<script setup lang="ts">
import { useDataGridContext } from "@/lib/data-grid/context";

import DataGridHeaderCell from "./DataGridHeaderCell.vue";

const grid = useDataGridContext();
</script>

<template>
  <div role="rowgroup" class="bg-default" :class="grid.stickyHeader.value ? 'sticky top-0 z-10' : ''">
    <div
      role="row"
      :aria-rowindex="1"
      class="data-grid-header-row border-default bg-default grid border-b"
      :style="{ gridTemplateColumns: 'var(--data-grid-columns)' }">
      <template v-for="(column, index) in grid.columns.value" :key="column.id">
        <DataGridHeaderCell :column="column" :column-index="index">
          <slot :name="`header-${column.id}`">{{ column.header }}</slot>
        </DataGridHeaderCell>
      </template>
    </div>
  </div>
</template>
