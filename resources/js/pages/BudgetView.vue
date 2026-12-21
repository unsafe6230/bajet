<script setup lang="ts">
import { useToast } from "@nuxt/ui/composables/useToast";
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { z } from "zod";

import AvailablePill from "@/components/budget/AvailablePill.vue";
import CategoryPanel from "@/components/budget/CategoryPanel.vue";
import InlineAmount from "@/components/budget/InlineAmount.vue";
import { useShortcuts } from "@/composables/useShortcuts";
import { t } from "@/i18n/id";
import AppLayout from "@/layouts/AppLayout.vue";
import type { MonthCategory, MonthView } from "@/lib/contracts/budget";
import { currentMonth, monthLabel, monthName, shiftMonth } from "@/lib/dates";
import { icons } from "@/lib/icons";
import { formatAmountInput, formatMinor, formatMoney, minorFromWire, minorToWire, parseAmountInput } from "@/lib/money";
import {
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
  children: BudgetRow[];
}

interface BudgetColumn {
  id: string;
  header: string;
  accessorKey?: string;
  meta?: { class?: { th?: string; td?: string } };
}

const filters = computed(() => [
  { value: "all", label: t("budget.filterAll") },
  { value: "under", label: t("budget.filterUnder") },
  { value: "left", label: t("budget.filterLeft") },
  { value: "over", label: t("budget.filterOver") },
  { value: "skipped", label: t("budget.filterSkipped") },
]);

const columns: BudgetColumn[] = [
  { id: "name", header: t("budget.group"), accessorKey: "name" },
  { id: "assigned", header: t("budget.columnAssigned"), meta: { class: { th: "text-right", td: "text-right" } } },
  {
    id: "activity",
    header: t("budget.columnActivity"),
    meta: { class: { th: "hidden text-right sm:table-cell", td: "hidden text-right sm:table-cell" } },
  },
  { id: "available", header: t("budget.columnAvailable"), meta: { class: { th: "text-right", td: "text-right" } } },
  { id: "actions", header: "", meta: { class: { th: "w-10", td: "w-10" } } },
];

const route = useRoute();
const router = useRouter();
const toast = useToast();
const budgets = useBudgetsQuery();
const budgetId = computed(() => budgets.data.value?.items[0]?.public_id ?? "");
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

