<script setup lang="ts">
import type { ContextMenuItem } from "@nuxt/ui";
import { useToast } from "@nuxt/ui/composables/useToast";
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { z } from "zod";

import AvailablePill from "@/components/budget/AvailablePill.vue";
import CategoryPanel from "@/components/budget/CategoryPanel.vue";
import InlineAmount from "@/components/budget/InlineAmount.vue";
import ReorderHandle from "@/components/budget/ReorderHandle.vue";
import SwipeRow from "@/components/SwipeRow.vue";
import DataGrid from "@/components/ui/data-grid/DataGrid.vue";
import UndoButtons from "@/components/undo/UndoButtons.vue";
import { useShortcuts } from "@/composables/useShortcuts";
import { t } from "@/i18n/id";
import AppLayout from "@/layouts/AppLayout.vue";
import { useBudgetSummary } from "@/lib/activeBudget";
import { useRouteBudgetId } from "@/lib/budgetRoute";
import type { MonthCategory, MonthView } from "@/lib/contracts/budget";
import type { DataGridColumn, DataGridRowClickEvent } from "@/lib/data-grid/types";
import { currentMonth, monthLabel, monthName, shiftMonth } from "@/lib/dates";
import { icons } from "@/lib/icons";
import { formatMinor, formatMoney, minorFromWire, minorToWire, parseAmountInput } from "@/lib/money";
import { reorderRelative, reorderWithAnchors } from "@/lib/reorder";
import {
  fetchMonthView,
  useAssignmentMutation,
  useBulkAssignmentMutation,
  useBudgetsQuery,
  useMonthQuery,
  useMoveMutation,
  useSnoozeMutation,
  useTargetMutation,
} from "@/queries/budget";
import {
  useCategoriesQuery,
  useCreateCategoryMutation,
  useCreateGroupMutation,
  useDeleteCategoryMutation,
  useDeleteGroupMutation,
  useReorderCategoriesMutation,
  useReorderGroupsMutation,
  useTransactionsQuery,
  useUpdateCategoryMutation,
  useUpdateGroupMutation,
} from "@/queries/ledger";

type Filter = "all" | "under" | "left" | "over" | "skipped";

interface BudgetRow {
  id: string;
  name: string;
  assigned: string;
  activity: string;
  available: string;
  target: MonthView["groups"][number]["categories"][number]["target"];
  snoozed: boolean;
  hidden: boolean;
  category: MonthCategory | null;
  pendingGroupId: string | null;
  locked: boolean;
  groupId: string;
  children: BudgetRow[];
}

const filters = computed(() => [
  { value: "all", label: t("budget.filterAll") },
  { value: "under", label: t("budget.filterUnder") },
  { value: "left", label: t("budget.filterLeft") },
  { value: "over", label: t("budget.filterOver") },
  { value: "skipped", label: t("budget.filterSkipped") },
]);

const columns: DataGridColumn<BudgetRow>[] = [
  { id: "name", header: t("budget.group"), minWidth: 220 },
  { id: "assigned", header: t("budget.columnAssigned"), align: "right", width: 128, minWidth: 110 },
  { id: "activity", header: t("budget.columnActivity"), align: "right", width: 120, minWidth: 100 },
  { id: "available", header: t("budget.columnAvailable"), align: "right", width: 136, minWidth: 110 },
];

const route = useRoute();
const router = useRouter();
const toast = useToast();
const budgets = useBudgetsQuery();
const budgetId = useRouteBudgetId();
const month = computed(() => String(route.params.month));
const view = useMonthQuery(budgetId, month);
const assignment = useAssignmentMutation();
const bulkAssignment = useBulkAssignmentMutation();
const movement = useMoveMutation();
const snooze = useSnoozeMutation();
const target = useTargetMutation();

const expanded = ref<Record<string, boolean>>({});
const isDesktop = ref(false);
const isWide = ref(false);
const selectedId = ref<string | null>(null);

const filter = computed<Filter>({
  get() {
    const value = String(route.query.filter ?? "all");
    return filters.value.some((entry) => entry.value === value) ? (value as Filter) : "all";
  },
  set(value) {
    void router.replace({
      query: value === "all" ? { ...route.query, filter: undefined } : { ...route.query, filter: value },
    });
  },
});

const categories = computed<MonthCategory[]>(() =>
  (view.data.value?.groups ?? []).flatMap((group) => group.categories),
);

const selected = computed(() => categories.value.find((category) => category.id === selectedId.value) ?? null);

function statusOf(category: MonthCategory): Filter {
  if (category.target?.snoozed) {
    return "skipped";
  }
  const available = minorFromWire(category.available_minor);
  if (available < 0) {
    return "over";
  }
  if (category.target && minorFromWire(category.target.underfunded_minor) > 0) {
    return "under";
  }
  return available > 0 ? "left" : "all";
}

function matches(category: MonthCategory): boolean {
  return filter.value === "all" || statusOf(category) === filter.value;
}

function sumOf(items: MonthCategory[], field: "assigned_minor" | "activity_minor" | "available_minor"): string {
  return minorToWire(items.reduce((total, category) => total + minorFromWire(category[field]), 0));
}

const addingGroup = ref(false);
const newGroupName = ref("");
const newGroupInput = ref<{ inputRef?: HTMLInputElement } | null>(null);
const addingCategoryGroupId = ref<string | null>(null);
const newCategoryName = ref("");

const rows = computed<BudgetRow[]>(() => {
  const groups = view.data.value?.groups ?? [];
  return groups
    .map((group) => ({ group, categories: group.categories.filter(matches) }))
    .filter(
      (entry) =>
        entry.categories.length > 0 ||
        (filter.value === "all" && entry.group.categories.length === 0) ||
        addingCategoryGroupId.value === entry.group.id,
    )
    .map((entry) => {
      const children: BudgetRow[] = entry.categories.map((category) => ({
        id: category.id,
        name: category.name,
        assigned: category.assigned_minor,
        activity: category.activity_minor,
        available: category.available_minor,
        target: category.target,
        snoozed: category.target?.snoozed ?? false,
        hidden: category.is_hidden,
        category,
        pendingGroupId: null,
        locked: entry.group.is_locked,
        groupId: entry.group.id,
        children: [],
      }));
      if (addingCategoryGroupId.value === entry.group.id) {
        children.push({
          id: `pending-${entry.group.id}`,
          name: "",
          assigned: "0.00",
          activity: "0.00",
          available: "0.00",
          target: null,
          snoozed: false,
          hidden: false,
          category: null,
          pendingGroupId: entry.group.id,
          locked: false,
          groupId: entry.group.id,
          children: [],
        });
      }
      return {
        id: entry.group.id,
        name: entry.group.name,
        assigned: sumOf(entry.categories, "assigned_minor"),
        activity: sumOf(entry.categories, "activity_minor"),
        available: sumOf(entry.categories, "available_minor"),
        target: null,
        snoozed: false,
        hidden: entry.group.is_hidden,
        category: null,
        pendingGroupId: null,
        locked: entry.group.is_locked,
        groupId: entry.group.id,
        children,
      };
    });
});

const visibleCategories = computed(() =>
  rows.value.flatMap((row) =>
    row.children.filter((child) => child.category).map((child) => child.category as MonthCategory),
  ),
);

watch(
  rows,
  (value) => {
    const next: Record<string, boolean> = {};
    for (const row of value) {
      next[row.id] = expanded.value[row.id] ?? true;
    }
    expanded.value = next;
  },
  { immediate: true },
);

const recent = useTransactionsQuery(
  budgetId,
  computed(() => ({ category: selectedId.value ?? "", month: month.value, page: 1 })),
);
const recentItems = computed(() => (recent.data.value?.items ?? []).slice(0, 5));

