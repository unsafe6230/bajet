<script setup lang="ts">
import { computed } from "vue";

import { t } from "@/i18n/id";
import type { UndoNode, UndoTree } from "@/lib/contracts/undo";
import { relativeTime } from "@/lib/dates";
import { icons } from "@/lib/icons";
import { undoShortLabel } from "@/lib/undo";

interface TreeRow {
  node: UndoNode | null;
  depth: number;
}

const props = defineProps<{ tree?: UndoTree; pending?: boolean }>();

const emit = defineEmits<{ checkout: [nodeId: string | null]; undo: []; redo: [] }>();

const nodes = computed<UndoNode[]>(() => props.tree?.nodes ?? []);
const headNode = computed(() => nodes.value.find((node) => node.active) ?? null);
const rootActive = computed(() => headNode.value === null);
const canRedo = computed(() => Boolean(props.tree?.redo_id));
const rows = computed<TreeRow[]>(() => buildRows(nodes.value));

function buildRows(list: UndoNode[]): TreeRow[] {
  const children = new Map<string | null, UndoNode[]>();
  for (const node of list) {
    const siblings = children.get(node.parent_id) ?? [];
    siblings.push(node);
    children.set(node.parent_id, siblings);
  }
  const result: TreeRow[] = [{ node: null, depth: 0 }];
  const roots = children.get(null) ?? [];
  appendSiblings(roots, roots.length > 1 ? 1 : 0, children, result);
  return result;
}

function appendSiblings(
  siblings: UndoNode[],
  depth: number,
  children: Map<string | null, UndoNode[]>,
  result: TreeRow[],
): void {
  for (const node of siblings) {
    result.push({ node, depth });
    const next = children.get(node.id) ?? [];
    if (next.length === 1) {
      appendSiblings(next, depth, children, result);
    } else if (next.length > 1) {
      appendSiblings(next, depth + 1, children, result);
    }
  }
}

function checkout(nodeId: string | null): void {
  emit("checkout", nodeId);
}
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
      <ul class="space-y-1">
        <li v-for="row in rows" :key="row.node?.id ?? 'root'">
          <div class="flex items-start gap-2" :style="{ paddingLeft: `${row.depth * 14}px` }">
            <span class="text-muted mt-2 shrink-0 text-[10px]" aria-hidden="true">•</span>
            <UButton
              v-if="!row.node"
              color="neutral"
              :variant="rootActive ? 'soft' : 'ghost'"
              block
              class="min-w-0 justify-start gap-2 px-2 py-1.5 text-left"
              :class="rootActive ? 'ring-primary ring-1' : ''"
              :aria-label="t('undo.checkoutRootAria')"
              @click="checkout(null)">
              <span class="min-w-0 flex-1">
                <span class="block truncate text-xs font-medium">{{ t("undo.root") }}</span>
                <span class="text-muted block truncate text-[10px]">{{ t("undo.rootHint") }}</span>
              </span>
              <UBadge v-if="rootActive" color="primary" variant="soft" size="xs">
                {{ t("undo.current") }}
              </UBadge>
            </UButton>
            <UButton
              v-else
              color="neutral"
              :variant="row.node.on_head_path ? 'soft' : 'ghost'"
              block
              class="min-w-0 justify-start gap-2 px-2 py-1.5 text-left"
              :class="row.node.active ? 'ring-primary ring-1' : ''"
              :aria-label="t('undo.checkoutAria', { label: undoShortLabel(row.node) })"
              @click="checkout(row.node.id)">
              <span class="min-w-0 flex-1">
                <span class="block truncate text-xs font-medium">{{ undoShortLabel(row.node) }}</span>
                <span class="text-muted block truncate text-[10px]">
                  {{ relativeTime(row.node.created_at) }} · {{ row.node.target }}
                </span>
              </span>
              <UBadge v-if="row.node.active" color="primary" variant="soft" size="xs">
                {{ t("undo.current") }}
              </UBadge>
            </UButton>
          </div>
        </li>
      </ul>
    </div>

    <p v-if="nodes.length === 0" class="text-muted text-sm">{{ t("undo.empty") }}</p>
  </div>
</template>
