import { z } from "zod";

export const budgetSummarySchema = z.object({
  public_id: z.string().min(1),
  name: z.string().min(1),
  currency: z.string(),
  timezone: z.string(),
  first_month: z.string(),
  role: z.enum(["owner", "member"]),
});

export const budgetListSchema = z.object({ items: z.array(budgetSummarySchema) });

export const monthTargetSchema = z.object({
  cadence: z.enum(["weekly", "monthly", "yearly", "custom", "by_date"]),
  behavior: z.enum(["set_aside", "refill", "have_balance"]),
  amount_minor: z.string(),
  underfunded_minor: z.string(),
  due_day: z.number().int().nullable(),
  due_month: z.number().int().nullable(),
  due_date: z.string().nullable(),
  repeat_months: z.number().int().nullable(),
  start_month: z.string().nullable(),
  end_month: z.string().nullable(),
  snoozed: z.boolean(),
});

export const monthCategorySchema = z.object({
  id: z.string().min(1),
  name: z.string(),
  assigned_minor: z.string(),
  activity_minor: z.string(),
  available_minor: z.string(),
  target: monthTargetSchema.nullable(),
  is_hidden: z.boolean(),
});

export const monthGroupSchema = z.object({
  id: z.string().min(1),
  name: z.string(),
  sort_order: z.number(),
  is_hidden: z.boolean(),
  is_locked: z.boolean(),
  categories: z.array(monthCategorySchema),
});

export const paymentCategorySchema = z.object({
  id: z.string().min(1),
  available_minor: z.string(),
  assigned_minor: z.string(),
  activity_minor: z.string(),
});

export const creditAccountSchema = z.object({
  account_id: z.string().min(1),
  name: z.string(),
  balance_minor: z.string(),
  payment_category: paymentCategorySchema.nullable(),
});

export const monthViewSchema = z.object({
  month: z.string(),
  rta_minor: z.string(),
  income_minor: z.string(),
  assigned_minor: z.string(),
  activity_minor: z.string(),
  overspend_minor: z.string(),
  groups: z.array(monthGroupSchema),
  credit_accounts: z.array(creditAccountSchema),
});

export const monthListSchema = z.object({ first_month: z.string(), items: z.array(z.object({ month: z.string() })) });

export type BudgetSummary = z.infer<typeof budgetSummarySchema>;
export type MonthTarget = z.infer<typeof monthTargetSchema>;
export type MonthCategory = z.infer<typeof monthCategorySchema>;
export type MonthGroup = z.infer<typeof monthGroupSchema>;
export type MonthView = z.infer<typeof monthViewSchema>;
export type CreditAccount = z.infer<typeof creditAccountSchema>;
