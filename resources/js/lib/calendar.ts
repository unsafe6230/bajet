import type { CalendarData, CalendarReminder, CalendarSchedule } from "@/lib/contracts/reminders";

export type CalendarView = "week" | "month" | "year";

export interface CalendarEvent {
  key: string;
  kind: "reminder" | "schedule";
  publicId: string;
  title: string;
  date: string;
  amount: string;
  notes: string;
  categoryId: string | null;
  categoryName: string | null;
  reminder: CalendarReminder | null;
  schedule: CalendarSchedule | null;
}

export function parseISO(value: string): Date {
  const [year, month, day] = value.split("-").map(Number);
  return new Date(Date.UTC(year ?? 1970, (month ?? 1) - 1, day ?? 1));
}

export function isoDate(value: Date): string {
  const year = String(value.getUTCFullYear()).padStart(4, "0");
  const month = String(value.getUTCMonth() + 1).padStart(2, "0");
  const day = String(value.getUTCDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

export function isValidISODate(value: string): boolean {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) {
    return false;
  }
  return isoDate(parseISO(value)) === value;
}

export function addDays(value: Date, days: number): Date {
  return new Date(Date.UTC(value.getUTCFullYear(), value.getUTCMonth(), value.getUTCDate() + days));
}

export function addMonths(value: Date, months: number): Date {
  const year = value.getUTCFullYear();
  const month = value.getUTCMonth() + months;
  const target = new Date(Date.UTC(year, month, 1));
  const lastDay = new Date(Date.UTC(target.getUTCFullYear(), target.getUTCMonth() + 1, 0)).getUTCDate();
  return new Date(Date.UTC(target.getUTCFullYear(), target.getUTCMonth(), Math.min(value.getUTCDate(), lastDay)));
}

export function addYears(value: Date, years: number): Date {
  return addMonths(value, years * 12);
}

export function startOfWeek(value: Date): Date {
  const day = value.getUTCDay();
  const offset = day === 0 ? -6 : 1 - day;
  return addDays(value, offset);
}

export function startOfMonth(value: Date): Date {
  return new Date(Date.UTC(value.getUTCFullYear(), value.getUTCMonth(), 1));
}

export function endOfMonth(value: Date): Date {
  return new Date(Date.UTC(value.getUTCFullYear(), value.getUTCMonth() + 1, 0));
}

export function weekDays(value: Date): Date[] {
  const start = startOfWeek(value);
  return Array.from({ length: 7 }, (_, index) => addDays(start, index));
}

export function monthDays(value: Date): Date[] {
  const start = startOfWeek(startOfMonth(value));
  return Array.from({ length: 42 }, (_, index) => addDays(start, index));
}

export function yearDays(value: Date): Date[] {
  const start = new Date(Date.UTC(value.getUTCFullYear(), 0, 1));
  const end = new Date(Date.UTC(value.getUTCFullYear(), 11, 31));
  const days: Date[] = [];
  for (let cursor = start; cursor <= end; cursor = addDays(cursor, 1)) {
    days.push(cursor);
  }
  return days;
}

export function calendarRange(view: CalendarView, value: Date): { from: string; to: string } {
  if (view === "week") {
    const days = weekDays(value);
    return { from: isoDate(days[0] as Date), to: isoDate(days[6] as Date) };
  }
  if (view === "year") {
    return { from: `${value.getUTCFullYear()}-01-01`, to: `${value.getUTCFullYear()}-12-31` };
  }
  const days = monthDays(value);
  return { from: isoDate(days[0] as Date), to: isoDate(days[days.length - 1] as Date) };
}

export function shiftCalendarDate(view: CalendarView, value: Date, delta: number): Date {
  if (view === "week") {
    return addDays(value, delta * 7);
  }
  if (view === "year") {
    return addYears(value, delta);
  }
  return addMonths(value, delta);
}

export function calendarEvents(data: CalendarData | undefined): CalendarEvent[] {
  if (!data) {
    return [];
  }
  const reminders: CalendarEvent[] = data.reminders.map((reminder) => ({
    key: `reminder:${reminder.public_id}:${reminder.date}`,
    kind: "reminder",
    publicId: reminder.public_id,
    title: reminder.title,
    date: reminder.date,
    amount: reminder.amount,
    notes: reminder.notes,
    categoryId: reminder.category_public_id,
    categoryName: reminder.category_name,
    reminder,
    schedule: null,
  }));
  const schedules: CalendarEvent[] = data.schedules.map((schedule) => ({
    key: `schedule:${schedule.public_id}:${schedule.date}`,
    kind: "schedule",
    publicId: schedule.public_id,
    title: schedule.name,
    date: schedule.date,
    amount: schedule.amount,
    notes: schedule.memo,
    categoryId: schedule.category_public_id,
    categoryName: schedule.category_name,
    reminder: null,
    schedule,
  }));
  return [...reminders, ...schedules].sort((left, right) => {
    if (left.date !== right.date) {
      return left.date.localeCompare(right.date);
    }
    if (left.kind !== right.kind) {
      return left.kind === "reminder" ? -1 : 1;
    }
    return left.title.localeCompare(right.title);
  });
}

export function eventsByDate(events: readonly CalendarEvent[]): Map<string, CalendarEvent[]> {
  const grouped = new Map<string, CalendarEvent[]>();
  for (const event of events) {
    const list = grouped.get(event.date) ?? [];
    list.push(event);
    grouped.set(event.date, list);
  }
  return grouped;
}
