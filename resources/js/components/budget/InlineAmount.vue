<script setup lang="ts">
import { computed, ref } from "vue";

import { formatAmountInput, formatMoney, minorFromWire, parseAmountInput } from "@/lib/money";

const props = withDefaults(defineProps<{ value: string; label: string; disabled?: boolean; doubleClick?: boolean }>(), {
  disabled: false,
  doubleClick: false,
});
const emit = defineEmits<{ save: [minor: number] }>();

const editing = ref(false);
const draft = ref("");
const displayed = computed(() => formatMoney(props.value));

function start(): void {
  if (props.disabled) {
    return;
  }
  draft.value = formatAmountInput(minorFromWire(props.value));
  editing.value = true;
}

function commit(): void {
  if (!editing.value) {
    return;
  }
  const parsed = parseAmountInput(draft.value);
  editing.value = false;
  if (parsed !== null && parsed !== minorFromWire(props.value)) {
    emit("save", parsed);
  }
}

function cancel(): void {
  editing.value = false;
}

function onClick(event: MouseEvent): void {
  if (!props.doubleClick || event.detail === 0) {
    start();
  }
}

function onDblclick(): void {
  if (props.doubleClick) {
    start();
  }
}

function onKeydown(event: KeyboardEvent): void {
  if (event.key === "Enter") {
    event.preventDefault();
    commit();
  } else if (event.key === "Escape") {
    event.preventDefault();
    cancel();
  }
}
</script>

<template>
  <UInput
    v-if="editing"
    v-model="draft"
    data-grid-cell-editor
    :aria-label="label"
    inputmode="decimal"
    autofocus
    size="sm"
    variant="ghost"
    class="w-full text-right tabular-nums"
    @keydown="onKeydown"
    @blur="commit" />
  <UButton
    v-else
    data-grid-cell-trigger
    color="neutral"
    variant="ghost"
    size="sm"
    block
    class="justify-end tabular-nums"
    :aria-label="label"
    :disabled="disabled"
    :label="displayed"
    @click="onClick"
    @dblclick="onDblclick" />
</template>