const rtaMinor = computed(() => minorFromWire(view.data.value?.rta_minor ?? "0.00"));
const rta = computed(() => formatMoney(view.data.value?.rta_minor ?? "0.00"));
const hasBudget = computed(() => budgetId.value.length > 0);

const categoriesQuery = useCategoriesQuery(budgetId);
const allGroups = computed(() => categoriesQuery.data.value?.groups ?? []);
const allCategories = computed(() => categoriesQuery.data.value?.items ?? []);

const createGroup = useCreateGroupMutation();
const updateGroup = useUpdateGroupMutation();
const removeGroup = useDeleteGroupMutation();
const createCategory = useCreateCategoryMutation();
const updateCategory = useUpdateCategoryMutation();
const removeCategory = useDeleteCategoryMutation();
const groupReorder = useReorderGroupsMutation();
const categoryReorder = useReorderCategoriesMutation();

interface DragState {
  kind: "group" | "category";
  id: string;
  groupId: string;
  overId: string | null;
  after: boolean;
  active: boolean;
  startX: number;
  startY: number;
}

const drag = ref<DragState | null>(null);
const flatRows = computed<BudgetRow[]>(() =>
  rows.value
    .flatMap((group) => [group, ...(expanded.value[group.id] === false ? [] : group.children)])
    .filter((row) => !row.pendingGroupId),
);
const rowsById = computed(() => new Map(flatRows.value.map((row) => [row.id, row])));

function dragClass(row: BudgetRow): string {
  const state = drag.value;
  if (!state?.active) {
    return "";
  }
  if (state.id === row.id) {
    return "bajet-reorder-dragging";
  }
  if (state.overId === row.id) {
    return state.after ? "bajet-reorder-after" : "bajet-reorder-before";
  }
  return "";
}

function locateRow(x: number, y: number): { row: BudgetRow; rect: DOMRect } | null {
  const element = document.elementFromPoint(x, y) as HTMLElement | null;
  if (!element) {
    return null;
  }
  const gridRow = element.closest<HTMLElement>("[data-row-id]");
  const gridRowId = gridRow?.dataset.rowId;
  if (gridRow && gridRowId) {
    const row = rowsById.value.get(gridRowId);
    if (row) {
      return { row, rect: gridRow.getBoundingClientRect() };
    }
  }
  const marker = element.closest<HTMLElement>("[data-reorder-id]");
  if (!marker) {
    return null;
  }
  const row = rowsById.value.get(marker.dataset.reorderId ?? "");
  return row ? { row, rect: marker.getBoundingClientRect() } : null;
}

function validDropTarget(state: DragState, target: BudgetRow): boolean {
  if (target.id === state.id || target.locked || target.pendingGroupId) {
    return false;
  }
  return state.kind === "group" ? target.category === null : true;
}

function onDragMove(event: PointerEvent): void {
  const state = drag.value;
  if (!state) {
    return;
  }
  if (!state.active) {
    if (Math.hypot(event.clientX - state.startX, event.clientY - state.startY) < 5) {
      return;
    }
    state.active = true;
    document.body.style.userSelect = "none";
  }
  event.preventDefault();
  const target = locateRow(event.clientX, event.clientY);
  if (!target || !validDropTarget(state, target.row)) {
    state.overId = null;
    return;
  }
  state.overId = target.row.id;
  state.after = event.clientY > target.rect.top + target.rect.height / 2;
}

function finishDrag(): void {
  window.removeEventListener("pointermove", onDragMove);
  window.removeEventListener("pointerup", onDragEnd);
  window.removeEventListener("pointercancel", cancelDrag);
  document.body.style.userSelect = "";
  drag.value = null;
}

function commitDrag(state: DragState): void {
  const viewGroups = view.data.value?.groups ?? [];
  if (state.kind === "group") {
    const ids = viewGroups.map((group) => group.id);
    const locked = new Set(viewGroups.filter((group) => group.is_locked).map((group) => group.id));
    const next = reorderWithAnchors({
      ids,
      locked,
      sourceId: state.id,
      targetId: state.overId ?? "",
      after: state.after,
    });
    if (next.join("|") !== ids.join("|")) {
      groupReorder.mutate({ budgetId: budgetId.value, month: month.value, ids: next });
    }
    return;
  }
  const target = rowsById.value.get(state.overId ?? "");
  if (!target) {
    return;
  }
  const currentItems = viewGroups.flatMap((entry) =>
    entry.categories.map((category) => ({ id: category.id, groupId: entry.id })),
  );
  const nextGroups = viewGroups.map((entry) => ({
    id: entry.id,
    categoryIds: entry.categories.map((category) => category.id),
  }));
  const source = nextGroups.find((entry) => entry.id === state.groupId);
  const destination = nextGroups.find((entry) => entry.id === target.groupId);
  if (!source || !destination) {
    return;
  }
  source.categoryIds = source.categoryIds.filter((id) => id !== state.id);
  let insertIndex = 0;
  if (target.category) {
    insertIndex = destination.categoryIds.indexOf(target.id) + (state.after ? 1 : 0);
  } else if (state.after) {
    insertIndex = destination.categoryIds.length;
  }
  if (insertIndex < 0) {
    return;
  }
  destination.categoryIds.splice(insertIndex, 0, state.id);
  const nextItems = nextGroups.flatMap((entry) => entry.categoryIds.map((id) => ({ id, groupId: entry.id })));
  const changed =
    nextItems.length !== currentItems.length ||
    nextItems.some(
      (item, index) => item.id !== currentItems[index]?.id || item.groupId !== currentItems[index]?.groupId,
    );
  if (changed) {
    categoryReorder.mutate({ budgetId: budgetId.value, month: month.value, items: nextItems });
  }
}

function onDragEnd(): void {
  const state = drag.value;
  if (!state) {
    return;
  }
  if (state.active && state.overId && state.overId !== state.id) {
    commitDrag(state);
  }
  finishDrag();
}

function cancelDrag(): void {
  finishDrag();
}

function startDrag(event: PointerEvent, kind: DragState["kind"], row: BudgetRow): void {
  if (drag.value || row.locked || row.pendingGroupId || filter.value !== "all") {
    return;
  }
  drag.value = {
    kind,
    id: row.id,
    groupId: row.groupId,
    overId: null,
    after: false,
    active: false,
    startX: event.clientX,
    startY: event.clientY,
  };
  window.addEventListener("pointermove", onDragMove, { passive: false });
  window.addEventListener("pointerup", onDragEnd);
  window.addEventListener("pointercancel", cancelDrag);
}

function startGroupCreate(): void {
  newGroupName.value = "";
  addingGroup.value = true;
  void nextTick(() => newGroupInput.value?.inputRef?.focus());
}

function cancelGroupCreate(): void {
  addingGroup.value = false;
  newGroupName.value = "";
}

function submitGroupCreate(): void {
  const name = newGroupName.value.trim();
  if (name === "") {
    return;
  }
  createGroup.mutate(
    { budgetId: budgetId.value, body: { name, sort_order: allGroups.value.length, is_hidden: false } },
    {
      onSuccess: () => {
        addingGroup.value = false;
        newGroupName.value = "";
      },
    },
  );
}

function startCategoryCreate(groupId: string): void {
  addingCategoryGroupId.value = groupId;
  expanded.value = { ...expanded.value, [groupId]: true };
  newCategoryName.value = "";
  void nextTick(() => document.querySelector<HTMLInputElement>("[data-new-category-input]")?.focus());
}

function cancelCategoryCreate(): void {
  addingCategoryGroupId.value = null;
  newCategoryName.value = "";
}

