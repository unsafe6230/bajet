<script setup lang="ts">
import type { DropdownMenuItem } from "@nuxt/ui";
import { computed } from "vue";

import { useDataGridContext } from "@/lib/data-grid/context";
import { icons } from "@/lib/icons";

export interface DataGridColumnMenuLabels {
  trigger?: string;
  visibility?: string;
  show?: string;
  hide?: string;
  moveLeft?: string;
  moveRight?: string;
  resetWidth?: string;
  resetLayout?: string;
}

const props = defineProps<{ labels?: DataGridColumnMenuLabels }>();

const grid = useDataGridContext();
const labels = computed<DataGridColumnMenuLabels>(() => props.labels ?? {});

function toggleItem(columnId: string, hidden: boolean, hideable: boolean): DropdownMenuItem {
  const label = hidden ? labels.value.show : labels.value.hide;
  return {
    label: label,
    icon: hidden ? icons.show : icons.hide,
    disabled: !hideable || (!hidden && grid.columns.value.length <= 1),
    onSelect: () => grid.setColumnHidden(columnId, !hidden),
  };
}

const items = computed<DropdownMenuItem[]>(() => {
  const columns = grid.orderedColumns.value;
  const entries: DropdownMenuItem[] = columns.map((column, index) => {
    const hidden = grid.hiddenColumns.value.some((entry) => entry.id === column.id);
    const previous = columns[index - 1];
    const next = columns[index + 1];
    return {
      label: column.header,
      icon: hidden ? icons.hide : icons.show,
      children: [
        toggleItem(column.id, hidden, column.hideable !== false),
        {
          label: labels.value.moveLeft,
          icon: icons.previous,
          disabled: previous === undefined,
          onSelect: () => {
            if (previous) {
              grid.moveColumn(column.id, previous.id, "before");
            }
          },
        },
        {
          label: labels.value.moveRight,
          icon: icons.next,
          disabled: next === undefined,
          onSelect: () => {
            if (next) {
              grid.moveColumn(column.id, next.id, "after");
            }
          },
        },
        { label: labels.value.resetWidth, icon: icons.refresh, onSelect: () => grid.resetColumnWidth(column.id) },
      ],
    };
  });
  return [
    ...(labels.value.visibility ? [{ type: "label" as const, label: labels.value.visibility }] : []),
    ...entries,
    { type: "separator" as const },
    { label: labels.value.resetLayout, icon: icons.undo, onSelect: () => grid.resetColumnLayout() },
  ];
});
</script>

<template>
  <UDropdownMenu :items="items" :content="{ align: 'end' }">
    <slot>
      <UButton :icon="icons.more" color="neutral" variant="ghost" size="xs" :aria-label="labels.trigger" />
    </slot>
  </UDropdownMenu>
</template>
