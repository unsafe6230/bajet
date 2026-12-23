<script setup lang="ts">
import { onBeforeUnmount, ref } from "vue";

import { useDataGridContext } from "@/lib/data-grid/context";
import { clampColumnWidth } from "@/lib/data-grid/layout";

const props = withDefaults(
  defineProps<{
    columnId: string;
    width: number;
    minWidth?: number;
    maxWidth?: number;
    label?: string;
    step?: number;
  }>(),
  { minWidth: 64, maxWidth: 1200, step: 8 },
);

const grid = useDataGridContext();
const handleRef = ref<HTMLElement | null>(null);
const dragging = ref(false);
let startX = 0;
let startWidth = 0;
let currentWidth = 0;

function clamp(width: number): number {
  return Math.round(clampColumnWidth(width, props.minWidth, props.maxWidth));
}

function onPointerDown(event: PointerEvent): void {
  if (event.button !== 0) {
    return;
  }
  const cell = handleRef.value?.parentElement;
  const measured = cell?.getBoundingClientRect().width ?? 0;
  if (props.width > 0) {
    startWidth = props.width;
  } else if (measured > 0) {
    startWidth = measured;
  } else {
    startWidth = props.minWidth;
  }
  startX = event.clientX;
  currentWidth = clamp(startWidth);
  dragging.value = true;
  handleRef.value?.setPointerCapture?.(event.pointerId);
  window.addEventListener("pointermove", onPointerMove);
  window.addEventListener("pointerup", onPointerUp);
  window.addEventListener("pointercancel", onPointerCancel);
  event.preventDefault();
}

function onPointerMove(event: PointerEvent): void {
  if (!dragging.value) {
    return;
  }
  const next = clamp(startWidth + (event.clientX - startX));
  currentWidth = next;
  grid.setColumnWidth(props.columnId, next, { persist: false });
}

function removeListeners(): void {
  window.removeEventListener("pointermove", onPointerMove);
  window.removeEventListener("pointerup", onPointerUp);
  window.removeEventListener("pointercancel", onPointerCancel);
}

function finish(event: PointerEvent | null): void {
  if (!dragging.value) {
    return;
  }
  dragging.value = false;
  removeListeners();
  if (event) {
    handleRef.value?.releasePointerCapture?.(event.pointerId);
  }
}

function onPointerUp(event: PointerEvent): void {
  const width = currentWidth;
  finish(event);
  grid.setColumnWidth(props.columnId, width, { persist: true });
}

function onPointerCancel(event: PointerEvent): void {
  finish(event);
  grid.setColumnWidth(props.columnId, clamp(startWidth), { persist: true });
}

function onKeydown(event: KeyboardEvent): void {
  const current = props.width > 0 ? props.width : props.minWidth;
  let next: number | null = null;
  if (event.key === "ArrowLeft") {
    next = clamp(current - props.step);
  } else if (event.key === "ArrowRight") {
    next = clamp(current + props.step);
  } else if (event.key === "Home") {
    next = clamp(props.minWidth);
  } else if (event.key === "End") {
    next = clamp(props.maxWidth);
  }
  if (next === null) {
    return;
  }
  event.preventDefault();
  grid.setColumnWidth(props.columnId, next);
}

function onDoubleClick(): void {
  grid.autoFitColumn(props.columnId);
}

onBeforeUnmount(() => {
  removeListeners();
});
</script>

<template>
  <div
    ref="handleRef"
    role="separator"
    aria-orientation="vertical"
    :aria-label="props.label"
    :aria-valuenow="Math.round(props.width > 0 ? props.width : props.minWidth)"
    :aria-valuemin="props.minWidth"
    :aria-valuemax="props.maxWidth"
    :tabindex="0"
    class="data-grid-resize-handle hover:bg-primary/40 focus-visible:bg-primary/40 focus-visible:ring-primary absolute top-0 right-0 z-10 h-full w-1.5 cursor-col-resize touch-none outline-none focus-visible:ring-2 focus-visible:ring-inset"
    :class="{ 'bg-primary/40': dragging }"
    @pointerdown="onPointerDown"
    @keydown="onKeydown"
    @dblclick.stop="onDoubleClick" />
</template>
