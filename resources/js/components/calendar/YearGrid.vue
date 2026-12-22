<script setup lang="ts">
import { computed } from "vue";

import { t } from "@/i18n/id";
import type { CalendarEvent } from "@/lib/calendar";
import { isoDate, monthDays } from "@/lib/calendar";
import { monthName } from "@/lib/dates";

const props = defineProps<{ year: number; events: Map<string, CalendarEvent[]>; today: string }>();
const emit = defineEmits<{ selectDate: [date: string]; selectMonth: [date: string] }>();

const monthOptions = computed(() =>
  Array.from({ length: 12 }, (_, index) => {
    const month = `${props.year}-${String(index + 1).padStart(2, "0")}`;
    const first = new Date(Date.UTC(props.year, index, 1));
    return { index, month, name: monthName(month), days: monthDays(first) };
  }),
);

function hasEvents(day: Date): boolean {
  return (props.events.get(isoDate(day)) ?? []).length > 0;
}
</script>

<template>
  <div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
    <UCard v-for="entry in monthOptions" :key="entry.month" :ui="{ body: 'p-3' }">
      <template #header>
        <UButton
          color="neutral"
          variant="ghost"
          size="xs"
          block
          class="justify-between px-1"
          @click="emit('selectMonth', `${entry.month}-01`)">
          <span class="text-highlighted text-sm font-semibold">{{ entry.name }}</span>
          <span class="text-muted text-xs tabular-nums">{{ entry.month.slice(0, 4) }}</span>
        </UButton>
      </template>
      <div class="grid grid-cols-7 gap-0.5">
        <UButton
          v-for="day in entry.days"
          :key="isoDate(day)"
          color="neutral"
          :variant="hasEvents(day) ? 'soft' : 'ghost'"
          :class="[
            'h-7 min-w-0 justify-center rounded px-0 text-[10px] font-normal tabular-nums',
            day.getUTCMonth() !== entry.index ? 'text-dimmed' : '',
            hasEvents(day) ? 'text-primary font-semibold' : '',
            isoDate(day) === today ? 'ring-primary ring-1' : '',
          ]"
          :aria-label="`${t('calendar.title')} ${isoDate(day)}`"
          @click="emit('selectDate', isoDate(day))">
          {{ day.getUTCDate() }}
        </UButton>
      </div>
    </UCard>
  </div>
</template>
