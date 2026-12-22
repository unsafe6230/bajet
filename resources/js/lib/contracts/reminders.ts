import { z } from "zod";

export const reminderRecurrenceSchema = z.enum(["none", "daily", "weekly", "monthly", "yearly"]);

export const reminderSchema = z.object({
  public_id: z.string().min(1),
  title: z.string(),
  notes: z.string(),
  due_on: z.string(),
  recurrence: reminderRecurrenceSchema,
  repeat_every: z.number().int(),
  lead_days: z.number().int(),
  amount: z.string(),
  category_public_id: z.string().nullable(),
  category_name: z.string().nullable(),
  is_active: z.boolean(),
  last_done_on: z.string().nullable(),
  completed_at: z.string().nullable(),
});

export const reminderListSchema = z.object({
  items: z.array(reminderSchema),
  page: z.object({ page: z.number(), per_page: z.number(), total: z.number(), has_next: z.boolean() }),
});

export const calendarReminderSchema = z.object({
  public_id: z.string().min(1),
  title: z.string(),
  notes: z.string(),
  date: z.string(),
  due_on: z.string(),
  recurrence: reminderRecurrenceSchema,
  repeat_every: z.number().int(),
  lead_days: z.number().int(),
  amount: z.string(),
  category_public_id: z.string().nullable(),
  category_name: z.string().nullable(),
  is_active: z.boolean(),
  last_done_on: z.string().nullable(),
  completed_at: z.string().nullable(),
});

export const calendarScheduleSchema = z.object({
  public_id: z.string().min(1),
  name: z.string(),
  date: z.string(),
  due_on: z.string(),
  frequency: z.enum(["weekly", "monthly", "yearly"]),
  amount: z.string(),
  memo: z.string(),
  account_public_id: z.string().min(1),
  category_public_id: z.string().nullable(),
  category_name: z.string().nullable(),
});

export const calendarSchema = z.object({
  from: z.string(),
  to: z.string(),
  reminders: z.array(calendarReminderSchema),
  schedules: z.array(calendarScheduleSchema),
});

export type Reminder = z.infer<typeof reminderSchema>;
export type ReminderList = z.infer<typeof reminderListSchema>;
export type CalendarReminder = z.infer<typeof calendarReminderSchema>;
export type CalendarSchedule = z.infer<typeof calendarScheduleSchema>;
export type CalendarData = z.infer<typeof calendarSchema>;
export type ReminderRecurrence = z.infer<typeof reminderRecurrenceSchema>;
