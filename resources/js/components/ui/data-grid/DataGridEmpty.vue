<script setup lang="ts">
import { computed } from "vue";

import { useDataGridContext } from "@/lib/data-grid/context";
import { dataGridRowAriaIndex } from "@/lib/data-grid/headerGroups";
import { icons } from "@/lib/icons";

const props = defineProps<{ text?: string }>();
const grid = useDataGridContext();
const rowIndex = computed(() => dataGridRowAriaIndex(0, grid.headerRowCount.value));
</script>

<template>
  <div role="rowgroup">
    <div
      role="row"
      :aria-rowindex="rowIndex"
      class="data-grid-empty-row grid"
      :style="{ gridTemplateColumns: 'var(--data-grid-columns)' }">
      <div role="gridcell" aria-colindex="1" style="grid-column: 1 / -1">
        <slot>
          <UEmpty :title="props.text" :icon="icons.empty" size="sm" variant="naked" />
        </slot>
      </div>
    </div>
  </div>
</template>
