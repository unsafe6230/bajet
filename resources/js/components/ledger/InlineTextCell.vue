<script setup lang="ts">
import { nextTick, ref } from "vue";

const props = withDefaults(
  defineProps<{
    display: string;
    value: string;
    label: string;
    type?: "text" | "date" | "decimal";
    align?: "left" | "right";
    tone?: "default" | "muted" | "inflow";
    disabled?: boolean;
    doubleClick?: boolean;
  }>(),
  { type: "text", align: "left", tone: "default", disabled: false, doubleClick: false },
);
const emit = defineEmits<{ save: [value: string] }>();

const editing = ref(false);
const draft = ref("");
const input = ref<{ inputRef?: HTMLInputElement } | null>(null);

const toneClass = { default: "text-default", muted: "text-muted", inflow: "text-success" };

function start(): void {
  if (props.disabled) {
    return;
  }
  draft.value = props.value;
  editing.value = true;
  void nextTick(() => {
    input.value?.inputRef?.focus();
    input.value?.inputRef?.select();
  });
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

function commit(): void {
  if (!editing.value) {
    return;
  }
  editing.value = false;
  const next = draft.value.trim();
  if (next !== props.value) {
    emit("save", next);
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
    ref="input"
    v-model="draft"
    data-grid-cell-editor
    :type="type === 'date' ? 'date' : 'text'"
    :inputmode="type === 'decimal' ? 'decimal' : undefined"
    :aria-label="label"
    size="xs"
    variant="ghost"
    class="w-full tabular-nums"
    :class="align === 'right' ? 'text-right' : ''"
    @keydown="onKeydown"
    @blur="commit" />
  <span v-else-if="disabled" class="block px-1 py-0.5 text-xs tabular-nums" :class="toneClass[tone]">
    {{ display }}
  </span>
  <UButton
    v-else
    data-grid-cell-trigger
    color="neutral"
    variant="ghost"
    size="xs"
    block
    class="px-1 py-0.5 text-xs font-normal tabular-nums"
    :class="[align === 'right' ? 'justify-end' : 'justify-start', toneClass[tone]]"
    :label="display"
    :aria-label="`${label}: ${display}`"
    @click="onClick"
    @dblclick="onDblclick" />
</template>
