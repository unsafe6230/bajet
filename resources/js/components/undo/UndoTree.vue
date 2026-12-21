<script setup lang="ts">
import { computed } from "vue";

import UndoTreeBranch from "@/components/undo/UndoTreeBranch.vue";
import { t } from "@/i18n/id";
import type { UndoNode, UndoTree } from "@/lib/contracts/undo";
import { icons } from "@/lib/icons";

const props = defineProps<{ tree?: UndoTree; pending?: boolean }>();

const emit = defineEmits<{ checkout: [nodeId: string | null]; undo: []; redo: [] }>();

const nodes = computed<UndoNode[]>(() => props.tree?.nodes ?? []);
const headNode = computed(() => nodes.value.find((node) => node.active) ?? null);
const rootActive = computed(() => headNode.value === null);
const canRedo = computed(() => Boolean(props.tree?.redo_id));
</script>

<template>
  <div class="space-y-4">
    <div class="flex flex-wrap items-center gap-2">
      <UButton
        :icon="icons.undo"
        color="neutral"
        variant="soft"
        size="sm"
        :label="t('undo.undo')"
        :disabled="rootActive || pending"
        :loading="pending"
        @click="emit('undo')" />
      <UButton
        :icon="icons.redo"
        color="neutral"
        variant="soft"
        size="sm"
        :label="t('undo.redo')"
        :disabled="!canRedo || pending"
        @click="emit('redo')" />
    </div>

    <div class="border-default rounded-lg border p-2">
      <div class="flex items-start gap-2">
        <span class="text-muted mt-2 shrink-0 text-[10px]" aria-hidden="true">•</span>
        <UButton
          color="neutral"
          :variant="rootActive ? 'soft' : 'ghost'"
          block
          class="min-w-0 justify-start gap-2 px-2 py-1.5 text-left"
          :class="rootActive ? 'ring-primary ring-1' : ''"
          :aria-label="t('undo.checkoutRootAria')"
          @click="emit('checkout', null)">
          <span class="min-w-0 flex-1">
            <span class="block truncate text-xs font-medium">{{ t("undo.root") }}</span>
            <span class="text-muted block truncate text-[10px]">{{ t("undo.rootHint") }}</span>
          </span>
          <UBadge v-if="rootActive" color="primary" variant="soft" size="xs">{{ t("undo.current") }}</UBadge>
        </UButton>
      </div>
      <UndoTreeBranch
        v-if="nodes.length > 0"
        :nodes="nodes"
        :parent-id="null"
        :depth="0"
        @checkout="emit('checkout', $event)" />
    </div>

    <p v-if="nodes.length === 0" class="text-muted text-sm">{{ t("undo.empty") }}</p>
  </div>
</template>
