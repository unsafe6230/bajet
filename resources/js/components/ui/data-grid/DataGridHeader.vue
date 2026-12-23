<script setup lang="ts">
import { useDataGridContext } from "@/lib/data-grid/context";
import type { ResolvedHeaderGroup } from "@/lib/data-grid/headerGroups";

import DataGridHeaderCell from "./DataGridHeaderCell.vue";

const grid = useDataGridContext();

interface HeaderGroupRun {
  start: number;
  span: number;
}

function groupRuns(group: ResolvedHeaderGroup): HeaderGroupRun[] {
  const indices = group.columns
    .map((id) => grid.columns.value.findIndex((column) => column.id === id))
    .filter((index) => index >= 0);
  if (indices.length === 0) {
    return [{ start: 0, span: 1 }];
  }
  const runs: HeaderGroupRun[] = [];
  for (const index of indices) {
    const last = runs[runs.length - 1];
    if (last && index === last.start + last.span) {
      last.span += 1;
    } else if (last && index <= last.start + last.span - 1) {
      continue;
    } else {
      runs.push({ start: index, span: 1 });
    }
  }
  return runs;
}

function runStyle(run: HeaderGroupRun): Record<string, string> {
  return { gridColumn: `${run.start + 1} / span ${run.span}` };
}

function groupAlignClass(group: ResolvedHeaderGroup): string {
  if (group.align === "right") {
    return "text-right";
  }
  if (group.align === "center") {
    return "text-center";
  }
  return "text-left";
}
</script>

<template>
  <div role="rowgroup" data-grid-header class="bg-default" :class="grid.stickyHeader.value ? 'sticky top-0 z-20' : ''">
    <div
      v-if="grid.headerGroups.value.length > 0"
      role="row"
      aria-rowindex="1"
      class="data-grid-group-header-row border-default bg-default grid border-b"
      :style="{ gridTemplateColumns: 'var(--data-grid-columns)' }">
      <template v-for="group in grid.headerGroups.value" :key="group.id">
        <div
          v-for="run in groupRuns(group)"
          :key="`${group.id}-${run.start}`"
          role="columnheader"
          :aria-colspan="run.span"
          :aria-colindex="run.start + 1"
          :style="runStyle(run)"
          class="min-w-0 truncate px-2 py-1 text-xs font-semibold"
          :class="groupAlignClass(group)">
          <slot :name="`header-group-${group.id}`" :group="group">{{ group.header }}</slot>
        </div>
      </template>
    </div>
    <div
      role="row"
      :aria-rowindex="grid.headerRowCount.value"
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