function submitCategoryCreate(): void {
  const groupId = addingCategoryGroupId.value;
  const name = newCategoryName.value.trim();
  if (groupId === null || name === "") {
    return;
  }
  const siblings = allCategories.value.filter((entry) => entry.group_public_id === groupId);
  createCategory.mutate(
    {
      budgetId: budgetId.value,
      body: { group_public_id: groupId, name, sort_order: siblings.length, is_hidden: false },
    },
    {
      onSuccess: () => {
        addingCategoryGroupId.value = null;
        newCategoryName.value = "";
      },
    },
  );
}

interface ContextEdit {
  kind: "group" | "category";
  id: string;
  groupId: string;
  name: string;
  hidden: boolean;
  x: number;
  y: number;
}

const contextEdit = ref<ContextEdit | null>(null);
const contextInput = ref<{ inputRef?: HTMLInputElement } | null>(null);
const contextLeft = computed(() => Math.max(8, Math.min((contextEdit.value?.x ?? 0) + 4, window.innerWidth - 340)));
const contextTop = computed(() => Math.max(8, Math.min((contextEdit.value?.y ?? 0) + 4, window.innerHeight - 150)));

function openContext(edit: ContextEdit): void {
  closeCellMenu();
  contextEdit.value = edit;
  void nextTick(() => contextInput.value?.inputRef?.focus());
}

function closeContext(): void {
  contextEdit.value = null;
}

interface CellMenuItem {
  label: string;
  icon: string;
  disabled?: boolean;
  onSelect: () => void;
}

interface CellMenuState {
  x: number;
  y: number;
  items: CellMenuItem[];
}

const cellMenu = ref<CellMenuState | null>(null);
const cellMenuLeft = computed(() => Math.max(8, Math.min((cellMenu.value?.x ?? 0) + 4, window.innerWidth - 224)));
const cellMenuTop = computed(() =>
  Math.max(
    8,
    Math.min((cellMenu.value?.y ?? 0) + 4, window.innerHeight - 48 - (cellMenu.value?.items.length ?? 0) * 36),
  ),
);

function openCellMenu(x: number, y: number, items: CellMenuItem[]): void {
  if (items.length === 0) {
    return;
  }
  closeContext();
  cellMenu.value = { x, y, items };
}

function closeCellMenu(): void {
  cellMenu.value = null;
}

function runCellMenu(item: CellMenuItem): void {
  closeCellMenu();
  item.onSelect();
}

function cellMenuFor(row: BudgetRow, columnId: string): CellMenuItem[] {
  if (!row.category) {
    return [];
  }
  const category = row.category;
  if (columnId === "assigned") {
    return [
      { label: t("budget.plan"), icon: icons.target, onSelect: () => planTarget(category) },
      { label: t("budget.move"), icon: icons.move, onSelect: () => openMove(row.id) },
    ];
  }
  if (columnId === "activity") {
    return [
      {
        label: t("budget.detail"),
        icon: icons.transactions,
        onSelect: () => {
          selectedId.value = category.id;
        },
      },
    ];
  }
  if (columnId === "available") {
    return [
      { label: t("budget.plan"), icon: icons.target, onSelect: () => planTarget(category) },
      {
        label: category.target?.snoozed ? t("budget.unsnooze") : t("budget.snooze"),
        icon: icons.snooze,
        onSelect: () => toggleSnooze(category),
      },
      { label: t("budget.move"), icon: icons.move, onSelect: () => openMove(row.id) },
    ];
  }
  return [];
}

function openGroupContext(row: BudgetRow, x: number, y: number): void {
  if (row.category) {
    return;
  }
  openContext({ kind: "group", id: row.id, groupId: row.id, name: row.name, hidden: row.hidden, x, y });
}

function openCategoryContext(row: BudgetRow, x: number, y: number): void {
  if (!row.category) {
    return;
  }
  selectedId.value = row.category.id;
  const source = allCategories.value.find((entry) => entry.public_id === row.category?.id);
  openContext({
    kind: "category",
    id: row.category.id,
    groupId: source?.group_public_id ?? "",
    name: row.category.name,
    hidden: row.category.is_hidden,
    x,
    y,
  });
}

function openEditorFromMenu(row: BudgetRow): void {
  const x = Math.max(16, Math.round(window.innerWidth / 2 - 160));
  if (row.category) {
    openCategoryContext(row, x, 140);
    return;
  }
  openGroupContext(row, x, 140);
}

function saveContext(): void {
  const edit = contextEdit.value;
  if (!edit) {
    return;
  }
  const name = edit.name.trim();
  if (name === "") {
    return;
  }
  if (edit.kind === "group") {
    const source = allGroups.value.find((entry) => entry.public_id === edit.id);
    updateGroup.mutate(
      {
        budgetId: budgetId.value,
        groupId: edit.id,
        body: { name, sort_order: source?.sort_order ?? 0, is_hidden: edit.hidden },
      },
      { onSuccess: () => closeContext() },
    );
    return;
  }
  const source = allCategories.value.find((entry) => entry.public_id === edit.id);
  updateCategory.mutate(
    {
      budgetId: budgetId.value,
      categoryId: edit.id,
      body: {
        group_public_id: edit.groupId || source?.group_public_id || "",
        name,
        sort_order: source?.sort_order ?? 0,
        is_hidden: edit.hidden,
      },
    },
    { onSuccess: () => closeContext() },
  );
}

function toggleContextHidden(): void {
  const edit = contextEdit.value;
  if (!edit) {
    return;
  }
  if (edit.kind === "group") {
    const source = allGroups.value.find((entry) => entry.public_id === edit.id);
    updateGroup.mutate(
      {
        budgetId: budgetId.value,
        groupId: edit.id,
        body: { name: edit.name.trim() || edit.name, sort_order: source?.sort_order ?? 0, is_hidden: !edit.hidden },
      },
      { onSuccess: () => closeContext() },
    );
    return;
  }
  const source = allCategories.value.find((entry) => entry.public_id === edit.id);
  updateCategory.mutate(
    {
      budgetId: budgetId.value,
      categoryId: edit.id,
      body: {
        group_public_id: edit.groupId || source?.group_public_id || "",
        name: edit.name.trim() || edit.name,
        sort_order: source?.sort_order ?? 0,
        is_hidden: !edit.hidden,
      },
    },
    { onSuccess: () => closeContext() },
  );
}

function deleteContext(): void {
  const edit = contextEdit.value;
  if (!edit) {
    return;
  }
  if (edit.kind === "group") {
    removeGroup.mutate({ budgetId: budgetId.value, groupId: edit.id }, { onSuccess: () => closeContext() });
    return;
  }
  removeCategory.mutate({ budgetId: budgetId.value, categoryId: edit.id }, { onSuccess: () => closeContext() });
}

function setHidden(kind: "group" | "category", id: string, hidden: boolean): void {
  if (kind === "group") {
    const source = allGroups.value.find((entry) => entry.public_id === id);
    if (source) {
      updateGroup.mutate({
        budgetId: budgetId.value,
        groupId: id,
        body: { name: source.name, sort_order: source.sort_order, is_hidden: hidden },
      });
    }
    return;
  }
  const source = allCategories.value.find((entry) => entry.public_id === id);
  if (source) {
    updateCategory.mutate({
      budgetId: budgetId.value,
      categoryId: id,
      body: {
        group_public_id: source.group_public_id,
        name: source.name,
        sort_order: source.sort_order,
        is_hidden: hidden,
      },
    });
  }
}

function toggleRowHidden(row: BudgetRow): void {
  if (!row.category) {
    return;
  }
  setHidden("category", row.category.id, !row.hidden);
}

