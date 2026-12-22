<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from "vue";

import { t } from "@/i18n/id";
import type { UndoNode, UndoTree } from "@/lib/contracts/undo";
import { relativeTime } from "@/lib/dates";
import { icons } from "@/lib/icons";
import { undoShortLabel } from "@/lib/undo";
import { flattenUndoTree, type UndoTreeRow } from "@/lib/undoTree";

interface Edge {
  key: string;
  d: string;
}

interface Point {
  x: number;
  y: number;
}

const props = defineProps<{ tree?: UndoTree; pending?: boolean }>();

const emit = defineEmits<{ checkout: [nodeId: string | null]; undo: []; redo: [] }>();

const expanded = ref<Set<string>>(new Set());
const listRef = ref<HTMLElement | null>(null);
const edges = ref<Edge[]>([]);
const dotEls = new Map<string, HTMLElement>();
let observer: ResizeObserver | null = null;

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

watch(
  rows,
  async () => {
    await nextTick();
    measureEdges();
  },
  { flush: "post" },
);

onMounted(() => {
  void nextTick(measureEdges);
  observer = new ResizeObserver(measureEdges);
  if (listRef.value) {
    observer.observe(listRef.value);
  }
  window.addEventListener("resize", measureEdges);
});

onUnmounted(() => {
  observer?.disconnect();
  window.removeEventListener("resize", measureEdges);
});

function setDotRef(key: string, el: unknown): void {
  if (el instanceof HTMLElement) {
    dotEls.set(key, el);
  } else {
    dotEls.delete(key);
  }
}

function centerOf(el: HTMLElement, base: DOMRect): Point {
  const rect = el.getBoundingClientRect();
  return { x: rect.left + rect.width / 2 - base.left, y: rect.top + rect.height / 2 - base.top };
}

function edgePath(parent: Point, child: Point): string {
  if (Math.abs(parent.x - child.x) < 0.5) {
    return `M ${parent.x} ${parent.y} L ${child.x} ${child.y}`;
  }
  const midY = (parent.y + child.y) / 2;
  return `M ${parent.x} ${parent.y} C ${parent.x} ${midY}, ${child.x} ${midY}, ${child.x} ${child.y}`;
}

function measureEdges(): void {
  const container = listRef.value;
  if (!container) {
    edges.value = [];
    return;
  }
  const base = container.getBoundingClientRect();
  const keyByNodeId = new Map<string, string>();
  for (const row of rows.value) {
    if (row.kind === "root") {
      keyByNodeId.set("root", row.key);
    } else if (row.kind === "node" && row.node) {
      keyByNodeId.set(row.node.id, row.key);
    }
  }
  const next: Edge[] = [];
  for (const row of rows.value) {
    if (row.kind !== "node" || !row.node) {
      continue;
    }
    const parentKey = row.node.parent_id ? keyByNodeId.get(row.node.parent_id) : keyByNodeId.get("root");
    if (!parentKey) {
      continue;
    }
    const parentEl = dotEls.get(parentKey);
    const childEl = dotEls.get(row.key);
    if (!parentEl || !childEl) {
      continue;
    }
    next.push({ key: `edge-${parentKey}-${row.key}`, d: edgePath(centerOf(parentEl, base), centerOf(childEl, base)) });
  }
  edges.value = next;
}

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
      <div ref="listRef" class="relative">
        <svg
          class="text-primary/40 pointer-events-none absolute inset-0 h-full w-full overflow-visible"
          aria-hidden="true">
          <path
            v-for="edge in edges"
            :key="edge.key"
            :d="edge.d"
            fill="none"
            stroke="currentColor"
            stroke-width="1.5"
            stroke-linecap="round" />
        </svg>

        <ul class="relative space-y-0">
          <li v-for="row in rows" :key="row.key">
            <div class="flex items-start" :style="rowStyle(row)">
              <template v-if="row.kind === 'chip'">
                <div class="mr-2 flex w-5 shrink-0 justify-center self-stretch">
                  <span
                    class="text-inverted mt-1 flex size-5 shrink-0 items-center justify-center rounded-full"
                    :class="row.depth > 0 ? 'bg-primary/60' : 'bg-primary'">
                    <UIcon
                      :name="row.expanded ? icons.chevronDown : icons.next"
                      class="size-3.5 shrink-0"
                      aria-hidden="true" />
                  </span>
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
                <div class="mr-2 flex w-5 shrink-0 justify-center self-stretch">
                  <span
                    :ref="(el) => setDotRef(row.key, el)"
                    class="mt-2.5 size-2.5 shrink-0 rounded-full"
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
    </div>

    <p v-if="nodes.length === 0" class="text-muted text-sm">{{ t("undo.empty") }}</p>
  </div>
</template>
