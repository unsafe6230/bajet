<script setup lang="ts">
import { computed, ref, watch } from "vue";

import { t } from "@/i18n/id";
import type { UndoNode, UndoTree } from "@/lib/contracts/undo";
import { relativeTime } from "@/lib/dates";
import { icons } from "@/lib/icons";
import { undoShortLabel } from "@/lib/undo";
import { flattenUndoTree, type UndoTreeRow } from "@/lib/undoTree";

const props = defineProps<{ tree?: UndoTree; pending?: boolean }>();

const emit = defineEmits<{ checkout: [nodeId: string | null]; undo: []; redo: [] }>();

const expanded = ref<Set<string>>(new Set());
const nodes = computed<UndoNode[]>(() => props.tree?.nodes ?? []);
const rootActive = computed(() => !nodes.value.some((node) => node.active));
const canRedo = computed(() => Boolean(props.tree?.redo_id));
const rows = computed<UndoTreeRow[]>(() => flattenUndoTree(props.tree, expanded.value));

watch(
  () => props.tree?.head_id,
  () => {
    expanded.value = new Set();
  },
);

function toggleBranch(branchId: string): void {
  const next = new Set(expanded.value);
  if (next.has(branchId)) {
    next.delete(branchId);
  } else {
    next.add(branchId);
  }
  expanded.value = next;
}

function checkout(nodeId: string | null): void {
  emit("checkout", nodeId);
}

function rowNodeLabel(row: UndoTreeRow): string {
  return row.node ? undoShortLabel(row.node) : "";
}

function rowStyle(row: UndoTreeRow): Record<string, string> {
  if (row.depth === 0) {
    return {};
  }
  return { marginLeft: `${row.depth * 8}px` };
}

function branchAria(row: UndoTreeRow): string {
  const key = row.expanded ? "undo.hideBranchAria" : "undo.showBranchAria";
  return t(key, { label: rowNodeLabel(row), count: row.count ?? 0 });
}

function hasNodeBefore(index: number, depth: number): boolean {
  return rows.value.slice(0, index).some((item) => item.kind !== "chip" && item.depth === depth);
}

function hasNodeAfter(index: number, depth: number): boolean {
  return rows.value.slice(index + 1).some((item) => item.kind !== "chip" && item.depth === depth);
}

function isBranchStart(row: UndoTreeRow, index: number): boolean {
  if (row.kind !== "node" || row.depth === 0 || index === 0) {
    return false;
  }
  const previous = rows.value[index - 1];
  return previous?.kind === "chip" && previous.depth === row.depth - 1;
}

function ancestorRails(row: UndoTreeRow, index: number): { key: string; left: string }[] {
  const rails: { key: string; left: string }[] = [];
  for (let depth = 0; depth < row.depth; depth += 1) {
    if (hasNodeBefore(index, depth) && hasNodeAfter(index, depth)) {
      rails.push({ key: `ancestor-${depth}`, left: `${depth * 8 + 8 - row.depth * 8}px` });
    }
  }
  return rails;
}

function railClass(row: UndoTreeRow, index: number): string {
  const before = hasNodeBefore(index, row.depth);
  const after = hasNodeAfter(index, row.depth);
  if (row.kind === "chip") {
    return before && after ? "top-0 bottom-0" : "";
  }
  if (!before && !after) {
    return "";
  }
  if (!before) {
    return "top-3 bottom-0";
  }
  if (!after) {
    return "top-0 h-3.5";
  }
  return "top-0 bottom-0";
}
</script>

<template>
  <div class="space-y-5">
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

    <div>
      <ul class="space-y-0">
        <li v-for="(row, index) in rows" :key="row.key">
          <div class="relative flex items-start" :style="rowStyle(row)">
            <span
              v-for="rail in ancestorRails(row, index)"
              :key="rail.key"
              class="bg-primary/40 absolute top-0 bottom-0 w-0.5 -translate-x-1/2"
              :style="{ left: rail.left }"
              aria-hidden="true" />

            <template v-if="row.kind === 'chip'">
              <div class="relative mr-2 flex w-4 shrink-0 justify-center self-stretch">
                <span
                  v-if="railClass(row, index)"
                  class="bg-primary/40 absolute left-1/2 w-0.5 -translate-x-1/2"
                  :class="railClass(row, index)"
                  aria-hidden="true" />
                <UIcon
                  :name="row.expanded ? icons.chevronDown : icons.next"
                  class="text-muted relative z-10 mt-1 size-4 shrink-0"
                  aria-hidden="true" />
              </div>
              <UButton
                color="neutral"
                variant="ghost"
                block
                class="min-w-0 flex-1 justify-start gap-2 px-2.5 py-1.5 text-left"
                :aria-expanded="row.expanded"
                :aria-label="branchAria(row)"
                @click="toggleBranch(row.branchId ?? '')">
                <span class="min-w-0 flex-1">
                  <span class="block truncate text-xs font-medium">{{ rowNodeLabel(row) }}</span>
                  <span class="text-muted block truncate text-[10px]">
                    {{ t("undo.branchCount", { count: row.count ?? 0 }) }}
                  </span>
                </span>
              </UButton>
            </template>

            <template v-else>
              <div class="relative mr-2 flex w-4 shrink-0 justify-center self-stretch">
                <template v-if="isBranchStart(row, index)">
                  <span class="bg-primary/40 absolute top-0 left-0 h-3.5 w-0.5" aria-hidden="true" />
                  <span class="bg-primary/40 absolute top-3.5 left-0 h-0.5 w-2" aria-hidden="true" />
                </template>
                <span
                  v-if="railClass(row, index)"
                  class="bg-primary/40 absolute left-1/2 w-0.5 -translate-x-1/2"
                  :class="railClass(row, index)"
                  aria-hidden="true" />
                <span
                  class="relative z-10 mt-2.5 size-2 shrink-0 rounded-full"
                  :class="row.depth > 0 ? 'bg-primary/60' : 'bg-primary'"
                  aria-hidden="true" />
              </div>

              <UButton
                v-if="row.kind === 'root'"
                color="neutral"
                variant="ghost"
                block
                class="min-w-0 flex-1 justify-start gap-2 px-2.5 py-2 text-left"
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
                variant="ghost"
                block
                class="min-w-0 flex-1 justify-start gap-2 px-2.5 py-2 text-left"
                :class="row.node?.active ? 'ring-primary ring-1' : ''"
                :aria-label="t('undo.checkoutAria', { label: rowNodeLabel(row) })"
                @click="checkout(row.node?.id ?? null)">
                <span class="min-w-0 flex-1">
                  <span class="block truncate text-xs font-medium">{{ rowNodeLabel(row) }}</span>
                  <span class="text-muted block truncate text-[10px]">
                    {{ row.node ? relativeTime(row.node.created_at) : "" }}
                  </span>
                </span>
                <UBadge v-if="row.node?.active" color="primary" variant="soft" size="xs">
                  {{ t("undo.current") }}
                </UBadge>
              </UButton>
            </template>
          </div>
        </li>
      </ul>
    </div>

    <p v-if="nodes.length === 0" class="text-muted text-sm">{{ t("undo.empty") }}</p>
  </div>
</template>