function moveGroup(id: string, delta: number): void {
  const sorted = [...allGroups.value].sort((left, right) => left.sort_order - right.sort_order);
  const index = sorted.findIndex((entry) => entry.public_id === id);
  const current = sorted[index];
  const target = sorted[index + delta];
  if (!current || !target) {
    return;
  }
  updateGroup.mutate({
    budgetId: budgetId.value,
    groupId: current.public_id,
    body: { name: current.name, sort_order: target.sort_order, is_hidden: current.is_hidden },
  });
  updateGroup.mutate({
    budgetId: budgetId.value,
    groupId: target.public_id,
    body: { name: target.name, sort_order: current.sort_order, is_hidden: target.is_hidden },
  });
}

function moveCategory(id: string, delta: number): void {
  const source = allCategories.value.find((entry) => entry.public_id === id);
  if (!source) {
    return;
  }
  const siblings = allCategories.value
    .filter((entry) => entry.group_public_id === source.group_public_id)
    .sort((left, right) => left.sort_order - right.sort_order);
  const index = siblings.findIndex((entry) => entry.public_id === id);
  const current = siblings[index];
  const target = siblings[index + delta];
  if (!current || !target) {
    return;
  }
  for (const [entry, order] of [
    [current, target.sort_order],
    [target, current.sort_order],
  ] as const) {
    updateCategory.mutate({
      budgetId: budgetId.value,
      categoryId: entry.public_id,
      body: { group_public_id: entry.group_public_id, name: entry.name, sort_order: order, is_hidden: entry.is_hidden },
    });
  }
}

function captureBudgetContext(event: MouseEvent): void {
  const element = event.target as HTMLElement | null;
  const rowElement = element?.closest<HTMLElement>("[data-row-id]");
  const rowIdValue = rowElement?.dataset.rowId;
  if (!rowIdValue) {
    return;
  }
  const row = rowsById.value.get(rowIdValue);
  if (!row || row.pendingGroupId) {
    return;
  }
  event.preventDefault();
  const columnId = element?.closest<HTMLElement>("[data-grid-column]")?.dataset.gridColumn ?? "name";
  if (columnId === "name") {
    if (row.category) {
      openCategoryContext(row, event.clientX, event.clientY);
    } else {
      openGroupContext(row, event.clientX, event.clientY);
    }
    return;
  }
  openCellMenu(event.clientX, event.clientY, cellMenuFor(row, columnId));
}

function rowId(row: BudgetRow): string {
  return row.id;
}

function subRows(row: BudgetRow): BudgetRow[] {
  return row.children;
}

function absolute(wire: string): string {
  return formatMinor(Math.abs(minorFromWire(wire)));
}

function assignRow(row: BudgetRow, minor: number): void {
  if (row.category) {
    assign(row.category, minor);
  }
}

function selectRow(event: DataGridRowClickEvent<BudgetRow>): void {
  if (event.row.category) {
    selectedId.value = event.row.category.id;
  }
}

function moveSelection(delta: number): void {
  if (visibleCategories.value.length === 0) {
    return;
  }
  const currentIndex = visibleCategories.value.findIndex((category) => category.id === selectedId.value);
  const nextIndex = Math.min(Math.max(currentIndex + delta, 0), visibleCategories.value.length - 1);
  selectedId.value = visibleCategories.value[nextIndex]?.id ?? null;
}

function goMonth(delta: number): void {
  void router.push(`/${budgetId.value}/budget/${shiftMonth(month.value, delta)}`);
}

function goToMonth(value: string): void {
  void router.push(`/${budgetId.value}/budget/${value}`);
}

function openActiveRowMenu(event: KeyboardEvent): void {
  if (event.key !== "Enter") {
    return;
  }
  const target = event.target as HTMLElement | null;
  if (!target || target.closest("button, input, a, [contenteditable]")) {
    return;
  }
  const trigger = target.closest("[data-row-id]")?.querySelector<HTMLButtonElement>("[data-row-actions]");
  if (!trigger) {
    return;
  }
  event.preventDefault();
  event.stopPropagation();
  trigger.click();
}

const monthMenuItems = computed(() => {
  const [yearPart, monthPart] = month.value.split("-");
  const year = Number(yearPart);
  const months = Array.from({ length: 12 }, (_, index) => {
    const value = `${yearPart}-${String(index + 1).padStart(2, "0")}`;
    return {
      label: monthName(value),
      icon: value === month.value ? icons.check : undefined,
      onSelect: () => goToMonth(value),
    };
  });
  return [
    months,
    [
      { label: String(year - 1), icon: icons.previous, onSelect: () => goToMonth(`${year - 1}-${monthPart}`) },
      { label: String(year + 1), icon: icons.next, onSelect: () => goToMonth(`${year + 1}-${monthPart}`) },
    ],
    [{ label: t("budget.monthThis"), icon: icons.calendar, onSelect: () => goToMonth(currentMonth()) }],
  ];
});

function assign(category: MonthCategory, minor: number): void {
  assignment.mutate({ budgetId: budgetId.value, month: month.value, categoryId: category.id, amountMinor: minor });
}

function assignSelected(minor: number): void {
  if (selected.value) {
    assign(selected.value, minor);
  }
}

function snoozeSelected(): void {
  if (selected.value) {
    toggleSnooze(selected.value);
  }
}

function moveSelected(): void {
  if (selected.value) {
    openMove(selected.value.id);
  }
}

const targetEditToken = ref(0);

function planTarget(category: MonthCategory): void {
  selectedId.value = category.id;
  targetEditToken.value += 1;
}

function toggleSnooze(category: MonthCategory): void {
  snooze.mutate({
    budgetId: budgetId.value,
    month: month.value,
    categoryId: category.id,
    snoozed: !category.target?.snoozed,
  });
}

const underfunded = computed(() =>
  categories.value
    .filter(
      (category) => category.target && minorFromWire(category.target.underfunded_minor) > 0 && !category.target.snoozed,
    )
    .map((category) => ({ category, underfundedMinor: minorFromWire(category.target?.underfunded_minor ?? "0.00") })),
);

type AutoAssignMode =
  | "underfunded"
  | "assignedLast"
  | "spentLast"
  | "averageAssigned"
  | "averageSpent"
  | "resetAvailable"
  | "resetAssigned";

const autoBusy = ref(false);
const activeBudget = useBudgetSummary(budgets, budgetId);
const firstMonth = computed(() => activeBudget.value?.first_month ?? month.value);

function historyMonths(count: number): string[] {
  const months: string[] = [];
  for (let offset = 1; offset <= count; offset += 1) {
    const candidate = shiftMonth(month.value, -offset);
    if (candidate < firstMonth.value) {
      break;
    }
    months.push(candidate);
  }
  return months;
}

function historicalAmount(views: MonthView[], categoryId: string, field: "assigned_minor" | "activity_minor"): number {
  let total = 0;
  for (const monthView of views) {
    const category = monthView.groups.flatMap((group) => group.categories).find((entry) => entry.id === categoryId);
    total += minorFromWire(category?.[field] ?? "0.00");
  }
  return total;
}