const rows = computed<BudgetRow[]>(() => {
  const groups = view.data.value?.groups ?? [];
  return groups
    .map((group) => ({ group, categories: group.categories.filter(matches) }))
    .filter((entry) => entry.categories.length > 0)
    .map((entry) => ({
      id: entry.group.id,
      name: entry.group.name,
      assigned: sumOf(entry.categories, "assigned_minor"),
      activity: sumOf(entry.categories, "activity_minor"),
      available: sumOf(entry.categories, "available_minor"),
      target: null,
      snoozed: false,
      hidden: entry.group.is_hidden,
      category: null,
      children: entry.categories.map((category) => ({
        id: category.id,
        name: category.name,
        assigned: category.assigned_minor,
        activity: category.activity_minor,
        available: category.available_minor,
        target: category.target,
        snoozed: category.target?.snoozed ?? false,
        hidden: category.is_hidden,
        category,
        children: [],
      })),
    }));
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

const groupOpen = ref(false);
const groupState = ref({ name: "" });

function openGroupCreate(): void {
  groupState.value = { name: "" };
  groupOpen.value = true;
}

function submitGroupCreate(): void {
  const name = groupState.value.name.trim();
  if (name === "") {
    return;
  }
  createGroup.mutate(
    { budgetId: budgetId.value, body: { name, sort_order: allGroups.value.length, is_hidden: false } },
    { onSuccess: () => (groupOpen.value = false) },
  );
}

const categoryOpen = ref(false);
const categoryState = ref({ groupId: "", name: "" });
const groupOptions = computed(() => allGroups.value.map((group) => ({ label: group.name, value: group.public_id })));

function openCategoryCreate(groupId?: string): void {
  categoryState.value = { groupId: groupId ?? allGroups.value[0]?.public_id ?? "", name: "" };
  categoryOpen.value = true;
}

function submitCategoryCreate(): void {
  const name = categoryState.value.name.trim();
  if (name === "" || categoryState.value.groupId === "") {
    return;
  }
  const siblings = allCategories.value.filter((entry) => entry.group_public_id === categoryState.value.groupId);
  createCategory.mutate(
    {
      budgetId: budgetId.value,
      body: { group_public_id: categoryState.value.groupId, name, sort_order: siblings.length, is_hidden: false },
    },
    { onSuccess: () => (categoryOpen.value = false) },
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
  contextEdit.value = edit;
  void nextTick(() => contextInput.value?.inputRef?.focus());
}

function closeContext(): void {
  contextEdit.value = null;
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
  const rowElement = element?.closest("tbody tr");
  if (!rowElement) {
    return;
  }
  const body = rowElement.parentElement;
  if (!body) {
    return;
  }
  const index = Array.from(body.children).indexOf(rowElement);
  const flat = rows.value.flatMap((group) => [group, ...(expanded.value[group.id] === false ? [] : group.children)]);
  const name = rowElement.querySelector("td")?.innerText.trim().split("\n")[0] ?? "";
  const row = flat.find((entry) => entry.name === name) ?? flat[index];
  if (!row) {
    return;
  }
  event.preventDefault();
  if (row.category) {
    openCategoryContext(row, event.clientX, event.clientY);
  } else {
    openGroupContext(row, event.clientX, event.clientY);
  }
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

function assignRow(row: { original: BudgetRow }, minor: number): void {
  if (row.original.category) {
    assign(row.original.category, minor);
  }
}

function selectRow(_event: Event, row: { original: BudgetRow }): void {
  if (row.original.category) {
    selectedId.value = row.original.category.id;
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
  void router.push(`/budget/${shiftMonth(month.value, delta)}`);
}

function goToMonth(value: string): void {
  void router.push(`/budget/${value}`);
}

function openActiveRowMenu(event: KeyboardEvent): void {
  if (event.key !== "Enter") {
    return;
  }
  const target = event.target as HTMLElement | null;
  if (!target || target.closest("button, input, a, [contenteditable]")) {
    return;
  }
  const trigger = target.closest("tr")?.querySelector<HTMLButtonElement>("[data-row-actions]");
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

function targetSelected(): void {
  if (selected.value) {
    openTarget(selected.value);
  }
}

function toggleSnooze(category: MonthCategory): void {
  snooze.mutate({
    budgetId: budgetId.value,
    month: month.value,
    categoryId: category.id,
    snoozed: !category.target?.snoozed,
  });
}

const assignOpen = ref(false);
const assignDrafts = ref<Record<string, string>>({});

const underfunded = computed(() =>
  categories.value
    .filter(
      (category) => category.target && minorFromWire(category.target.underfunded_minor) > 0 && !category.target.snoozed,
    )
    .map((category) => ({ category, underfundedMinor: minorFromWire(category.target?.underfunded_minor ?? "0.00") })),
);

function fillDrafts(): void {
  assignDrafts.value = Object.fromEntries(
    underfunded.value.map((entry) => [entry.category.id, formatAmountInput(entry.underfundedMinor)]),
  );
}

function openAssign(): void {
  fillDrafts();
  assignOpen.value = true;
}

function submitAssign(): void {
  const items = underfunded.value.flatMap((entry) => {
    const parsed = parseAmountInput(assignDrafts.value[entry.category.id] ?? "");
    const original = minorFromWire(entry.category.assigned_minor);
    return parsed === null ? [] : [{ categoryId: entry.category.id, amountMinor: original + parsed }];
  });
  if (items.length === 0) {
    assignOpen.value = false;
    return;
  }
  bulkAssignment.mutate(
    { budgetId: budgetId.value, month: month.value, items },
    { onSuccess: () => (assignOpen.value = false) },
  );
}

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

const targetSchema = z.object({
  cadence: z.string().min(1),
  behavior: z.string().min(1),
  amount: z.string().min(1, t("budget.amountRequired")),
});

const targetOpen = ref(false);
const targetState = ref({ cadence: "monthly", behavior: "set_aside", amount: "" });

const cadenceOptions = computed(() => [
  { label: t("budget.cadenceMonthly"), value: "monthly" },
  { label: t("budget.cadenceWeekly"), value: "weekly" },
  { label: t("budget.cadenceYearly"), value: "yearly" },
  { label: t("budget.cadenceCustom"), value: "custom" },
  { label: t("budget.cadenceByDate"), value: "by_date" },
]);

const behaviorOptions = computed(() => [
  { label: t("budget.behaviorSetAside"), value: "set_aside" },
  { label: t("budget.behaviorRefill"), value: "refill" },
  { label: t("budget.behaviorHaveBalance"), value: "have_balance" },
]);

function openTarget(category: MonthCategory): void {
  selectedId.value = category.id;
  targetState.value = {
    cadence: category.target?.cadence ?? "monthly",
    behavior: category.target?.behavior ?? "set_aside",
    amount: formatAmountInput(minorFromWire(category.target?.amount_minor ?? "0.00")),
  };
  targetOpen.value = true;
}

function submitTarget(): void {
  const parsed = parseAmountInput(targetState.value.amount);
  if (parsed === null || parsed <= 0 || selectedId.value === null) {
    return;
  }
  target.mutate(
    {
      budgetId: budgetId.value,
      categoryId: selectedId.value,
      cadence: targetState.value.cadence,
      behavior: targetState.value.behavior,
      amountMinor: parsed,
    },
    { onSuccess: () => (targetOpen.value = false) },
  );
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
  search: () => router.push("/transactions"),
  add: () => router.push("/transactions"),
  next: () => moveSelection(1),
  previous: () => moveSelection(-1),
  escape: () => {
    selectedId.value = null;
  },
});

function rowMenuFor(row: BudgetRow) {
  if (!row.category) {
    return [
      [
        { label: t("budget.addCategory"), icon: icons.add, onSelect: () => openCategoryCreate(row.id) },
        { label: t("budget.editGroup"), icon: icons.edit, onSelect: () => openEditorFromMenu(row) },
      ],
      [
        {
          label: row.hidden ? t("budget.unhide") : t("budget.hide"),
          icon: row.hidden ? icons.show : icons.hide,
          onSelect: () => setHidden("group", row.id, !row.hidden),
        },
        { label: t("settings.orderUp"), icon: icons.up, onSelect: () => moveGroup(row.id, -1) },
        { label: t("settings.orderDown"), icon: icons.down, onSelect: () => moveGroup(row.id, 1) },
      ],
      [
        {
          label: t("budget.deleteGroup"),
          icon: icons.delete,
          color: "error",
          onSelect: () => removeGroup.mutate({ budgetId: budgetId.value, groupId: row.id }),
        },
      ],
    ];
  }
  const category = row.category;
  return [
    [
      { label: t("budget.move"), icon: icons.move, onSelect: () => openMove(row.id) },
      { label: t("budget.plan"), icon: icons.preferences, onSelect: () => openTarget(category) },
      { label: t("budget.snooze"), icon: icons.snooze, onSelect: () => toggleSnooze(category) },
    ],
    [
      { label: t("budget.editCategory"), icon: icons.edit, onSelect: () => openEditorFromMenu(row) },
      { label: t("budget.addCategory"), icon: icons.add, onSelect: () => openCategoryCreate(contextGroupFor(row)) },
      {
        label: row.hidden ? t("budget.unhide") : t("budget.hide"),
        icon: row.hidden ? icons.show : icons.hide,
        onSelect: () => setHidden("category", row.id, !row.hidden),
      },
    ],
    [
      { label: t("settings.orderUp"), icon: icons.up, onSelect: () => moveCategory(row.id, -1) },
      { label: t("settings.orderDown"), icon: icons.down, onSelect: () => moveCategory(row.id, 1) },
      {
        label: t("budget.deleteCategory"),
        icon: icons.delete,
        color: "error",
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

function rowClass(row: { original: BudgetRow }): string {
  const classes = row.original.category ? [] : ["bg-elevated/40"];
  if (row.original.hidden) {
    classes.push("opacity-60");
  }
  if (row.original.category?.id === selectedId.value) {
    classes.push("bajet-budget-row-selected");
  }
  return classes.join(" ");
}

function selectChild(row: BudgetRow): void {
  if (row.category) {
    selectedId.value = row.category.id;
  }
}
</script>

<template>
  <AppLayout :title="t('nav.budget')" hide-navbar>
    <header class="bajet-page-header px-4 py-3 sm:px-6">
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
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <div
            class="bajet-rta-card"
            :class="rtaMinor < 0 ? 'bajet-rta-negative' : 'bajet-rta-positive'"
            aria-live="polite"
            :aria-label="t('budget.ariaTotal', { amount: rta })">
            <p class="text-base font-semibold tabular-nums sm:text-lg">{{ rta }}</p>
            <p class="text-[11px] font-medium">
              {{ rtaMinor < 0 ? t("budget.rtaNegative") : t("budget.rta") }}
            </p>
          </div>
          <UButton
            color="success"
            :label="t('budget.assign')"
            :icon="icons.add"
            :disabled="!hasBudget || underfunded.length === 0"
            @click="openAssign" />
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
          @click="openGroupCreate" />
      </div>
    </header>

    <div class="grid gap-4 p-4 sm:p-6 lg:grid-cols-[minmax(0,1fr)_22rem]">
      <div
        v-if="isWide"
        class="min-w-0 overflow-x-auto"
        @keydown.capture="openActiveRowMenu"
        @contextmenu.capture="captureBudgetContext">
        <UTable
          v-model:expanded="expanded"
          :data="rows"
          :columns="columns"
          :loading="view.isPending.value"
          :get-row-id="rowId"
          :get-sub-rows="subRows"
          :on-select="selectRow"
          :meta="{ class: { tr: rowClass } }"
          :empty="t('common.empty')"
          :ui="{
            th: 'px-3 py-2 text-xs font-semibold uppercase tracking-wide text-muted',
            td: 'px-3 py-2 align-middle empty:hidden',
          }">
          <template #name-cell="{ row }">
            <div v-if="!row.original.category" class="flex items-center gap-2">
              <UButton
                v-if="row.original.children.length > 0"
                :icon="icons.next"
                color="neutral"
                variant="ghost"
                size="xs"
                :aria-label="t('budget.toggleGroup', { name: row.original.name })"
                :class="row.getIsExpanded() ? 'rotate-90' : ''"
                @click="row.toggleExpanded()" />
              <span class="text-highlighted text-sm font-semibold">{{ row.original.name }}</span>
              <UBadge
                v-if="row.original.hidden"
                color="neutral"
                variant="subtle"
                size="sm"
                :label="t('budget.hidden')" />
              <UButton
                :icon="icons.add"
                color="neutral"
                variant="ghost"
                size="xs"
                :aria-label="`${t('budget.addCategory')} ${row.original.name}`"
                @click.stop="openCategoryCreate(row.original.id)" />
            </div>
            <div v-else class="flex min-w-0 flex-col gap-1 md:pl-5">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-highlighted text-sm font-medium">{{ row.original.name }}</span>
                <UBadge
                  v-if="row.original.hidden"
                  color="neutral"
                  variant="subtle"
                  size="sm"
                  :label="t('budget.hidden')" />
                <UBadge
                  v-if="row.original.snoozed"
                  color="warning"
                  variant="subtle"
                  size="sm"
                  :label="t('budget.snoozed')" />
              </div>
              <p
                v-if="row.original.category && categoryHint(row.original.category)"
                class="text-xs"
                :class="minorFromWire(row.original.available) < 0 ? 'text-error font-medium' : 'text-muted'">
                {{ categoryHint(row.original.category) }}
              </p>
              <UProgress
                v-if="row.original.category?.target && !row.original.snoozed"
                :model-value="fundedPercent(row.original.category)"
                :color="fundedColor(row.original.category)"
                size="xs"
                class="max-w-48" />
            </div>
          </template>

          <template #assigned-cell="{ row }">
            <span v-if="!row.original.category" class="text-highlighted text-sm font-medium tabular-nums">
              {{ formatMoney(row.original.assigned) }}
            </span>
            <InlineAmount
              v-else
              :value="row.original.category.assigned_minor"
              :label="`${t('budget.columnAssigned')} ${row.original.name}`"
              @save="(minor: number) => assignRow(row, minor)" />
          </template>

          <template #activity-cell="{ row }">
            <span
              class="tabular-nums"
              :class="!row.original.category ? 'text-highlighted text-sm font-medium' : 'text-muted text-sm'">
              {{ formatMoney(row.original.activity) }}
            </span>
          </template>

          <template #available-cell="{ row }">
            <span
              v-if="!row.original.category"
              class="text-sm font-semibold tabular-nums"
              :class="minorFromWire(row.original.available) < 0 ? 'text-error' : 'text-highlighted'">
              {{ formatMoney(row.original.available) }}
            </span>
            <AvailablePill v-else :value="row.original.available" :category="row.original.category" />
          </template>

          <template #actions-cell="{ row }">
            <UDropdownMenu :items="rowMenuFor(row.original)" :content="{ align: 'end' }">
              <UButton
                :icon="icons.more"
                color="neutral"
                variant="ghost"
                size="xs"
                data-row-actions
                :aria-label="t('budget.actionsFor', { name: row.original.name })" />
            </UDropdownMenu>
          </template>
        </UTable>
      </div>

      <div v-else class="min-w-0 space-y-3">
        <UCard
          v-for="group in rows"
          :key="group.id"
          :class="group.hidden ? 'opacity-60' : ''"
          :ui="{ body: 'p-0 sm:p-0' }">
          <template #header>
            <div class="flex items-center justify-between gap-2">
              <div class="flex min-w-0 flex-wrap items-center gap-2">
                <h2 class="text-highlighted text-sm font-semibold">{{ group.name }}</h2>
                <UBadge v-if="group.hidden" color="neutral" variant="subtle" size="sm" :label="t('budget.hidden')" />
                <UButton
                  :icon="icons.add"
                  color="neutral"
                  variant="ghost"
                  size="xs"
                  :aria-label="`${t('budget.addCategory')} ${group.name}`"
                  @click="openCategoryCreate(group.id)" />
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
              v-for="row in group.children"
              :key="row.id"
              class="flex items-start justify-between gap-3 px-4 py-3"
              :class="row.category?.id === selectedId ? 'bajet-budget-row-selected' : ''">
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-2">
                  <UButton
                    color="neutral"
                    variant="ghost"
                    size="sm"
                    class="max-w-full justify-start px-0 font-medium"
                    :label="row.name"
                    @click="selectChild(row)" />
                  <UBadge v-if="row.hidden" color="neutral" variant="subtle" size="sm" :label="t('budget.hidden')" />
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
                <UBadge v-if="row.snoozed" color="warning" variant="subtle" size="sm" :label="t('budget.snoozed')" />
                <UDropdownMenu :items="rowMenuFor(row)" :content="{ align: 'end' }">
                  <UButton
                    :icon="icons.more"
                    color="neutral"
                    variant="ghost"
                    size="xs"
                    :aria-label="t('budget.actionsFor', { name: row.name })" />
                </UDropdownMenu>
              </div>
            </li>
          </ul>
        </UCard>
        <UEmpty v-if="rows.length === 0" :title="t('common.empty')" :icon="icons.empty" />
      </div>

      <aside v-if="isDesktop" class="hidden lg:block">
        <div class="sticky top-4">
          <CategoryPanel
            v-if="selected"
            :category="selected"
            :transactions="recentItems"
            @assign="assignSelected"
            @snooze="snoozeSelected"
            @move="moveSelected"
            @target="targetSelected" />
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
          @assign="assignSelected"
          @snooze="snoozeSelected"
          @move="moveSelected"
          @target="targetSelected" />
      </template>
    </USlideover>

    <UModal v-model:open="assignOpen" :title="t('budget.assignTitle')" :dismissible="false">
      <template #body>
        <UEmpty v-if="underfunded.length === 0" :title="t('budget.assignEmpty')" :icon="icons.check" size="sm" />
        <div v-else class="divide-default divide-y">
          <UFormField
            v-for="entry in underfunded"
            :key="entry.category.id"
            :label="entry.category.name"
            :hint="t('budget.statusUnder', { amount: formatMinor(entry.underfundedMinor) })"
            class="py-2">
            <UInput
              v-model="assignDrafts[entry.category.id]"
              inputmode="decimal"
              class="w-full text-right tabular-nums" />
          </UFormField>
        </div>
      </template>
      <template #footer>
        <div class="flex w-full items-center justify-between gap-2">
          <UButton color="neutral" variant="outline" :label="t('budget.fillAll')" @click="fillDrafts" />
          <div class="flex gap-2">
            <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="assignOpen = false" />
            <UButton :label="t('common.save')" @click="submitAssign" />
          </div>
        </div>
      </template>
    </UModal>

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

    <UModal v-model:open="targetOpen" :title="t('budget.planTitle')" :dismissible="false">
      <template #body>
        <UForm :schema="targetSchema" :state="targetState" class="space-y-4" @submit="submitTarget">
          <UFormField :label="t('budget.planCadence')" name="cadence">
            <USelectMenu
              v-model="targetState.cadence"
              :items="cadenceOptions"
              label-key="label"
              value-key="value"
              class="w-full" />
          </UFormField>
          <UFormField :label="t('budget.planBehavior')" name="behavior">
            <USelectMenu
              v-model="targetState.behavior"
              :items="behaviorOptions"
              label-key="label"
              value-key="value"
              class="w-full" />
          </UFormField>
          <UFormField :label="t('settings.targetAmount')" name="amount" required>
            <UInput v-model="targetState.amount" inputmode="decimal" class="w-full text-right tabular-nums" />
          </UFormField>
        </UForm>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="targetOpen = false" />
          <UButton :label="t('common.save')" :loading="target.isPending.value" @click="submitTarget" />
        </div>
      </template>
    </UModal>

    <UModal v-model:open="groupOpen" :title="t('budget.addGroup')" :dismissible="false">
      <template #body>
        <UFormField :label="t('settings.groupName')" required>
          <UInput v-model="groupState.name" autofocus class="w-full" @keydown.enter="submitGroupCreate" />
        </UFormField>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="groupOpen = false" />
          <UButton :label="t('common.save')" :loading="createGroup.isPending.value" @click="submitGroupCreate" />
        </div>
      </template>
    </UModal>

    <UModal v-model:open="categoryOpen" :title="t('budget.addCategory')" :dismissible="false">
      <template #body>
        <div class="space-y-4">
          <UFormField :label="t('budget.group')" required>
            <USelectMenu
              v-model="categoryState.groupId"
              :items="groupOptions"
              label-key="label"
              value-key="value"
              class="w-full" />
          </UFormField>
          <UFormField :label="t('settings.categoryName')" required>
            <UInput v-model="categoryState.name" autofocus class="w-full" @keydown.enter="submitCategoryCreate" />
          </UFormField>
        </div>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="categoryOpen = false" />
          <UButton :label="t('common.save')" :loading="createCategory.isPending.value" @click="submitCategoryCreate" />
        </div>
      </template>
    </UModal>

    <div v-if="contextEdit" class="fixed inset-0 z-50" role="presentation" @mousedown.self="closeContext">
      <UCard
        class="absolute w-80 shadow-xl"
        :style="{ left: `${contextLeft}px`, top: `${contextTop}px` }"
        :ui="{ body: 'space-y-3 p-3' }">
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
  </AppLayout>
</template>
