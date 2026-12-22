<script setup lang="ts">
import { computed } from "vue";

import EventChip from "@/components/calendar/EventChip.vue";
import { t } from "@/i18n/id";
import type { CalendarEvent } from "@/lib/calendar";
import { isoDate } from "@/lib/calendar";

const props = defineProps<{
  days: Date[];
  events: Map<string, CalendarEvent[]>;
  selectedDate: string;
  month: number;
  today: string;
}>();
const emit = defineEmits<{ selectDate: [date: string]; selectEvent: [event: CalendarEvent] }>();

const weekdays = computed(() => [
  t("calendar.weekdayMon"),
  t("calendar.weekdayTue"),
  t("calendar.weekdayWed"),
  t("calendar.weekdayThu"),
  t("calendar.weekdayFri"),
  t("calendar.weekdaySat"),
  t("calendar.weekdaySun"),
]);

function eventsFor(day: Date): CalendarEvent[] {
  return props.events.get(isoDate(day)) ?? [];
}

function isOutside(day: Date): boolean {
  return day.getUTCMonth() !== props.month;
}

function cellClass(day: Date): string {
  const date = isoDate(day);
  const classes = ["min-h-24 w-full items-start justify-start rounded-none border-0 p-1.5 text-left font-normal"];
  if (isOutside(day)) {
    classes.push("text-dimmed");
  }
  if (date === props.selectedDate) {
    classes.push("bg-primary/10 ring-primary ring-2 ring-inset");
  }
  return classes.join(" ");
}
</script>

<template>
  <div class="border-default overflow-hidden rounded-lg border">
    <div class="bg-elevated border-default grid grid-cols-7 border-b">
      <p v-for="weekday in weekdays" :key="weekday" class="text-muted px-2 py-2 text-center text-xs font-medium">
        {{ weekday }}
      </p>
    </div>
    <div class="grid grid-cols-7">
      <UButton
        v-for="day in days"
        :key="isoDate(day)"
        color="neutral"
        variant="ghost"
        block
        :class="cellClass(day)"
        :aria-label="isoDate(day)"
        @click="emit('selectDate', isoDate(day))">
        <span class="flex w-full min-w-0 flex-col gap-1">
          <span class="text-xs font-semibold tabular-nums" :class="isoDate(day) === today ? 'text-primary' : ''">
            {{ day.getUTCDate() }}
          </span>
          <EventChip
            v-for="event in eventsFor(day).slice(0, 3)"
            :key="event.key"
            :event="event"
            @select="emit('selectEvent', event)" />
          <span v-if="eventsFor(day).length > 3" class="text-muted text-[10px]">
            {{ t("calendar.more", { count: eventsFor(day).length - 3 }) }}
          </span>
        </span>
      </UButton>
    </div>
  </div>
</template>
