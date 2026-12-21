<script setup lang="ts">
import { useUndo } from "@/composables/useUndo";
import { t } from "@/i18n/id";
import { useRouteBudgetId } from "@/lib/budgetRoute";
import { icons } from "@/lib/icons";

const budgetId = useRouteBudgetId();
const { busy, canUndo, canRedo, openHistory, performUndo, performRedo } = useUndo(budgetId);
</script>

<template>
  <UFieldGroup :aria-label="t('undo.controls')">
    <UButton
      :icon="icons.undo"
      color="neutral"
      variant="ghost"
      :disabled="!canUndo || busy"
      :aria-label="t('undo.undo')"
      @click="performUndo" />
    <UButton
      :icon="icons.redo"
      color="neutral"
      variant="ghost"
      :disabled="!canRedo || busy"
      :aria-label="t('undo.redo')"
      @click="performRedo" />
    <UButton
      :icon="icons.history"
      color="neutral"
      variant="ghost"
      :aria-label="t('undo.history')"
      @click="openHistory" />
  </UFieldGroup>
</template>