async function applyAutoAssign(mode: AutoAssignMode): Promise<void> {
  if (autoBusy.value) {
    return;
  }
  if (mode === "underfunded") {
    bulkAssignment.mutate({
      budgetId: budgetId.value,
      month: month.value,
      items: underfunded.value.map((entry) => ({
        categoryId: entry.category.id,
        amountMinor: minorFromWire(entry.category.assigned_minor) + entry.underfundedMinor,
      })),
    });
    return;
  }
  if (mode === "resetAssigned") {
    bulkAssignment.mutate({
      budgetId: budgetId.value,
      month: month.value,
      items: categories.value.map((category) => ({ categoryId: category.id, amountMinor: 0 })),
    });
    return;
  }
  if (mode === "resetAvailable") {
    bulkAssignment.mutate({
      budgetId: budgetId.value,
      month: month.value,
      items: categories.value.map((category) => ({
        categoryId: category.id,
        amountMinor: minorFromWire(category.assigned_minor) - minorFromWire(category.available_minor),
      })),
    });
    return;
  }
  const months = historyMonths(mode === "averageAssigned" || mode === "averageSpent" ? 3 : 1);
  if (months.length === 0) {
    toast.add({ title: t("budget.noHistory"), color: "warning", duration: 4000 });
    return;
  }
  autoBusy.value = true;
  try {
    const views = await Promise.all(months.map((value) => fetchMonthView(budgetId.value, value)));
    const items = categories.value.map((category) => {
      const assignedTotal = historicalAmount(views, category.id, "assigned_minor");
      const spentTotal = -historicalAmount(views, category.id, "activity_minor");
      let amountMinor = 0;
      if (mode === "assignedLast") {
        amountMinor = assignedTotal;
      } else if (mode === "spentLast") {
        amountMinor = Math.max(0, spentTotal);
      } else if (mode === "averageAssigned") {
        amountMinor = Math.round(assignedTotal / views.length);
      } else if (mode === "averageSpent") {
        amountMinor = Math.round(Math.max(0, spentTotal) / views.length);
      }
      return { categoryId: category.id, amountMinor };
    });
    bulkAssignment.mutate({ budgetId: budgetId.value, month: month.value, items });
  } catch {
    toast.add({ title: t("common.error"), color: "error", duration: 5000 });
  } finally {
    autoBusy.value = false;
  }
}

const assignMenuItems = computed<ContextMenuItem[][]>(() => [
  [
    {
      label: t("budget.autoUnderfunded"),
      icon: icons.target,
      disabled: underfunded.value.length === 0 || bulkAssignment.isPending.value,
      onSelect: () => void applyAutoAssign("underfunded"),
    },
  ],
  [
    {
      label: t("budget.autoAssignedLast"),
      icon: icons.previous,
      disabled: autoBusy.value || bulkAssignment.isPending.value,
      onSelect: () => void applyAutoAssign("assignedLast"),
    },
    {
      label: t("budget.autoSpentLast"),
      icon: icons.transactions,
      disabled: autoBusy.value || bulkAssignment.isPending.value,
      onSelect: () => void applyAutoAssign("spentLast"),
    },
  ],
  [
    {
      label: t("budget.autoAverageAssigned"),
      icon: icons.calendar,
      disabled: autoBusy.value || bulkAssignment.isPending.value,
      onSelect: () => void applyAutoAssign("averageAssigned"),
    },
    {
      label: t("budget.autoAverageSpent"),
      icon: icons.calendar,
      disabled: autoBusy.value || bulkAssignment.isPending.value,
      onSelect: () => void applyAutoAssign("averageSpent"),
    },
  ],
  [
    {
      label: t("budget.autoResetAvailable"),
      icon: icons.refresh,
      disabled: autoBusy.value || bulkAssignment.isPending.value,
      onSelect: () => void applyAutoAssign("resetAvailable"),
    },
    {
      label: t("budget.autoResetAssigned"),
      icon: icons.undo,
      disabled: autoBusy.value || bulkAssignment.isPending.value,
      onSelect: () => void applyAutoAssign("resetAssigned"),
    },
  ],
]);

const moveSchema = z.object({
  from: z.string().min(1, t("budget.moveSelect")),
  to: z.string().min(1, t("budget.moveSelect")),
  amount: z.string().min(1, t("budget.amountRequired")),
});

const moveOpen = ref(false);
const moveState = ref({ from: "", to: "", amount: "" });

const categoryOptions = computed(() =>
  categories.value.map((category) => ({ label: category.name, value: category.id })),
);

function openMove(fromId?: string): void {
  moveState.value = {
    from: fromId ?? selectedId.value ?? categories.value[0]?.id ?? "",
    to: categories.value.find((category) => category.id !== (fromId ?? selectedId.value))?.id ?? "",
    amount: "",
  };
  moveOpen.value = true;
}

function submitMove(): void {
  const parsed = parseAmountInput(moveState.value.amount);
  if (parsed === null || parsed <= 0 || moveState.value.from === moveState.value.to) {
    toast.add({ title: t("budget.moveInvalid"), color: "error", duration: 4000 });
    return;
  }
  movement.mutate(
    {
      budgetId: budgetId.value,
      month: month.value,
      fromCategoryId: moveState.value.from,
      toCategoryId: moveState.value.to,
      amountMinor: parsed,
    },
    { onSuccess: () => (moveOpen.value = false) },
  );
}

function saveSelectedTarget(payload: {
  cadence: string;
  behavior: string;
  amountMinor: number;
  dueDay: number | null;
  dueMonth: number | null;
  dueDate: string | null;
  repeatMonths: number | null;
  startMonth: string | null;
  endMonth: string | null;
}): void {
  if (!selected.value) {
    return;
  }
  target.mutate({
    budgetId: budgetId.value,
    categoryId: selected.value.id,
    cadence: payload.cadence,
    behavior: payload.behavior,
    amountMinor: payload.amountMinor,
    dueDay: payload.dueDay,
    dueMonth: payload.dueMonth,
    dueDate: payload.dueDate,
    repeatMonths: payload.repeatMonths,
    startMonth: payload.startMonth,
    endMonth: payload.endMonth,
  });
}

watch(month, () => {
  selectedId.value = null;
});

const desktopQuery = window.matchMedia("(min-width: 1024px)");
const wideQuery = window.matchMedia("(min-width: 768px)");

function syncDesktop(): void {
  isDesktop.value = desktopQuery.matches;
  isWide.value = wideQuery.matches;
}

onMounted(() => {
  syncDesktop();
  desktopQuery.addEventListener("change", syncDesktop);
  wideQuery.addEventListener("change", syncDesktop);
});

onUnmounted(() => {
  desktopQuery.removeEventListener("change", syncDesktop);
  wideQuery.removeEventListener("change", syncDesktop);
});

useShortcuts({
  search: () => router.push(`/${budgetId.value}/transactions`),
  add: () => router.push(`/${budgetId.value}/transactions`),
  next: () => moveSelection(1),
  previous: () => moveSelection(-1),
  escape: () => {
    selectedId.value = null;
    closeContext();
    closeCellMenu();
  },
});

