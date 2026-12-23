<script setup lang="ts">
import { computed } from "vue";

import { t } from "@/i18n/id";
import { useDataGridContext } from "@/lib/data-grid/context";
import { icons } from "@/lib/icons";

const props = withDefaults(defineProps<{ rowId: string; locked?: boolean; label?: string }>(), { locked: false });

const grid = useDataGridContext();
const label = computed(() => props.label ?? t("dataGrid.dragRow"));

function onDragStart(event: DragEvent): void {
  if (props.locked) {
    event.preventDefault();
    return;
  }
  grid.setDraggingRow(props.rowId);
  grid.setRowDropTarget(null);
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = "move";
    event.dataTransfer.setData("application/x-data-grid-row", props.rowId);
  }
}

function onDragEnd(): void {
  grid.setDraggingRow(null);
  grid.setRowDropTarget(null);
}
</script>

<template>
  <UIcon
    v-if="props.locked"
    :name="icons.lock"
    class="text-muted size-3.5 shrink-0"
    :aria-label="t('dataGrid.lockedRow')" />
  <UButton
    v-else
    :icon="icons.drag"
    color="neutral"
    variant="ghost"
    size="xs"
    draggable="true"
    class="cursor-grab touch-none"
    :aria-label="label"
    @dragstart="onDragStart"
    @dragend="onDragEnd"
    @click.stop />
</template>
