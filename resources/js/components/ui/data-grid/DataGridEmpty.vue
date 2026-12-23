<script setup lang="ts">
import { icons } from "@/lib/icons";

const props = defineProps<{ text?: string }>();
</script>

<template>
  <div role="rowgroup">
    <div role="row" class="data-grid-empty-row grid" :style="{ gridTemplateColumns: 'var(--data-grid-columns)' }">
      <div role="gridcell" aria-colindex="1" style="grid-column: 1 / -1">
        <slot>
          <UEmpty :title="props.text" :icon="icons.empty" size="sm" variant="naked" />
        </slot>
      </div>
    </div>
  </div>
</template>
