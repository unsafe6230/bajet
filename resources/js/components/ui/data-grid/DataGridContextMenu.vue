<script setup lang="ts" generic="T">
import { nextTick, onBeforeUnmount, ref, watch } from "vue";

import { clampContextMenuPosition } from "@/lib/data-grid/contextMenu";
import type { DataGridContextMenuEvent, DataGridSelection } from "@/lib/data-grid/types";

const props = defineProps<{
  state: DataGridContextMenuEvent<T> | null;
  selection: DataGridSelection;
  label?: string;
}>();

const emit = defineEmits<{ close: [restoreFocus: boolean] }>();

const menu = ref<HTMLElement | null>(null);
const position = ref({ left: 0, top: 0 });

function focusableItems(): HTMLElement[] {
  if (!menu.value) {
    return [];
  }
  return Array.from(
    menu.value.querySelectorAll<HTMLElement>(
      "[role='menuitem']:not([disabled]), button:not([disabled]), a[href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex='-1'])",
    ),
  );
}

function focusMenu(): void {
  const item = focusableItems()[0];
  (item ?? menu.value)?.focus();
}

function placeMenu(): void {
  const state = props.state;
  const element = menu.value;
  if (!state || !element || typeof window === "undefined") {
    return;
  }
  const rect = element.getBoundingClientRect();
  position.value = clampContextMenuPosition(
    state.x,
    state.y,
    { width: window.innerWidth, height: window.innerHeight },
    { width: rect.width, height: rect.height },
  );
}

function isInsideMenu(target: EventTarget | null): boolean {
  return target instanceof Node && menu.value?.contains(target) === true;
}

function onPointerDown(event: PointerEvent): void {
  if (isInsideMenu(event.target)) {
    return;
  }
  emit("close", false);
}

function onScroll(event: Event): void {
  if (isInsideMenu(event.target)) {
    return;
  }
  emit("close", true);
}

function onResize(): void {
  emit("close", true);
}

function isTextEntry(target: EventTarget | null): boolean {
  return target instanceof Element && target.closest("input, textarea, select, [contenteditable='true']") !== null;
}

function moveItemFocus(step: number): void {
  const items = focusableItems();
  if (items.length === 0) {
    return;
  }
  const current = items.indexOf(document.activeElement as HTMLElement);
  const next = (current + step + items.length) % items.length;
  items[next]?.focus();
}

function onKeydown(event: KeyboardEvent): void {
  if (event.key === "Escape" || event.key === "Esc") {
    event.preventDefault();
    event.stopPropagation();
    emit("close", true);
    return;
  }
  if (isTextEntry(event.target)) {
    return;
  }
  if (event.key === "ArrowDown") {
    event.preventDefault();
    moveItemFocus(1);
  } else if (event.key === "ArrowUp") {
    event.preventDefault();
    moveItemFocus(-1);
  } else if (event.key === "Home") {
    event.preventDefault();
    focusableItems()[0]?.focus();
  } else if (event.key === "End") {
    event.preventDefault();
    focusableItems().at(-1)?.focus();
  }
}

function detach(): void {
  window.removeEventListener("pointerdown", onPointerDown, true);
  window.removeEventListener("scroll", onScroll, true);
  window.removeEventListener("resize", onResize);
  window.removeEventListener("keydown", onKeydown, true);
}

function attach(): void {
  window.addEventListener("pointerdown", onPointerDown, true);
  window.addEventListener("scroll", onScroll, true);
  window.addEventListener("resize", onResize);
  window.addEventListener("keydown", onKeydown, true);
}

watch(
  () => props.state,
  (state, previous) => {
    if (previous) {
      detach();
    }
    if (!state) {
      return;
    }
    position.value = { left: state.x, top: state.y };
    attach();
    void nextTick(() => {
      placeMenu();
      focusMenu();
    });
  },
  { immediate: true },
);

onBeforeUnmount(detach);
</script>

<template>
  <div
    v-if="props.state"
    ref="menu"
    role="menu"
    :aria-label="props.label"
    tabindex="-1"
    class="border-default bg-default fixed z-50 max-h-96 min-w-40 overflow-auto rounded-md border p-1 shadow-lg outline-none"
    :style="{ left: `${position.left}px`, top: `${position.top}px` }"
    @contextmenu.prevent>
    <slot :close="() => emit('close', true)" />
  </div>
</template>
