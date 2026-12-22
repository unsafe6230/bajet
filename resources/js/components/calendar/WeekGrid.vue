<script setup lang="ts">
import { computed } from "vue";

import EventChip from "@/components/calendar/EventChip.vue";
import { t } from "@/i18n/id";
import type { CalendarEvent } from "@/lib/calendar";
import { isoDate } from "@/lib/calendar";
import { shortDate } from "@/lib/dates";

const props = defineProps<{
  days: Date[];
  events: Map<string, CalendarEvent[]>;
  selectedDate: string;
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
</script>

<template>
  <div class="grid gap-2 md:grid-cols-7">
    <UCard
      v-for="(day, index) in props.days"
      :key="isoDate(day)"
      :class="isoDate(day) === props.selectedDate ? 'ring-primary ring-2' : ''"
      :ui="{ body: 'p-2 sm:p-2.5' }">
      <template #header>
        <UButton
          color="neutral"
          variant="ghost"
          block
          size="xs"
          class="justify-between px-1"
          @click="emit('selectDate', isoDate(day))">
          <span class="text-muted text-xs font-medium">{{ weekdays[index] }}</span>
          <span
            class="text-highlighted text-xs font-semibold tabular-nums"
            :class="isoDate(day) === today ? 'text-primary' : ''">
            {{ shortDate(isoDate(day)) }}
          </span>
        </UButton>
      </template>
      <div class="flex min-h-16 flex-col gap-1">
        <EventChip
          v-for="event in eventsFor(day)"
          :key="event.key"
          :event="event"
          show-amount
          @select="emit('selectEvent', event)" />
        <p v-if="eventsFor(day).length === 0" class="text-dimmed py-2 text-center text-xs">
          {{ t("common.emptyValue") }}
        </p>
      </div>
    </UCard>
  </div>
</template>
