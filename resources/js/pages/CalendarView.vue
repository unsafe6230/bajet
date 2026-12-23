<script setup lang="ts">
import { useToast } from "@nuxt/ui/composables/useToast";
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";

import EventChip from "@/components/calendar/EventChip.vue";
import MonthGrid from "@/components/calendar/MonthGrid.vue";
import ReminderModal from "@/components/calendar/ReminderModal.vue";
import YearGrid from "@/components/calendar/YearGrid.vue";
import { t } from "@/i18n/id";
import AppLayout from "@/layouts/AppLayout.vue";
import { useRouteBudgetId } from "@/lib/budgetRoute";
import {
  calendarEvents,
  calendarRange,
  eventsByDate,
  isValidISODate,
  isoDate,
  monthDays,
  parseISO,
  shiftCalendarDate,
  type CalendarEvent,
  type CalendarView,
} from "@/lib/calendar";
import type { Reminder } from "@/lib/contracts/reminders";
import { monthLabel, shortDate, todayISO } from "@/lib/dates";
import { icons } from "@/lib/icons";
import { formatMinor, formatMoney, minorFromWire } from "@/lib/money";
import { useMonthQuery } from "@/queries/budget";
import { useCategoriesQuery } from "@/queries/ledger";
import { useCalendarQuery, useCompleteReminderMutation, useDeleteReminderMutation } from "@/queries/reminders";

const route = useRoute();
const router = useRouter();
const toast = useToast();
const budgetId = useRouteBudgetId();
const today = ref(todayISO());

const view = computed<CalendarView>(() => (String(route.query.view ?? "month") === "year" ? "year" : "month"));
const anchorDate = computed(() => {
  const raw = typeof route.query.date === "string" ? route.query.date : "";
  return isValidISODate(raw) ? raw : today.value;
});
const anchor = computed(() => parseISO(anchorDate.value));
const range = computed(() => calendarRange(view.value, anchor.value));
const calendar = useCalendarQuery(
  budgetId,
  computed(() => range.value.from),
  computed(() => range.value.to),
);
const categories = useCategoriesQuery(budgetId);
const complete = useCompleteReminderMutation();
const remove = useDeleteReminderMutation();

const events = computed(() => calendarEvents(calendar.data.value));
const grouped = computed(() => eventsByDate(events.value));
const days = computed(() => (view.value === "year" ? [] : monthDays(anchor.value)));

const selectedDate = ref(anchorDate.value);
watch(anchorDate, (value) => {
  selectedDate.value = value;
});
const selectedEvent = ref<CalendarEvent | null>(null);
const selectedDateEvents = computed(() => grouped.value.get(selectedDate.value) ?? []);

const selectedMonth = computed(() => (selectedEvent.value?.date ?? selectedDate.value).slice(0, 7));
const monthView = useMonthQuery(budgetId, selectedMonth);
const linkedCategory = computed(() => {
  const categoryId = selectedEvent.value?.categoryId;
  if (!categoryId) {
    return null;
  }
  for (const group of monthView.data.value?.groups ?? []) {
    for (const category of group.categories) {
      if (category.id === categoryId) {
        return category;
      }
    }
  }
  return null;
});

const viewOptions = computed(() => [
  { label: t("calendar.month"), value: "month" },
  { label: t("calendar.year"), value: "year" },
]);

const title = computed(() => {
  if (view.value === "year") {
    return String(anchor.value.getUTCFullYear());
  }
  return monthLabel(anchorDate.value.slice(0, 7));
});

const recurrenceText = computed(() => {
  const reminder = selectedEvent.value?.reminder;
  if (!reminder) {
    return "";
  }
  if (reminder.recurrence === "none") {
    return t("reminder.noRecurrence");
  }
  const labels: Record<string, string> = {
    daily: t("reminder.repeatUnitDay"),
    weekly: t("reminder.repeatUnitWeek"),
    monthly: t("reminder.repeatUnitMonth"),
    yearly: t("reminder.repeatUnitYear"),
  };
  return t("reminder.repeatSuffix", {
    count: reminder.repeat_every,
    unit: labels[reminder.recurrence] ?? reminder.recurrence,
  });
});

