<script setup lang="ts">
import { t } from "@/i18n/id";
import { icons } from "@/lib/icons";

defineProps<{ label: string; locked?: boolean; disabled?: boolean }>();
const emit = defineEmits<{ start: [event: PointerEvent] }>();
</script>

<template>
  <UButton
    v-if="!locked && !disabled"
    :icon="icons.drag"
    color="neutral"
    variant="ghost"
    size="xs"
    class="cursor-grab touch-none"
    :aria-label="t('budget.reorderHandle', { name: label })"
    @pointerdown.prevent="emit('start', $event)" />
  <UIcon
    v-else
    :name="icons.lock"
    class="text-muted size-3.5 shrink-0"
    :aria-label="t('budget.reorderLocked', { name: label })" />
</template>