function rowMenuFor(row: BudgetRow) {
  if (row.pendingGroupId) {
    return [];
  }
  if (!row.category) {
    return [
      [
        {
          label: t("budget.addCategory"),
          icon: icons.add,
          disabled: row.locked,
          onSelect: () => startCategoryCreate(row.id),
        },
        { label: t("budget.editGroup"), icon: icons.edit, onSelect: () => openEditorFromMenu(row) },
      ],
      [
        {
          label: row.hidden ? t("budget.unhide") : t("budget.hide"),
          icon: row.hidden ? icons.show : icons.hide,
          onSelect: () => setHidden("group", row.id, !row.hidden),
        },
        { label: t("settings.orderUp"), icon: icons.up, disabled: row.locked, onSelect: () => moveGroup(row.id, -1) },
        {
          label: t("settings.orderDown"),
          icon: icons.down,
          disabled: row.locked,
          onSelect: () => moveGroup(row.id, 1),
        },
      ],
      [
        {
          label: t("budget.deleteGroup"),
          icon: icons.delete,
          color: "error",
          disabled: row.locked,
          onSelect: () => removeGroup.mutate({ budgetId: budgetId.value, groupId: row.id }),
        },
      ],
    ];
  }
  const category = row.category;
  return [
    [
      { label: t("budget.move"), icon: icons.move, onSelect: () => openMove(row.id) },
      { label: t("budget.plan"), icon: icons.preferences, onSelect: () => planTarget(category) },
      { label: t("budget.snooze"), icon: icons.snooze, onSelect: () => toggleSnooze(category) },
    ],
    [
      { label: t("budget.editCategory"), icon: icons.edit, onSelect: () => openEditorFromMenu(row) },
      {
        label: t("budget.addCategory"),
        icon: icons.add,
        disabled: row.locked,
        onSelect: () => startCategoryCreate(contextGroupFor(row)),
      },
      {
        label: row.hidden ? t("budget.unhide") : t("budget.hide"),
        icon: row.hidden ? icons.show : icons.hide,
        onSelect: () => setHidden("category", row.id, !row.hidden),
      },
    ],
    [
      { label: t("settings.orderUp"), icon: icons.up, disabled: row.locked, onSelect: () => moveCategory(row.id, -1) },
      {
        label: t("settings.orderDown"),
        icon: icons.down,
        disabled: row.locked,
        onSelect: () => moveCategory(row.id, 1),
      },
      {
        label: t("budget.deleteCategory"),
        icon: icons.delete,
        color: "error",
        disabled: row.locked,
        onSelect: () => removeCategory.mutate({ budgetId: budgetId.value, categoryId: row.id }),
      },
    ],
  ];
}

function contextGroupFor(row: BudgetRow): string {
  return allCategories.value.find((entry) => entry.public_id === row.id)?.group_public_id ?? "";
}

function cadenceLabel(category: MonthCategory): string {
  const cadence = category.target?.cadence;
  if (cadence === "weekly") {
    return t("budget.cadenceWeekly");
  }
  if (cadence === "yearly") {
    return t("budget.cadenceYearly");
  }
  if (cadence === "custom") {
    return t("budget.cadenceCustom");
  }
  if (cadence === "by_date") {
    return t("budget.cadenceByDate");
  }
  return t("budget.cadenceMonthly");
}

function categoryHint(category: MonthCategory): string {
  const available = minorFromWire(category.available_minor);
  if (available < 0) {
    return t("budget.statusOver", { amount: formatMinor(Math.abs(available)) });
  }
  const target = category.target;
  if (!target) {
    return "";
  }
  if (target.snoozed) {
    return t("budget.snoozed");
  }
  if (minorFromWire(target.underfunded_minor) > 0) {
    return t("budget.statusUnder", { amount: formatMoney(target.underfunded_minor) });
  }
  return t("budget.targetLine", { amount: formatMoney(target.amount_minor), cadence: cadenceLabel(category) });
}

function fundedPercent(category: MonthCategory): number {
  if (!category.target) {
    return 0;
  }
  const underfunded = minorFromWire(category.target.underfunded_minor);
  if (underfunded <= 0) {
    return 100;
  }
  const available = Math.max(minorFromWire(category.available_minor), 0);
  return Math.min(100, Math.round((available / Math.max(available + underfunded, 1)) * 100));
}

function fundedColor(category: MonthCategory): "success" | "warning" | "error" {
  const available = minorFromWire(category.available_minor);
  if (available < 0) {
    return "error";
  }
  const underfunded = minorFromWire(category.target?.underfunded_minor ?? "0.00");
  return underfunded > 0 ? "warning" : "success";
}

function rowClass(row: BudgetRow): string {
  const classes = row.category ? [] : ["bg-elevated/40"];
  if (row.hidden) {
    classes.push("opacity-60");
  }
  if (row.category?.id === selectedId.value) {
    classes.push("bg-primary/10");
  }
  const dragState = dragClass(row);
  if (dragState !== "") {
    classes.push(dragState);
  }
  return classes.join(" ");
}

function selectChild(row: BudgetRow): void {
  if (row.category) {
    selectedId.value = row.category.id;
  }
}

const content = ref<HTMLElement | null>(null);

function forwardWheel(event: WheelEvent): void {
  if (event.ctrlKey) {
    return;
  }
  const target = event.target instanceof Element ? event.target : null;
  if (target?.closest("[data-grid-scroll]")) {
    return;
  }
  const aside = target?.closest("aside");
  const panel = aside?.querySelector<HTMLElement>("[data-budget-panel-scroll]");
  if (panel && panel.scrollHeight > panel.clientHeight + 1) {
    return;
  }
  const scroll = content.value?.querySelector<HTMLElement>("[data-grid-scroll]");
  if (!scroll || scroll.scrollHeight <= scroll.clientHeight) {
    return;
  }
  event.preventDefault();
  scroll.scrollTop += event.deltaY;
}
</script>