const formOpen = ref(false);
const formReminder = ref<Reminder | null>(null);
const formDate = ref(today.value);
const deleteOpen = ref(false);
const deleteTarget = ref<Reminder | null>(null);

function hasAmount(event: CalendarEvent | null): boolean {
  return event !== null && minorFromWire(event.amount) !== 0;
}

function updateQuery(nextView: CalendarView, nextDate: string): void {
  void router.replace({ query: { ...route.query, view: nextView, date: nextDate } });
}

function setView(nextView: CalendarView): void {
  updateQuery(nextView, anchorDate.value);
}

const monthDirection = ref<"next" | "prev">("next");
const monthTransition = computed(() => `month-${monthDirection.value}`);

function shift(delta: number): void {
  monthDirection.value = delta < 0 ? "prev" : "next";
  const next = shiftCalendarDate(view.value, anchor.value, delta);
  updateQuery(view.value, isoDate(next));
}

function goToday(): void {
  const value = todayISO();
  today.value = value;
  updateQuery(view.value, value);
}

let wheelAccum = 0;
let wheelLocked = false;
let wheelLockTimer: number | null = null;

function resetWheelLock(): void {
  if (wheelLockTimer !== null) {
    window.clearTimeout(wheelLockTimer);
  }
  wheelLockTimer = window.setTimeout(() => {
    wheelLocked = false;
    wheelLockTimer = null;
  }, 180);
}

function onMonthWheel(event: WheelEvent): void {
  if (event.ctrlKey) {
    return;
  }
  event.preventDefault();
  if (wheelLocked) {
    resetWheelLock();
    return;
  }
  wheelAccum += event.deltaY;
  if (Math.abs(wheelAccum) < 24) {
    return;
  }
  const direction = wheelAccum > 0 ? 1 : -1;
  wheelAccum = 0;
  wheelLocked = true;
  shift(direction);
  resetWheelLock();
}

function selectDate(date: string): void {
  selectedDate.value = date;
  selectedEvent.value = null;
  if (view.value === "year") {
    updateQuery("month", date);
  }
}

function selectMonth(date: string): void {
  updateQuery("month", date);
}

function selectEvent(event: CalendarEvent): void {
  selectedDate.value = event.date;
  selectedEvent.value = event;
}

function openCreate(): void {
  formReminder.value = null;
  formDate.value = selectedDate.value;
  formOpen.value = true;
}

function openEdit(): void {
  const reminder = selectedEvent.value?.reminder;
  if (!reminder) {
    return;
  }
  formReminder.value = reminder;
  formDate.value = reminder.due_on;
  formOpen.value = true;
}

function onSaved(saved: Reminder): void {
  selectedEvent.value = null;
  selectedDate.value = saved.due_on;
}

function completeSelected(): void {
  const reminder = selectedEvent.value?.reminder;
  if (!reminder) {
    return;
  }
  complete.mutate(
    { budgetId: budgetId.value, reminderId: reminder.public_id },
    {
      onSuccess: () => {
        selectedEvent.value = null;
        toast.add({ title: t("reminder.completed"), duration: 2500 });
      },
    },
  );
}

function openDelete(): void {
  const reminder = selectedEvent.value?.reminder;
  if (!reminder) {
    return;
  }
  deleteTarget.value = reminder;
  deleteOpen.value = true;
}

function confirmDelete(): void {
  const target = deleteTarget.value;
  if (!target) {
    return;
  }
  remove.mutate(
    { budgetId: budgetId.value, reminderId: target.public_id },
    {
      onSuccess: () => {
        deleteOpen.value = false;
        deleteTarget.value = null;
        selectedEvent.value = null;
        toast.add({ title: t("reminder.deleted"), duration: 2500 });
      },
    },
  );
}

function isTypingTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) {
    return false;
  }
  return target.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(target.tagName);
}

