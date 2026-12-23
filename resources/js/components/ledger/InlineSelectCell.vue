<script setup lang="ts">
import { ref } from "vue";

import { t } from "@/i18n/id";

interface Option {
  label: string;
  value: string;
}

const props = withDefaults(
  defineProps<{
    display: string;
    value: string;
    label: string;
    items: Option[];
    placeholder?: string;
    disabled?: boolean;
    doubleClick?: boolean;
    createItem?: boolean;
  }>(),
  { placeholder: "", disabled: false, doubleClick: false, createItem: false },
);
const emit = defineEmits<{ save: [value: string]; create: [name: string] }>();

const editing = ref(false);
const open = ref(false);
const draft = ref("");

function start(): void {
  if (props.disabled) {
    return;
  }
  draft.value = props.value;
  editing.value = true;
  open.value = true;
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

function onCreate(name: string): void {
  editing.value = false;
  open.value = false;
  draft.value = name;
  emit("create", name);
}

function onSelect(value: string | null): void {
  if (typeof value === "string") {
    draft.value = value;
  }
}

function onOpen(value: boolean): void {
  open.value = value;
  if (value || !editing.value) {
    return;
  }
  editing.value = false;
  if (draft.value !== "" && draft.value !== props.value) {
    emit("save", draft.value);
  }
}
</script>

<template>
  <USelectMenu
    v-if="editing"
    data-grid-cell-editor
    :model-value="draft"
    :items="items"
    :open="open"
    label-key="label"
    value-key="value"
    search-input
    size="xs"
    variant="ghost"
    class="w-full"
    :aria-label="label"
    :create-item="createItem"
    @update:model-value="onSelect"
    @update:open="onOpen"
    @create="onCreate">
    <template v-if="createItem" #create-item-label="{ item }">
      {{ t("common.createOption", { value: item }) }}
    </template>
  </USelectMenu>
  <span v-else-if="disabled" class="text-muted block px-1 py-0.5 text-xs">
    {{ display || placeholder }}
  </span>
  <UButton
    v-else
    data-grid-cell-trigger
    color="neutral"
    variant="ghost"
    size="xs"
    block
    class="justify-start px-1 py-0.5 text-xs font-normal"
    :label="display || placeholder"
    :aria-label="`${label}: ${display || placeholder}`"
    @click="onClick"
    @dblclick="onDblclick" />
</template>