<template>
  <AppLayout :title="t('nav.budget')" hide-navbar fill>
    <template #toolbar>
      <header class="bajet-page-header px-4 py-3 sm:px-5">
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div class="flex flex-wrap items-center gap-2">
            <UFieldGroup>
              <UButton
                :icon="icons.previous"
                color="neutral"
                variant="outline"
                :aria-label="t('budget.monthPrev')"
                @click="goMonth(-1)" />
              <UDropdownMenu :items="monthMenuItems" :content="{ align: 'start' }">
                <UButton
                  color="neutral"
                  variant="ghost"
                  :label="monthLabel(month)"
                  :trailing-icon="icons.chevronDown"
                  :aria-label="t('budget.pickMonth')" />
              </UDropdownMenu>
              <UButton
                :icon="icons.next"
                color="neutral"
                variant="outline"
                :aria-label="t('budget.monthNext')"
                @click="goMonth(1)" />
            </UFieldGroup>
            <UndoButtons class="hidden lg:flex" />
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <div
              class="rounded-lg px-3.5 py-1.5 text-right leading-tight"
              :class="rtaMinor < 0 ? 'bg-error/10 text-error' : 'bg-success/10 text-success'"
              aria-live="polite"
              :aria-label="t('budget.ariaTotal', { amount: rta })">
              <p class="text-base font-semibold tabular-nums sm:text-lg">{{ rta }}</p>
              <p class="text-[11px] font-medium">
                {{ rtaMinor < 0 ? t("budget.rtaNegative") : t("budget.rta") }}
              </p>
            </div>
            <UDropdownMenu :items="assignMenuItems" :content="{ align: 'end' }">
              <UButton
                color="success"
                :label="t('budget.assign')"
                :trailing-icon="icons.chevronDown"
                :disabled="!hasBudget"
                :loading="bulkAssignment.isPending.value || autoBusy" />
            </UDropdownMenu>
          </div>
        </div>

        <div class="mt-3 flex flex-wrap items-center gap-2">
          <UTabs
            :items="filters"
            :model-value="filter"
            :content="false"
            size="sm"
            :aria-label="t('budget.filterAria')"
            @update:model-value="(value: string | number) => (filter = String(value) as Filter)" />
          <UButton
            class="ml-auto"
            color="neutral"
            variant="outline"
            size="sm"
            :icon="icons.add"
            :label="t('budget.addGroup')"
            @click="startGroupCreate" />
        </div>

        <div v-if="addingGroup" class="mt-3 flex flex-wrap items-center gap-2">
          <UInput
            ref="newGroupInput"
            v-model="newGroupName"
            size="sm"
            :placeholder="t('budget.newGroupName')"
            :aria-label="t('budget.newGroupName')"
            class="max-w-72 min-w-48 flex-1"
            @keydown.enter.prevent="submitGroupCreate"
            @keydown.esc.prevent="cancelGroupCreate" />
          <UButton
            :icon="icons.check"
            color="success"
            size="sm"
            :aria-label="t('common.save')"
            :loading="createGroup.isPending.value"
            @click="submitGroupCreate" />
          <UButton
            :icon="icons.close"
            color="neutral"
            variant="ghost"
            size="sm"
            :aria-label="t('common.cancel')"
            @click="cancelGroupCreate" />
        </div>
      </header>
    </template>

    <div
      ref="content"
      class="grid gap-4 py-3 lg:min-h-0 lg:flex-1 lg:grid-cols-[minmax(0,1fr)_22rem] lg:grid-rows-[minmax(0,1fr)]"
      @wheel="forwardWheel">
      <div
        v-if="isWide"
        class="flex min-w-0 flex-col lg:min-h-0"
        @keydown.capture="openActiveRowMenu"
        @contextmenu.capture="captureBudgetContext">
        <DataGrid
          v-model:expanded="expanded"
          fill
          class="lg:min-h-0 lg:flex-1"
          :rows="rows"
          :columns="columns"
          :loading="view.isPending.value"
          :get-row-id="rowId"
          :get-sub-rows="subRows"
          :row-class="rowClass"
          :empty-text="t('common.empty')"
          :aria-label="t('budget.title')"
          :show-default-expander="false"
          grid-id="budget"
          sticky-header
          @row-click="selectRow">
          <template #cell-name="{ row, expanded, toggleExpanded }">
            <div v-if="row.pendingGroupId" class="flex items-center gap-2 md:pl-5">
              <UInput
                v-model="newCategoryName"
                data-new-category-input
                size="xs"
                :placeholder="t('budget.newCategoryName')"
                :aria-label="t('budget.newCategoryName')"
                class="min-w-40 flex-1"
                @keydown.enter.prevent="submitCategoryCreate"
                @keydown.esc.prevent="cancelCategoryCreate" />
              <UButton
                :icon="icons.check"
                color="success"
                size="xs"
                :aria-label="t('common.save')"
                :loading="createCategory.isPending.value"
                @click="submitCategoryCreate" />
              <UButton
                :icon="icons.close"
                color="neutral"
                variant="ghost"
                size="xs"
                :aria-label="t('common.cancel')"
                @click="cancelCategoryCreate" />
            </div>
            <div v-else-if="!row.category" class="flex items-center gap-2">
              <ReorderHandle
                :label="row.name"
                :locked="row.locked"
                :disabled="filter !== 'all'"
                @start="(event: PointerEvent) => startDrag(event, 'group', row)" />
              <UButton
                v-if="row.children.length > 0"
                :icon="icons.next"
                color="neutral"
                variant="ghost"
                size="xs"
                :aria-label="t('budget.toggleGroup', { name: row.name })"
                :class="expanded ? 'rotate-90' : ''"
                @click="toggleExpanded?.()" />
              <span class="text-highlighted text-sm font-semibold">{{ row.name }}</span>
              <UBadge v-if="row.hidden" color="neutral" variant="subtle" size="sm" :label="t('budget.hidden')" />
              <UButton
                v-if="!row.locked"
                :icon="icons.add"
                color="neutral"
                variant="ghost"
                size="xs"
                :aria-label="`${t('budget.addCategory')} ${row.name}`"
                @click.stop="startCategoryCreate(row.id)" />
            </div>
            <div v-else class="flex min-w-0 flex-col gap-1 md:pl-5">
              <div class="flex flex-wrap items-center gap-2">
                <ReorderHandle
                  :label="row.name"
                  :locked="row.locked"
                  :disabled="filter !== 'all'"
                  @start="(event: PointerEvent) => startDrag(event, 'category', row)" />
                <span class="text-highlighted text-sm font-medium">{{ row.name }}</span>
                <UBadge v-if="row.hidden" color="neutral" variant="subtle" size="sm" :label="t('budget.hidden')" />
                <UBadge v-if="row.snoozed" color="warning" variant="subtle" size="sm" :label="t('budget.snoozed')" />
              </div>
              <p
                v-if="row.category && categoryHint(row.category)"
                class="text-xs"
                :class="minorFromWire(row.available) < 0 ? 'text-error font-medium' : 'text-muted'">
                {{ categoryHint(row.category) }}
              </p>
              <UProgress
                v-if="row.category?.target && !row.snoozed"
                :model-value="fundedPercent(row.category)"
                :color="fundedColor(row.category)"
                size="xs"
                class="max-w-48" />
            </div>
          </template>

          <template #cell-assigned="{ row }">
            <span v-if="!row.category && !row.pendingGroupId" class="text-highlighted text-sm font-medium tabular-nums">
              {{ formatMoney(row.assigned) }}
            </span>
            <InlineAmount
              v-else-if="row.category"
              :value="row.category.assigned_minor"
              :label="`${t('budget.columnAssigned')} ${row.name}`"
              double-click
              @save="(minor: number) => assignRow(row, minor)" />
          </template>

          <template #cell-activity="{ row }">
            <span
              v-if="!row.pendingGroupId"
              class="tabular-nums"
              :class="!row.category ? 'text-highlighted text-sm font-medium' : 'text-muted text-sm'">
              {{ formatMoney(row.activity) }}
            </span>
          </template>

          <template #cell-available="{ row }">
            <span
              v-if="!row.category && !row.pendingGroupId"
              class="text-sm font-semibold tabular-nums"
              :class="minorFromWire(row.available) < 0 ? 'text-error' : 'text-highlighted'">
              {{ formatMoney(row.available) }}
            </span>
            <AvailablePill v-else-if="row.category" :value="row.available" :category="row.category" />
          </template>
        </DataGrid>
      </div>

      <div v-else class="min-w-0 space-y-3">
        <UCard
          v-for="group in rows"
          :key="group.id"
          :data-reorder-id="group.id"
          :class="[group.hidden ? 'opacity-60' : '', dragClass(group)]"
          :ui="{ body: 'p-0 sm:p-0' }">
          <template #header>
            <div class="flex items-center justify-between gap-2">
              <div class="flex min-w-0 flex-wrap items-center gap-2">
                <ReorderHandle
                  :label="group.name"
                  :locked="group.locked"
                  :disabled="filter !== 'all'"
                  @start="(event: PointerEvent) => startDrag(event, 'group', group)" />
                <h2 class="text-highlighted text-sm font-semibold">{{ group.name }}</h2>
                <UBadge v-if="group.hidden" color="neutral" variant="subtle" size="sm" :label="t('budget.hidden')" />
                <UButton
                  v-if="!group.locked"
                  :icon="icons.add"
                  color="neutral"
                  variant="ghost"
                  size="xs"
                  :aria-label="`${t('budget.addCategory')} ${group.name}`"
                  @click="startCategoryCreate(group.id)" />
              </div>
              <span
                class="text-sm font-semibold tabular-nums"
                :class="minorFromWire(group.available) < 0 ? 'text-error' : 'text-highlighted'">
                {{ formatMoney(group.available) }}
              </span>
            </div>
          </template>

          <ul class="divide-default divide-y">
            <li
              v-for="row in group.children.filter((child) => !child.pendingGroupId)"
              :key="row.id"
              :data-reorder-id="row.id"
              :class="[row.hidden ? 'opacity-60' : '', dragClass(row)]">
              <SwipeRow
                :leading-label="t('budget.detail')"
                :leading-icon="icons.target"
                leading-color="primary"
                :trailing-label="row.hidden ? t('budget.unhide') : t('budget.hide')"
                :trailing-icon="row.hidden ? icons.show : icons.hide"
                trailing-color="warning"
                :content-class="row.category?.id === selectedId ? 'bg-primary/10' : 'bg-default'"
                @leading="selectChild(row)"
                @trailing="toggleRowHidden(row)">
                <div class="flex items-start justify-between gap-3 px-3 py-3">
                  <div class="min-w-0">
                    <div class="flex flex-wrap items-center gap-2">
                      <ReorderHandle
                        :label="row.name"
                        :locked="row.locked"
                        :disabled="filter !== 'all'"
                        @start="(event: PointerEvent) => startDrag(event, 'category', row)" />
                      <UButton
                        color="neutral"
                        variant="ghost"
                        size="sm"
                        class="max-w-full justify-start px-0 font-medium"
                        :label="row.name"
                        @click="selectChild(row)" />
                      <UBadge
                        v-if="row.hidden"
                        color="neutral"
                        variant="subtle"
                        size="sm"
                        :label="t('budget.hidden')" />
                    </div>
                    <p
                      v-if="row.category && categoryHint(row.category)"
                      class="mt-0.5 text-xs"
                      :class="minorFromWire(row.available) < 0 ? 'text-error font-medium' : 'text-muted'">
                      {{ categoryHint(row.category) }}
                    </p>
                    <p class="text-muted mt-1 text-xs">
                      {{ t("budget.columnAssigned") }}
                      <span class="whitespace-nowrap tabular-nums">{{ formatMoney(row.assigned) }}</span>
                      · {{ t("budget.columnActivity") }}
                      <span class="whitespace-nowrap tabular-nums">{{ formatMoney(row.activity) }}</span>
                    </p>
                  </div>

                  <div class="flex shrink-0 flex-col items-end gap-1">
                    <AvailablePill v-if="row.category" :value="row.available" :category="row.category" />
                    <span v-else class="text-base font-semibold tabular-nums">{{ formatMoney(row.available) }}</span>
                    <UBadge
                      v-if="row.snoozed"
                      color="warning"
                      variant="subtle"
                      size="sm"
                      :label="t('budget.snoozed')" />
                    <UDropdownMenu :items="rowMenuFor(row)" :content="{ align: 'end' }">
                      <UButton
                        :icon="icons.more"
                        color="neutral"
                        variant="ghost"
                        size="xs"
                        :aria-label="t('budget.actionsFor', { name: row.name })" />
                    </UDropdownMenu>
                  </div>
                </div>
              </SwipeRow>
            </li>
            <li v-if="addingCategoryGroupId === group.id" class="flex items-center gap-2 px-3 py-2">
              <UInput
                v-model="newCategoryName"
                data-new-category-input
                size="xs"
                :placeholder="t('budget.newCategoryName')"
                :aria-label="t('budget.newCategoryName')"
                class="min-w-0 flex-1"
                @keydown.enter.prevent="submitCategoryCreate"
                @keydown.esc.prevent="cancelCategoryCreate" />
              <UButton
                :icon="icons.check"
                color="success"
                size="xs"
                :aria-label="t('common.save')"
                :loading="createCategory.isPending.value"
                @click="submitCategoryCreate" />
              <UButton
                :icon="icons.close"
                color="neutral"
                variant="ghost"
                size="xs"
                :aria-label="t('common.cancel')"
                @click="cancelCategoryCreate" />
            </li>
          </ul>
        </UCard>
        <UEmpty v-if="rows.length === 0" :title="t('common.empty')" :icon="icons.empty" />
      </div>

      <aside v-if="isDesktop" class="hidden min-h-0 lg:block">
        <div data-budget-panel-scroll class="h-full overflow-y-auto">
          <CategoryPanel
            v-if="selected"
            :category="selected"
            :transactions="recentItems"
            :month="month"
            :target-saving="target.isPending.value"
            :edit-target-token="targetEditToken"
            @assign="assignSelected"
            @snooze="snoozeSelected"
            @move="moveSelected"
            @save-target="saveSelectedTarget" />
          <UEmpty v-else :title="t('budget.panelEmpty')" :icon="icons.target" />
        </div>
      </aside>
    </div>

    <USlideover
      :open="!isDesktop && selected !== null"
      :title="selected?.name ?? t('budget.panelTitle')"
      @update:open="
        (value: boolean) => {
          if (!value) selectedId = null;
        }
      ">
      <template #body>
        <CategoryPanel
          v-if="selected"
          :category="selected"
          :transactions="recentItems"
          :month="month"
          :target-saving="target.isPending.value"
          :edit-target-token="targetEditToken"
          @assign="assignSelected"
          @snooze="snoozeSelected"
          @move="moveSelected"
          @save-target="saveSelectedTarget" />
      </template>
    </USlideover>

    <UModal v-model:open="moveOpen" :title="t('budget.moveTitle')" :dismissible="false">
      <template #body>
        <UForm :schema="moveSchema" :state="moveState" class="space-y-4" @submit="submitMove">
          <UFormField :label="t('budget.moveFrom')" name="from" required>
            <USelectMenu
              v-model="moveState.from"
              :items="categoryOptions"
              label-key="label"
              value-key="value"
              search-input
              class="w-full" />
          </UFormField>
          <UFormField :label="t('budget.moveTo')" name="to" required>
            <USelectMenu
              v-model="moveState.to"
              :items="categoryOptions"
              label-key="label"
              value-key="value"
              search-input
              class="w-full" />
          </UFormField>
          <UFormField :label="t('common.amount')" name="amount" required>
            <UInput v-model="moveState.amount" inputmode="decimal" class="w-full text-right tabular-nums" />
          </UFormField>
        </UForm>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="moveOpen = false" />
          <UButton :label="t('budget.move')" :loading="movement.isPending.value" @click="submitMove" />
        </div>
      </template>
    </UModal>

    <div v-if="contextEdit" class="fixed inset-0 z-50" role="presentation" @mousedown.self="closeContext">
      <UCard
        class="absolute w-80 shadow-xl"
        :style="{ left: `${contextLeft}px`, top: `${contextTop}px` }"
        :ui="{ body: 'space-y-2 p-2.5 sm:p-2.5' }">
        <UInput
          ref="contextInput"
          v-model="contextEdit.name"
          autofocus
          class="w-full"
          :aria-label="contextEdit.kind === 'group' ? t('budget.contextEditGroup') : t('budget.contextEditCategory')"
          @keydown.enter="saveContext"
          @keydown.esc="closeContext" />
        <div class="flex flex-wrap items-center gap-2">
          <UButton
            color="neutral"
            variant="outline"
            size="sm"
            :label="contextEdit.hidden ? t('budget.unhide') : t('budget.hide')"
            @click="toggleContextHidden" />
          <UButton color="error" variant="subtle" size="sm" :label="t('common.delete')" @click="deleteContext" />
          <div class="ml-auto flex items-center gap-2">
            <UButton color="neutral" variant="outline" size="sm" :label="t('common.cancel')" @click="closeContext" />
            <UButton size="sm" :label="t('common.save')" @click="saveContext" />
          </div>
        </div>
      </UCard>
    </div>

    <div v-if="cellMenu" class="fixed inset-0 z-50" role="presentation" @mousedown.self="closeCellMenu">
      <UCard
        class="absolute w-52 shadow-xl"
        :style="{ left: `${cellMenuLeft}px`, top: `${cellMenuTop}px` }"
        :ui="{ body: 'space-y-1 p-1 sm:p-1' }">
        <UButton
          v-for="item in cellMenu.items"
          :key="item.label"
          color="neutral"
          variant="ghost"
          size="sm"
          block
          class="justify-start"
          :icon="item.icon"
          :label="item.label"
          :disabled="item.disabled"
          @click="runCellMenu(item)" />
      </UCard>
    </div>
  </AppLayout>
</template>
