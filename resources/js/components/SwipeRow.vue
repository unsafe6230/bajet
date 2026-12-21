<script setup lang="ts">
import { computed, ref } from "vue";

type SwipeColor = "primary" | "secondary" | "success" | "info" | "warning" | "error" | "neutral";

const props = withDefaults(
  defineProps<{
    leadingLabel?: string;
    leadingIcon?: string;
    leadingColor?: SwipeColor;
    trailingLabel?: string;
    trailingIcon?: string;
    trailingColor?: SwipeColor;
    contentClass?: string;
    disabled?: boolean;
  }>(),
  { leadingColor: "success", trailingColor: "error", contentClass: "bg-default", disabled: false },
);

const emit = defineEmits<{ leading: []; trailing: [] }>();

const ACTION_WIDTH = 112;
const snapWidth = ACTION_WIDTH / 2;
const side = ref<"leading" | "trailing" | null>(null);
const dragging = ref(false);
const offset = ref(0);
const pointer = ref<number | null>(null);
const startX = ref(0);
const startY = ref(0);
const startOffset = ref(0);
const axis = ref<"x" | "y" | null>(null);
const moved = ref(false);

function currentOffset(): number {
  if (dragging.value) {
    return offset.value;
  }
  if (side.value === "leading") {
    return ACTION_WIDTH;
  }
  return side.value === "trailing" ? -ACTION_WIDTH : 0;
}

const transform = computed(() => ({ transform: `translateX(${currentOffset()}px)` }));

function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value));
}

function baseOffset(): number {
  if (side.value === "leading") {
    return ACTION_WIDTH;
  }
  return side.value === "trailing" ? -ACTION_WIDTH : 0;
}

function onPointerDown(event: PointerEvent): void {
  if (props.disabled || (event.pointerType === "mouse" && event.button !== 0)) {
    return;
  }
  pointer.value = event.pointerId;
  startX.value = event.clientX;
  startY.value = event.clientY;
  startOffset.value = baseOffset();
  axis.value = null;
  moved.value = false;
  dragging.value = false;
}

function beginHorizontal(event: PointerEvent): boolean {
  axis.value = Math.abs(event.clientX - startX.value) >= Math.abs(event.clientY - startY.value) ? "x" : "y";
  if (axis.value !== "x") {
    pointer.value = null;
    return false;
  }
  moved.value = true;
  dragging.value = true;
  if (event.currentTarget instanceof HTMLElement) {
    event.currentTarget.setPointerCapture(event.pointerId);
  }
  return true;
}

function onPointerMove(event: PointerEvent): void {
  if (pointer.value === null || event.pointerId !== pointer.value) {
    return;
  }
  const dx = event.clientX - startX.value;
  const dy = event.clientY - startY.value;
  if (axis.value === null) {
    if (Math.abs(dx) < 6 && Math.abs(dy) < 6) {
      return;
    }
    if (!beginHorizontal(event)) {
      return;
    }
  }
  if (axis.value !== "x") {
    return;
  }
  const min = props.trailingLabel ? -ACTION_WIDTH : 0;
  const max = props.leadingLabel ? ACTION_WIDTH : 0;
  offset.value = clamp(startOffset.value + dx, min, max);
}

function settle(): void {
  if (offset.value <= -snapWidth && props.trailingLabel) {
    side.value = "trailing";
    return;
  }
  if (offset.value >= snapWidth && props.leadingLabel) {
    side.value = "leading";
    return;
  }
  side.value = null;
}

function onPointerUp(event: PointerEvent): void {
  if (pointer.value === null || event.pointerId !== pointer.value) {
    return;
  }
  pointer.value = null;
  if (axis.value === "x" && moved.value) {
    settle();
  }
  dragging.value = false;
  axis.value = null;
}

function onClickCapture(event: MouseEvent): void {
  if (!moved.value && side.value === null) {
    return;
  }
  event.preventDefault();
  event.stopPropagation();
  if (!moved.value) {
    side.value = null;
  }
  moved.value = false;
}

function fire(action: "leading" | "trailing"): void {
  side.value = null;
  if (action === "leading") {
    emit("leading");
    return;
  }
  emit("trailing");
}
</script>

<template>
  <div class="relative overflow-hidden" @pointercancel="onPointerUp">
    <div v-if="leadingLabel" class="absolute inset-y-0 left-0 flex w-28">
      <UButton
        :label="leadingLabel"
        :icon="leadingIcon"
        :color="leadingColor"
        variant="solid"
        block
        class="h-full w-full rounded-none px-1 text-xs font-semibold"
        :aria-label="leadingLabel"
        :aria-hidden="side !== 'leading'"
        :tabindex="side === 'leading' ? 0 : -1"
        @click.stop="fire('leading')" />
    </div>
    <div v-if="trailingLabel" class="absolute inset-y-0 right-0 flex w-28">
      <UButton
        :label="trailingLabel"
        :icon="trailingIcon"
        :color="trailingColor"
        variant="solid"
        block
        class="h-full w-full rounded-none px-1 text-xs font-semibold"
        :aria-label="trailingLabel"
        :aria-hidden="side !== 'trailing'"
        :tabindex="side === 'trailing' ? 0 : -1"
        @click.stop="fire('trailing')" />
    </div>
    <div
      class="relative touch-pan-y"
      :class="[contentClass, { 'transition-transform duration-200 ease-out': !dragging }]"
      :style="transform"
      @pointerdown="onPointerDown"
      @pointermove="onPointerMove"
      @pointerup="onPointerUp"
      @click.capture="onClickCapture">
      <slot />
    </div>
  </div>
</template>