function onKeydown(event: KeyboardEvent): void {
  if (formOpen.value || deleteOpen.value) {
    if (event.key === "Escape") {
      formOpen.value = false;
      deleteOpen.value = false;
    }
    return;
  }
  if (isTypingTarget(event.target) || event.metaKey || event.ctrlKey || event.altKey) {
    return;
  }
  const key = event.key.toLowerCase();
  if (key === "t") {
    goToday();
  } else if (key === "m") {
    setView("month");
  } else if (key === "y") {
    setView("year");
  } else if (key === "n") {
    openCreate();
  } else if (key === "arrowleft") {
    shift(-1);
  } else if (key === "arrowright") {
    shift(1);
  } else if (key === "escape") {
    selectedEvent.value = null;
  } else {
    return;
  }
  event.preventDefault();
}

onMounted(() => window.addEventListener("keydown", onKeydown));
onUnmounted(() => {
  window.removeEventListener("keydown", onKeydown);
  if (wheelLockTimer !== null) {
    window.clearTimeout(wheelLockTimer);
  }
});
</script>

<template>
  <AppLayout :title="t('calendar.title')" hide-navbar hide-undo>
    <template #toolbar>
      <header class="bajet-page-header px-4 py-3 sm:px-5">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h1 class="text-highlighted text-xl font-semibold">{{ t("calendar.title") }}</h1>
            <p class="text-muted text-sm">{{ title }}</p>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <UFieldGroup>
              <UButton :icon="icons.previous" color="neutral" :aria-label="t('calendar.prev')" @click="shift(-1)" />
              <UButton color="neutral" :label="t('calendar.today')" @click="goToday" />
              <UButton :icon="icons.next" color="neutral" :aria-label="t('calendar.next')" @click="shift(1)" />
            </UFieldGroup>
            <UTabs
              :items="viewOptions"
              :model-value="view"
              :content="false"
              size="sm"
              :aria-label="t('calendar.view')"
              @update:model-value="(value: string | number) => setView(String(value) as CalendarView)" />
            <UButton :icon="icons.add" :label="t('calendar.newReminder')" @click="openCreate" />
          </div>
        </div>
      </header>
    </template>

    <div class="grid gap-3 px-4 py-3 sm:px-5 lg:grid-cols-[minmax(0,1fr)_340px]">
      <div class="min-w-0 space-y-3">
        <UAlert
          v-if="calendar.isError.value"
          color="error"
          variant="subtle"
          :icon="icons.warning"
          :title="t('common.error')"
          :actions="[{ label: t('common.retry'), onClick: () => calendar.refetch() }]" />
        <div v-if="view === 'month'" @wheel="onMonthWheel">
          <Transition :name="monthTransition" mode="out-in">
            <MonthGrid
              :key="anchorDate.slice(0, 7)"
              :days="days"
              :events="grouped"
              :selected-date="selectedDate"
              :month="anchor.getUTCMonth()"
              :today="today"
              @select-date="selectDate"
              @select-event="selectEvent" />
          </Transition>
        </div>
        <YearGrid
          v-else
          :year="anchor.getUTCFullYear()"
          :events="grouped"
          :today="today"
          @select-date="selectDate"
          @select-month="selectMonth" />
      </div>

      <UCard class="h-fit">
        <template #header>
          <div class="flex items-center justify-between gap-2">
            <h2 class="text-highlighted text-sm font-semibold">{{ t("calendar.detail") }}</h2>
            <UBadge color="neutral" variant="subtle" :label="shortDate(selectedDate)" />
          </div>
        </template>

        <div v-if="selectedEvent" class="space-y-4">
          <div class="space-y-1">
            <div class="flex items-center gap-2">
              <UBadge
                :color="selectedEvent.kind === 'reminder' ? 'primary' : 'neutral'"
                variant="subtle"
                size="sm"
                :label="selectedEvent.kind === 'reminder' ? t('calendar.reminder') : t('calendar.schedule')" />
              <span class="text-muted text-xs">{{ shortDate(selectedEvent.date) }}</span>
            </div>
            <h3 class="text-highlighted text-base font-semibold">{{ selectedEvent.title }}</h3>
            <p v-if="selectedEvent.notes" class="text-muted text-sm">{{ selectedEvent.notes }}</p>
          </div>

          <dl class="space-y-2 text-sm">
            <div v-if="hasAmount(selectedEvent)" class="flex items-center justify-between gap-2">
              <dt class="text-muted">{{ t("reminder.amount") }}</dt>
              <dd class="text-highlighted font-medium tabular-nums">{{ formatMoney(selectedEvent.amount) }}</dd>
            </div>
            <div v-if="selectedEvent.categoryId" class="flex items-center justify-between gap-2">
              <dt class="text-muted">{{ t("calendar.category") }}</dt>
              <dd class="text-highlighted">{{ selectedEvent.categoryName }}</dd>
            </div>
            <div v-if="selectedEvent.reminder" class="flex items-center justify-between gap-2">
              <dt class="text-muted">{{ t("reminder.recurrence") }}</dt>
              <dd class="text-highlighted">{{ recurrenceText }}</dd>
            </div>
          </dl>

          <div v-if="selectedEvent.categoryId" class="border-default space-y-2 border-t pt-3">
            <h4 class="text-muted text-xs font-semibold tracking-wide uppercase">{{ t("calendar.funding") }}</h4>
            <template v-if="linkedCategory">
              <div class="flex items-center justify-between gap-2 text-sm">
                <span class="text-muted">{{ t("budget.columnAvailable") }}</span>
                <span class="text-highlighted font-medium tabular-nums">
                  {{ formatMinor(minorFromWire(linkedCategory.available_minor)) }}
                </span>
              </div>
              <UAlert
                v-if="linkedCategory.available_minor && minorFromWire(linkedCategory.available_minor) < 0"
                color="error"
                variant="subtle"
                :title="t('calendar.fundingAvailable', { amount: formatMoney(linkedCategory.available_minor) })" />
              <UAlert
                v-else-if="linkedCategory.target && minorFromWire(linkedCategory.target.underfunded_minor) > 0"
                color="warning"
                variant="subtle"
                :title="
                  t('calendar.fundingUnderfunded', { amount: formatMoney(linkedCategory.target.underfunded_minor) })
                " />
              <UAlert
                v-else-if="linkedCategory.target"
                color="success"
                variant="subtle"
                :title="t('calendar.fundingFull')" />
              <p v-else class="text-muted text-xs">{{ t("calendar.fundingNone") }}</p>
            </template>
            <p v-else class="text-muted text-xs">{{ t("common.loading") }}</p>
          </div>

          <div v-if="selectedEvent.reminder" class="border-default flex flex-wrap gap-2 border-t pt-3">
            <UButton
              :icon="icons.check"
              :label="t('reminder.complete')"
              :loading="complete.isPending.value"
              size="sm"
              @click="completeSelected" />
            <UButton
              :icon="icons.edit"
              :label="t('common.edit')"
              color="neutral"
              variant="outline"
              size="sm"
              @click="openEdit" />
            <UButton
              :icon="icons.delete"
              :label="t('common.delete')"
              color="error"
              variant="ghost"
              size="sm"
              @click="openDelete" />
          </div>
        </div>

        <div v-else-if="selectedDateEvents.length > 0" class="space-y-2">
          <EventChip
            v-for="event in selectedDateEvents"
            :key="event.key"
            :event="event"
            show-amount
            @select="selectEvent(event)" />
        </div>
        <UEmpty v-else :title="t('calendar.detailEmpty')" :icon="icons.calendar" size="sm" variant="naked" />
      </UCard>
    </div>

    <ReminderModal
      :open="formOpen"
      :budget-id="budgetId"
      :reminder="formReminder"
      :categories="categories.data.value?.items ?? []"
      :default-date="formDate"
      @close="formOpen = false"
      @saved="onSaved" />

    <UModal v-model:open="deleteOpen" :dismissible="false">
      <template #header>
        <h2 class="text-highlighted text-base font-semibold">{{ t("reminder.deleteTitle") }}</h2>
      </template>
      <template #body>
        <p class="text-default text-sm">
          {{ t("reminder.deleteBody", { title: deleteTarget?.title ?? "" }) }}
        </p>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="deleteOpen = false" />
          <UButton color="error" :label="t('common.delete')" :loading="remove.isPending.value" @click="confirmDelete" />
        </div>
      </template>
    </UModal>
  </AppLayout>
</template>
