<script setup lang="ts">
import { computed } from "vue";

import { t } from "@/i18n/id";
import type { UndoNode } from "@/lib/contracts/undo";
import { relativeTime } from "@/lib/dates";
import { undoShortLabel } from "@/lib/undo";

const props = defineProps<{ nodes: UndoNode[]; parentId: string | null; depth: number }>();

const emit = defineEmits<{ checkout: [nodeId: string | null] }>();

const children = computed(() => props.nodes.filter((node) => node.parent_id === props.parentId));

function childrenOf(id: string): UndoNode[] {
  return props.nodes.filter((node) => node.parent_id === id);
}

function select(node: UndoNode): void {
  emit("checkout", node.id);
}
</script>

<template>
  <ul class="space-y-1">
    <li v-for="node in children" :key="node.id">
      <div class="flex items-start gap-2" :style="{ paddingLeft: `${depth * 14}px` }">
        <span class="text-muted mt-2 shrink-0 text-[10px]" aria-hidden="true">•</span>
        <UButton
          color="neutral"
          :variant="node.on_head_path ? 'soft' : 'ghost'"
          block
          class="min-w-0 justify-start gap-2 px-2 py-1.5 text-left"
          :class="node.active ? 'ring-primary ring-1' : ''"
          :aria-label="t('undo.checkoutAria', { label: undoShortLabel(node) })"
          @click="select(node)">
          <span class="min-w-0 flex-1">
            <span class="block truncate text-xs font-medium">{{ undoShortLabel(node) }}</span>
            <span class="text-muted block truncate text-[10px]">
              {{ relativeTime(node.created_at) }} · {{ node.target }}
            </span>
          </span>
          <UBadge v-if="node.active" color="primary" variant="soft" size="xs">{{ t("undo.current") }}</UBadge>
        </UButton>
      </div>
      <UndoTreeBranch
        v-if="childrenOf(node.id).length > 0"
        :nodes="nodes"
        :parent-id="node.id"
        :depth="depth + 1"
        @checkout="emit('checkout', $event)" />
    </li>
  </ul>
</template>
